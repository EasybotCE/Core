package api

import (
	"context"
	"easybot/internal/adapter/types"
	"easybot/internal/application"
	"easybot/internal/model"
	"easybot/internal/runtime"
	"easybot/internal/store"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDiagnosticsUseRuntimeContractAndNeverExecute(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/diagnostics.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createTestSession(t, db)
	ctx := context.Background()
	handler := New(db, slog.New(slog.NewTextHandler(io.Discard, nil)), runtime.NewLogs(100, nil))
	invoke := func(path string, body any, auth bool) *httptest.ResponseRecorder {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", path, strings.NewReader(string(raw)))
		if auth {
			req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "test-session"})
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}
	detail := `{"keyword":"hi","aliases":["hello"],"prefix":"/","match":"exact","reply":"你好 {sender} {arg1}","permission":"all","minArgs":1,"maxArgs":1,"perMinute":30}`
	records := application.NewRecords(db)
	item, err := records.Create(ctx, model.Record{Kind: "commands", Name: "runtime", Detail: detail, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = records.Create(ctx, model.Record{Kind: "commands", Name: "second", Detail: detail, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Save(ctx, model.Record{Kind: "commands", Name: "legacy", Detail: `{"schemaVersion":1}`, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	event := types.Event{Type: "message", AdapterID: "a", Platform: "qq", MessageType: "private", PeerID: "p", SenderID: "u", SenderName: "测试", Content: "/hello 世界"}
	request := map[string]any{"event": event}
	for _, path := range []string{"/api/v1/commands/diagnose", "/api/v1/commands/simulate", "/api/v1/commands/validate"} {
		if w := invoke(path, request, false); w.Code != 401 {
			t.Fatalf("unprotected %s: %d", path, w.Code)
		}
	}
	w := invoke("/api/v1/commands/diagnose", request, true)
	var report application.CommandDiagnostics
	if err = json.Unmarshal(w.Body.Bytes(), &report); err != nil || w.Code != 200 || report.Invalid != 0 || report.Unsupported != 1 || report.Matched != 2 || !report.Conflict || report.Executed || report.FirstMatchID == "" {
		t.Fatalf("%d %s %v", w.Code, w.Body.String(), err)
	}
	for _, entry := range report.Items {
		d, err := application.NewCommands(db, nil, nil).Simulate(ctx, entry.ID, event)
		if err != nil || entry.Result == nil || d.Reply != entry.Result.Reply || d.Reason != entry.Result.Reason {
			t.Fatal("diagnostic diverges from runtime", d, entry, err)
		}
	}
	draft := map[string]any{"detail": detail, "enabled": true, "event": event}
	w = invoke("/api/v1/commands/simulate", draft, true)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"reply":"你好 测试 世界"`) || !strings.Contains(w.Body.String(), `"executed":false`) {
		t.Fatal(w.Code, w.Body.String())
	}
	draft["id"] = item.ID
	if w = invoke("/api/v1/commands/simulate", draft, true); w.Code != 400 {
		t.Fatal("draft override accepted")
	}
	delete(draft, "detail")
	delete(draft, "enabled")
	if w = invoke("/api/v1/commands/simulate", draft, true); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	if w = invoke("/api/v1/commands/validate", map[string]any{"detail": detail}, true); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	if w = invoke("/api/v1/commands/validate", map[string]any{"detail": `{"schemaVersion":1}`}, true); w.Code != 400 {
		t.Fatal("duplicate contract accepted")
	}
	if w = invoke("/api/v1/commands/diagnose", map[string]any{"message": "/hello 世界"}, true); w.Code != 400 {
		t.Fatal("legacy request silently accepted")
	}
	event.Content = strings.Repeat("x", 8193)
	if w = invoke("/api/v1/commands/diagnose", map[string]any{"event": event}, true); w.Code != 400 {
		t.Fatal("oversized event accepted")
	}
	stored, err := db.Get(ctx, "commands", item.ID)
	if err != nil || stored.Detail != item.Detail || !stored.UpdatedAt.Equal(item.UpdatedAt) {
		t.Fatal("simulation changed configuration")
	}
	audits, err := db.CommandAudits(ctx)
	if err != nil || len(audits) != 0 {
		t.Fatal("simulation wrote audit", audits, err)
	}
}

func TestDeleteReferencedCommandReturnsConflictAndGroupCanBeDisabled(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/references.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createTestSession(t, db)
	ctx := context.Background()
	a, err := db.Save(ctx, model.Record{Kind: "adapters", Name: "adapter", Detail: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	c, err := application.NewRecords(db).Create(ctx, model.Record{Kind: "commands", Name: "command", Detail: `{"keyword":"hi","match":"exact","reply":"ok","permission":"all","perMinute":30}`, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	g := model.SocialGroup{AdapterID: a.ID, PeerType: "group", PeerID: "g", Name: "引用群", Enabled: true, CommandsEnabled: true, AllowedCommands: []string{c.ID}}
	if _, err = db.SaveSocialGroup(ctx, g); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("DELETE", "/api/v1/records/commands/"+c.ID, nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "test-session"})
	w := httptest.NewRecorder()
	New(db, slog.New(slog.NewTextHandler(io.Discard, nil)), runtime.NewLogs(100, nil)).ServeHTTP(w, req)
	if w.Code != 409 || !strings.Contains(w.Body.String(), "引用群") {
		t.Fatal(w.Code, w.Body.String())
	}
	if _, err = db.Get(ctx, "commands", c.ID); err != nil {
		t.Fatal("referenced command deleted")
	}
	// Existing orphaned data can still be turned off without silently clearing scope.
	g.AllowedCommands = []string{"already-deleted"}
	if _, err = db.SaveSocialGroup(ctx, g); err != nil {
		t.Fatal(err)
	}
	g.Enabled = false
	got, err := application.NewSocialGroups(db, db, nil).Save(ctx, g)
	if err != nil || got.Enabled || len(got.AllowedCommands) != 1 {
		t.Fatal(got, err)
	}
	g.Enabled = true
	if _, err = application.NewSocialGroups(db, db, nil).Save(ctx, g); err == nil {
		t.Fatal("orphan scope enabled")
	}
	g.Enabled = false
	g.AllowedCommands = []string{}
	if _, err = db.SaveSocialGroup(ctx, g); err != nil {
		t.Fatal(err)
	}
	if err = application.NewRecords(db).Delete(ctx, "commands", c.ID); err != nil {
		t.Fatal(err)
	}
}
