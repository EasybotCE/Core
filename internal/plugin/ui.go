package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"sync"
)

type PageRequest struct {
	ServerID string
	Query    map[string]string
}
type ActionRequest struct {
	ServerID string
	Input    json.RawMessage
}
type PageLoader func(context.Context, PageRequest) (any, error)
type PageAction func(context.Context, ActionRequest) (any, error)
type Page struct {
	ID       string                `json:"id"`
	PluginID string                `json:"pluginId"`
	ServerID string                `json:"serverId,omitempty"`
	Title    string                `json:"title"`
	Menu     string                `json:"menu,omitempty"`
	Schema   json.RawMessage       `json:"schema"`
	Load     PageLoader            `json:"-"`
	Actions  map[string]PageAction `json:"-"`
}
type UIRegistry struct {
	mu    sync.RWMutex
	pages map[string]Page
}

func NewUIRegistry() *UIRegistry { return &UIRegistry{pages: map[string]Page{}} }
func (r *UIRegistry) RegisterPage(p Page) error {
	if p.PluginID == "" || p.ID == "" || p.Title == "" {
		return errors.New("plugin, page id and title are required")
	}
	if len(p.Schema) == 0 || !json.Valid(p.Schema) {
		return errors.New("page schema must be valid JSON")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	key := p.PluginID + "/" + p.ID
	if _, ok := r.pages[key]; ok {
		return errors.New("page already registered")
	}
	if p.Actions == nil {
		p.Actions = map[string]PageAction{}
	}
	r.pages[key] = p
	return nil
}
func (r *UIRegistry) List(pluginID string) []Page {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []Page
	for _, p := range r.pages {
		if pluginID == "" || p.PluginID == pluginID {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].PluginID == out[j].PluginID {
			return out[i].ID < out[j].ID
		}
		return out[i].PluginID < out[j].PluginID
	})
	return out
}
func (r *UIRegistry) Get(pluginID, pageID string) (Page, error) { return r.get(pluginID, pageID) }
func (r *UIRegistry) Load(ctx context.Context, pluginID, pageID string, req PageRequest) (any, error) {
	p, err := r.get(pluginID, pageID)
	if err != nil {
		return nil, err
	}
	if p.Load == nil {
		return nil, nil
	}
	return p.Load(ctx, req)
}
func (r *UIRegistry) Invoke(ctx context.Context, pluginID, pageID, action string, req ActionRequest) (any, error) {
	p, err := r.get(pluginID, pageID)
	if err != nil {
		return nil, err
	}
	fn := p.Actions[action]
	if fn == nil {
		return nil, errors.New("page action not found")
	}
	return fn(ctx, req)
}
func (r *UIRegistry) get(pluginID, pageID string) (Page, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.pages[pluginID+"/"+pageID]
	if !ok {
		return Page{}, errors.New("page not found")
	}
	return p, nil
}
func (r *UIRegistry) UnregisterPlugin(pluginID string) { r.UnregisterPluginServer(pluginID, "") }
func (r *UIRegistry) UnregisterPluginServer(pluginID, serverID string) {
	r.mu.Lock()
	for k, p := range r.pages {
		if p.PluginID == pluginID && (serverID == "" || p.ServerID == serverID) {
			delete(r.pages, k)
		}
	}
	r.mu.Unlock()
}
