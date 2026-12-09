package rendering

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestChromiumRenderIntegration is enabled by setting EASYBOT_CHROMIUM to a
// locally installed Chrome or Edge executable. CI without a browser skips it.
func TestChromiumRenderIntegration(t *testing.T) {
	executable := os.Getenv("EASYBOT_CHROMIUM")
	if executable == "" {
		t.Skip("set EASYBOT_CHROMIUM to run the real browser integration test")
	}
	root := t.TempDir()
	page := `<!doctype html><html><body style="margin:0;background:#fff"><div id="result" style="width:320px;height:180px;background:#2458a6;color:white;font:24px sans-serif">Easybot template render</div></body></html>`
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte(page), 0600); err != nil {
		t.Fatal(err)
	}
	renderer := NewChromiumRenderer(ChromiumConfig{Executable: executable, MaxConcurrent: 1, DefaultTimeout: 20 * time.Second})
	defer renderer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	status := renderer.Probe(ctx)
	if !status.Available {
		t.Fatalf("configured browser unavailable: %s", status.Error)
	}
	result, err := renderer.Render(ctx, RenderRequest{
		TemplateRoot:  root,
		ItemPath:      "index.html",
		Width:         320,
		Height:        180,
		AllowNoServer: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.PNG) < 8 || string(result.PNG[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("renderer returned invalid PNG (%d bytes)", len(result.PNG))
	}
}
