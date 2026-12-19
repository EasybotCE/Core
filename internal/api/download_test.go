package api

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"easybot/internal/application"
	"easybot/internal/rendering"
	"easybot/internal/runtime"
	"easybot/internal/store"
)

func TestDownloadSession(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "session.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createTestSession(t, db)
	d := rendering.NewDownload(t.Context(), t.TempDir(), nil)
	defer d.Close()
	h := NewForListenerWithManagers(db, slog.Default(), runtime.NewLogs(10, nil), nil, nil, "", "", "", application.NewBridgeListener("", false), ManagerOptions{Download: d})
	for _, method := range []string{"GET", "POST", "DELETE"} {
		req := httptest.NewRequest(method, "/api/v1/templates/runtime/download", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("unauthenticated %s: %d", method, w.Code)
		}
		if method == "POST" {
			continue
		}
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "test-session"})
		w = httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", method, w.Code, w.Body)
		}
	}
}
