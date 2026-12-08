package application

import (
	"context"
	"encoding/base64"
	"errors"
	"time"

	"easybot/internal/adapter/types"
	"easybot/internal/rendering"
	"easybot/internal/template"
)

// TemplateCommandExecutor connects server-scoped template rendering to an
// adapter's structured image message capability. The event's resolved server
// identity is the only source of template scope.
type TemplateCommandExecutor struct {
	Templates *template.Service
	Renderer  rendering.Renderer
	Adapters  *Adapters
}

func NewTemplateCommandExecutor(templates *template.Service, renderer rendering.Renderer, adapters *Adapters) *TemplateCommandExecutor {
	return &TemplateCommandExecutor{Templates: templates, Renderer: renderer, Adapters: adapters}
}

func (e *TemplateCommandExecutor) RenderCommandImage(ctx context.Context, event types.Event, templateID, itemKey string) ([]byte, error) {
	if e == nil || e.Templates == nil || e.Renderer == nil {
		return nil, errors.New("template renderer is unavailable")
	}
	result, err := e.Templates.Render(ctx, e.Renderer, event.ServerID, templateID, itemKey, rendering.RenderContext{
		ServerID: event.ServerID,
		UserID:   event.SenderID,
		UserName: event.SenderName,
		Now:      time.Now().UTC(),
	})
	if err != nil {
		return nil, err
	}
	if len(result.PNG) == 0 {
		return nil, errors.New("template renderer returned empty image")
	}
	return result.PNG, nil
}

func (e *TemplateCommandExecutor) SendCommandImage(ctx context.Context, event types.Event, png []byte) error {
	if e == nil || e.Adapters == nil {
		return errors.New("adapter image sender is unavailable")
	}
	if len(png) == 0 {
		return errors.New("image is empty")
	}
	encoded := "base64://" + base64.StdEncoding.EncodeToString(png)
	_, err := e.Adapters.SendImage(ctx, event.AdapterID, event.MessageType, event.PeerID, encoded)
	return err
}
