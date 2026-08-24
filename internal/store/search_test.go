package store

import (
	"context"
	"testing"
	"time"

	"semver-resolver/internal/domain"
)

func seedSearchData(t *testing.T, s Store) {
	t.Helper()
	ctx := context.Background()
	for _, name := range []string{"alpha", "alpine", "beta"} {
		pkg, _, err := s.GetOrCreatePackage(ctx, name)
		if err != nil {
			t.Fatalf("create package %s: %v", name, err)
		}
		v := &domain.Version{
			PackageID:   pkg.ID,
			Version:     "1.0.0",
			Major:       1,
			State:       domain.StateActive,
			PublishedAt: time.Now().UTC(),
		}
		if err := s.CreateVersion(ctx, v, nil, &domain.AuditLog{
			Action: domain.ActionPublish, PackageName: name, Version: "1.0.0", CreatedAt: time.Now().UTC(),
		}); err != nil {
			t.Fatalf("create version %s: %v", name, err)
		}
	}
}

func TestSearchPackages(t *testing.T) {
	s := newTestStore(t)
	seedSearchData(t, s)
	ctx := context.Background()

	// Prefix/substring "al" matches alpha and alpine.
	pkgs, total, err := s.SearchPackages(ctx, PackageFilter{Query: "al"}, Pagination{Offset: 0, Limit: 10})
	if err != nil {
		t.Fatalf("search packages: %v", err)
	}
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
	if len(pkgs) != 2 {
		t.Errorf("len = %d, want 2", len(pkgs))
	}
}

func TestSearchPackagesPagination(t *testing.T) {
	s := newTestStore(t)
	seedSearchData(t, s)
	ctx := context.Background()

	pkgs, total, err := s.SearchPackages(ctx, PackageFilter{}, Pagination{Offset: 0, Limit: 2})
	if err != nil {
		t.Fatalf("search packages: %v", err)
	}
	if total != 3 || len(pkgs) != 2 {
		t.Errorf("page1 total=%d len=%d, want total=3 len=2", total, len(pkgs))
	}
	pkgs2, _, err := s.SearchPackages(ctx, PackageFilter{}, Pagination{Offset: 2, Limit: 2})
	if err != nil {
		t.Fatalf("search packages: %v", err)
	}
	if len(pkgs2) != 1 {
		t.Errorf("page2 len = %d, want 1", len(pkgs2))
	}
}

func TestSearchVersionsBySubstring(t *testing.T) {
	s := newTestStore(t)
	seedSearchData(t, s)
	ctx := context.Background()

	pkg, _ := s.GetPackageByName(ctx, "alpha")
	v := &domain.Version{
		PackageID:   pkg.ID,
		Version:     "2.5.0",
		Major:       2,
		Minor:       5,
		State:       domain.StateActive,
		PublishedAt: time.Now().UTC(),
	}
	_ = s.CreateVersion(ctx, v, nil, &domain.AuditLog{
		Action: domain.ActionPublish, PackageName: "alpha", Version: "2.5.0", CreatedAt: time.Now().UTC(),
	})

	vs, total, err := s.SearchVersions(ctx, VersionFilter{Version: "2.5"}, Pagination{Offset: 0, Limit: 10})
	if err != nil {
		t.Fatalf("search by substring: %v", err)
	}
	if total != 1 || len(vs) != 1 || vs[0].Version != "2.5.0" {
		t.Errorf("substring search total=%d len=%d version=%q", total, len(vs), vs[0].Version)
	}
}

func TestSearchVersionsByState(t *testing.T) {
	s := newTestStore(t)
	seedSearchData(t, s)
	ctx := context.Background()

	pkg, _ := s.GetPackageByName(ctx, "beta")
	_, _ = s.YankVersion(ctx, pkg.ID, "1.0.0", &domain.AuditLog{
		Action: domain.ActionYank, PackageName: "beta", Version: "1.0.0", CreatedAt: time.Now().UTC(),
	})

	active, total, err := s.SearchVersions(ctx, VersionFilter{State: domain.StateActive}, Pagination{Offset: 0, Limit: 100})
	if err != nil {
		t.Fatalf("search active: %v", err)
	}
	if total != 2 || len(active) != 2 {
		t.Errorf("active total=%d len=%d, want 2/2", total, len(active))
	}

	yanked, total2, err := s.SearchVersions(ctx, VersionFilter{State: domain.StateYanked}, Pagination{Offset: 0, Limit: 100})
	if err != nil {
		t.Fatalf("search yanked: %v", err)
	}
	if total2 != 1 || len(yanked) != 1 || yanked[0].PackageName != "beta" {
		t.Errorf("yanked total=%d len=%d pkg=%q", total2, len(yanked), yanked[0].PackageName)
	}
}
