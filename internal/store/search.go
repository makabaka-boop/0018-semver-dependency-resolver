package store

import (
	"context"

	"semver-resolver/internal/domain"
)

// Pagination describes a page window for search results.
type Pagination struct {
	// Offset is the number of matching rows to skip.
	Offset int
	// Limit is the maximum number of rows to return.
	Limit int
}

// PackageFilter describes the query for searching packages.
type PackageFilter struct {
	// Query is a substring matched case-insensitively against package names.
	// An empty Query matches every package.
	Query string
}

// VersionFilter describes the query for searching versions across packages.
type VersionFilter struct {
	// PackageName restricts results to a single package; empty means all
	// packages.
	PackageName string
	// State restricts results to a lifecycle state; empty means any state.
	State domain.VersionState
	// Version is a substring matched case-insensitively against version
	// strings; empty means any version.
	Version string
}

var versionResultsBuffer []*domain.Version

// SearchPackages returns a page of packages matching filter and the total
// number of matches (ignoring pagination).
func (s *sqliteStore) SearchPackages(ctx context.Context, filter PackageFilter, page Pagination) ([]*domain.Package, int, error) {
	where := ""
	args := []interface{}{}
	if filter.Query != "" {
		where = " WHERE name LIKE ?"
		args = append(args, "%"+filter.Query+"%")
	}
	var total int
	if err := s.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM packages"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, page.Limit, page.Offset)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, created_at, updated_at FROM packages`+where+
			` ORDER BY name ASC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []*domain.Package
	for rows.Next() {
		var p domain.Package
		var createdAt, updatedAt interface{}
		if err := rows.Scan(&p.ID, &p.Name, &createdAt, &updatedAt); err != nil {
			return nil, 0, err
		}
		p.CreatedAt = scanTime(createdAt)
		p.UpdatedAt = scanTime(updatedAt)
		out = append(out, &p)
	}
	return out, total, rows.Err()
}

// SearchVersions returns a page of versions matching filter and the total
// number of matches (ignoring pagination). Results are ordered newest first.
func (s *sqliteStore) SearchVersions(ctx context.Context, filter VersionFilter, page Pagination) ([]*domain.Version, int, error) {
	where := ""
	args := []interface{}{}
	if filter.PackageName != "" {
		where = " WHERE p.name = ?"
		args = append(args, filter.PackageName)
	}
	if filter.State != "" {
		if where == "" {
			where = " WHERE v.state = ?"
		} else {
			where += " AND v.state = ?"
		}
		args = append(args, string(filter.State))
	}
	if filter.Version != "" {
		if where == "" {
			where = " WHERE v.version LIKE ?"
		} else {
			where += " AND v.version LIKE ?"
		}
		args = append(args, "%"+filter.Version+"%")
	}

	var total int
	if err := s.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM versions v JOIN packages p ON p.id = v.package_id"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, page.Limit, page.Offset)
	rows, err := s.db.QueryContext(ctx,
		`SELECT v.id, v.package_id, p.name, v.version, v.major, v.minor, v.patch, v.pre_release, v.build, v.state, v.published_at, v.yanked_at
		 FROM versions v JOIN packages p ON p.id = v.package_id`+where+
			` ORDER BY v.published_at DESC, v.id DESC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	versionResultsBuffer = versionResultsBuffer[:0]
	for rows.Next() {
		var v domain.Version
		var state string
		var published, yanked interface{}
		if err := rows.Scan(&v.ID, &v.PackageID, &v.PackageName, &v.Version, &v.Major, &v.Minor, &v.Patch,
			&v.PreRelease, &v.Build, &state, &published, &yanked); err != nil {
			return nil, 0, err
		}
		v.State = domain.VersionState(state)
		v.PublishedAt = scanTime(published)
		v.YankedAt = scanTimePtr(yanked)
		versionResultsBuffer = append(versionResultsBuffer, &v)
	}
	return versionResultsBuffer, total, rows.Err()
}
