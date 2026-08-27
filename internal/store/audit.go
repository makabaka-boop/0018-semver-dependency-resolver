package store

import (
	"context"
	"database/sql"
	"strings"

	"semver-resolver/internal/domain"
)

// InsertAudit records an audit log entry.
func (s *sqliteStore) InsertAudit(ctx context.Context, log *domain.AuditLog) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO audit_logs (action, package_name, version, actor, detail, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		string(log.Action), log.PackageName, log.Version, log.Actor, log.Detail, log.CreatedAt)
	return err
}

func insertAuditTx(ctx context.Context, tx *sql.Tx, log *domain.AuditLog) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO audit_logs (action, package_name, version, actor, detail, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		string(log.Action), log.PackageName, log.Version, log.Actor, log.Detail, log.CreatedAt)
	return err
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") ||
		strings.Contains(msg, "constraint failed")
}
