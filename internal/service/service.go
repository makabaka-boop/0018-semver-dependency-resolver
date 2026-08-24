package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"semver-resolver/internal/domain"
	"semver-resolver/internal/resolver"
	"semver-resolver/internal/semver"
	"semver-resolver/internal/store"
)

// Service orchestrates the application domain.
type Service struct {
	store store.Store
}

// New creates a Service backed by the given Store.
func New(s store.Store) *Service {
	return &Service{store: s}
}

// PublishInput describes a version publication request.
type PublishInput struct {
	PackageName  string
	Version      string
	Dependencies []DependencyInput
}

// DependencyInput is a single dependency declaration.
type DependencyInput struct {
	PackageName string `json:"package_name"`
	Constraint  string `json:"constraint"`
}

// Publish validates and persists a new version.
func (s *Service) Publish(ctx context.Context, in PublishInput) (*domain.Version, error) {
	if !domain.ValidPackageName(in.PackageName) {
		return nil, ErrInvalidPackage
	}
	sv, err := semver.Parse(in.Version)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidVersion, err)
	}
	if in.PackageName == "" {
		return nil, ErrInvalidPackage
	}

	deps := make([]*domain.Dependency, 0, len(in.Dependencies))
	for _, d := range in.Dependencies {
		if !domain.ValidPackageName(d.PackageName) {
			return nil, ErrInvalidPackage
		}
		if d.PackageName == in.PackageName {
			return nil, ErrSelfDependency
		}
		if _, err := semver.ParseConstraint(d.Constraint); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidConstraint, err)
		}
		deps = append(deps, &domain.Dependency{
			PackageName: d.PackageName,
			Constraint:  d.Constraint,
			CreatedAt:   time.Now().UTC().Truncate(time.Microsecond),
		})
	}

	v := &domain.Version{
		Version:     in.Version,
		Major:       int64(sv.Major),
		Minor:       int64(sv.Minor),
		Patch:       int64(sv.Patch),
		PreRelease:  sv.PreRelease,
		Build:       sv.Build,
		State:       domain.StateActive,
		PublishedAt: time.Now().UTC().Truncate(time.Microsecond),
	}

	detail := map[string]interface{}{
		"dependencies": len(in.Dependencies),
	}
	detailJSON, _ := json.Marshal(detail)
	log := &domain.AuditLog{
		Action:      domain.ActionPublish,
		PackageName: in.PackageName,
		Version:     in.Version,
		Actor:       "",
		Detail:      string(detailJSON),
		CreatedAt:   time.Now().UTC().Truncate(time.Microsecond),
	}

	pkg, _, err := s.store.GetOrCreatePackage(ctx, in.PackageName)
	if err != nil {
		return nil, err
	}
	v.PackageID = pkg.ID

	if err := s.store.CreateVersion(ctx, v, deps, log); err != nil {
		if errors.Is(err, store.ErrDuplicateVersion) {
			return nil, ErrDuplicateVersion
		}
		return nil, err
	}
	return v, nil
}

// YankInput describes a version withdrawal request.
type YankInput struct {
	PackageName string
	Version     string
	Actor       string
}

// Yank marks a version as yanked.
func (s *Service) Yank(ctx context.Context, in YankInput) (*domain.Version, error) {
	p, err := s.store.GetPackageByName(ctx, in.PackageName)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrPackageNotFound
		}
		return nil, err
	}
	detail, _ := json.Marshal(map[string]interface{}{"actor": in.Actor})
	log := &domain.AuditLog{
		Action:      domain.ActionYank,
		PackageName: in.PackageName,
		Version:     in.Version,
		Actor:       in.Actor,
		Detail:      string(detail),
		CreatedAt:   time.Now().UTC().Truncate(time.Microsecond),
	}
	v, err := s.store.YankVersion(ctx, p.ID, in.Version, log)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return nil, ErrVersionNotFound
		case errors.Is(err, store.ErrAlreadyYanked):
			return nil, ErrAlreadyYanked
		}
		return nil, err
	}
	return v, nil
}

// Health reports whether the service and its store are healthy.
func (s *Service) Health(ctx context.Context) error {
	return s.store.Ping(ctx)
}

// CompareResult is the outcome of a version comparison.
type CompareResult struct {
	Result int `json:"result"`
}

// Compare compares two version strings.
func (s *Service) Compare(ctx context.Context, left, right string) (int, error) {
	_ = ctx
	lv, err := semver.Parse(left)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrInvalidVersion, err)
	}
	rv, err := semver.Parse(right)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrInvalidVersion, err)
	}
	return semver.Compare(lv, rv), nil
}

// ListVersions returns the version history for a package.
func (s *Service) ListVersions(ctx context.Context, packageName string) ([]*domain.Version, error) {
	p, err := s.store.GetPackageByName(ctx, packageName)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrPackageNotFound
		}
		return nil, err
	}
	return s.store.ListVersions(ctx, p.ID)
}

// ResolveInput describes a dependency resolution request.
type ResolveInput struct {
	PackageName string `json:"package_name"`
	Constraint  string `json:"constraint"`
}

// Resolve resolves the dependency tree for a package.
func (s *Service) Resolve(ctx context.Context, in ResolveInput) (*resolver.Node, error) {
	node, _, err := s.resolveCore(ctx, in.PackageName, in.Constraint)
	return node, err
}

// resolveCore validates a resolve request and resolves the dependency tree,
// returning the tree and its flat selection details. It is shared by Resolve,
// Lockfile, Report and Batch so that validation and error mapping stay in one
// place.
func (s *Service) resolveCore(ctx context.Context, packageName, constraint string) (*resolver.Node, []resolver.Selection, error) {
	return s.resolveCoreWithWorkspace(ctx, packageName, constraint, nil)
}

// resolveCoreWithWorkspace is the allocation-aware form used by callers that
// perform a series of independent resolutions. Validation, store access and
// resolver error translation remain identical to resolveCore.
func (s *Service) resolveCoreWithWorkspace(
	ctx context.Context,
	packageName string,
	constraint string,
	workspace *resolver.Workspace,
) (*resolver.Node, []resolver.Selection, error) {
	if !domain.ValidPackageName(packageName) {
		return nil, nil, ErrInvalidPackage
	}
	if _, err := semver.ParseConstraint(constraint); err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrInvalidConstraint, err)
	}
	if _, err := s.store.GetPackageByName(ctx, packageName); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, nil, ErrPackageNotFound
		}
		return nil, nil, err
	}
	versions, deps, err := s.store.AllActiveVersions(ctx)
	if err != nil {
		return nil, nil, err
	}
	r := resolver.NewWithWorkspace(versions, deps, workspace)
	node, sel, err := r.ResolveDetailed(packageName, constraint)
	if err != nil {
		switch {
		case errors.Is(err, resolver.ErrCycle):
			return nil, nil, ErrCyclicDependency
		case errors.Is(err, resolver.ErrNoCandidate):
			return nil, nil, ErrConstraintConflict
		case errors.Is(err, resolver.ErrInvalidConstraint):
			return nil, nil, ErrInvalidConstraint
		}
		return nil, nil, err
	}
	return node, sel, nil
}
