package feature

import (
	"context"
	"sync"
	"time"

	"semver-resolver/internal/resolver"
)

// ReportEntry mirrors a single resolved edge with its selection rationale.
type ReportEntry struct {
	PackageName string                      `json:"package_name"`
	Constraint  string                      `json:"constraint"`
	Chosen      string                      `json:"chosen"`
	Reason      string                      `json:"reason"`
	Skipped     []resolver.SkippedCandidate `json:"skipped,omitempty"`
}

// ReportConflict records a package that was resolved to more than one version
// across different branches of the graph (a diamond-dependency conflict).
type ReportConflict struct {
	PackageName string   `json:"package_name"`
	Versions    []string `json:"versions"`
	Constraints []string `json:"constraints"`
}

// Report is a human-auditable explanation of how a dependency tree was
// resolved: every selected version, why it was chosen and which candidates
// were skipped along the way. Conflicts lists packages resolved to more than
// one version in a single tree.
type Report struct {
	PackageName string           `json:"package_name"`
	Constraint  string           `json:"constraint"`
	GeneratedAt time.Time        `json:"generated_at"`
	Entries     []ReportEntry    `json:"entries"`
	Conflicts   []ReportConflict `json:"conflicts,omitempty"`
}

// NewReport builds a resolution report from a resolved tree and the flat
// selection list produced by Resolver.ResolveDetailed.
func NewReport(packageName, constraint string, selections []resolver.Selection) *Report {
	return newReport(packageName, constraint, selections, detectConflicts(selections))
}

// NewReportContext builds a resolution report while allowing conflict detail
// construction to stop when the caller's context is canceled.
func NewReportContext(ctx context.Context, packageName, constraint string, selections []resolver.Selection) (*Report, error) {
	conflicts, err := detectConflictsContext(ctx, selections)
	if err != nil {
		return nil, err
	}
	return newReport(packageName, constraint, selections, conflicts), nil
}

func newReport(packageName, constraint string, selections []resolver.Selection, conflicts []ReportConflict) *Report {
	entries := make([]ReportEntry, 0, len(selections))
	for _, s := range selections {
		skipped := s.Skipped
		if skipped == nil {
			skipped = []resolver.SkippedCandidate{}
		}
		entries = append(entries, ReportEntry{
			PackageName: s.PackageName,
			Constraint:  s.Constraint,
			Chosen:      s.Chosen,
			Reason:      s.Reason,
			Skipped:     skipped,
		})
	}
	return &Report{
		PackageName: packageName,
		Constraint:  constraint,
		GeneratedAt: time.Now().UTC().Truncate(time.Microsecond),
		Entries:     entries,
		Conflicts:   conflicts,
	}
}

func detectConflictsContext(ctx context.Context, selections []resolver.Selection) ([]ReportConflict, error) {
	type acc struct {
		versions    []string
		seenVersion map[string]bool
		constraints []string
		seen        map[string]bool
	}
	byName := map[string]*acc{}
	order := []string{}
	for _, s := range selections {
		a, ok := byName[s.PackageName]
		if !ok {
			a = &acc{seenVersion: map[string]bool{}, seen: map[string]bool{}}
			byName[s.PackageName] = a
			order = append(order, s.PackageName)
		}
		if !a.seenVersion[s.Chosen] {
			a.seenVersion[s.Chosen] = true
			a.versions = append(a.versions, s.Chosen)
		}
		if !a.seen[s.Constraint] {
			a.seen[s.Constraint] = true
			a.constraints = append(a.constraints, s.Constraint)
		}
	}

	conflicts := make([]ReportConflict, 0)
	for _, name := range order {
		a := byName[name]
		if len(a.versions) <= 1 {
			continue
		}
		conflicts = append(conflicts, ReportConflict{
			PackageName: name,
			Versions:    make([]string, len(a.versions)),
			Constraints: a.constraints,
		})
	}

	var wg sync.WaitGroup
	for i := range conflicts {
		conflict := &conflicts[i]
		versions := byName[conflict.PackageName].versions
		// Every spawned goroutine must call wg.Done exactly once, so Add and
		// the loop must cover the same set of slots. Capping the Add counter
		// below the number of goroutines made WaitGroup go negative when a
		// package resolved to more than two versions, panicking the process.
		wg.Add(len(versions))
		for j, version := range versions {
			go func(slot int, selected string) {
				defer wg.Done()
				select {
				case <-ctx.Done():
					return
				default:
					conflict.Versions[slot] = selected
				}
			}(j, version)
		}
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return conflicts, nil
}

// detectConflicts finds packages that were resolved to more than one distinct
// version across the graph. A package resolved consistently (a single version)
// is not reported.
func detectConflicts(selections []resolver.Selection) []ReportConflict {
	type acc struct {
		versions    map[string]bool
		constraints map[string]bool
	}
	byName := map[string]*acc{}
	order := []string{}
	for _, s := range selections {
		a, ok := byName[s.PackageName]
		if !ok {
			a = &acc{versions: map[string]bool{}, constraints: map[string]bool{}}
			byName[s.PackageName] = a
			order = append(order, s.PackageName)
		}
		a.versions[s.Chosen] = true
		a.constraints[s.Constraint] = true
	}

	var conflicts []ReportConflict
	for _, name := range order {
		a := byName[name]
		if len(a.versions) <= 1 {
			continue
		}
		versions := make([]string, 0, len(a.versions))
		constraints := make([]string, 0, len(a.constraints))
		for v := range a.versions {
			versions = append(versions, v)
		}
		for c := range a.constraints {
			constraints = append(constraints, c)
		}
		conflicts = append(conflicts, ReportConflict{
			PackageName: name,
			Versions:    versions,
			Constraints: constraints,
		})
	}
	return conflicts
}
