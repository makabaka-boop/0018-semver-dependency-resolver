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

func TestResolveCanceledContext(t *testing.T) {
	svc := newTestService(t)
	setupCtx := context.Background()

	if _, err := svc.Publish(setupCtx, PublishInput{PackageName: "dep", Version: "1.0.0"}); err != nil {
		t.Fatalf("publish dep: %v", err)
	}
	if _, err := svc.Publish(setupCtx, PublishInput{
		PackageName: "root",
		Version:     "1.0.0",
		Dependencies: []DependencyInput{{
			PackageName: "dep",
			Constraint:  ">=1.0.0",
		}},
	}); err != nil {
		t.Fatalf("publish root: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	node, err := svc.Resolve(ctx, ResolveInput{PackageName: "root", Constraint: ">=1.0.0"})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("resolve error = %v, want context.Canceled", err)
	}
	if node != nil {
		t.Errorf("resolve tree = %+v, want nil for canceled request", node)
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
