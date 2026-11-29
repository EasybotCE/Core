package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"easybot/internal/model"
)

// ActivateSocialGroup commits the state change and event receipt together.
// A duplicate delivery must never reapply a later administrator preference.
func (s *Store) ActivateSocialGroup(ctx context.Context, adapterID, peerID, senderID, eventID string) (model.GroupActivation, error) {
	if adapterID == "" || peerID == "" || senderID == "" || eventID == "" || len(adapterID) > 36 || len(peerID) > 128 || len(senderID) > 128 {
		return model.GroupActivation{}, errors.New("群启用缺少事件标识")
	}
	sum := sha256.Sum256([]byte(adapterID + "\x00group\x00" + peerID + "\x00" + senderID + "\x00" + eventID))
	a := model.GroupActivation{Key: hex.EncodeToString(sum[:])}
	if _, err := s.db.ExecContext(ctx, s.query(`DELETE FROM social_group_activations WHERE updated_at<?`), time.Now().UTC().Add(-30*24*time.Hour)); err != nil {
		return a, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return a, err
	}
	defer tx.Rollback()
	insert := `INSERT INTO social_group_activations(event_key,adapter_id,state,reply_state,updated_at) VALUES(?,?,'pending','unconfirmed',?) ON CONFLICT(event_key) DO NOTHING`
	if s.dialect == "mysql" {
		insert = `INSERT IGNORE INTO social_group_activations(event_key,adapter_id,state,reply_state,updated_at) VALUES(?,?,'pending','unconfirmed',?)`
	}
	result, err := tx.ExecContext(ctx, s.query(insert), a.Key, adapterID, time.Now().UTC())
	if err != nil {
		return a, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return a, err
	}
	if n == 0 {
		a.State = "duplicate"
		return a, tx.Commit()
	}
	observe := `INSERT INTO social_groups(adapter_id,peer_type,peer_id,name,enabled,commands_enabled,updated_at) SELECT ?,'group',?,?,FALSE,FALSE,? FROM records WHERE id=? AND kind='adapters' ON CONFLICT(adapter_id,peer_type,peer_id) DO NOTHING`
	if s.dialect == "mysql" {
		observe = `INSERT IGNORE INTO social_groups(adapter_id,peer_type,peer_id,name,enabled,commands_enabled,updated_at) SELECT ?,'group',?,?,FALSE,FALSE,? FROM records WHERE id=? AND kind='adapters'`
	}
	if _, err := tx.ExecContext(ctx, s.query(observe), adapterID, peerID, peerID, time.Now().UTC(), adapterID); err != nil {
		return a, err
	}
	query := `SELECT enabled,activation_blocked FROM social_groups WHERE adapter_id=? AND peer_type='group' AND peer_id=?`
	if s.dialect != "sqlite" {
		query += ` FOR UPDATE`
	}
	var enabled, blocked bool
	if err := tx.QueryRowContext(ctx, s.query(query), adapterID, peerID).Scan(&enabled, &blocked); err != nil {
		return a, err
	}
	switch {
	case blocked:
		a.State = "blocked"
	case enabled:
		a.State = "already_enabled"
	default:
		a.State = "enabled"
		if _, err := tx.ExecContext(ctx, s.query(`UPDATE social_groups SET enabled=TRUE,commands_enabled=TRUE,updated_at=? WHERE adapter_id=? AND peer_type='group' AND peer_id=? AND activation_blocked=FALSE`), time.Now().UTC(), adapterID, peerID); err != nil {
			return a, err
		}
	}
	if _, err := tx.ExecContext(ctx, s.query(`UPDATE social_group_activations SET state=? WHERE event_key=?`), a.State, a.Key); err != nil {
		return a, err
	}
	return a, tx.Commit()
}

func (s *Store) FinishGroupActivation(ctx context.Context, key, replyState string) error {
	if replyState != "accepted" && replyState != "failed" && replyState != "unconfirmed" {
		return errors.New("群启用回复状态无效")
	}
	result, err := s.db.ExecContext(ctx, s.query(`UPDATE social_group_activations SET reply_state=?,updated_at=? WHERE event_key=?`), replyState, time.Now().UTC(), key)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}
