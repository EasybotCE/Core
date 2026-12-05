package model

import (
	"errors"
	"time"
)

var ErrConversationCommandConflict = errors.New("同一会话只能由一台服务器处理命令，请先关闭另一台服务器的会话命令")

// SocialGroup scopes preferences to a concrete adapter and conversation type.
// A discovered conversation is disabled until an administrator opts it in.
type SocialGroup struct {
	ActivationBlocked bool      `json:"activationBlocked"`
	ServerIDs         []string  `json:"serverIds"`
	AllowedCommands   []string  `json:"allowedCommands"`
	AdapterID         string    `json:"adapterId"`
	PeerType          string    `json:"peerType"`
	PeerID            string    `json:"peerId"`
	Name              string    `json:"name"`
	Enabled           bool      `json:"enabled"`
	CommandsEnabled   bool      `json:"commandsEnabled"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// ServerSocialGroup is one server’s independent configuration for a platform conversation.
type ServerSocialGroup struct {
	AdapterID       string   `json:"adapterId"`
	PeerType        string   `json:"peerType"`
	PeerID          string   `json:"peerId"`
	Name            string   `json:"name"`
	Linked          bool     `json:"linked"`
	Enabled         bool     `json:"enabled"`
	CommandsEnabled bool     `json:"commandsEnabled"`
	AllowedCommands []string `json:"allowedCommands"`
}

// GroupActivation is a durable receipt; no message body or credential is kept.
type GroupActivation struct {
	Key   string
	State string
}
