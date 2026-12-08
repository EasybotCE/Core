package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type Status string

const (
	StatusInstalled Status = "installed"
	StatusEnabled   Status = "enabled"
	StatusDisabled  Status = "disabled"
	StatusFailed    Status = "failed"
)

type Installation struct {
	Manifest    Manifest  `json:"manifest"`
	SourcePath  string    `json:"sourcePath"`
	InstallDir  string    `json:"installDir"`
	Status      Status    `json:"status"`
	InstalledAt time.Time `json:"installedAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Error       string    `json:"error,omitempty"`
}
type Binding struct {
	ServerID  string          `json:"serverId"`
	PluginID  string          `json:"pluginId"`
	Enabled   bool            `json:"enabled"`
	Config    json.RawMessage `json:"config,omitempty"`
	UpdatedAt time.Time       `json:"updatedAt"`
}
type State struct {
	Installations map[string]Installation `json:"installations"`
	Bindings      map[string]Binding      `json:"bindings"`
}

type Repository interface {
	Load(context.Context) (State, error)
	Save(context.Context, State) error
}
type FileRepository struct {
	Path string
	mu   sync.Mutex
}

func (r *FileRepository) Load(ctx context.Context) (State, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return State{}, err
	}
	data, err := os.ReadFile(r.Path)
	if errors.Is(err, os.ErrNotExist) {
		return newState(), nil
	}
	if err != nil {
		return State{}, err
	}
	var s State
	if err = json.Unmarshal(data, &s); err != nil {
		return State{}, err
	}
	if s.Installations == nil {
		s.Installations = map[string]Installation{}
	}
	if s.Bindings == nil {
		s.Bindings = map[string]Binding{}
	}
	return s, nil
}
func (r *FileRepository) Save(ctx context.Context, s State) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(r.Path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := r.Path + ".tmp"
	if err = os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	if err = os.Rename(tmp, r.Path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
func newState() State {
	return State{Installations: map[string]Installation{}, Bindings: map[string]Binding{}}
}
func bindingKey(server, plugin string) string { return server + "\x00" + plugin }

type Runtime interface {
	Start(context.Context, Manifest, string, Host) (func(), error)
}
type Host struct {
	PluginID    string
	ServerID    string
	Permissions map[string]bool
	Logger      Logger
	Config      ConfigAPI
	Storage     StorageAPI
	HTTP        HTTPAPI
	UI          *UIRegistry
	Events      *EventBus
}
type Logger interface{ Log(level, message string) }
type ConfigAPI interface {
	Get(context.Context, string) (json.RawMessage, error)
	Set(context.Context, string, json.RawMessage) error
}
type StorageAPI interface {
	Get(context.Context, string) (json.RawMessage, error)
	Set(context.Context, string, json.RawMessage) error
	Delete(context.Context, string) error
}
type HTTPAPI interface {
	Do(context.Context, string, string, []byte) (int, []byte, error)
}
type HostFactory func(pluginID, serverID string, permissions []string) Host

type SourceInstaller interface {
	Install(context.Context, Source) (Installation, error)
}
type Manager struct {
	root    string
	repo    Repository
	runtime Runtime
	host    HostFactory
	limits  InstallLimits
	mu      sync.Mutex
	state   State
	running map[string]func()
	events  *EventBus
	ui      *UIRegistry
}

func NewManager(root string, repo Repository, runtime Runtime, host HostFactory) (*Manager, error) {
	if root == "" || repo == nil {
		return nil, errors.New("plugin root and repository are required")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	s, err := repo.Load(context.Background())
	if err != nil {
		return nil, err
	}
	return &Manager{root: root, repo: repo, runtime: runtime, host: host, state: s, running: map[string]func(){}, events: NewEventBus(), ui: NewUIRegistry()}, nil
}
func (m *Manager) Events() *EventBus { return m.events }
func (m *Manager) UI() *UIRegistry   { return m.ui }
func (m *Manager) Install(ctx context.Context, src Source) (Installation, error) {
	stage, err := stageSource(ctx, src, filepath.Join(m.root, ".staging"), m.limits)
	if err != nil {
		return Installation{}, err
	}
	defer stage.cleanup()
	m.mu.Lock()
	defer m.mu.Unlock()
	id := stage.manifest.ID
	target := filepath.Join(m.root, id)
	if existing, ok := m.state.Installations[id]; ok && existing.Status == StatusEnabled {
		return Installation{}, errors.New("disable plugin before replacing it")
	}
	tmp := target + ".installing"
	_ = os.RemoveAll(tmp)
	if err = os.Rename(stage.Root, tmp); err != nil {
		if err = copyTree(stage.Root, tmp, m.limits.withDefaults()); err != nil {
			return Installation{}, err
		}
	}
	oldDir := target + ".previous"
	_ = os.RemoveAll(oldDir)
	if _, statErr := os.Stat(target); statErr == nil {
		if err = os.Rename(target, oldDir); err != nil {
			return Installation{}, err
		}
	}
	if err = os.Rename(tmp, target); err != nil {
		_ = os.Rename(oldDir, target)
		return Installation{}, err
	}
	now := time.Now().UTC()
	if old, ok := m.state.Installations[id]; ok {
		now = old.InstalledAt
	}
	ins := Installation{Manifest: stage.manifest, SourcePath: src.Path, InstallDir: target, Status: StatusInstalled, InstalledAt: now, UpdatedAt: time.Now().UTC()}
	prior, hadPrior := m.state.Installations[id]
	m.state.Installations[id] = ins
	if err = m.persist(ctx); err != nil {
		if hadPrior {
			m.state.Installations[id] = prior
		} else {
			delete(m.state.Installations, id)
		}
		_ = os.RemoveAll(target)
		_ = os.Rename(oldDir, target)
		return Installation{}, err
	}
	_ = os.RemoveAll(oldDir)
	return ins, nil
}
func (m *Manager) List(ctx context.Context) ([]Installation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return m.ListAll(), nil
}

func (m *Manager) ListAll() []Installation {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Installation, 0, len(m.state.Installations))
	for _, i := range m.state.Installations {
		out = append(out, i)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Manifest.ID < out[j].Manifest.ID })
	return out
}
func (m *Manager) Get(ctx context.Context, id string) (Installation, error) {
	if err := ctx.Err(); err != nil {
		return Installation{}, err
	}
	return m.GetByID(id)
}

func (m *Manager) GetByID(id string) (Installation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.state.Installations[id]
	if !ok {
		return Installation{}, os.ErrNotExist
	}
	return v, nil
}
func (m *Manager) Enable(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.enableLocked(ctx, id, map[string]bool{}, map[string]bool{})
}

func (m *Manager) StartEnabled(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := make([]string, 0, len(m.state.Installations))
	for id, installation := range m.state.Installations {
		if installation.Status == StatusEnabled {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		if err := m.enableLocked(ctx, id, map[string]bool{}, map[string]bool{}); err != nil {
			return err
		}
	}
	return nil
}
func (m *Manager) enableLocked(ctx context.Context, id string, visiting map[string]bool, started map[string]bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	ins, ok := m.state.Installations[id]
	if !ok {
		return fmt.Errorf("plugin %s is not installed", id)
	}
	if m.running[id] != nil {
		return nil
	}
	if visiting[id] {
		return fmt.Errorf("dependency cycle at %s", id)
	}
	visiting[id] = true
	for _, dep := range ins.Manifest.Dependencies {
		if !dep.Required {
			continue
		}
		d, exists := m.state.Installations[dep.ID]
		if !exists {
			return fmt.Errorf("required dependency %s is missing", dep.ID)
		}
		if dep.Version != "" && d.Manifest.Version != dep.Version {
			return fmt.Errorf("dependency %s version mismatch", dep.ID)
		}
		if err := m.enableLocked(ctx, dep.ID, visiting, started); err != nil {
			for startedID := range started {
				if stop := m.running[startedID]; stop != nil {
					stop()
					delete(m.running, startedID)
					m.events.UnsubscribePlugin(startedID)
					m.ui.UnregisterPlugin(startedID)
					depIns := m.state.Installations[startedID]
					depIns.Status = StatusInstalled
					m.state.Installations[startedID] = depIns
				}
			}
			return err
		}
	}
	delete(visiting, id)
	if m.runtime == nil {
		return errors.New("plugin runtime is unavailable")
	}
	var host Host
	if m.host != nil {
		host = m.host(id, "", ins.Manifest.Permissions)
	}
	host.PluginID = id
	host.Permissions = permissionSet(ins.Manifest.Permissions)
	host.UI = m.ui
	host.Events = m.events
	stop, err := m.runtime.Start(ctx, ins.Manifest, filepath.Join(ins.InstallDir, ins.Manifest.Entry), host)
	if err != nil {
		ins.Status = StatusFailed
		ins.Error = err.Error()
		ins.UpdatedAt = time.Now().UTC()
		m.state.Installations[id] = ins
		_ = m.persist(ctx)
		return err
	}
	m.running[id] = stop
	started[id] = true
	ins.Status = StatusEnabled
	ins.Error = ""
	ins.UpdatedAt = time.Now().UTC()
	m.state.Installations[id] = ins
	return m.persist(ctx)
}
func (m *Manager) Disable(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.disableLocked(ctx, id)
}
func (m *Manager) disableLocked(ctx context.Context, id string) error {
	if stop := m.running[id]; stop != nil {
		stop()
		delete(m.running, id)
	}
	m.events.UnsubscribePlugin(id)
	m.ui.UnregisterPlugin(id)
	ins, ok := m.state.Installations[id]
	if !ok {
		return os.ErrNotExist
	}
	ins.Status = StatusDisabled
	ins.UpdatedAt = time.Now().UTC()
	m.state.Installations[id] = ins
	return m.persist(ctx)
}
func (m *Manager) Reload(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.state.Installations[id]; !ok {
		return os.ErrNotExist
	}
	if stop := m.running[id]; stop != nil {
		stop()
		delete(m.running, id)
	}
	m.events.UnsubscribePlugin(id)
	m.ui.UnregisterPlugin(id)
	return m.enableLocked(ctx, id, map[string]bool{}, map[string]bool{})
}
func (m *Manager) Remove(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.state.Installations[id]; !ok {
		return os.ErrNotExist
	}
	for _, b := range m.state.Bindings {
		if b.PluginID == id {
			return fmt.Errorf("plugin is bound to server %s", b.ServerID)
		}
	}
	if stop := m.running[id]; stop != nil {
		stop()
		delete(m.running, id)
	}
	m.events.UnsubscribePlugin(id)
	m.ui.UnregisterPlugin(id)
	ins := m.state.Installations[id]
	if err := os.RemoveAll(ins.InstallDir); err != nil {
		return err
	}
	delete(m.state.Installations, id)
	return m.persist(ctx)
}
func (m *Manager) Bind(ctx context.Context, serverID, pluginID string, req BindingRequest) (Binding, error) {
	if serverID == "" {
		return Binding{}, errors.New("server id is required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.state.Installations[pluginID]; !ok {
		return Binding{}, fmt.Errorf("plugin %s is not installed", pluginID)
	}
	raw := req.Config
	if len(raw) > 0 && !json.Valid(raw) {
		return Binding{}, errors.New("binding config must be valid JSON")
	}
	b := Binding{ServerID: serverID, PluginID: pluginID, Enabled: req.Enabled, Config: append(json.RawMessage(nil), raw...), UpdatedAt: time.Now().UTC()}
	m.state.Bindings[bindingKey(serverID, pluginID)] = b
	return b, m.persist(ctx)
}

type BindingRequest struct {
	Enabled bool            `json:"enabled"`
	Config  json.RawMessage `json:"config,omitempty"`
}

func (m *Manager) GetBinding(ctx context.Context, serverID, pluginID string) (Binding, error) {
	if err := ctx.Err(); err != nil {
		return Binding{}, err
	}
	return m.GetBindingByServer(serverID, pluginID)
}

func (m *Manager) GetBindingByServer(serverID, pluginID string) (Binding, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.state.Bindings[bindingKey(serverID, pluginID)]
	if !ok {
		return Binding{}, os.ErrNotExist
	}
	return b, nil
}
func (m *Manager) ListBindings(ctx context.Context, serverID string) ([]Binding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return m.ListBindingsByServer(serverID), nil
}

func (m *Manager) ListBindingsByServer(serverID string) []Binding {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []Binding
	for _, b := range m.state.Bindings {
		if b.ServerID == serverID {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PluginID < out[j].PluginID })
	return out
}
func (m *Manager) Unbind(ctx context.Context, serverID, pluginID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.state.Bindings, bindingKey(serverID, pluginID))
	return m.persist(ctx)
}
func (m *Manager) persist(ctx context.Context) error { return m.repo.Save(ctx, m.state) }
func permissionSet(in []string) map[string]bool {
	out := map[string]bool{}
	for _, p := range in {
		out[p] = true
	}
	return out
}
