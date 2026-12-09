package plugin

import (
	"archive/zip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"easybot/internal/model"
)

type fakeServerRepository struct{}

func (fakeServerRepository) Get(_ context.Context, kind, id string) (model.Record, error) {
	if kind != "servers" || id == "" {
		return model.Record{}, os.ErrNotExist
	}
	return model.Record{ID: id, Kind: kind}, nil
}

type fakeRuntime struct {
	starts, stops int
	err           error
	servers       []string
}

func (f *fakeRuntime) Start(_ context.Context, _ Manifest, _ string, host Host) (func(), error) {
	f.starts++
	f.servers = append(f.servers, host.ServerID)
	if f.err != nil {
		return nil, f.err
	}
	return func() { f.stops++ }, nil
}
func writePlugin(t *testing.T, root, id, entry, code string, deps []Dependency) {
	t.Helper()
	dir := filepath.Join(root, id)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	m := Manifest{SchemaVersion: 1, ID: id, Name: id, Version: "1.0.0", Entry: entry, Dependencies: deps}
	data, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, entry), []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
}
func TestInstallEnableDisableBinding(t *testing.T) {
	root := t.TempDir()
	writePlugin(t, root, "demo", "main.js", "module.exports = 1", nil)
	repo := &FileRepository{Path: filepath.Join(root, "state.json")}
	rt := &fakeRuntime{}
	m, err := NewManager(filepath.Join(root, "installed"), repo, rt, nil, fakeServerRepository{})
	if err != nil {
		t.Fatal(err)
	}
	ins, err := m.Install(context.Background(), Source{Path: filepath.Join(root, "demo"), Kind: SourceDirectory})
	if err != nil {
		t.Fatal(err)
	}
	if ins.Manifest.ID != "demo" {
		t.Fatalf("unexpected install: %#v", ins)
	}
	if err = m.Enable(context.Background(), "demo"); err != nil {
		t.Fatal(err)
	}
	if err = m.Enable(context.Background(), "demo"); err != nil {
		t.Fatal(err)
	}
	if rt.starts != 0 {
		t.Fatalf("unbound plugin unexpectedly started: starts=%d", rt.starts)
	}
	b, err := m.Bind(context.Background(), "server-a", "demo", BindingRequest{Enabled: true, Config: json.RawMessage(`{"x":1}`)})
	if err != nil {
		t.Fatal(err)
	}
	if b.ServerID != "server-a" {
		t.Fatal(b)
	}
	loaded, err := repo.Load(context.Background())
	if err != nil || len(loaded.Bindings) != 1 {
		t.Fatalf("state=%#v err=%v", loaded, err)
	}
	if err = m.EnableForServer(context.Background(), "server-a", "demo"); err != nil {
		t.Fatal(err)
	}
	if rt.starts != 1 || len(rt.servers) != 1 || rt.servers[0] != "server-a" {
		t.Fatalf("server scoped starts=%d ids=%v", rt.starts, rt.servers)
	}
	if err = m.Disable(context.Background(), "demo"); err != nil {
		t.Fatal(err)
	}
	if rt.stops != 1 {
		t.Fatalf("stops=%d", rt.stops)
	}
}
func TestDependencyCycle(t *testing.T) {
	root := t.TempDir()
	writePlugin(t, root, "a", "a.js", "", []Dependency{{ID: "b", Required: true}})
	writePlugin(t, root, "b", "b.js", "", []Dependency{{ID: "a", Required: true}})
	m, _ := NewManager(filepath.Join(root, "installed"), &FileRepository{Path: filepath.Join(root, "state.json")}, &fakeRuntime{}, nil, fakeServerRepository{})
	for _, id := range []string{"a", "b"} {
		if _, err := m.Install(context.Background(), Source{Path: filepath.Join(root, id)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.Enable(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
	if m.enableLocked(context.Background(), "a", "server-a", map[string]bool{}, map[string]bool{}) == nil {
		t.Fatal("expected dependency cycle")
	}
}
func TestZipRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "bad.zip")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	w, _ := z.Create("../escape.txt")
	_, _ = w.Write([]byte("bad"))
	_ = z.Close()
	_ = f.Close()
	_, err = stageSource(context.Background(), Source{Path: file, Kind: SourceZip}, filepath.Join(root, "stage"), InstallLimits{})
	if err == nil {
		t.Fatal("expected zip path rejection")
	}
}
func TestEventPriorityCancelAndErrorIsolation(t *testing.T) {
	bus := NewEventBus()
	var order []int
	_, _ = bus.Subscribe("low", "x", 1, func(context.Context, EventEnvelope) (EventResult, error) {
		order = append(order, 1)
		return EventResult{}, nil
	})
	_, _ = bus.Subscribe("broken", "x", 10, func(context.Context, EventEnvelope) (EventResult, error) { return EventResult{}, os.ErrInvalid })
	_, _ = bus.Subscribe("high", "x", 5, func(context.Context, EventEnvelope) (EventResult, error) {
		order = append(order, 5)
		return EventResult{Cancel: true}, nil
	})
	r, err := bus.Publish(context.Background(), EventEnvelope{Type: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if !r.Cancelled || len(r.Errors) != 1 || len(order) != 1 || order[0] != 5 {
		t.Fatalf("result=%#v order=%v", r, order)
	}
}
func TestGojaRunTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	root := t.TempDir()
	entry := filepath.Join(root, "main.js")
	if err := os.WriteFile(entry, []byte("while (true) {}"), 0600); err != nil {
		t.Fatal(err)
	}
	r := NewGojaRuntime(30*time.Millisecond, nil)
	if _, err := r.Start(context.Background(), Manifest{ID: "busy"}, entry, Host{}); err == nil {
		t.Fatal("expected timeout")
	}
}
func TestSingleFileHeaderInstall(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "plugin.js")
	body := "// easybot-manifest: {\"schemaVersion\":1,\"id\":\"single\",\"name\":\"Single\",\"version\":\"1.0.0\"}\nmodule.exports = true"
	if err := os.WriteFile(file, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	stage, err := stageSource(context.Background(), Source{Path: file, Kind: SourceFile}, filepath.Join(root, "stage"), InstallLimits{})
	if err != nil {
		t.Fatal(err)
	}
	if stage.manifest.ID != "single" {
		t.Fatal(stage.manifest)
	}
	stage.cleanup()
}
