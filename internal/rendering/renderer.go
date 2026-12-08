package rendering

import (
	"context"
	"errors"
	"time"
)

var (
	ErrInvalidContext = errors.New("rendering context requires server identity")
	ErrUnavailable    = errors.New("chromium runtime unavailable")
)

type RenderRequest struct {
	TemplateRoot  string
	ItemPath      string
	Width, Height int
	FullPage      bool
	Wait          time.Duration
	Timeout       time.Duration
	AllowNoServer bool
	Context       RenderContext
}
type RenderResult struct {
	PNG            []byte        `json:"-"`
	Width          int           `json:"width"`
	Height         int           `json:"height"`
	Duration       time.Duration `json:"duration"`
	Logs           []string      `json:"logs,omitempty"`
	FailedRequests []string      `json:"failedRequests,omitempty"`
}
type Renderer interface {
	Render(context.Context, RenderRequest) (RenderResult, error)
}
type RuntimeStatus struct {
	Available  bool      `json:"available"`
	Executable string    `json:"executable,omitempty"`
	Version    string    `json:"version,omitempty"`
	CheckedAt  time.Time `json:"checkedAt"`
	Error      string    `json:"error,omitempty"`
}
type Runtime interface {
	Probe(context.Context) RuntimeStatus
}
type PreviewService struct{ renderer Renderer }

func NewPreviewService(r Renderer) *PreviewService { return &PreviewService{renderer: r} }
func (s *PreviewService) Preview(ctx context.Context, req RenderRequest) (RenderResult, error) {
	return s.renderer.Render(ctx, req)
}
