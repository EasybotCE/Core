package store

import (
	"context"
	"errors"
	"time"

	"github.com/go-sql-driver/mysql"
)

// A nullable slot allows many server links but only one enabled command owner.
// The same unique-index contract works on SQLite, MySQL and PostgreSQL.
func (s *Store) migrateServerConversationScope(ctx context.Context) error {
	hasColumn, err := s.tableColumn(ctx, "server_social_groups", "command_slot")
	if err != nil {
		return err
	}
	if !hasColumn {
		if _, err = s.db.ExecContext(ctx, `ALTER TABLE server_social_groups ADD COLUMN command_slot SMALLINT NULL`); err != nil {
			return err
		}
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE server_social_groups SET command_slot=CASE WHEN enabled=TRUE AND commands_enabled=TRUE THEN 1 ELSE NULL END`); err != nil {
		return err
	}
	statement := `CREATE UNIQUE INDEX IF NOT EXISTS ux_server_conversation_commands ON server_social_groups(adapter_id,peer_type,peer_id,command_slot)`
	if s.dialect == "mysql" {
		var count int
		if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema=DATABASE() AND table_name='server_social_groups' AND index_name='ux_server_conversation_commands'`).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			statement = ""
		} else {
			statement = `CREATE UNIQUE INDEX ux_server_conversation_commands ON server_social_groups(adapter_id,peer_type,peer_id,command_slot)`
		}
	}
	if statement != "" {
		if _, err = s.db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	_, err = s.db.ExecContext(ctx, s.query(`INSERT INTO schema_migrations(version,applied_at) VALUES(?,?)`), 15, time.Now().UTC())
	return err
}

func isUniqueConstraint(err error) bool {
	if err == nil {
		return false
	}
	var mysqlError *mysql.MySQLError
	if errors.As(err, &mysqlError) && mysqlError.Number == 1062 {
		return true
	}
	var state interface{ SQLState() string }
	if errors.As(err, &state) && state.SQLState() == "23505" {
		return true
	}
	var code interface{ Code() int }
	return errors.As(err, &code) && (code.Code() == 2067 || code.Code() == 1555)
}
