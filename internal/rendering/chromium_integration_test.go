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
//
// EASYBOT_CHROMIUM_PROFILE optionally points Chromium at a writable profile
// directory, which is required on hosts whose system temp directory is not
// writable for the browser process.
//
// EASYBOT_CHROMIUM_NO_SANDBOX=1 disables the browser sandbox for hosts where the
// sandboxed renderer cannot start and the DevTools socket never becomes
// reachable. It stays opt-in so the default renderer keeps the sandbox.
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
	profile := os.Getenv("EASYBOT_CHROMIUM_PROFILE")
	if profile == "" {
		profile = filepath.Join(root, "profile")
	}
	renderer := NewChromiumRenderer(ChromiumConfig{
		Executable:     executable,
		MaxConcurrent:  1,
		DefaultTimeout: 20 * time.Second,
		UserDataDir:    profile,
		ArtifactDir:    filepath.Join(root, "artifacts"),
		NoSandbox:      os.Getenv("EASYBOT_CHROMIUM_NO_SANDBOX") == "1",
	})
	defer renderer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	status := renderer.Probe(ctx)
	if !status.Available {
		t.Fatalf("configured browser unavailable: %s", status.Error)
	}
	started := time.Now()
	result, err := renderer.Render(ctx, RenderRequest{
		TemplateRoot:  root,
		ItemPath:      "index.html",
		Width:         320,
		Height:        180,
		AllowNoServer: true,
		Timeout:       20 * time.Second,
		TemplateID:    "integration",
		ItemKey:       "index.html",
	})
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	if len(result.PNG) < 8 || string(result.PNG[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("renderer returned invalid PNG (%d bytes)", len(result.PNG))
	}
	if result.JobID == "" {
		t.Fatal("render result omitted its diagnostic job id")
	}
	// The job must be retrievable and its PNG readable through the controlled path.
	job, err := renderer.Jobs().GetJob(context.Background(), result.JobID)
	if err != nil {
		t.Fatalf("render job %q missing: %v", result.JobID, err)
	}
	if job.Status != "completed" || job.ItemKey != "index.html" || job.Duration <= 0 {
		t.Fatalf("unexpected render job: %#v", job)
	}
	image, err := renderer.Jobs().OpenJobImage(context.Background(), result.JobID)
	if err != nil {
		t.Fatalf("open job image: %v", err)
	}
	defer image.Close()
	buf := make([]byte, 8)
	if _, err := image.Read(buf); err != nil || string(buf) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("job image is not a PNG: %v", err)
	}
	t.Logf("real Chromium render: job=%s size=%d duration=%s elapsed=%s", result.JobID, len(result.PNG), job.Duration, time.Since(started))
}
