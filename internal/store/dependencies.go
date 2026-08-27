package store

import (
	"context"

	"semver-resolver/internal/domain"
)

// ListDependencies returns dependencies declared by a version.
func (s *sqliteStore) ListDependencies(ctx context.Context, versionID int64) ([]*domain.Dependency, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, version_id, package_name, version_constraint, created_at FROM dependencies WHERE version_id = ?`, versionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Dependency
	for rows.Next() {
		var d domain.Dependency
		var created interface{}
		if err := rows.Scan(&d.ID, &d.VersionID, &d.PackageName, &d.Constraint, &created); err != nil {
			return nil, err
		}
		d.CreatedAt = scanTime(created)
		out = append(out, &d)
	}
	return out, rows.Err()
}
