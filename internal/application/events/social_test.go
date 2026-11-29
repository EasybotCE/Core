package events

import (
	"context"
	"database/sql"
	"easybot/internal/adapter/types"
	"easybot/internal/model"
	"easybot/internal/store"
	"path/filepath"
	"testing"
	"time"
)

type activationSender struct {
	senderStub
	references []string
}

func (s *activationSender) SendReply(ctx context.Context, a, k, p, text, reference string) (string, error) {
	s.references = append(s.references, reference)
	return s.Send(ctx, a, k, p, text)
}

func TestQQGroupActivationPersistsBeforeConsumersAndReplies(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "activation.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Use a real stored adapter so new groups follow the normal foreign-key scope.
	a, err := db.Save(ctx, model.Record{Kind: "adapters", Name: "QQ", Detail: `{}`, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	s, _, _, _, router := newService(t)
	sender := &activationSender{}
	s.Connect(sender, router)
	s.SetSocialPipeline(NewSocialPipeline(db), nil)
	processed := 0
	s.SetSocialProcessor(func(types.Event) error { processed++; return nil })
	e := types.Event{Mentioned: true, ID: "activation", MessageID: "source", Platform: "qqbot", SubType: "GROUP_AT_MESSAGE_CREATE", Type: "message", MessageType: "group", PeerID: "observed-openid", SenderID: "member", Content: " 启用 "}
	if err := s.ProcessSocialEvent(a.ID, e); err != nil {
		t.Fatal(err)
	}
	g, err := db.SocialGroup(ctx, a.ID, "group", e.PeerID)
	if err != nil || !g.Enabled || !g.CommandsEnabled {
		t.Fatalf("activation not persisted: %+v %v", g, err)
	}
	if len(sender.references) != 1 || sender.references[0] != "source" || processed != 0 || len(router.social) != 0 {
		t.Fatal("activation must reply to source without business consumers")
	}
	if err := s.ProcessSocialEvent(a.ID, e); err != nil || len(sender.references) != 1 {
		t.Fatal("duplicate activation replied twice")
	}
	g.Name, g.AllowedCommands = "自定义群名", []string{"keep-command"}
	g.Enabled, g.CommandsEnabled = false, false
	if _, err := db.SaveSocialGroup(ctx, g); err != nil {
		t.Fatal(err)
	}
	e.ID, e.MessageID = "activation-2", "source-2"
	if err := s.ProcessSocialEvent(a.ID, e); err != nil {
		t.Fatal(err)
	}
	g, _ = db.SocialGroup(ctx, a.ID, "group", e.PeerID)
	if g.Name != "自定义群名" || len(g.AllowedCommands) != 1 || g.AllowedCommands[0] != "keep-command" {
		t.Fatal("activation overwrote preferences")
	}
	if g.Enabled || !g.ActivationBlocked {
		t.Fatal("group command overrode administrator disable")
	}
	g.Enabled = true
	if _, err := db.SaveSocialGroup(ctx, g); err != nil {
		t.Fatal(err)
	}
	e.ID, e.Content = "normal", "hello"
	if err := s.ProcessSocialEvent(a.ID, e); err != nil || processed != 1 {
		t.Fatal("enabled group cannot process subsequent messages")
	}
}

func TestGroupActivationRequiresQQGroupAtEvent(t *testing.T) {
	base := types.Event{ID: "activation", Mentioned: true, Platform: "qqbot", SubType: "GROUP_AT_MESSAGE_CREATE", Type: "message", MessageType: "group", PeerID: "g", SenderID: "u", Content: "启用"}
	for _, mutate := range []func(*types.Event){
		func(e *types.Event) { e.MessageType = "private" },
		func(e *types.Event) { e.Platform = "onebot11" },
		func(e *types.Event) { e.SubType = "MESSAGE_CREATE" },
		func(e *types.Event) { e.IsBot = true },
		func(e *types.Event) { e.SelfID = "u" },
		func(e *types.Event) { e.Content = "启用其他功能" },
		func(e *types.Event) { e.Mentioned = false },
		func(e *types.Event) { e.ID = "" },
	} {
		e := base
		mutate(&e)
		if isGroupActivation(e) {
			t.Fatalf("unexpected activation: %+v", e)
		}
	}
}

func TestGeneralQQGroupActivationRequiresMention(t *testing.T) {
	e := types.Event{ID: "activation", Platform: "qqbot", SubType: "GROUP_MESSAGE_CREATE", Type: "message", MessageType: "group", PeerID: "g", SenderID: "u", Content: " 启用 "}
	if isGroupActivation(e) {
		t.Fatal("plain activation text must not enable a group")
	}
	e.Mentioned = true
	if !isGroupActivation(e) {
		t.Fatal("verified self mention must enable group")
	}
	for _, text := range []string{"请启用", "启用其他功能", "启用 now", ""} {
		e.Content = text
		if isGroupActivation(e) {
			t.Fatalf("unexpected activation: %q", text)
		}
	}
}

type policyStub struct{ groups map[string]model.SocialGroup }

func (p *policyStub) SocialGroup(_ context.Context, a, k, id string) (model.SocialGroup, error) {
	g, ok := p.groups[a+k+id]
	if !ok {
		return g, sql.ErrNoRows
	}
	return g, nil
}
func (p *policyStub) ObserveSocialGroup(_ context.Context, g model.SocialGroup) error {
	p.groups[g.AdapterID+g.PeerType+g.PeerID] = g
	return nil
}
func TestSocialAdmissionAndReplayScope(t *testing.T) {
	ctx := context.Background()
	policy := &policyStub{groups: map[string]model.SocialGroup{}}
	p := NewSocialPipeline(policy)
	e := types.Event{ID: "1", Type: "message", MessageType: "group", PeerID: "group", SenderID: "user", SelfID: "bot"}
	admit := func(a string, event types.Event, want bool) {
		t.Helper()
		ok, err := p.Admit(ctx, a, event)
		if err != nil || ok != want {
			t.Fatalf("admit %s %+v = %v,%v want %v", a, event, ok, err, want)
		}
	}
	admit("a", e, false) // observation is not permission
	g := policy.groups["agroupgroup"]
	g.Enabled = true
	policy.groups["agroupgroup"] = g
	admit("a", e, true)
	admit("a", e, false)
	other := e
	other.PeerID = "other"
	policy.groups["agroupother"] = model.SocialGroup{Enabled: true}
	admit("a", other, true)
	policy.groups["bgroupgroup"] = model.SocialGroup{Enabled: true}
	admit("b", e, true)
	other = e
	other.ID = "2"
	other.IsBot = true
	admit("a", other, false)
	other.IsBot = false
	other.SenderID = "bot"
	admit("a", other, false)
	other = e
	other.Type = "notice"
	admit("a", other, false)
	// Expired IDs can be processed again without suppressing repeated text.
	p.now = func() time.Time { return time.Now().Add(11 * time.Minute) }
	admit("a", e, true)
	e.ID = "3"
	admit("a", e, true)
}
func TestSocialPolicyIsAppliedBeforeAllConsumers(t *testing.T) {
	service, _, _, _, router := newService(t)
	policy := &policyStub{groups: map[string]model.SocialGroup{}}
	count := 0
	service.SetSocialPipeline(NewSocialPipeline(policy), func(types.Event) { count++ })
	service.OnSocialEvent("a", groupEvent("hello"))
	if count != 0 || len(router.social) != 0 {
		t.Fatal("disabled group reached business consumers")
	}
	policy.groups["agroupgroup1"] = model.SocialGroup{Enabled: true}
	service.OnSocialEvent("a", groupEvent("hello"))
	service.OnSocialEvent("a", groupEvent("hello"))
	if count != 1 || len(router.social) != 1 {
		t.Fatal("duplicate reached a consumer")
	}
}
