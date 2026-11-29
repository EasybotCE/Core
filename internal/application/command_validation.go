package application

import (
	"context"
	"easybot/internal/command"
	"encoding/json"
)

func (s *Records) validateCommandIdentity(ctx context.Context, item Record) error {
	if item.Kind == "commands" && !command.IsVersionedCommandConfig(item.Detail) {
		var c TextCommand
		_ = json.Unmarshal([]byte(item.Detail), &c)
		if c.Permission == "custom" {
			if _, err := s.repository.Get(ctx, "command-identities", c.IdentityID); err != nil {
				return &ValidationError{Message: "命令身份不存在"}
			}
		}
	}
	return nil
}
