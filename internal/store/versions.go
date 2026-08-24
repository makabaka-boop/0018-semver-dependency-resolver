package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"semver-resolver/internal/domain"
)

// ErrDuplicateVersion reports a (package, version) uniqueness violation.
var ErrDuplicateVersion = errors.New("version already exists")

// ErrAlreadyYanked reports an attempt to yank an already-yanked version.
var ErrAlreadyYanked = errors.New("version already yanked")

// CreateVersion inserts a version, its dependencies and the audit log in a
// single transaction.
func (s *sqliteStore) CreateVersion(ctx context.Context, v *domain.Version, deps []*domain.Dependency, log *domain.AuditLog) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`INSERT INTO versions (package_id, version, major, minor, patch, pre_release, build, state, published_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		v.PackageID, v.Version, v.Major, v.Minor, v.Patch, v.PreRelease, v.Build,
		string(v.State), v.PublishedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrDuplicateVersion
		}
		return err
	}
	vid, err := res.LastInsertId()
	if err != nil {
		return err
	}
	v.ID = vid

	for _, d := range deps {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO dependencies (version_id, package_name, version_constraint, created_at)
			 VALUES (?, ?, ?, ?)`,
			vid, d.PackageName, d.Constraint, d.CreatedAt); err != nil {
			return err
		}
	}

	if err := insertAuditTx(ctx, tx, log); err != nil {
		return err
	}
	return tx.Commit()
}

// YankVersion marks a version as yanked and records the audit log.
func (s *sqliteStore) YankVersion(ctx context.Context, packageID int64, version string, log *domain.AuditLog) (*domain.Version, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	v, err := getVersionTx(ctx, tx, packageID, version)
	if err != nil {
		return nil, err
	}
	if v.State == domain.StateYanked {
		return nil, ErrAlreadyYanked
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	if _, err := tx.ExecContext(ctx,
		`UPDATE versions SET state = ?, yanked_at = ? WHERE id = ?`,
		string(domain.StateYanked), now, v.ID); err != nil {
		return nil, err
	}
	if err := insertAuditTx(ctx, tx, log); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	v.State = domain.StateYanked
	v.YankedAt = &now
	return v, nil
}

// GetVersion returns a version by package ID and version string.
func (s *sqliteStore) GetVersion(ctx context.Context, packageID int64, version string) (*domain.Version, error) {
	return getVersion(s.db, ctx, packageID, version)
}

func getVersion(q interface {
	QueryRowContext(context.Context, string, ...interface{}) *sql.Row
}, ctx context.Context, packageID int64, version string) (*domain.Version, error) {
	v, err := scanVersion(q.QueryRowContext(ctx,
		`SELECT id, package_id, version, major, minor, patch, pre_release, build, state, published_at, yanked_at
		 FROM versions WHERE package_id = ? AND version = ?`, packageID, version))
	if err != nil {
		return nil, err
	}
	return v, nil
}

func getVersionTx(ctx context.Context, tx *sql.Tx, packageID int64, version string) (*domain.Version, error) {
	return scanVersion(tx.QueryRowContext(ctx,
		`SELECT id, package_id, version, major, minor, patch, pre_release, build, state, published_at, yanked_at
		 FROM versions WHERE package_id = ? AND version = ?`, packageID, version))
}

func scanVersion(row *sql.Row) (*domain.Version, error) {
	var v domain.Version
	var state string
	var published, yanked interface{}
	err := row.Scan(&v.ID, &v.PackageID, &v.Version, &v.Major, &v.Minor, &v.Patch,
		&v.PreRelease, &v.Build, &state, &published, &yanked)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	v.State = domain.VersionState(state)
	v.PublishedAt = scanTime(published)
	v.YankedAt = scanTimePtr(yanked)
	return &v, nil
}

// ListVersions returns all versions for a package ordered by publish time desc.
func (s *sqliteStore) ListVersions(ctx context.Context, packageID int64) ([]*domain.Version, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, package_id, version, major, minor, patch, pre_release, build, state, published_at, yanked_at
		 FROM versions WHERE package_id = ? ORDER BY published_at DESC, id DESC`, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Version
	for rows.Next() {
		var v domain.Version
		var state string
		var published, yanked interface{}
		if err := rows.Scan(&v.ID, &v.PackageID, &v.Version, &v.Major, &v.Minor, &v.Patch,
			&v.PreRelease, &v.Build, &state, &published, &yanked); err != nil {
			return nil, err
		}
		v.State = domain.VersionState(state)
		v.PublishedAt = scanTime(published)
		v.YankedAt = scanTimePtr(yanked)
		out = append(out, &v)
	}
	return out, rows.Err()
}

// AllActiveVersions returns all active versions and all dependencies.
func (s *sqliteStore) AllActiveVersions(ctx context.Context) ([]*domain.Version, []*domain.Dependency, error) {
	versions, err := s.allActive(ctx)
	if err != nil {
		return nil, nil, err
	}
	deps, err := s.allDeps(ctx)
	if err != nil {
		return nil, nil, err
	}
	return versions, deps, nil
}

func (s *sqliteStore) allActive(ctx context.Context) ([]*domain.Version, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT v.id, v.package_id, p.name, v.version, v.major, v.minor, v.patch, v.pre_release, v.build, v.state, v.published_at, v.yanked_at
		 FROM versions v JOIN packages p ON p.id = v.package_id WHERE v.state = 'active'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Version
	for rows.Next() {
		var v domain.Version
		var state string
		var published, yanked interface{}
		if err := rows.Scan(&v.ID, &v.PackageID, &v.PackageName, &v.Version, &v.Major, &v.Minor, &v.Patch,
			&v.PreRelease, &v.Build, &state, &published, &yanked); err != nil {
			return nil, err
		}
		v.State = domain.VersionState(state)
		v.PublishedAt = scanTime(published)
		v.YankedAt = scanTimePtr(yanked)
		out = append(out, &v)
	}
	return out, rows.Err()
}

func (s *sqliteStore) allDeps(ctx context.Context) ([]*domain.Dependency, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, version_id, package_name, version_constraint, created_at FROM dependencies`)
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
