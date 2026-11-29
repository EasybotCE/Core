package store

import (
	"context"
	"easybot/internal/model"
	"path/filepath"
	"testing"
)

func TestActivationReceiptSurvivesRestartAndRespectsAdminPreferences(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "activation.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a, err := db.Save(ctx, Record{Kind: "adapters", Name: "test", Detail: `{}`})
	if err != nil {
		t.Fatal(err)
	}
	first, err := db.ActivateSocialGroup(ctx, a.ID, "g", "u", "event")
	if err != nil || first.State != "enabled" {
		t.Fatal(first, err)
	}
	g, _ := db.SocialGroup(ctx, a.ID, "group", "g")
	g.Name, g.AllowedCommands, g.CommandsEnabled = "custom", []string{"restricted"}, false
	if _, err := db.SaveSocialGroup(ctx, g); err != nil {
		t.Fatal(err)
	}
	if result, err := db.ActivateSocialGroup(ctx, a.ID, "g", "u", "new-event"); err != nil || result.State != "already_enabled" {
		t.Fatal(result, err)
	}
	g, _ = db.SocialGroup(ctx, a.ID, "group", "g")
	if g.CommandsEnabled || g.Name != "custom" || len(g.AllowedCommands) != 1 {
		t.Fatal("overwrote existing settings", g)
	}
	g.Enabled = false
	if _, err := db.SaveSocialGroup(ctx, g); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ActivateSocialGroup(ctx, "missing-adapter", "g", "u", "missing-event"); err == nil {
		t.Fatal("activation without an adapter must roll back")
	}
	if result, err := db.ActivateSocialGroup(ctx, a.ID, "g", "u", "event"); err != nil || result.State != "duplicate" {
		t.Fatal(result, err)
	}
	if result, err := db.ActivateSocialGroup(ctx, a.ID, "g", "u", "another-event"); err != nil || result.State != "blocked" {
		t.Fatal(result, err)
	}
	g, _ = db.SocialGroup(ctx, a.ID, "group", "g")
	if g.Enabled || !g.ActivationBlocked {
		t.Fatal("administrator disable lost", g)
	}
	if err := db.FinishGroupActivation(ctx, first.Key, "unconfirmed"); err != nil {
		t.Fatal(err)
	}
	var state string
	if err := db.db.QueryRow(`SELECT reply_state FROM social_group_activations WHERE event_key=?`, first.Key).Scan(&state); err != nil || state != "unconfirmed" {
		t.Fatal(state, err)
	}
	if err := db.Delete(ctx, "adapters", a.ID); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.db.QueryRow(`SELECT COUNT(*) FROM social_group_activations`).Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

func TestActivationMigrationProtectsOldDisabledGroupsAndResumes(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "upgrade.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a, err := db.Save(ctx, Record{Kind: "adapters", Name: "test", Detail: `{}`})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.ObserveSocialGroup(ctx, model.SocialGroup{AdapterID: a.ID, PeerType: "group", PeerID: "old", Name: "old"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`ALTER TABLE social_groups DROP COLUMN activation_blocked`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`DELETE FROM schema_migrations WHERE version=11`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	g, err := db.SocialGroup(ctx, a.ID, "group", "old")
	if err != nil || !g.ActivationBlocked {
		t.Fatal(g, err)
	}
	if _, err := db.db.Exec(`DELETE FROM schema_migrations WHERE version=11`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(path)
	if err != nil {
		t.Fatal("cannot resume migration", err)
	}
	defer db.Close()
	if err := db.ObserveSocialGroup(ctx, model.SocialGroup{AdapterID: a.ID, PeerType: "group", PeerID: "new", Name: "new"}); err != nil {
		t.Fatal(err)
	}
	g, err = db.SocialGroup(ctx, a.ID, "group", "new")
	if err != nil || g.ActivationBlocked {
		t.Fatal(g, err)
	}
}
