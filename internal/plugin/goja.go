package plugin

import (
	"bytes"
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
	serverID string
	mu       sync.Mutex
	active   sync.WaitGroup
	stopping chan struct{}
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
	ctxRun, cancel := context.WithCancel(context.Background())
	instance := &gojaVM{vm: vm, cancel: cancel, pluginID: m.ID, serverID: host.ServerID, stopping: make(chan struct{})}
	runtimeKey := m.ID + "\x00" + host.ServerID
	g.mu.Lock()
	if g.runtimes == nil {
		g.runtimes = map[string]*gojaVM{}
	}
	if old := g.runtimes[runtimeKey]; old != nil {
		old.cancel()
		old.vm.Interrupt("plugin replaced")
	}
	g.runtimes[runtimeKey] = instance
	g.mu.Unlock()
	g.expose(vm, host)
	done := make(chan struct{})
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
		instance.mu.Lock()
		close(instance.stopping)
		instance.mu.Unlock()
		<-done
		g.remove(runtimeKey, instance)
		return nil, err
	}
	stop := func() {
		cancel()
		vm.Interrupt("plugin stopped")
		<-done
		instance.mu.Lock()
		close(instance.stopping)
		instance.mu.Unlock()
		instance.active.Wait()
		g.remove(runtimeKey, instance)
	}
	return stop, nil
}
func (g *GojaRuntime) remove(key string, want *gojaVM) {
	g.mu.Lock()
	if g.runtimes[key] == want {
		delete(g.runtimes, key)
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
	instance := g.getRuntime(h.PluginID, h.ServerID)
	logger := map[string]func(...any){"info": func(v ...any) { g.log(h, "info", v) }, "warn": func(v ...any) { g.log(h, "warn", v) }, "error": func(v ...any) { g.log(h, "error", v) }}
	_ = vm.Set("logger", logger)
	_ = vm.Set("plugin", map[string]any{"id": h.PluginID, "serverId": h.ServerID})
	_ = vm.Set("on", func(event string, fn func(goja.FunctionCall) goja.Value) error {
		if !h.Permissions["events"] || h.Events == nil {
			return errors.New("events permission denied")
		}
		_, err := h.Events.SubscribeScoped(h.PluginID, h.ServerID, event, 0, func(ctx context.Context, e EventEnvelope) (EventResult, error) {
			if instance == nil {
				return EventResult{}, errors.New("plugin runtime unavailable")
			}
			var out EventResult
			err := g.invoke(instance, ctx, func() error {
				v := fn(goja.FunctionCall{This: vm.ToValue(nil), Arguments: []goja.Value{vm.ToValue(e)}})
				return vm.ExportTo(v, &out)
			})
			return out, err
		})
		return err
	})
	if h.Config != nil && h.Permissions["config"] {
		_ = vm.Set("config", map[string]any{"get": func(key string) (any, error) {
			value, err := h.Config.Get(context.Background(), key)
			if err != nil {
				return nil, err
			}
			var out any
			err = json.Unmarshal(value, &out)
			return out, err
		}, "set": func(key string, value any) error {
			raw, err := json.Marshal(value)
			if err != nil {
				return err
			}
			return h.Config.Set(context.Background(), key, raw)
		}})
	}
	if h.Storage != nil && h.Permissions["storage"] {
		storage := map[string]any{
			"get": func(key string) (any, error) {
				value, err := h.Storage.Get(context.Background(), key)
				if err != nil {
					return nil, err
				}
				var out any
				err = json.Unmarshal(value, &out)
				return out, err
			},
			"set": func(key string, value any) error {
				raw, err := json.Marshal(value)
				if err != nil {
					return err
				}
				return h.Storage.Set(context.Background(), key, raw)
			},
			"delete": func(key string) error { return h.Storage.Delete(context.Background(), key) },
		}
		_ = vm.Set("storage", storage)
	}
	if h.HTTP != nil && h.Permissions["http"] {
		_ = vm.Set("http", map[string]any{"get": func(rawURL string) (any, error) {
			status, body, err := h.HTTP.Do(context.Background(), "GET", rawURL, nil)
			return map[string]any{"status": status, "body": string(body)}, err
		}})
	}
	if h.UI != nil && h.Permissions["ui"] {
		_ = vm.Set("registerPage", func(id, title string, schema any, options map[string]goja.Value) error {
			raw, err := json.Marshal(schema)
			if err != nil {
				return err
			}
			page := Page{ID: id, PluginID: h.PluginID, ServerID: h.ServerID, Title: title, Schema: raw, Actions: map[string]PageAction{}}
			if value, ok := options["load"]; ok {
				if load, ok := goja.AssertFunction(value); ok {
					page.Load = func(ctx context.Context, req PageRequest) (any, error) {
						var out any
						err := g.invoke(instance, ctx, func() error {
							v, e := load(vm.ToValue(nil), vm.ToValue(req))
							if e != nil {
								return e
							}
							return vm.ExportTo(v, &out)
						})
						return out, err
					}
				}
			}
			if value, ok := options["actions"]; ok {
				if actions, ok := value.(*goja.Object); ok {
					for _, action := range actions.Keys() {
						if fn, ok := goja.AssertFunction(actions.Get(action)); ok {
							actionName, callback := action, fn
							page.Actions[actionName] = func(ctx context.Context, req ActionRequest) (any, error) {
								var out any
								err := g.invoke(instance, ctx, func() error {
									v, e := callback(vm.ToValue(nil), vm.ToValue(req))
									if e != nil {
										return e
									}
									return vm.ExportTo(v, &out)
								})
								return out, err
							}
						}
					}
				}
			}
			return h.UI.RegisterPage(page)
		})
	}
}

func (g *GojaRuntime) getRuntime(pluginID, serverID string) *gojaVM {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.runtimes[pluginID+"\x00"+serverID]
}
func (g *GojaRuntime) invoke(instance *gojaVM, ctx context.Context, fn func() error) error {
	instance.mu.Lock()
	select {
	case <-instance.stopping:
		instance.mu.Unlock()
		return errors.New("plugin is stopping")
	default:
	}
	instance.active.Add(1)
	instance.mu.Unlock()
	defer instance.active.Done()
	instance.mu.Lock()
	defer instance.mu.Unlock()
	return g.run(ctx, instance.vm, fn)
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
	if !c.allowedHost(host) {
		return 0, nil, errors.New("HTTP host is not allowed")
	}
	transport := &http.Transport{Proxy: nil, DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		dialHost, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(strings.Trim(dialHost, "[]"), host) {
			return nil, errors.New("redirect host changed")
		}
		ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, err
		}
		for _, candidate := range ips {
			if !candidate.IP.IsGlobalUnicast() || candidate.IP.IsPrivate() || candidate.IP.IsLoopback() || candidate.IP.IsLinkLocalUnicast() || candidate.IP.IsUnspecified() {
				return nil, errors.New("HTTP destination resolves to a non-public address")
			}
		}
		dialer := net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
		var last error
		for _, candidate := range ips {
			conn, e := dialer.DialContext(ctx, network, net.JoinHostPort(candidate.IP.String(), port))
			if e == nil {
				return conn, nil
			}
			last = e
		}
		return nil, last
	}}
	client := &http.Client{Transport: transport, Timeout: 10 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return errors.New("too many redirects")
		}
		if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
			return errors.New("redirect scheme is not allowed")
		}
		if !c.allowedHost(strings.ToLower(req.URL.Hostname())) {
			return errors.New("redirect host is not allowed")
		}
		return nil
	}}
	limit := c.MaxBody
	if limit <= 0 {
		limit = 2 << 20
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(body))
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
func (c SafeHTTPClient) allowedHost(host string) bool {
	if len(c.AllowedHosts) == 0 {
		return false
	}
	for _, allowed := range c.AllowedHosts {
		if strings.EqualFold(host, strings.ToLower(strings.TrimSpace(allowed))) {
			return true
		}
	}
	return false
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
