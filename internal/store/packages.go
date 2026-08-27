package store

import (
	"context"
	"database/sql"
	"time"

	"semver-resolver/internal/domain"
)

// GetOrCreatePackage returns an existing package by name or creates it.
// The boolean is true when the package was newly created.
func (s *sqliteStore) GetOrCreatePackage(ctx context.Context, name string) (*domain.Package, bool, error) {
	p, err := s.GetPackageByName(ctx, name)
	if err == nil {
		return p, false, nil
	}
	if err != ErrNotFound {
		return nil, false, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO packages (name, created_at, updated_at) VALUES (?, ?, ?)`,
		name, now, now)
	if err != nil {
		return nil, false, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, false, err
	}
	return &domain.Package{ID: id, Name: name, CreatedAt: now, UpdatedAt: now}, true, nil
}

// GetPackageByName returns a package by name or ErrNotFound.
func (s *sqliteStore) GetPackageByName(ctx context.Context, name string) (*domain.Package, error) {
	var p domain.Package
	var createdAt, updatedAt interface{}
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, created_at, updated_at FROM packages WHERE name = ?`, name).
		Scan(&p.ID, &p.Name, &createdAt, &updatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	p.CreatedAt = scanTime(createdAt)
	p.UpdatedAt = scanTime(updatedAt)
	return &p, nil
}
