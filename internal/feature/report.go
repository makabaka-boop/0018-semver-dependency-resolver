package feature

import (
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
		Conflicts:   detectConflicts(selections),
	}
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
