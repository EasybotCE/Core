package application

import (
	"context"
	"easybot/internal/model"
	"fmt"
	"strings"
)

type SocialRepository interface {
	SocialGroups(context.Context, string) ([]model.SocialGroup, error)
	SocialGroup(context.Context, string, string, string) (model.SocialGroup, error)
	ObserveSocialGroup(context.Context, model.SocialGroup) error
	SaveSocialGroup(context.Context, model.SocialGroup) (model.SocialGroup, error)
}

type SocialGroups struct {
	records    RecordRepository
	repository SocialRepository
	adapters   *Adapters
}
type SocialDirectory struct {
	Items          []model.SocialGroup `json:"items"`
	DiscoveryError string              `json:"discoveryError,omitempty"`
	Notice         string              `json:"notice,omitempty"`
}

func NewSocialGroups(records RecordRepository, repository SocialRepository, adapters *Adapters) *SocialGroups {
	return &SocialGroups{records, repository, adapters}
}
func (s *SocialGroups) List(ctx context.Context, id string) (SocialDirectory, error) {
	result := SocialDirectory{Items: []model.SocialGroup{}}
	if _, err := s.records.Get(ctx, "adapters", id); err != nil {
		return result, err
	}
	groups, err := s.adapters.Groups(ctx, id)
	if err != nil {
		result.DiscoveryError = "平台发现失败，显示已保存或已观测的会话；请检查连接和平台权限。"
	} else {
		for _, raw := range groups {
			kind := socialString(raw, "peerType")
			if kind == "" {
				kind = "group"
			}
			peer := socialString(raw, "peerId")
			if peer == "" {
				peer = socialString(raw, "group_id")
			}
			name := socialString(raw, "name")
			if name == "" {
				name = socialString(raw, "group_name")
			}
			if name == "" {
				name = peer
			}
			if peer == "" || (kind != "group" && kind != "channel") {
				continue
			}
			if err := s.repository.ObserveSocialGroup(ctx, model.SocialGroup{AdapterID: id, PeerType: kind, PeerID: peer, Name: name}); err != nil {
				return result, err
			}
		}
	}
	result.Items, err = s.repository.SocialGroups(ctx, id)
	result.Notice = "新发现的会话默认停用；可在管理台启用群和群命令，QQ 普通群可由成员 @当前机器人并发送“启用”首次开启两项；管理台停用的群必须在管理台重新启用，已启用群不会被指令改写命令设置。空命令范围代表允许所有符合自身权限的命令。QQ 官方 Bot 的频道通过频道 API 发现，普通群仅在收到消息后观测，不提供普通群完整列表。"
	return result, err
}
func (s *SocialGroups) Save(ctx context.Context, g model.SocialGroup) (model.SocialGroup, error) {
	if (g.PeerType != "group" && g.PeerType != "channel") || strings.TrimSpace(g.PeerID) == "" || len(g.PeerID) > 128 || len(g.Name) > 255 || len(g.AllowedCommands) > 1000 {
		return g, &ValidationError{Message: "会话类型、ID、名称或命令范围无效"}
	}
	if _, err := s.records.Get(ctx, "adapters", g.AdapterID); err != nil {
		return g, err
	}
	// Preferences can only be changed for discovered/observed conversations.
	old, err := s.repository.SocialGroup(ctx, g.AdapterID, g.PeerType, g.PeerID)
	if err != nil {
		return g, err
	}
	if strings.TrimSpace(g.Name) == "" {
		g.Name = old.Name
	}
	for _, id := range g.AllowedCommands {
		if _, err := s.records.Get(ctx, "commands", id); err != nil {
			// Old orphan references must never prevent turning a conversation off.
			if (!g.Enabled || !g.CommandsEnabled) && includes(old.AllowedCommands, id) {
				continue
			}
			return g, &ValidationError{Message: "允许的命令不存在"}
		}
	}
	return s.repository.SaveSocialGroup(ctx, g)
}
func socialString(raw map[string]any, key string) string {
	if raw[key] == nil {
		return ""
	}
	return fmt.Sprint(raw[key])
}
