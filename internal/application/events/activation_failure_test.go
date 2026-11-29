package events

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"easybot/internal/adapter/types"
	"easybot/internal/model"
	"easybot/internal/runtime"
	"easybot/internal/store"
)

type failingActivationSender struct {
	err   error
	calls int
}

func (s *failingActivationSender) Send(context.Context, string, string, string, string) (string, error) {
	panic("must use reply")
}
func (s *failingActivationSender) SendReply(context.Context, string, string, string, string, string) (string, error) {
	s.calls++
	return "", s.err
}

func TestActivationReplyFailureDoesNotReplayOrOverrideAdminDisable(t *testing.T) {
	for _, tc := range []struct {
		name  string
		err   error
		calls int
	}{
		{"permanent", &types.APIError{Code: "adapter_api_failed", Message: "HTTP 400"}, 1},
		{"network_unconfirmed", &types.APIError{Code: "adapter_network_error", Message: "timeout", Retryable: true}, 1},
		{"unknown_unconfirmed", errors.New("connection lost"), 1},
		{"rate_limited", &types.APIError{Code: "adapter_rate_limited", Message: "limited", Retryable: true}, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			db, err := store.Open(filepath.Join(t.TempDir(), "failure.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			a, err := db.Save(ctx, model.Record{Kind: "adapters", Name: "test", Detail: `{}`})
			if err != nil {
				t.Fatal(err)
			}
			s, _, _, _, router := newService(t)
			sender := &failingActivationSender{err: tc.err}
			s.Connect(sender, router)
			s.SetSocialPipeline(NewSocialPipeline(db), nil)
			e := types.Event{ID: "activation", MessageID: "source", Mentioned: true, Type: "message", SubType: "GROUP_MESSAGE_CREATE", Platform: "qqbot", MessageType: "group", PeerID: "g", SenderID: "u", Content: "启用"}
			if err := s.ProcessSocialEvent(a.ID, e); err != nil {
				t.Fatal("reply failure must not requeue", err)
			}
			if sender.calls != tc.calls {
				t.Fatal("unexpected retries", sender.calls)
			}
			g, err := db.SocialGroup(ctx, a.ID, "group", "g")
			if err != nil || !g.Enabled {
				t.Fatal(g, err)
			}
			g.Enabled = false
			if _, err := db.SaveSocialGroup(ctx, g); err != nil {
				t.Fatal(err)
			}
			// Simulate restart / replay after completion acknowledgement fails.
			s.SetSocialPipeline(NewSocialPipeline(db), nil)
			if err := s.ProcessSocialEvent(a.ID, e); err != nil {
				t.Fatal(err)
			}
			g, _ = db.SocialGroup(ctx, a.ID, "group", "g")
			if g.Enabled || sender.calls != tc.calls {
				t.Fatal("replayed state or response", g, sender.calls)
			}
		})
	}
}

func TestGroupDiagnosticsNeverPersistCandidateBody(t *testing.T) {
	s, _, _, _, _ := newService(t)
	logs := runtime.NewLogs(30, slog.New(slog.NewTextHandler(io.Discard, nil)))
	s.adapterLogger = logs.New("adapter")
	s.SetSocialPipeline(NewSocialPipeline(&policyStub{groups: map[string]model.SocialGroup{}}), nil)
	e := groupEvent("请启用 private-sensitive-body")
	e.Platform = "qqbot"
	e.SubType = "GROUP_MESSAGE_CREATE"
	if err := s.ProcessSocialEvent("a", e); err != nil {
		t.Fatal(err)
	}
	for _, entry := range logs.Recent(30) {
		if strings.Contains(entry.Message, "private-sensitive-body") || strings.Contains(entry.Message, "请启用") {
			t.Fatal(entry.Message)
		}
	}
}

func TestForwardingPreservesOriginalQQMessage(t *testing.T) {
	s, _, _, _, router := newService(t)
	e := groupEvent("/hi")
	e.OriginalContent = "<@own> /hi"
	if err := s.ProcessSocialEvent("a", e); err != nil {
		t.Fatal(err)
	}
	if len(router.social) != 1 || router.social[0][4] != e.OriginalContent {
		t.Fatal(router.social)
	}
}
