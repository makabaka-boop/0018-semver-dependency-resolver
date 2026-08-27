package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"semver-resolver/internal/domain"
)

func newTestStore(t *testing.T) Store {
	t.Helper()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestPublishAndList(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	pkg, created, err := s.GetOrCreatePackage(ctx, "app")
	if err != nil || !created {
		t.Fatalf("get-or-create package: %v, created=%v", err, created)
	}

	v := &domain.Version{
		PackageID: pkg.ID,
		Version:   "1.0.0",
		Major:     1, Minor: 0, Patch: 0,
		State:       domain.StateActive,
		PublishedAt: time.Now().UTC(),
	}
	log := &domain.AuditLog{Action: domain.ActionPublish, PackageName: "app", Version: "1.0.0", CreatedAt: time.Now().UTC()}
	if err := s.CreateVersion(ctx, v, nil, log); err != nil {
		t.Fatalf("create version: %v", err)
	}

	// duplicate publish => ErrDuplicateVersion
	if err := s.CreateVersion(ctx, v, nil, log); !errors.Is(err, ErrDuplicateVersion) {
		t.Errorf("expected duplicate error, got %v", err)
	}

	versions, err := s.ListVersions(ctx, pkg.ID)
	if err != nil {
		t.Fatalf("list versions: %v", err)
	}
	if len(versions) != 1 || versions[0].Version != "1.0.0" {
		t.Errorf("unexpected versions: %+v", versions)
	}
}

func TestYank(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	pkg, _, _ := s.GetOrCreatePackage(ctx, "app")
	v := &domain.Version{PackageID: pkg.ID, Version: "1.0.0", Major: 1, State: domain.StateActive, PublishedAt: time.Now().UTC()}
	log := &domain.AuditLog{Action: domain.ActionPublish, PackageName: "app", Version: "1.0.0", CreatedAt: time.Now().UTC()}
	if err := s.CreateVersion(ctx, v, nil, log); err != nil {
		t.Fatalf("create version: %v", err)
	}

	yanked, err := s.YankVersion(ctx, pkg.ID, "1.0.0", &domain.AuditLog{Action: domain.ActionYank, PackageName: "app", Version: "1.0.0", CreatedAt: time.Now().UTC()})
	if err != nil {
		t.Fatalf("yank: %v", err)
	}
	if yanked.State != domain.StateYanked {
		t.Errorf("state = %s, want yanked", yanked.State)
	}

	if _, err := s.YankVersion(ctx, pkg.ID, "1.0.0", &domain.AuditLog{}); !errors.Is(err, ErrAlreadyYanked) {
		t.Errorf("expected already-yanked, got %v", err)
	}
}

func TestAllActiveExcludesYanked(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	pkg, _, _ := s.GetOrCreatePackage(ctx, "lib")
	v1 := &domain.Version{PackageID: pkg.ID, Version: "1.0.0", Major: 1, State: domain.StateActive, PublishedAt: time.Now().UTC()}
	v2 := &domain.Version{PackageID: pkg.ID, Version: "2.0.0", Major: 2, State: domain.StateActive, PublishedAt: time.Now().UTC()}
	l := &domain.AuditLog{Action: domain.ActionPublish, PackageName: "lib", CreatedAt: time.Now().UTC()}
	_ = s.CreateVersion(ctx, v1, nil, l)
	_ = s.CreateVersion(ctx, v2, nil, l)
	_, _ = s.YankVersion(ctx, pkg.ID, "2.0.0", &domain.AuditLog{Action: domain.ActionYank, PackageName: "lib", Version: "2.0.0", CreatedAt: time.Now().UTC()})

	versions, _, err := s.AllActiveVersions(ctx)
	if err != nil {
		t.Fatalf("all active: %v", err)
	}
	if len(versions) != 1 || versions[0].Version != "1.0.0" {
		t.Errorf("active versions = %+v, want only 1.0.0", versions)
	}
}
