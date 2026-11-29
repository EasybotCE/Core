package events

import (
	"context"
	"database/sql"
	"easybot/internal/adapter/types"
	"easybot/internal/model"
	"testing"
	"time"
)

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
