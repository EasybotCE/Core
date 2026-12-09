package plugin

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"
)

type EventEnvelope struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	ServerID   string    `json:"serverId,omitempty"`
	OccurredAt time.Time `json:"occurredAt"`
	Source     string    `json:"source,omitempty"`
	Actor      string    `json:"actor,omitempty"`
	Payload    any       `json:"payload,omitempty"`
	RequestID  string    `json:"requestId,omitempty"`
}
type EventResult struct {
	Cancel bool `json:"cancel,omitempty"`
	Value  any  `json:"value,omitempty"`
}
type EventHandler func(context.Context, EventEnvelope) (EventResult, error)
type Subscription struct {
	ID       uint64
	PluginID string
	ServerID string
	Event    string
	Priority int
	Handler  EventHandler
}
type PublishResult struct {
	Delivered int
	Cancelled bool
	Errors    []error
}
type EventBus struct {
	mu        sync.RWMutex
	next      uint64
	subs      map[uint64]Subscription
	authorize func(pluginID, serverID string) bool
}

func NewEventBus() *EventBus { return &EventBus{subs: map[uint64]Subscription{}} }
func (b *EventBus) SetAuthorizer(fn func(pluginID, serverID string) bool) {
	b.mu.Lock()
	b.authorize = fn
	b.mu.Unlock()
}
func (b *EventBus) Subscribe(pluginID, event string, priority int, handler EventHandler) (Subscription, error) {
	return b.SubscribeScoped(pluginID, "", event, priority, handler)
}
func (b *EventBus) SubscribeScoped(pluginID, serverID, event string, priority int, handler EventHandler) (Subscription, error) {
	if pluginID == "" || event == "" || handler == nil {
		return Subscription{}, errors.New("plugin, event and handler are required")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.next++
	s := Subscription{ID: b.next, PluginID: pluginID, ServerID: serverID, Event: event, Priority: priority, Handler: handler}
	b.subs[s.ID] = s
	return s, nil
}
func (b *EventBus) Unsubscribe(id uint64) { b.mu.Lock(); delete(b.subs, id); b.mu.Unlock() }
func (b *EventBus) UnsubscribePlugin(pluginID string) {
	b.UnsubscribePluginServer(pluginID, "")
}
func (b *EventBus) UnsubscribePluginServer(pluginID, serverID string) {
	b.mu.Lock()
	for id, s := range b.subs {
		if s.PluginID == pluginID && (serverID == "" || s.ServerID == serverID) {
			delete(b.subs, id)
		}
	}
	b.mu.Unlock()
}
func (b *EventBus) Subscriptions() []Subscription {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]Subscription, 0, len(b.subs))
	for _, s := range b.subs {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority == out[j].Priority {
			return out[i].ID < out[j].ID
		}
		return out[i].Priority > out[j].Priority
	})
	return out
}
func (b *EventBus) Publish(ctx context.Context, e EventEnvelope) (PublishResult, error) {
	if e.Type == "" {
		return PublishResult{}, errors.New("event type is required")
	}
	b.mu.RLock()
	list := make([]Subscription, 0, len(b.subs))
	auth := b.authorize
	for _, s := range b.subs {
		if s.Event != e.Type {
			continue
		}
		if e.ServerID == "" && s.ServerID != "" {
			continue
		}
		if s.ServerID != "" && s.ServerID != e.ServerID {
			continue
		}
		if s.ServerID != "" && (auth == nil || !auth(s.PluginID, s.ServerID)) {
			continue
		}
		if e.ServerID != "" && (auth == nil || !auth(s.PluginID, e.ServerID)) {
			continue
		}
		list = append(list, s)
	}
	b.mu.RUnlock()
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Priority == list[j].Priority {
			return list[i].ID < list[j].ID
		}
		return list[i].Priority > list[j].Priority
	})
	var result PublishResult
	for _, s := range list {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		r, err := safeEventCall(ctx, s.Handler, e)
		result.Delivered++
		if err != nil {
			result.Errors = append(result.Errors, err)
			continue
		}
		if r.Cancel {
			result.Cancelled = true
			break
		}
	}
	return result, nil
}
func safeEventCall(ctx context.Context, h EventHandler, e EventEnvelope) (result EventResult, err error) {
	defer func() {
		if v := recover(); v != nil {
			err = panicError(v)
		}
	}()
	return h(ctx, e)
}
func panicError(v any) error { return &EventPanicError{Value: v} }

type EventPanicError struct{ Value any }

func (e *EventPanicError) Error() string { return "plugin event handler panic" }
