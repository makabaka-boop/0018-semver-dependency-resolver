package service

import (
	"context"
	"errors"
	"testing"

	"semver-resolver/internal/store"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	s, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return New(s)
}

func TestPublishValidation(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	// invalid semver
	if _, err := svc.Publish(ctx, PublishInput{PackageName: "app", Version: "not-a-version"}); !errors.Is(err, ErrInvalidVersion) {
		t.Errorf("expected invalid version, got %v", err)
	}
	// invalid package
	if _, err := svc.Publish(ctx, PublishInput{PackageName: "Bad_Upper", Version: "1.0.0"}); !errors.Is(err, ErrInvalidPackage) {
		t.Errorf("expected invalid package, got %v", err)
	}
	// self dependency
	if _, err := svc.Publish(ctx, PublishInput{
		PackageName: "app", Version: "1.0.0",
		Dependencies: []DependencyInput{{PackageName: "app", Constraint: "*"}},
	}); !errors.Is(err, ErrSelfDependency) {
		t.Errorf("expected self dependency, got %v", err)
	}
	// invalid constraint
	if _, err := svc.Publish(ctx, PublishInput{
		PackageName: "app", Version: "1.0.0",
		Dependencies: []DependencyInput{{PackageName: "lib", Constraint: "^"}},
	}); !errors.Is(err, ErrInvalidConstraint) {
		t.Errorf("expected invalid constraint, got %v", err)
	}
}

func TestPublishDuplicate(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	if _, err := svc.Publish(ctx, PublishInput{PackageName: "app", Version: "1.0.0"}); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if _, err := svc.Publish(ctx, PublishInput{PackageName: "app", Version: "1.0.0"}); !errors.Is(err, ErrDuplicateVersion) {
		t.Errorf("expected duplicate, got %v", err)
	}
}

func TestFullPublishResolveYank(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	if _, err := svc.Publish(ctx, PublishInput{PackageName: "b", Version: "1.2.0"}); err != nil {
		t.Fatalf("publish b: %v", err)
	}
	if _, err := svc.Publish(ctx, PublishInput{
		PackageName:  "a",
		Version:      "1.0.0",
		Dependencies: []DependencyInput{{PackageName: "b", Constraint: "^1.0.0"}},
	}); err != nil {
		t.Fatalf("publish a: %v", err)
	}

	node, err := svc.Resolve(ctx, ResolveInput{PackageName: "a", Constraint: "^1.0.0"})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if node.Children[0].PackageName != "b" || node.Children[0].Version != "1.2.0" {
		t.Errorf("child = %+v", node.Children[0])
	}

	// yank b
	if _, err := svc.Yank(ctx, YankInput{PackageName: "b", Version: "1.2.0", Actor: "ci"}); err != nil {
		t.Fatalf("yank: %v", err)
	}
	if _, err := svc.Resolve(ctx, ResolveInput{PackageName: "a", Constraint: "^1.0.0"}); !errors.Is(err, ErrConstraintConflict) {
		t.Errorf("expected constraint conflict after yank, got %v", err)
	}

	// history still shows yanked
	versions, err := svc.ListVersions(ctx, "b")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(versions) != 1 || versions[0].State != "yanked" {
		t.Errorf("history = %+v", versions)
	}
}

func TestCompareService(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	r, err := svc.Compare(ctx, "1.0.0", "1.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if r != -1 {
		t.Errorf("compare = %d, want -1", r)
	}
	if _, err := svc.Compare(ctx, "bad", "1.0.0"); !errors.Is(err, ErrInvalidVersion) {
		t.Errorf("expected invalid version, got %v", err)
	}
}

func TestResolveBatchKeepsIndependentDependencyTrees(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	publications := []PublishInput{
		{PackageName: "lib-a", Version: "1.0.0"},
		{PackageName: "lib-b", Version: "1.0.0"},
		{
			PackageName: "app-a",
			Version:     "1.0.0",
			Dependencies: []DependencyInput{
				{PackageName: "lib-a", Constraint: "1.0.0"},
			},
		},
		{
			PackageName: "app-b",
			Version:     "1.0.0",
			Dependencies: []DependencyInput{
				{PackageName: "lib-b", Constraint: "1.0.0"},
			},
		},
	}
	for _, publication := range publications {
		if _, err := svc.Publish(ctx, publication); err != nil {
			t.Fatalf("publish %s@%s: %v", publication.PackageName, publication.Version, err)
		}
	}

	batch, err := svc.ResolveBatch(ctx, []BatchInput{
		{PackageName: "app-a", Constraint: "1.0.0"},
		{PackageName: "app-b", Constraint: "1.0.0"},
	})
	if err != nil {
		t.Fatalf("resolve two-root batch: %v", err)
	}
	if batch.Succeeded != 2 || batch.Failed != 0 {
		t.Errorf("two-root counts = succeeded %d, failed %d; want succeeded 2, failed 0", batch.Succeeded, batch.Failed)
	}
	if len(batch.Results) != 2 {
		t.Fatalf("two-root results = %d, want 2", len(batch.Results))
	}

	assertResolvedTree := func(label string, resultIndex int, wantRoot, wantChild string) {
		t.Helper()
		result := batch.Results[resultIndex]
		if result.PackageName != wantRoot || result.Constraint != "1.0.0" {
			t.Errorf("%s entry = package %q, constraint %q; want package %q, constraint 1.0.0", label, result.PackageName, result.Constraint, wantRoot)
		}
		if result.ErrorMessage != "" {
			t.Errorf("%s error = %q, want empty", label, result.ErrorMessage)
		}
		if result.Tree == nil {
			t.Errorf("%s tree is nil", label)
			return
		}
		if result.Tree.PackageName != wantRoot || result.Tree.Version != "1.0.0" {
			t.Errorf("%s root = %s@%s, want %s@1.0.0", label, result.Tree.PackageName, result.Tree.Version, wantRoot)
		}
		if len(result.Tree.Children) != 1 {
			t.Errorf("%s child count = %d, want 1", label, len(result.Tree.Children))
			return
		}
		child := result.Tree.Children[0]
		if child.PackageName != wantChild || child.Version != "1.0.0" {
			t.Errorf("%s child = %s@%s, want %s@1.0.0", label, child.PackageName, child.Version, wantChild)
		}
	}

	assertResolvedTree("first two-root result", 0, "app-a", "lib-a")
	assertResolvedTree("second two-root result", 1, "app-b", "lib-b")

	single, err := svc.ResolveBatch(ctx, []BatchInput{
		{PackageName: "app-a", Constraint: "1.0.0"},
	})
	if err != nil {
		t.Fatalf("resolve app-a single-root batch: %v", err)
	}
	if single.Succeeded != 1 || single.Failed != 0 {
		t.Errorf("single-root counts = succeeded %d, failed %d; want succeeded 1, failed 0", single.Succeeded, single.Failed)
	}
	if len(single.Results) != 1 {
		t.Fatalf("single-root results = %d, want 1", len(single.Results))
	}
	singleResult := single.Results[0]
	if singleResult.PackageName != "app-a" || singleResult.Constraint != "1.0.0" {
		t.Errorf("single-root entry = package %q, constraint %q; want package app-a, constraint 1.0.0", singleResult.PackageName, singleResult.Constraint)
	}
	if singleResult.ErrorMessage != "" {
		t.Errorf("single-root error = %q, want empty", singleResult.ErrorMessage)
	}
	if singleResult.Tree == nil {
		t.Fatal("single-root tree is nil")
	}
	if singleResult.Tree.PackageName != "app-a" || singleResult.Tree.Version != "1.0.0" {
		t.Errorf("single-root root = %s@%s, want app-a@1.0.0", singleResult.Tree.PackageName, singleResult.Tree.Version)
	}
	if len(singleResult.Tree.Children) != 1 {
		t.Fatalf("single-root child count = %d, want 1", len(singleResult.Tree.Children))
	}
	singleChild := singleResult.Tree.Children[0]
	if singleChild.PackageName != "lib-a" || singleChild.Version != "1.0.0" {
		t.Errorf("single-root child = %s@%s, want lib-a@1.0.0", singleChild.PackageName, singleChild.Version)
	}
}
