package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
)

// GojaRuntime starts one isolated VM per enabled plugin. It intentionally supports
// CommonJS only; unrestricted Node APIs, dynamic import, and raw HTML are excluded.
type GojaRuntime struct {
	Timeout  time.Duration
	Logger   Logger
	mu       sync.Mutex
	runtimes map[string]*gojaVM
}
type gojaVM struct {
	vm       *goja.Runtime
	cancel   func()
	pluginID string
}

func NewGojaRuntime(timeout time.Duration, logger Logger) *GojaRuntime {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &GojaRuntime{Timeout: timeout, Logger: logger, runtimes: map[string]*gojaVM{}}
}

func (g *GojaRuntime) Start(ctx context.Context, m Manifest, entry string, host Host) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !host.Permissions["events"] {
		host.Events = nil
	}
	if !host.Permissions["config"] {
		host.Config = nil
	}
	if !host.Permissions["storage"] {
		host.Storage = nil
	}
	if !host.Permissions["http"] {
		host.HTTP = nil
	}
	data, err := os.ReadFile(entry)
	if err != nil {
		return nil, err
	}
	vm := goja.New()
	registry := require.NewRegistry(require.WithGlobalFolders(filepath.Dir(entry)))
	registry.Enable(vm)
	g.expose(vm, host)
	ctxRun, cancel := context.WithCancel(context.Background())
	instance := &gojaVM{vm: vm, cancel: cancel, pluginID: m.ID}
	done := make(chan struct{})
	g.mu.Lock()
	if g.runtimes == nil {
		g.runtimes = map[string]*gojaVM{}
	}
	if old := g.runtimes[m.ID]; old != nil {
		old.cancel()
	}
	g.runtimes[m.ID] = instance
	g.mu.Unlock()
	go func() {
		defer close(done)
		select {
		case <-ctxRun.Done():
			vm.Interrupt("plugin stopped")
		case <-ctx.Done():
			vm.Interrupt("plugin start context canceled")
		}
	}()
	if err := g.run(ctx, vm, func() error { _, e := vm.RunScript(entry, string(data)); return e }); err != nil {
		cancel()
		g.remove(m.ID, instance)
		return nil, err
	}
	stop := func() { cancel(); vm.Interrupt("plugin stopped"); <-done; g.remove(m.ID, instance) }
	return stop, nil
}
func (g *GojaRuntime) remove(id string, want *gojaVM) {
	g.mu.Lock()
	if g.runtimes[id] == want {
		delete(g.runtimes, id)
	}
	g.mu.Unlock()
}
func (g *GojaRuntime) run(ctx context.Context, vm *goja.Runtime, fn func() error) error {
	done := make(chan error, 1)
	go func() { done <- fn() }()
	timer := time.NewTimer(g.Timeout)
	defer timer.Stop()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		vm.Interrupt("context canceled")
		return ctx.Err()
	case <-timer.C:
		vm.Interrupt("execution timeout")
		return errors.New("plugin execution timed out")
	}
}
func (g *GojaRuntime) expose(vm *goja.Runtime, h Host) {
	logger := map[string]func(...any){"info": func(v ...any) { g.log(h, "info", v) }, "warn": func(v ...any) { g.log(h, "warn", v) }, "error": func(v ...any) { g.log(h, "error", v) }}
	_ = vm.Set("logger", logger)
	_ = vm.Set("plugin", map[string]any{"id": h.PluginID, "serverId": h.ServerID})
	_ = vm.Set("on", func(event string, fn func(goja.FunctionCall) goja.Value) error {
		if !h.Permissions["events"] || h.Events == nil {
			return errors.New("events permission denied")
		}
		_, err := h.Events.Subscribe(h.PluginID, event, 0, func(ctx context.Context, e EventEnvelope) (EventResult, error) {
			v := fn(goja.FunctionCall{This: vm.ToValue(nil), Arguments: []goja.Value{vm.ToValue(e)}})
			var out EventResult
			if exportErr := vm.ExportTo(v, &out); exportErr != nil {
				return EventResult{}, exportErr
			}
			return out, nil
		})
		return err
	})
}
func (g *GojaRuntime) log(h Host, level string, args []any) {
	if !h.Permissions["log"] && level != "error" {
		return
	}
	s := make([]string, 0, len(args))
	for _, v := range args {
		s = append(s, fmt.Sprint(v))
	}
	if h.Logger != nil {
		h.Logger.Log(level, strings.Join(s, " "))
	}
	if g.Logger != nil {
		g.Logger.Log(level, strings.Join(s, " "))
	}
}

type ScopedConfig struct {
	PluginID, ServerID string
	Backend            ConfigAPI
}

func (s ScopedConfig) Get(ctx context.Context, key string) (json.RawMessage, error) {
	if s.Backend == nil {
		return nil, errors.New("config unavailable")
	}
	return s.Backend.Get(ctx, s.PluginID+"/"+s.ServerID+"/"+key)
}
func (s ScopedConfig) Set(ctx context.Context, key string, v json.RawMessage) error {
	if s.Backend == nil {
		return errors.New("config unavailable")
	}
	if !json.Valid(v) {
		return errors.New("invalid config JSON")
	}
	return s.Backend.Set(ctx, s.PluginID+"/"+s.ServerID+"/"+key, v)
}

type ScopedStorage struct {
	PluginID string
	Backend  StorageAPI
}

func (s ScopedStorage) Get(ctx context.Context, key string) (json.RawMessage, error) {
	if s.Backend == nil {
		return nil, errors.New("storage unavailable")
	}
	return s.Backend.Get(ctx, s.PluginID+"/"+key)
}
func (s ScopedStorage) Set(ctx context.Context, key string, v json.RawMessage) error {
	if s.Backend == nil {
		return errors.New("storage unavailable")
	}
	return s.Backend.Set(ctx, s.PluginID+"/"+key, v)
}
func (s ScopedStorage) Delete(ctx context.Context, key string) error {
	if s.Backend == nil {
		return errors.New("storage unavailable")
	}
	return s.Backend.Delete(ctx, s.PluginID+"/"+key)
}

type SafeHTTPClient struct {
	Client       *http.Client
	AllowedHosts []string
	MaxBody      int64
}

func (c SafeHTTPClient) Do(ctx context.Context, method, rawURL string, body []byte) (int, []byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return 0, nil, errors.New("only http(s) URLs are allowed")
	}
	if u.User != nil {
		return 0, nil, errors.New("URL credentials are not allowed")
	}
	host := strings.ToLower(u.Hostname())
	ip := net.ParseIP(host)
	if ip != nil && !ip.IsGlobalUnicast() {
		return 0, nil, errors.New("private network destinations are not allowed")
	}
	allowed := false
	for _, h := range c.AllowedHosts {
		if strings.EqualFold(host, h) {
			allowed = true
			break
		}
	}
	if len(c.AllowedHosts) > 0 && !allowed {
		return 0, nil, errors.New("HTTP host is not allowed")
	}
	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	limit := c.MaxBody
	if limit <= 0 {
		limit = 2 << 20
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), strings.NewReader(string(body)))
	if err != nil {
		return 0, nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	b, err := ioReadLimited(resp.Body, limit)
	return resp.StatusCode, b, err
}
func ioReadLimited(r io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, errors.New("HTTP response exceeds limit")
	}
	return b, nil
}
