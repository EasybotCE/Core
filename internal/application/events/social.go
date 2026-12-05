package events

import (
	"context"
	"database/sql"
	"easybot/internal/adapter/types"
	"easybot/internal/model"
	"errors"
	"strings"
	"sync"
	"time"
)

type SocialPolicy interface {
	SocialGroup(context.Context, string, string, string) (model.SocialGroup, error)
	ObserveSocialGroup(context.Context, model.SocialGroup) error
}

type ServerConversationResolver interface {
	ServerForConversation(context.Context, string, string, string) (string, error)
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
	linked, serverEnabled := false, false
	if scoped, ok := p.policy.(interface {
		ServerConversationPolicy(context.Context, string, string, string) (bool, bool, error)
	}); ok && e.MessageType != "private" {
		var err error
		linked, serverEnabled, err = scoped.ServerConversationPolicy(ctx, adapterID, e.MessageType, e.PeerID)
		if err != nil {
			return false, err
		}
	}
	if p.policy != nil && e.MessageType != "private" && !isGroupActivation(e) && !linked {
		g, err := p.policy.SocialGroup(ctx, adapterID, e.MessageType, e.PeerID)
		if errors.Is(err, sql.ErrNoRows) {
			return false, p.policy.ObserveSocialGroup(ctx, model.SocialGroup{AdapterID: adapterID, PeerType: e.MessageType, PeerID: e.PeerID, Name: e.PeerID})
		}
		if err != nil {
			return false, err
		}
		enabled := g.Enabled
		if !enabled {
			return false, nil
		}
	}
	if linked && !serverEnabled && !isGroupActivation(e) {
		return false, nil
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

func isGroupActivation(e types.Event) bool {
	return e.Type == "message" && e.Platform == "qqbot" && (e.SubType == "GROUP_AT_MESSAGE_CREATE" || e.SubType == "GROUP_MESSAGE_CREATE") &&
		e.MessageType == "group" && e.Mentioned && !e.IsBot && e.SenderID != "" && e.PeerID != "" &&
		(e.SelfID == "" || e.SenderID != e.SelfID) && strings.TrimSpace(e.Content) == "启用" && (e.MessageID != "" || e.ID != "")
}

func (h *Service) activateGroup(id string, e types.Event) error {
	policy, ok := h.socialPipeline.policy.(interface {
		ActivateSocialGroup(context.Context, string, string, string, string) (model.GroupActivation, error)
		FinishGroupActivation(context.Context, string, string) error
	})
	if !ok {
		return errors.New("群启用存储不可用")
	}
	reference := e.MessageID
	if reference == "" {
		reference = e.ID
	}
	a, err := policy.ActivateSocialGroup(h.ctx, id, e.PeerID, e.SenderID, reference)
	if err != nil {
		return err
	}
	if a.State == "duplicate" {
		return nil
	}
	message := "已在本群启用机器人及群命令。"
	if a.State == "blocked" {
		message = "本群已被管理台停用，请由管理台重新启用。"
	}
	if a.State == "already_enabled" {
		message = "本群机器人已启用，现有命令开关和范围保持不变。"
	}
	h.adapterLogger.Info("群启用指令已处理", "adapter", id, "group", e.PeerID, "result", a.State)
	ctx, cancel := context.WithTimeout(h.ctx, 10*time.Second)
	defer cancel()
	replyState := "failed"
	sender, ok := h.sender.(interface {
		SendReply(context.Context, string, string, string, string, string) (string, error)
	})
	if !ok {
		err = errors.New("群启用回复通道不可用")
	} else {
		for attempt := 0; attempt < 3; attempt++ {
			_, err = sender.SendReply(ctx, id, "group", e.PeerID, message, reference)
			if err == nil {
				replyState = "accepted"
				break
			}
			var apiErr *types.APIError
			if !errors.As(err, &apiErr) || apiErr.Code == "adapter_network_error" {
				replyState = "unconfirmed"
				break
			}
			if !apiErr.Retryable || (apiErr.Code != "adapter_rate_limited" && apiErr.Code != "adapter_offline") || attempt == 2 {
				break
			}
			timer := time.NewTimer(time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				replyState = "unconfirmed"
				attempt = 2
			case <-timer.C:
			}
		}
	}
	if err != nil {
		h.adapterLogger.Warn("群启用确认未成功，已保存的群状态不会重放", "adapter", id, "group", e.PeerID, "error", err)
	}
	// Sending may have reached QQ even if its result is unknown. The durable
	// receipt is already committed; never ask the inbox to replay the action.
	if err := policy.FinishGroupActivation(h.ctx, a.Key, replyState); err != nil {
		h.adapterLogger.Error("群启用回复结果保存失败，保留已有去重凭据", "adapter", id, "error", err)
	}
	return nil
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
