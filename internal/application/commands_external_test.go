package application_test

import (
	"context"
	"easybot/internal/adapter/types"
	"easybot/internal/application"
	"easybot/internal/model"
	"easybot/internal/store"
	"encoding/json"
	"io"
	"log/slog"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type replySender struct {
	mu       sync.Mutex
	messages []string
	refs     []string
	err      error
}

type retrySender struct {
	calls int
	code  string
}

func (s *retrySender) SendReply(context.Context, string, string, string, string, string) (string, error) {
	s.calls++
	if s.calls == 1 {
		return "", &types.APIError{Code: s.code, Retryable: true, Message: "test failure"}
	}
	return "accepted", nil
}
func TestCommandRetriesOnlyExplicitNonAcceptance(t *testing.T) {
	for _, code := range []string{"adapter_rate_limited", "adapter_network_error"} {
		t.Run(code, func(t *testing.T) {
			db, _, _, _, e := fixture(t)
			sender := &retrySender{code: code}
			service := application.NewCommands(db, sender, slog.New(slog.NewTextHandler(io.Discard, nil)))
			if err := service.Handle(context.Background(), e); err != nil {
				t.Fatal(err)
			}
			want := 1
			state := "failed"
			if code == "adapter_rate_limited" {
				want = 2
				state = "accepted"
			}
			if sender.calls != want {
				t.Fatal(sender.calls, want)
			}
			audits, _ := db.CommandAudits(context.Background())
			if len(audits) != 1 || audits[0].State != state {
				t.Fatal(audits)
			}
		})
	}
}

func (s *replySender) SendReply(_ context.Context, _, _, _, message, reference string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.messages = append(s.messages, message)
	s.refs = append(s.refs, reference)
	return "receipt", s.err
}
func fixture(t *testing.T) (*store.Store, *application.Commands, *replySender, model.Record, types.Event) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "commands.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ctx := context.Background()
	a, err := db.Save(ctx, model.Record{Kind: "adapters", Name: "bot", Detail: `{"adapterType":"Onebot11"}`, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.SaveSocialGroup(ctx, model.SocialGroup{AdapterID: a.ID, PeerType: "group", PeerID: "g", Name: "群", Enabled: true, CommandsEnabled: true}); err != nil {
		t.Fatal(err)
	}
	c := application.TextCommand{Keyword: "hi", Aliases: []string{"hello"}, Prefix: "/", Match: "exact", Reply: "你好 {sender} {arg1}", Permission: "all", MinArgs: 1, MaxArgs: 1, UserCooldown: 10, PerMinute: 2}
	raw, _ := json.Marshal(c)
	item, err := application.NewRecords(db).Create(ctx, model.Record{Kind: "commands", Name: "问候", Detail: string(raw), Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	sender := &replySender{}
	service := application.NewCommands(db, sender, slog.New(slog.NewTextHandler(io.Discard, nil)))
	e := types.Event{ID: "e", MessageID: "m", AdapterID: a.ID, Platform: "qq", Type: "message", MessageType: "group", PeerID: "g", SenderID: "u", SenderName: "用户", SenderRole: "member", Content: "/hello 世界", OccurredAt: time.Now()}
	return db, service, sender, item, e
}
func TestCommandExecutionDedupCooldownAndGroupSwitch(t *testing.T) {
	db, s, sender, item, e := fixture(t)
	ctx := context.Background()
	d, err := s.Simulate(ctx, item.ID, e)
	if err != nil || !d.Allowed || d.Reply != "你好 用户 世界" {
		t.Fatalf("%+v %v", d, err)
	}
	s.Handle(ctx, e)
	s.Handle(ctx, e)
	e.ID = "second"
	s.Handle(ctx, e)
	if len(sender.messages) != 1 || sender.refs[0] != "m" {
		t.Fatalf("duplicate/cooldown sent %+v", sender.messages)
	}
	// A newly constructed engine still respects the durable execution receipt.
	again := application.NewCommands(db, sender, slog.New(slog.NewTextHandler(io.Discard, nil)))
	e.ID = "e"
	again.Handle(ctx, e)
	if len(sender.messages) != 1 {
		t.Fatal("restart repeated reply")
	}
	g, _ := db.SocialGroup(ctx, e.AdapterID, "group", "g")
	g.CommandsEnabled = false
	db.SaveSocialGroup(ctx, g)
	e.ID = "third"
	again.Handle(ctx, e)
	rows, err := db.CommandAudits(ctx)
	if err != nil || len(rows) != 3 {
		t.Fatalf("%+v %v", rows, err)
	}
	reasons := map[string]bool{}
	for _, row := range rows {
		reasons[row.Reason] = true
	}
	for _, reason := range []string{"platform_accepted", "user_cooldown", "group_commands_disabled"} {
		if !reasons[reason] {
			t.Fatal(reason)
		}
	}
}
func TestCommandPermissionsRegexAndScope(t *testing.T) {
	db, s, _, item, e := fixture(t)
	ctx := context.Background()
	var c application.TextCommand
	json.Unmarshal([]byte(item.Detail), &c)
	for _, permission := range []string{"all", "admin", "owner"} {
		for _, role := range []string{"unknown", "member", "admin", "owner"} {
			c.Permission = permission
			raw, _ := json.Marshal(c)
			item.Detail = string(raw)
			db.Save(ctx, item)
			e.SenderRole = role
			d, err := s.Simulate(ctx, item.ID, e)
			want := permission == "all" || (permission == "admin" && (role == "admin" || role == "owner")) || (permission == "owner" && role == "owner")
			if err != nil || d.Allowed != want {
				t.Fatalf("%s/%s: %+v %v", permission, role, d, err)
			}
		}
	}
	identityRaw, _ := json.Marshal(application.CommandIdentity{Members: []application.CommandMember{{AdapterID: e.AdapterID, Platform: "qq", UserID: "u"}}})
	identity, _ := application.NewRecords(db).Create(ctx, model.Record{Kind: "command-identities", Name: "测试身份", Enabled: true, Detail: string(identityRaw)})
	c.Permission = "custom"
	c.IdentityID = identity.ID
	c.Match = "regex"
	c.Keyword = "hi (.+)"
	c.Aliases = nil
	raw, _ := json.Marshal(c)
	item.Detail = string(raw)
	db.Save(ctx, item)
	e.Content = "/hi 文本"
	d, _ := s.Simulate(ctx, item.ID, e)
	if !d.Allowed || len(d.Args) != 1 {
		t.Fatal(d)
	}
	e.Platform = "qqbot"
	d, _ = s.Simulate(ctx, item.ID, e)
	if d.Allowed {
		t.Fatal("cross-platform identity")
	}
	e.Platform = "qq"
	identity.Enabled = false
	db.Save(ctx, identity)
	d, _ = s.Simulate(ctx, item.ID, e)
	if d.Allowed {
		t.Fatal("disabled identity cached")
	}
	c.Permission = "all"
	c.UserIDs = []string{"other"}
	raw, _ = json.Marshal(c)
	item.Detail = string(raw)
	db.Save(ctx, item)
	d, _ = s.Simulate(ctx, item.ID, e)
	if d.Reason != "scope_denied" {
		t.Fatal(d)
	}
}
func TestCommandMinuteLimitAndAllowlist(t *testing.T) {
	db, s, sender, item, e := fixture(t)
	ctx := context.Background()
	var c application.TextCommand
	json.Unmarshal([]byte(item.Detail), &c)
	c.UserCooldown = 0
	c.PerMinute = 1
	raw, _ := json.Marshal(c)
	item.Detail = string(raw)
	db.Save(ctx, item)
	s.Handle(ctx, e)
	e.ID = "next"
	e.SenderID = "other"
	s.Handle(ctx, e)
	if len(sender.messages) != 1 {
		t.Fatal("rate limit failed")
	}
	g, _ := db.SocialGroup(ctx, e.AdapterID, "group", "g")
	g.AllowedCommands = []string{"different-command"}
	db.SaveSocialGroup(ctx, g)
	d, _ := s.Simulate(ctx, item.ID, e)
	if d.Reason != "group_command_not_allowed" {
		t.Fatal(d)
	}
}
func TestInvalidCommandCannotBeSaved(t *testing.T) {
	db, _, _, item, _ := fixture(t)
	ctx := context.Background()
	for _, raw := range []string{`{"keyword":"hi","match":"regex","reply":"a","permission":"all","perMinute":1,"maxArgs":0,"prefix":"/","aliases":["x"]}`, `{"keyword":"hi","match":"exact","reply":"a","permission":"binding","perMinute":1}`, `{"keyword":"(a","match":"regex","reply":"a","permission":"all","perMinute":1}`, `{"keyword":"hi","match":"exact","reply":"a","permission":"all","perMinute":0}`} {
		item.Detail = raw
		if _, err := application.NewRecords(db).Update(ctx, item); err == nil {
			t.Fatal("accepted invalid config", raw)
		}
	}
}

func TestLegacyPreviewIsPreservedButCannotRunOrBeCreated(t *testing.T) {
	db, service, sender, runtimeItem, event := fixture(t)
	ctx := context.Background()
	records := application.NewRecords(db)
	// Existing runtime records must still pass both application and storage validation.
	runtimeItem.Name = "updated runtime"
	if _, err := records.Update(ctx, runtimeItem); err != nil {
		t.Fatal(err)
	}
	raw := `{"schemaVersion":1,"triggers":["hello 世界"],"match":"regex","permission":"all","reply":"preview"}`
	if _, err := records.Create(ctx, model.Record{Kind: "commands", Name: "preview", Detail: raw, Enabled: true}); err == nil {
		t.Fatal("duplicate preview contract accepted")
	}
	// Storage fixture represents already persisted PR #10 data.
	preview, err := db.Save(ctx, model.Record{Kind: "commands", Name: "preview", Detail: raw, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := records.Update(ctx, preview); err == nil {
		t.Fatal("duplicate preview contract updated")
	}
	decision, err := service.Simulate(ctx, preview.ID, event)
	if err != nil || decision.Matched || decision.Allowed {
		t.Fatal("preview entered runtime simulation", decision, err)
	}
	if err := records.Delete(ctx, "commands", runtimeItem.ID); err != nil {
		t.Fatal(err)
	}
	if err := service.Handle(ctx, event); err != nil {
		t.Fatal(err)
	}
	audits, err := db.CommandAudits(ctx)
	if err != nil || len(audits) != 0 || len(sender.messages) != 0 {
		t.Fatal("preview executed or wrote audit", audits, sender.messages, err)
	}
	preview.Detail = `{"schemaVersion":0,"keyword":"hi","reply":"unsafe"}`
	if _, err := records.Update(ctx, preview); err == nil {
		t.Fatal("invalid preview version fell through to runtime validation")
	}
	stored, err := db.Get(ctx, "commands", preview.ID)
	if err != nil || stored.Detail != string(raw) {
		t.Fatal("failed update changed preview", err)
	}
}
