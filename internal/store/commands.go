package store

import (
	"context"
	"easybot/internal/model"
	"time"
)

func (s *Store) ReserveCommand(ctx context.Context, a model.CommandAudit) (bool, error) {
	if _, err := s.db.ExecContext(ctx, s.query(`DELETE FROM command_executions WHERE updated_at<?`), time.Now().UTC().Add(-30*24*time.Hour)); err != nil {
		return false, err
	}
	q := `INSERT INTO command_executions(id,command_id,adapter_id,peer_type,peer_id,sender_id,event_id,state,reason,duration_ms,updated_at) VALUES(?,?,?,?,?,?,?,?,?,0,?) ON CONFLICT(id) DO NOTHING`
	if s.dialect == "mysql" {
		q = `INSERT IGNORE INTO command_executions(id,command_id,adapter_id,peer_type,peer_id,sender_id,event_id,state,reason,duration_ms,updated_at) VALUES(?,?,?,?,?,?,?,?,?,0,?)`
	}
	result, err := s.db.ExecContext(ctx, s.query(q), a.ID, a.CommandID, a.AdapterID, a.PeerType, a.PeerID, a.SenderID, a.EventID, a.State, a.Reason, time.Now().UTC())
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}
func (s *Store) FinishCommand(ctx context.Context, a model.CommandAudit) error {
	_, err := s.db.ExecContext(ctx, s.query(`UPDATE command_executions SET state=?,reason=?,duration_ms=?,updated_at=? WHERE id=?`), a.State, a.Reason, a.DurationMS, time.Now().UTC(), a.ID)
	return err
}
func (s *Store) CommandAudits(ctx context.Context) ([]model.CommandAudit, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,command_id,adapter_id,peer_type,peer_id,sender_id,event_id,state,reason,duration_ms,updated_at FROM command_executions ORDER BY updated_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.CommandAudit{}
	for rows.Next() {
		var a model.CommandAudit
		if err = rows.Scan(&a.ID, &a.CommandID, &a.AdapterID, &a.PeerType, &a.PeerID, &a.SenderID, &a.EventID, &a.State, &a.Reason, &a.DurationMS, &a.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}
