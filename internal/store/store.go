package store

import (
	"context"

	"semver-resolver/internal/domain"
)

// Store is the persistence abstraction for the service.
type Store interface {
	// Packages
	GetOrCreatePackage(ctx context.Context, name string) (*domain.Package, bool, error)
	GetPackageByName(ctx context.Context, name string) (*domain.Package, error)

	// Versions
	GetVersion(ctx context.Context, packageID int64, version string) (*domain.Version, error)
	ListVersions(ctx context.Context, packageID int64) ([]*domain.Version, error)
	CreateVersion(ctx context.Context, v *domain.Version, deps []*domain.Dependency, log *domain.AuditLog) error
	YankVersion(ctx context.Context, packageID int64, version string, log *domain.AuditLog) (*domain.Version, error)

	// Dependencies
	ListDependencies(ctx context.Context, versionID int64) ([]*domain.Dependency, error)

	// Resolution snapshot: all active versions and all dependencies.
	AllActiveVersions(ctx context.Context) ([]*domain.Version, []*domain.Dependency, error)

	// Search
	SearchPackages(ctx context.Context, filter PackageFilter, page Pagination) ([]*domain.Package, int, error)
	SearchVersions(ctx context.Context, filter VersionFilter, page Pagination) ([]*domain.Version, int, error)

	// Audit
	InsertAudit(ctx context.Context, log *domain.AuditLog) error

	// Lifecycle
	Close() error

	// Ping verifies the backing store is reachable.
	Ping(ctx context.Context) error
}
