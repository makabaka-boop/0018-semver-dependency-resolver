package resolver

import (
	"testing"

	"semver-resolver/internal/domain"
)

func TestResolveDetailedSelection(t *testing.T) {
	a := ver("app", "1.0.0")
	a.ID = 1
	stable := ver("lib", "2.0.0")
	stable.ID = 2
	lower := ver("lib", "1.9.0")
	lower.ID = 3
	pre := ver("lib", "2.1.0-rc.1")
	pre.ID = 4

	r := New([]*domain.Version{a, stable, lower, pre}, []*domain.Dependency{dep(1, "lib", ">=1.0.0")})
	_, sels, err := r.ResolveDetailed("app", "1.0.0")
	if err != nil {
		t.Fatalf("ResolveDetailed: %v", err)
	}
	// Two selections: root + lib.
	if len(sels) != 2 {
		t.Fatalf("selections = %d, want 2", len(sels))
	}
	lib := sels[1]
	if lib.PackageName != "lib" || lib.Chosen != "2.0.0" {
		t.Errorf("lib selection = %+v", lib)
	}
	if lib.Reason != ReasonHighestStable {
		t.Errorf("reason = %q, want %q", lib.Reason, ReasonHighestStable)
	}
	// Verify skipped candidates include pre-release and superseded stable.
	reasons := map[string]bool{}
	for _, sc := range lib.Skipped {
		reasons[sc.Reason] = true
	}
	if !reasons[SkipPreRelease] || !reasons[SkipSuperseded] {
		t.Errorf("skipped reasons = %v, want pre_release and superseded", lib.Skipped)
	}
}

func TestResolveDetailedPreReleaseFallbackReason(t *testing.T) {
	a := ver("app", "1.0.0")
	a.ID = 1
	pre := ver("lib", "2.0.0-rc.1")
	pre.ID = 2

	r := New([]*domain.Version{a, pre}, []*domain.Dependency{dep(1, "lib", "^2.0.0-0")})
	_, sels, err := r.ResolveDetailed("app", "1.0.0")
	if err != nil {
		t.Fatalf("ResolveDetailed: %v", err)
	}
	if sels[1].Reason != ReasonPreReleaseFallback {
		t.Errorf("reason = %q, want %q", sels[1].Reason, ReasonPreReleaseFallback)
	}
}
