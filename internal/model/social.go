package model

import "time"

// SocialGroup scopes preferences to a concrete adapter and conversation type.
// A discovered conversation is disabled until an administrator opts it in.
type SocialGroup struct {
	AllowedCommands []string  `json:"allowedCommands"`
	AdapterID       string    `json:"adapterId"`
	PeerType        string    `json:"peerType"`
	PeerID          string    `json:"peerId"`
	Name            string    `json:"name"`
	Enabled         bool      `json:"enabled"`
	CommandsEnabled bool      `json:"commandsEnabled"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
