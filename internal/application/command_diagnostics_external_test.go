package application_test

import (
	"context"
	"easybot/internal/application"
	"easybot/internal/model"
	"encoding/json"
	"reflect"
	"testing"
)

func TestDiagnosticsMatchRuntimePoliciesWithoutConsumingCooldown(t *testing.T) {
	for _, scenario := range []string{"allowed", "group_disabled", "commands_disabled", "scope", "permission", "arguments", "custom_identity"} {
		t.Run(scenario, func(t *testing.T) {
			db, service, sender, item, event := fixture(t)
			ctx := context.Background()
			var config application.TextCommand
			if err := json.Unmarshal([]byte(item.Detail), &config); err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "group_disabled", "commands_disabled":
				g, err := db.SocialGroup(ctx, event.AdapterID, "group", event.PeerID)
				if err != nil {
					t.Fatal(err)
				}
				if scenario == "group_disabled" {
					g.Enabled = false
				} else {
					g.CommandsEnabled = false
				}
				if _, err = db.SaveSocialGroup(ctx, g); err != nil {
					t.Fatal(err)
				}
			case "scope":
				config.UserIDs = []string{"another-user"}
			case "permission":
				config.Permission = "owner"
			case "arguments":
				event.Content = "/hi"
			case "custom_identity":
				raw, err := json.Marshal(application.CommandIdentity{Members: []application.CommandMember{{AdapterID: event.AdapterID, Platform: event.Platform, UserID: event.SenderID}}})
				if err != nil {
					t.Fatal(err)
				}
				identity, err := application.NewRecords(db).Create(ctx, model.Record{Kind: "command-identities", Name: "member", Detail: string(raw), Enabled: true})
				if err != nil {
					t.Fatal(err)
				}
				config.Permission = "custom"
				config.IdentityID = identity.ID
			}
			raw, err := json.Marshal(config)
			if err != nil {
				t.Fatal(err)
			}
			item.Detail = string(raw)
			if _, err = application.NewRecords(db).Update(ctx, item); err != nil {
				t.Fatal(err)
			}
			want, err := service.Simulate(ctx, item.ID, event)
			if err != nil {
				t.Fatal(err)
			}
			report, err := service.Diagnose(ctx, event)
			if err != nil || len(report.Items) != 1 || report.Invalid != 0 {
				t.Fatal(report, err)
			}
			if report.Items[0].Result == nil || !reflect.DeepEqual(*report.Items[0].Result, want) {
				t.Fatalf("runtime=%+v diagnostic=%+v", want, report.Items[0])
			}
			if err = service.Handle(ctx, event); err != nil {
				t.Fatal(err)
			}
			if want.Allowed && len(sender.messages) != 1 {
				t.Fatal("diagnostic consumed runtime cooldown")
			}
			if !want.Allowed && len(sender.messages) != 0 {
				t.Fatal("denied command sent message")
			}
		})
	}
}

func TestDiagnosticsFirstDeniedMatchStillWins(t *testing.T) {
	db, service, sender, first, event := fixture(t)
	ctx := context.Background()
	second := first
	second.ID = ""
	second.Name = "second"
	second, err := application.NewRecords(db).Create(ctx, second)
	if err != nil {
		t.Fatal(err)
	}
	if second.ID < first.ID {
		first = second
	}
	var config application.TextCommand
	if err = json.Unmarshal([]byte(first.Detail), &config); err != nil {
		t.Fatal(err)
	}
	config.Permission = "owner"
	raw, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	first.Detail = string(raw)
	if _, err = application.NewRecords(db).Update(ctx, first); err != nil {
		t.Fatal(err)
	}
	report, err := service.Diagnose(ctx, event)
	if err != nil || !report.Conflict || report.FirstMatchID != first.ID || report.Matched != 2 || report.Allowed != 1 {
		t.Fatal(report, err)
	}
	if err = service.Handle(ctx, event); err != nil {
		t.Fatal(err)
	}
	if len(sender.messages) != 0 {
		t.Fatal("runtime bypassed first denied match")
	}
}
