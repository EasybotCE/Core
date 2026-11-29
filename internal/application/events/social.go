package events

import (
	"context"
	"database/sql"
	"easybot/internal/adapter/types"
	"easybot/internal/model"
	"errors"
	"sync"
	"time"
)

type SocialPolicy interface {
	SocialGroup(context.Context, string, string, string) (model.SocialGroup, error)
	ObserveSocialGroup(context.Context, model.SocialGroup) error
}

// SocialPipeline admits messages before any business consumer. Replay keys
// include adapter, conversation and sender, and are bounded in time and size.
type SocialPipeline struct {
	policy SocialPolicy
	mu     sync.Mutex
	seen   map[string]time.Time
	now    func() time.Time
}

func NewSocialPipeline(policy SocialPolicy) *SocialPipeline {
	return &SocialPipeline{policy: policy, seen: map[string]time.Time{}, now: time.Now}
}
func (p *SocialPipeline) Admit(ctx context.Context, adapterID string, e types.Event) (bool, error) {
	if e.Type == "notice" && e.Platform == "qqbot" && e.MessageType == "group" && e.PeerID != "" && p.policy != nil {
		return false, p.policy.ObserveSocialGroup(ctx, model.SocialGroup{AdapterID: adapterID, PeerType: "group", PeerID: e.PeerID, Name: e.PeerID})
	}
	if e.Type != "message" || e.IsBot || (e.SelfID != "" && e.SelfID == e.SenderID) || e.SenderID == "" || e.PeerID == "" {
		return false, nil
	}
	if e.MessageType != "group" && e.MessageType != "channel" && e.MessageType != "private" {
		return false, nil
	}
	if p.policy != nil && e.MessageType != "private" {
		g, err := p.policy.SocialGroup(ctx, adapterID, e.MessageType, e.PeerID)
		if errors.Is(err, sql.ErrNoRows) {
			return false, p.policy.ObserveSocialGroup(ctx, model.SocialGroup{AdapterID: adapterID, PeerType: e.MessageType, PeerID: e.PeerID, Name: e.PeerID})
		}
		if err != nil {
			return false, err
		}
		if !g.Enabled {
			return false, nil
		}
	}
	id := e.ID
	if id == "" {
		id = e.MessageID
	}
	if id == "" {
		return true, nil
	} // no content-based deduplication
	key := adapterID + "\x00" + e.MessageType + "\x00" + e.PeerID + "\x00" + e.SenderID + "\x00" + id
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	for k, t := range p.seen {
		if now.Sub(t) >= 10*time.Minute {
			delete(p.seen, k)
		}
	}
	if _, ok := p.seen[key]; ok {
		return false, nil
	}
	if len(p.seen) >= 10000 {
		var oldest string
		var at time.Time
		for k, t := range p.seen {
			if oldest == "" || t.Before(at) {
				oldest, at = k, t
			}
		}
		delete(p.seen, oldest)
	}
	p.seen[key] = now
	return true, nil
}

// SetSocialPipeline is called during startup before producers are started.
func (h *Service) SetSocialPipeline(p *SocialPipeline, consumer func(types.Event)) {
	h.socialPipeline = p
	h.socialConsumer = consumer
}

// A failed consumer may retry a persisted event. Successful business effects
// must provide their own durable idempotency key (commands do).
func (p *SocialPipeline) Forget(adapterID string, e types.Event) {
	id := e.ID
	if id == "" {
		id = e.MessageID
	}
	if id == "" {
		return
	}
	key := adapterID + "\x00" + e.MessageType + "\x00" + e.PeerID + "\x00" + e.SenderID + "\x00" + id
	p.mu.Lock()
	delete(p.seen, key)
	p.mu.Unlock()
}
func (h *Service) SetSocialProcessor(process func(types.Event) error) { h.socialProcessor = process }
