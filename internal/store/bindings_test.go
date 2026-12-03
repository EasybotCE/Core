package store

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestBindingChallengeIsSingleUseAndUnique(t *testing.T) {
	db, err := Open(t.TempDir() + "/bindings.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	challenge, err := db.CreateBindingChallenge(ctx, "player-1", "", "", 5*time.Minute, 5)
	if err != nil {
		t.Fatal(err)
	}
	binding, err := db.ConfirmBinding(ctx, challenge.Code, "onebot11", "qq-1", "Player", "")
	if err != nil {
		t.Fatal(err)
	}
	if binding.PlayerUUID != "player-1" || binding.AccountID != "qq-1" {
		t.Fatalf("unexpected binding %#v", binding)
	}
	if _, err = db.ConfirmBinding(ctx, challenge.Code, "onebot11", "qq-2", "Another", ""); !errors.Is(err, ErrChallengeInvalid) {
		t.Fatalf("challenge replay accepted: %v", err)
	}
	other, err := db.CreateBindingChallenge(ctx, "player-2", "", "", 5*time.Minute, 5)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ConfirmBinding(ctx, other.Code, "onebot11", "qq-1", "Private profile", "different-group"); err != nil {
		t.Fatalf("same platform identity should link another game player: %v", err)
	}
	items, err := db.ListBindings(ctx)
	if err != nil || len(items) != 2 {
		t.Fatalf("expected two game players linked to one social identity: %#v %v", items, err)
	}
}

func TestBindingChallengeConcurrentConsumeOnlyOnce(t *testing.T) {
	db, err := Open(t.TempDir() + "/concurrent.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	challenge, err := db.CreateBindingChallenge(ctx, "player-1", "", "", 5*time.Minute, 5)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	success := 0
	var mu sync.Mutex
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := db.ConfirmBinding(ctx, challenge.Code, "onebot11", string(rune('a'+i)), "", "")
			if err == nil {
				mu.Lock()
				success++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if success != 1 {
		t.Fatalf("expected one successful consume, got %d", success)
	}
	items, err := db.ListBindings(ctx)
	if err != nil || len(items) != 1 {
		t.Fatalf("unexpected bindings %#v %v", items, err)
	}
}

func TestSocialAccountCanBindAtMostDefaultPlayersAndChallengeIsNotGroupLocked(t *testing.T) {
	db, err := Open(t.TempDir() + "/limit.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	for i := 1; i <= 2; i++ {
		challenge, err := db.CreateBindingChallenge(ctx, fmt.Sprintf("p%d", i), "", "", 5*time.Minute, 5)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.ConfirmBinding(ctx, challenge.Code, "onebot11", "same-social", "", fmt.Sprintf("group-%d", i)); err != nil {
			t.Fatalf("link %d: %v", i, err)
		}
	}
	challenge, err := db.CreateBindingChallenge(ctx, "p3", "", "", 5*time.Minute, 5)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ConfirmBinding(ctx, challenge.Code, "onebot11", "same-social", "", "another-group"); !errors.Is(err, ErrBindingLimit) {
		t.Fatalf("third link err=%v, want ErrBindingLimit", err)
	}
	var attempts int
	if err = db.db.QueryRow(`SELECT attempts FROM binding_challenges WHERE code=?`, challenge.Code).Scan(&attempts); err != nil || attempts != 1 {
		t.Fatalf("rejected confirmation attempts = %d, %v; want persisted attempt 1", attempts, err)
	}
}

func TestBindingChallengeExpiryAndUnbindAudit(t *testing.T) {
	db, err := Open(t.TempDir() + "/expiry.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	challenge, err := db.CreateBindingChallenge(ctx, "player-1", "", "", time.Minute, 2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.db.Exec(`UPDATE binding_challenges SET expires_at=? WHERE code=?`, time.Now().Add(-time.Second), challenge.Code); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ConfirmBinding(ctx, challenge.Code, "onebot11", "qq-1", "", ""); !errors.Is(err, ErrChallengeInvalid) {
		t.Fatalf("expired challenge accepted: %v", err)
	}
	fresh, err := db.CreateBindingChallenge(ctx, "player-1", "", "", time.Minute, 2)
	if err != nil {
		t.Fatal(err)
	}
	binding, err := db.ConfirmBinding(ctx, fresh.Code, "onebot11", "qq-1", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.DeleteBinding(ctx, binding.ID); err != nil {
		t.Fatal(err)
	}
	bound, err := db.IsPlayerBound(ctx, "player-1")
	if err != nil || bound {
		t.Fatalf("binding still active: %v %v", bound, err)
	}
	audit, err := db.BindingAudit(ctx, 20)
	if err != nil || len(audit) != 2 {
		t.Fatalf("expected bind/unbind audit, got %#v %v", audit, err)
	}
}

func TestMaxPlayersPerAccountDefaultsAndPersists(t *testing.T) {
	db, err := Open(t.TempDir() + "/settings.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()

	limit, err := db.MaxPlayersPerAccount(ctx)
	if err != nil || limit != 2 {
		t.Fatalf("default limit = %d, %v; want 2", limit, err)
	}
	for _, tc := range []struct {
		input, want int
	}{
		{input: 1, want: 1},
		{input: 6, want: 6},
		{input: 0, want: 2},    // 非法值回落到默认
		{input: -3, want: 2},   // 负数回落到默认
		{input: 999, want: 32}, // 超出上限被夹住
	} {
		saved, err := db.SetMaxPlayersPerAccount(ctx, tc.input)
		if err != nil {
			t.Fatalf("set %d: %v", tc.input, err)
		}
		if saved != tc.want {
			t.Fatalf("set %d -> %d, want %d", tc.input, saved, tc.want)
		}
		read, err := db.MaxPlayersPerAccount(ctx)
		if err != nil || read != tc.want {
			t.Fatalf("read after set %d = %d, %v; want %d", tc.input, read, err, tc.want)
		}
	}
}

// 种子行被清空（旧库或手工清理）后仍能读写，且 upsert 不会产生重复行。
func TestBindingSettingsRecoversWithoutSeedRow(t *testing.T) {
	db, err := Open(t.TempDir() + "/settings-recover.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if _, err := db.db.Exec(`DELETE FROM binding_settings`); err != nil {
		t.Fatal(err)
	}
	if limit, err := db.MaxPlayersPerAccount(ctx); err != nil || limit != 2 {
		t.Fatalf("missing row limit = %d, %v; want default 2", limit, err)
	}
	if _, err := db.SetMaxPlayersPerAccount(ctx, 3); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SetMaxPlayersPerAccount(ctx, 5); err != nil {
		t.Fatal(err)
	}
	var rows, value int
	if err := db.db.QueryRow(`SELECT COUNT(*), MAX(max_players_per_account) FROM binding_settings`).Scan(&rows, &value); err != nil {
		t.Fatal(err)
	}
	if rows != 1 || value != 5 {
		t.Fatalf("rows=%d value=%d; want single row with 5", rows, value)
	}
}

func TestCustomLimitIsEnforcedWhenConfirming(t *testing.T) {
	db, err := Open(t.TempDir() + "/custom-limit.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	// 上限定为 1，验证自定义值（而非默认 2）真正生效。
	if _, err := db.SetMaxPlayersPerAccount(ctx, 1); err != nil {
		t.Fatal(err)
	}
	first, err := db.CreateBindingChallenge(ctx, "p1", "", "", 5*time.Minute, 5)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ConfirmBinding(ctx, first.Code, "onebot11", "limited", "", ""); err != nil {
		t.Fatalf("first link: %v", err)
	}
	challenge, err := db.CreateBindingChallenge(ctx, "p2", "", "", 5*time.Minute, 5)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ConfirmBinding(ctx, challenge.Code, "onebot11", "limited", "", ""); !errors.Is(err, ErrBindingLimit) {
		t.Fatalf("second link err=%v, want ErrBindingLimit", err)
	}
}
