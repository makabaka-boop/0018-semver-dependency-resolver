package service

import (
	"context"
	"errors"
	"testing"

	"semver-resolver/internal/feature"
)

func TestLockfile(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	mustPublish(t, svc, ctx, "b", "1.2.0", nil)
	mustPublish(t, svc, ctx, "a", "1.0.0", []DependencyInput{{PackageName: "b", Constraint: "^1.0.0"}})

	lf, err := svc.Lockfile(ctx, ResolveInput{PackageName: "a", Constraint: "^1.0.0"})
	if err != nil {
		t.Fatalf("lockfile: %v", err)
	}
	entries := map[string]string{}
	for _, e := range lf.Entries {
		entries[e.PackageName] = e.Version
	}
	if entries["a"] != "1.0.0" || entries["b"] != "1.2.0" {
		t.Errorf("entries = %v", entries)
	}
}

func TestLockfileRequestsAreIndependent(t *testing.T) {
	ctx := context.Background()
	dependency := []DependencyInput{{PackageName: "b", Constraint: "1.0.0"}}

	seed := func(t *testing.T, svc *Service) {
		t.Helper()
		mustPublish(t, svc, ctx, "b", "1.0.0", nil)
		mustPublish(t, svc, ctx, "a", "1.0.0", dependency)
		mustPublish(t, svc, ctx, "c", "1.0.0", dependency)
	}
	assertEntries := func(t *testing.T, label string, lf *feature.Lockfile, want map[string]string) {
		t.Helper()
		got := make(map[string]string, len(lf.Entries))
		for _, entry := range lf.Entries {
			got[entry.PackageName] = entry.Version
		}
		if len(lf.Entries) != len(want) {
			t.Errorf("%s entries = %+v, want exactly %v", label, lf.Entries, want)
		}
		for packageName, version := range want {
			if got[packageName] != version {
				t.Errorf("%s entry %s = %q, want %q; all entries = %+v", label, packageName, got[packageName], version, lf.Entries)
			}
		}
	}

	shared := newTestService(t)
	seed(t, shared)

	aLockfile, err := shared.Lockfile(ctx, ResolveInput{PackageName: "a", Constraint: "1.0.0"})
	if err != nil {
		t.Fatalf("lockfile a on shared service: %v", err)
	}
	assertEntries(t, "first shared request", aLockfile, map[string]string{
		"a": "1.0.0",
		"b": "1.0.0",
	})

	cAfterA, err := shared.Lockfile(ctx, ResolveInput{PackageName: "c", Constraint: "1.0.0"})
	if err != nil {
		t.Fatalf("lockfile c after a on shared service: %v", err)
	}
	assertEntries(t, "second shared request", cAfterA, map[string]string{
		"b": "1.0.0",
		"c": "1.0.0",
	})

	fresh := newTestService(t)
	seed(t, fresh)
	cAlone, err := fresh.Lockfile(ctx, ResolveInput{PackageName: "c", Constraint: "1.0.0"})
	if err != nil {
		t.Fatalf("lockfile c on fresh service: %v", err)
	}
	assertEntries(t, "fresh request", cAlone, map[string]string{
		"b": "1.0.0",
		"c": "1.0.0",
	})
}

func TestReport(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	mustPublish(t, svc, ctx, "lib", "1.2.0", nil)
	mustPublish(t, svc, ctx, "lib", "1.5.0-rc.1", nil)
	mustPublish(t, svc, ctx, "app", "1.0.0", []DependencyInput{{PackageName: "lib", Constraint: "^1.0.0"}})

	rep, err := svc.Report(ctx, ResolveInput{PackageName: "app", Constraint: "^1.0.0"})
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if len(rep.Entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(rep.Entries))
	}
	lib := rep.Entries[1]
	if lib.Chosen != "1.2.0" || lib.Reason != "highest_stable" {
		t.Errorf("lib entry = %+v", lib)
	}
}

func TestResolveBatch(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	mustPublish(t, svc, ctx, "b", "1.0.0", nil)
	mustPublish(t, svc, ctx, "a", "1.0.0", []DependencyInput{{PackageName: "b", Constraint: "*"}})

	res, err := svc.ResolveBatch(ctx, []BatchInput{
		{PackageName: "a", Constraint: "1.0.0"},
		{PackageName: "missing", Constraint: "*"},
	})
	if err != nil {
		t.Fatalf("batch: %v", err)
	}
	if len(res.Results) != 2 {
		t.Fatalf("results = %d", len(res.Results))
	}
	if res.Results[0].Tree == nil || res.Results[0].ErrorMessage != "" {
		t.Errorf("result[0] = %+v", res.Results[0])
	}
	if res.Results[1].Tree != nil || res.Results[1].ErrorMessage == "" {
		t.Errorf("result[1] = %+v", res.Results[1])
	}

	// empty roots => error
	if _, err := svc.ResolveBatch(ctx, nil); !errors.Is(err, ErrNoRoots) {
		t.Errorf("empty batch err = %v, want ErrNoRoots", err)
	}
}

func TestSearchService(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	mustPublish(t, svc, ctx, "foobar", "1.0.0", nil)
	mustPublish(t, svc, ctx, "baz", "1.0.0", nil)

	pkgs, err := svc.SearchPackages(ctx, SearchPackagesInput{Query: "foo", Page: 1, PerPage: 10})
	if err != nil {
		t.Fatalf("search packages: %v", err)
	}
	if pkgs.Total != 1 || pkgs.PageCount != 1 {
		t.Errorf("pkg search = %+v", pkgs)
	}

	vers, err := svc.SearchVersions(ctx, SearchVersionsInput{State: "active", Page: 1, PerPage: 10})
	if err != nil {
		t.Fatalf("search versions: %v", err)
	}
	if vers.Total != 2 {
		t.Errorf("version total = %d, want 2", vers.Total)
	}

	// invalid state
	if _, err := svc.SearchVersions(ctx, SearchVersionsInput{State: "bogus"}); !errors.Is(err, ErrInvalidState) {
		t.Errorf("invalid state err = %v", err)
	}
}

func mustPublish(t *testing.T, svc *Service, ctx context.Context, name, version string, deps []DependencyInput) {
	t.Helper()
	if _, err := svc.Publish(ctx, PublishInput{PackageName: name, Version: version, Dependencies: deps}); err != nil {
		t.Fatalf("publish %s@%s: %v", name, version, err)
	}
}
