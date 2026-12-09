package rendering

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

type ChromiumConfig struct {
	Executable      string
	MaxConcurrent   int
	DefaultTimeout  time.Duration
	ScreenshotDelay time.Duration
}
type ChromiumRenderer struct {
	cfg         ChromiumConfig
	sem         chan struct{}
	mu          sync.Mutex
	allocCtx    context.Context
	cancelAlloc context.CancelFunc
	status      RuntimeStatus
}

func NewChromiumRenderer(cfg ChromiumConfig) *ChromiumRenderer {
	if cfg.MaxConcurrent <= 0 {
		cfg.MaxConcurrent = 2
	}
	if cfg.DefaultTimeout <= 0 {
		cfg.DefaultTimeout = 30 * time.Second
	}
	return &ChromiumRenderer{cfg: cfg, sem: make(chan struct{}, cfg.MaxConcurrent)}
}
func (r *ChromiumRenderer) acquire(ctx context.Context) error {
	select {
	case r.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (r *ChromiumRenderer) release() { <-r.sem }
func initializeBrowser(allocator context.Context) error {
	browser, cancel := chromedp.NewContext(allocator)
	defer cancel()
	return chromedp.Run(browser)
}
func (r *ChromiumRenderer) allocator() (context.Context, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.allocCtx != nil {
		return r.allocCtx, nil
	}
	path := r.cfg.Executable
	if path == "" {
		path = detectChromium()
	}
	if path == "" {
		return nil, ErrUnavailable
	}
	opts := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	opts = append(opts, chromedp.ExecPath(path), chromedp.Flag("disable-gpu", true), chromedp.Flag("disable-extensions", true))
	allocator, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	browser, cancelBrowser := chromedp.NewContext(allocator)
	if err := chromedp.Run(browser); err != nil {
		cancelBrowser()
		cancel()
		return nil, fmt.Errorf("start Chromium browser: %w", err)
	}
	r.allocCtx = browser
	r.cancelAlloc = func() { cancelBrowser(); cancel() }
	return browser, nil
}
func (r *ChromiumRenderer) Close() {
	r.mu.Lock()
	if r.cancelAlloc != nil {
		r.cancelAlloc()
		r.cancelAlloc = nil
		r.allocCtx = nil
	}
	r.mu.Unlock()
}
func (r *ChromiumRenderer) Render(parent context.Context, req RenderRequest) (RenderResult, error) {
	started := time.Now()
	if !req.AllowNoServer {
		if err := req.Context.Validate(); err != nil {
			return RenderResult{}, err
		}
	}
	if err := validateRequest(req); err != nil {
		return RenderResult{}, err
	}
	if err := r.acquire(parent); err != nil {
		return RenderResult{}, err
	}
	defer r.release()
	browser, err := r.allocator()
	if err != nil {
		return RenderResult{}, err
	}
	timeout := req.Timeout
	if timeout <= 0 {
		timeout = r.cfg.DefaultTimeout
	}
	page, cancelPage := chromedp.NewContext(browser, chromedp.WithNewBrowserContext())
	defer cancelPage()
	ctx, cancel := context.WithTimeout(page, timeout)
	defer cancel()
	stopParent := make(chan struct{})
	defer close(stopParent)
	go func() {
		select {
		case <-parent.Done():
			cancel()
		case <-stopParent:
		}
	}()
	local, err := newTemplateServer(req.TemplateRoot)
	if err != nil {
		return RenderResult{}, err
	}
	defer local.Close()
	localURL := local.URL
	var failedMu sync.Mutex
	var failed []string
	chromedp.ListenTarget(page, func(ev any) {
		paused, ok := ev.(*fetch.EventRequestPaused)
		if !ok || paused.Request == nil {
			return
		}
		requestURL := paused.Request.URL
		allowed := requestURL == localURL || strings.HasPrefix(requestURL, localURL+"/")
		var action chromedp.Action = fetch.FailRequest(paused.RequestID, network.ErrorReasonBlockedByClient)
		if allowed {
			action = fetch.ContinueRequest(paused.RequestID)
		} else {
			failedMu.Lock()
			failed = append(failed, requestURL)
			failedMu.Unlock()
		}
		go func() { _ = chromedp.Run(ctx, action) }()
	})
	ctxValue, err := json.Marshal(req.Context)
	if err != nil {
		return RenderResult{}, err
	}
	expr := "window.__EASYBOT_CONTEXT__=" + string(ctxValue) + ";"
	actions := []chromedp.Action{fetch.Enable().WithPatterns([]*fetch.RequestPattern{{URLPattern: "*", RequestStage: fetch.RequestStageRequest}}), chromedp.EmulateViewport(int64(req.Width), int64(req.Height)), chromedp.Navigate(localURL + "/" + strings.TrimPrefix(filepath.ToSlash(req.ItemPath), "/")), chromedp.WaitReady("body", chromedp.ByQuery), chromedp.Evaluate(expr, nil)}
	delay := req.Wait
	if delay <= 0 {
		delay = r.cfg.ScreenshotDelay
	}
	if delay > 0 {
		actions = append(actions, chromedp.Sleep(delay))
	}
	var png []byte
	if req.FullPage {
		actions = append(actions, chromedp.FullScreenshot(&png, 100))
	} else {
		actions = append(actions, chromedp.CaptureScreenshot(&png))
	}
	if err := chromedp.Run(ctx, actions...); err != nil {
		failedMu.Lock()
		diagnostics := append([]string(nil), failed...)
		failedMu.Unlock()
		return RenderResult{Duration: time.Since(started), FailedRequests: diagnostics}, fmt.Errorf("chromium render: %w", err)
	}
	failedMu.Lock()
	diagnostics := append([]string(nil), failed...)
	failedMu.Unlock()
	return RenderResult{PNG: png, Width: req.Width, Height: req.Height, Duration: time.Since(started), FailedRequests: diagnostics}, nil
}
func validateRequest(req RenderRequest) error {
	if req.TemplateRoot == "" || req.ItemPath == "" {
		return errors.New("template root and item path are required")
	}
	root, err := filepath.Abs(req.TemplateRoot)
	if err != nil {
		return err
	}
	info, err := os.Stat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("template root is not a directory")
	}
	entry := filepath.Join(root, filepath.FromSlash(req.ItemPath))
	abs, err := filepath.Abs(entry)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return errors.New("template path escapes root")
	}
	st, err := os.Lstat(abs)
	if err != nil {
		return err
	}
	if st.Mode()&os.ModeSymlink != 0 || !st.Mode().IsRegular() {
		return errors.New("template item must be a regular file")
	}
	if req.Width <= 0 || req.Width > 8192 || req.Height <= 0 || req.Height > 8192 {
		return errors.New("invalid viewport dimensions")
	}
	return nil
}
func newTemplateServer(root string) (*httptest.Server, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if st, e := os.Stat(root); e != nil || !st.IsDir() {
		if e != nil {
			return nil, e
		}
		return nil, errors.New("template root is not a directory")
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; object-src 'none'; frame-src 'none'; base-uri 'none'; form-action 'none'")
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" || strings.ContainsRune(name, 0) {
			http.NotFound(w, r)
			return
		}
		name, err := urlPathUnescape(name)
		if err != nil {
			http.Error(w, "bad path", 400)
			return
		}
		target := filepath.Join(root, filepath.FromSlash(name))
		abs, e := filepath.Abs(target)
		if e != nil {
			http.Error(w, "bad path", 400)
			return
		}
		rel, e := filepath.Rel(root, abs)
		if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			http.Error(w, "forbidden", 403)
			return
		}
		st, e := os.Lstat(abs)
		if e != nil || !st.Mode().IsRegular() || st.Mode()&os.ModeSymlink != 0 {
			http.NotFound(w, r)
			return
		}
		if typ := mime.TypeByExtension(filepath.Ext(abs)); typ != "" {
			w.Header().Set("Content-Type", typ)
		}
		http.ServeFile(w, r, abs)
	})
	return httptest.NewServer(handler), nil
}
func urlPathUnescape(v string) (string, error) {
	for strings.Contains(v, "%") {
		next, err := url.PathUnescape(v)
		if err != nil {
			return "", err
		}
		if next == v {
			break
		}
		v = next
	}
	if strings.Contains(v, "\\") || strings.HasPrefix(v, "/") {
		return "", errors.New("unsafe path")
	}
	for _, part := range strings.Split(v, "/") {
		if part == "" || part == "." || part == ".." {
			return "", errors.New("unsafe path")
		}
	}
	return v, nil
}
func (r *ChromiumRenderer) Probe(ctx context.Context) RuntimeStatus {
	checked := time.Now().UTC()
	path := r.cfg.Executable
	if path == "" {
		path = detectChromium()
	}
	st := RuntimeStatus{CheckedAt: checked, Executable: path}
	if path == "" {
		st.Error = "Chromium executable not found"
		r.setStatus(st)
		return st
	}
	probeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	opts := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	opts = append(opts, chromedp.ExecPath(path), chromedp.Flag("disable-gpu", true))
	alloc, cancelAlloc := chromedp.NewExecAllocator(probeCtx, opts...)
	defer cancelAlloc()
	page, cancelPage := chromedp.NewContext(alloc)
	defer cancelPage()
	if err := chromedp.Run(page, chromedp.Navigate("about:blank")); err != nil {
		st.Error = err.Error()
		r.setStatus(st)
		return st
	}
	isolated, cancelIsolated := chromedp.NewContext(page, chromedp.WithNewBrowserContext())
	defer cancelIsolated()
	if err := chromedp.Run(isolated, chromedp.Navigate("about:blank")); err != nil {
		st.Error = err.Error()
		r.setStatus(st)
		return st
	}
	st.Available = true
	r.setStatus(st)
	return st
}
func (r *ChromiumRenderer) setStatus(st RuntimeStatus) { r.mu.Lock(); r.status = st; r.mu.Unlock() }
func (r *ChromiumRenderer) Status() RuntimeStatus      { r.mu.Lock(); defer r.mu.Unlock(); return r.status }
func detectChromium() string {
	if p := os.Getenv("EASYBOT_CHROMIUM"); p != "" {
		if st, e := os.Stat(p); e == nil && !st.IsDir() {
			return p
		}
	}
	names := []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable"}
	if runtime.GOOS == "windows" {
		names = []string{"chrome.exe", "msedge.exe", "chromium.exe"}
	}
	for _, name := range names {
		if p, e := exec.LookPath(name); e == nil {
			return p
		}
	}
	return ""
}
