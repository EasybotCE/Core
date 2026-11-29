package store

import (
	"context"
	"easybot/internal/model"
	"path/filepath"
	"testing"
)

func TestSocialPreferencesSurviveDiscoveryRestartAndAdapterDeletion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "social.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	adapter, err := db.Save(ctx, Record{Kind: "adapters", Name: "a", Detail: `{}`, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	g := model.SocialGroup{AdapterID: adapter.ID, PeerType: "group", PeerID: "same", Name: "群"}
	if err := db.ObserveSocialGroup(ctx, g); err != nil {
		t.Fatal(err)
	}
	got, err := db.SocialGroup(ctx, g.AdapterID, g.PeerType, g.PeerID)
	if err != nil || got.Enabled {
		t.Fatalf("discovery must opt out: %+v %v", got, err)
	}
	g.Enabled = true
	if _, err := db.SaveSocialGroup(ctx, g); err != nil {
		t.Fatal(err)
	}
	if err := db.ObserveSocialGroup(ctx, model.SocialGroup{AdapterID: adapter.ID, PeerType: "group", PeerID: "same", Name: "different"}); err != nil {
		t.Fatal(err)
	}
	channel := g
	channel.PeerType = "channel"
	if err := db.ObserveSocialGroup(ctx, channel); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	groups, err := db.SocialGroups(ctx, adapter.ID)
	if err != nil || len(groups) != 2 {
		t.Fatalf("groups: %+v %v", groups, err)
	}
	got, err = db.SocialGroup(ctx, adapter.ID, "group", "same")
	if err != nil || !got.Enabled || got.Name != "群" {
		t.Fatalf("saved preference lost: %+v %v", got, err)
	}
	got, err = db.SocialGroup(ctx, adapter.ID, "channel", "same")
	if err != nil || got.Enabled {
		t.Fatal("channel reused group setting")
	}
	if err := db.Delete(ctx, "adapters", adapter.ID); err != nil {
		t.Fatal(err)
	}
	groups, err = db.SocialGroups(ctx, adapter.ID)
	if err != nil || len(groups) != 0 {
		t.Fatal("orphaned group preferences")
	}
}

func TestSocialMigrationFromVersion7PreservesExistingRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upgrade.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	item, err := db.Save(context.Background(), Record{Kind: "commands", Name: "existing", Detail: `{"text":"保留"}`, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`DROP TABLE social_groups`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.db.Exec(`DELETE FROM schema_migrations WHERE version>=8`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	got, err := db.Get(context.Background(), "commands", item.ID)
	if err != nil || got.Detail != item.Detail {
		t.Fatal("upgrade changed existing records")
	}
	if _, err := db.SocialGroups(context.Background(), "a"); err != nil {
		t.Fatal("social table was not migrated")
	}
}
