package feature

import (
	"testing"

	"semver-resolver/internal/resolver"
)

func TestNewLockfileDeduplicatesAndSorts(t *testing.T) {
	root := &resolver.Node{
		PackageName: "app",
		Version:     "1.0.0",
		Children: []*resolver.Node{
			{PackageName: "b", Version: "1.2.0"},
			{PackageName: "a", Version: "0.5.0",
				Children: []*resolver.Node{{PackageName: "b", Version: "1.2.0"}}},
		},
	}
	lf := NewLockfile(root)
	if len(lf.Entries) != 3 {
		t.Fatalf("entries = %d, want 3 (dedup b)", len(lf.Entries))
	}
	if lf.Entries[0].PackageName != "a" || lf.Entries[1].PackageName != "app" || lf.Entries[2].PackageName != "b" {
		t.Errorf("entries not sorted: %+v", lf.Entries)
	}
}

func TestNewReportDetectsConflicts(t *testing.T) {
	sels := []resolver.Selection{
		{PackageName: "app", Constraint: "1.0.0", Chosen: "1.0.0", Reason: resolver.ReasonHighestStable},
		{PackageName: "d", Constraint: "^1.0.0", Chosen: "1.0.0", Reason: resolver.ReasonHighestStable},
		{PackageName: "d", Constraint: "^2.0.0", Chosen: "2.0.0", Reason: resolver.ReasonHighestStable},
	}
	rep := NewReport("app", "1.0.0", sels)
	if len(rep.Conflicts) != 1 || rep.Conflicts[0].PackageName != "d" {
		t.Fatalf("conflicts = %+v", rep.Conflicts)
	}
	if len(rep.Conflicts[0].Versions) != 2 {
		t.Errorf("versions = %v, want 2", rep.Conflicts[0].Versions)
	}
}

func TestNewReport(t *testing.T) {
	sels := []resolver.Selection{
		{PackageName: "app", Constraint: "1.0.0", Chosen: "1.0.0", Reason: resolver.ReasonHighestStable},
		{PackageName: "lib", Constraint: "^1.0.0", Chosen: "1.2.0", Reason: resolver.ReasonHighestStable,
			Skipped: []resolver.SkippedCandidate{{Version: "1.5.0-rc.1", Reason: resolver.SkipPreRelease}}},
	}
	rep := NewReport("app", "1.0.0", sels)
	if rep.PackageName != "app" || len(rep.Entries) != 2 {
		t.Fatalf("report = %+v", rep)
	}
	if rep.Entries[1].Skipped[0].Reason != resolver.SkipPreRelease {
		t.Errorf("skipped reason = %q", rep.Entries[1].Skipped[0].Reason)
	}
}
