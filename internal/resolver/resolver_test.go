package resolver

import (
	"errors"
	"testing"
	"time"

	"semver-resolver/internal/domain"
)

func ver(pkg, v string) *domain.Version {
	return &domain.Version{
		PackageName: pkg,
		Version:     v,
		State:       domain.StateActive,
		PublishedAt: time.Now(),
	}
}

func dep(vid int64, pkg, c string) *domain.Dependency {
	return &domain.Dependency{VersionID: vid, PackageName: pkg, Constraint: c}
}

func TestResolveSingleLevel(t *testing.T) {
	a := ver("app", "1.0.0")
	a.ID = 1
	b := ver("lib-b", "1.2.0")
	b.ID = 2
	b2 := ver("lib-b", "1.0.0")
	b2.ID = 3

	r := New([]*domain.Version{a, b, b2}, []*domain.Dependency{dep(1, "lib-b", "^1.0.0")})
	node, err := r.Resolve("app", "^1.0.0")
	if err != nil {
		t.Fatalf("Resolve error: %v", err)
	}
	if node.Version != "1.0.0" {
		t.Errorf("root version = %s, want 1.0.0", node.Version)
	}
	if len(node.Children) != 1 {
		t.Fatalf("children = %d, want 1", len(node.Children))
	}
	if node.Children[0].Version != "1.2.0" {
		t.Errorf("child version = %s, want 1.2.0", node.Children[0].Version)
	}
}

func TestResolvePreReleaseFallback(t *testing.T) {
	a := ver("app", "1.0.0")
	a.ID = 1
	pre := ver("lib", "2.0.0-rc.1")
	pre.ID = 2

	r := New([]*domain.Version{a, pre}, []*domain.Dependency{dep(1, "lib", "^2.0.0-0")})
	node, err := r.Resolve("app", "1.0.0")
	if err != nil {
		t.Fatalf("Resolve error: %v", err)
	}
	if node.Children[0].Version != "2.0.0-rc.1" {
		t.Errorf("child = %s, want 2.0.0-rc.1", node.Children[0].Version)
	}
}

func TestResolveStablePreferredOverPre(t *testing.T) {
	a := ver("app", "1.0.0")
	a.ID = 1
	stable := ver("lib", "2.0.0")
	stable.ID = 2
	pre := ver("lib", "2.1.0-rc.1")
	pre.ID = 3

	r := New([]*domain.Version{a, stable, pre}, []*domain.Dependency{dep(1, "lib", "^2.0.0")})
	node, err := r.Resolve("app", "1.0.0")
	if err != nil {
		t.Fatalf("Resolve error: %v", err)
	}
	// stable 2.0.0 chosen even though pre-release 2.1.0-rc.1 is higher within range
	if node.Children[0].Version != "2.0.0" {
		t.Errorf("child = %s, want 2.0.0", node.Children[0].Version)
	}
}

func TestResolveNoCandidate(t *testing.T) {
	a := ver("app", "1.0.0")
	a.ID = 1
	b := ver("lib", "1.0.0")
	b.ID = 2

	r := New([]*domain.Version{a, b}, []*domain.Dependency{dep(1, "lib", "^2.0.0")})
	if _, err := r.Resolve("app", "1.0.0"); err == nil {
		t.Fatal("expected no-candidate error")
	}
}

func TestResolveDirectCycle(t *testing.T) {
	a := ver("a", "1.0.0")
	a.ID = 1
	b := ver("b", "1.0.0")
	b.ID = 2

	r := New([]*domain.Version{a, b}, []*domain.Dependency{
		dep(1, "b", "*"),
		dep(2, "a", "*"),
	})
	if _, err := r.Resolve("a", "1.0.0"); err == nil {
		t.Fatal("expected cycle error")
	} else if !errors.Is(err, ErrCycle) {
		t.Errorf("expected cycle error, got %v", err)
	}
}

func TestResolveIndirectCycle(t *testing.T) {
	a := ver("a", "1.0.0")
	a.ID = 1
	b := ver("b", "1.0.0")
	b.ID = 2
	c := ver("c", "1.0.0")
	c.ID = 3

	r := New([]*domain.Version{a, b, c}, []*domain.Dependency{
		dep(1, "b", "*"),
		dep(2, "c", "*"),
		dep(3, "b", "*"),
	})
	if _, err := r.Resolve("a", "1.0.0"); err == nil {
		t.Fatal("expected cycle error")
	}
}

func TestResolveYankedExcluded(t *testing.T) {
	a := ver("app", "1.0.0")
	a.ID = 1
	yanked := ver("lib", "1.5.0")
	yanked.ID = 2
	yanked.State = domain.StateYanked
	active := ver("lib", "1.2.0")
	active.ID = 3

	r := New([]*domain.Version{a, yanked, active}, []*domain.Dependency{dep(1, "lib", "^1.0.0")})
	node, err := r.Resolve("app", "1.0.0")
	if err != nil {
		t.Fatalf("Resolve error: %v", err)
	}
	if node.Children[0].Version != "1.2.0" {
		t.Errorf("child = %s, want 1.2.0", node.Children[0].Version)
	}
}
