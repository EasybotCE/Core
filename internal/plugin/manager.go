package plugin

import "context"

// ListWithContext and GetWithContext are readable aliases for the primary ctx-first methods.
func (m *Manager) ListWithContext(ctx context.Context) ([]Installation, error) { return m.List(ctx) }
func (m *Manager) GetWithContext(ctx context.Context, id string) (Installation, error) {
	return m.Get(ctx, id)
}

// LoadBindingsContext lists only bindings owned by one server.
func (m *Manager) LoadBindingsContext(ctx context.Context, serverID string) ([]Binding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return m.ListBindings(ctx, serverID)
}

// GetBindingContext returns the binding for one server and plugin pair.
func (m *Manager) GetBindingContext(ctx context.Context, serverID, pluginID string) (Binding, error) {
	if err := ctx.Err(); err != nil {
		return Binding{}, err
	}
	return m.GetBinding(ctx, serverID, pluginID)
}

// BindContext and UnbindContext keep the server identity explicit at every call.
func (m *Manager) BindContext(ctx context.Context, serverID, pluginID string, req BindingRequest) (Binding, error) {
	return m.Bind(ctx, serverID, pluginID, req)
}
func (m *Manager) UnbindContext(ctx context.Context, serverID, pluginID string) error {
	return m.Unbind(ctx, serverID, pluginID)
}
