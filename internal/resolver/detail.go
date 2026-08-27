package resolver

import (
	"fmt"

	"semver-resolver/internal/domain"
	"semver-resolver/internal/semver"
)

// Selection reasons recorded by the resolver for each chosen version.
const (
	// ReasonHighestStable marks a node chosen because it is the highest
	// stable (non pre-release) version satisfying the constraint.
	ReasonHighestStable = "highest_stable"
	// ReasonPreReleaseFallback marks a node chosen from pre-release
	// versions because no stable version satisfied the constraint.
	ReasonPreReleaseFallback = "pre_release_fallback"
)

// Skip reasons recorded against candidates that were not selected.
const (
	// SkipConstraintMismatch marks a candidate that does not satisfy the
	// requested version range.
	SkipConstraintMismatch = "constraint_mismatch"
	// SkipPreRelease marks a matching pre-release candidate that was not
	// chosen because a stable version already satisfied the constraint.
	SkipPreRelease = "pre_release_not_preferred"
	// SkipSuperseded marks a matching candidate with a lower version than
	// the one finally selected.
	SkipSuperseded = "superseded"
)

// SkippedCandidate describes a candidate version that was considered but
// not selected, together with the reason it was skipped.
type SkippedCandidate struct {
	Version string `json:"version"`
	Reason  string `json:"reason"`
}

// Selection records the outcome of resolving a single dependency edge: the
// chosen version, the reason it was chosen and every candidate that was
// considered but skipped.
type Selection struct {
	PackageName string             `json:"package_name"`
	Constraint  string             `json:"constraint"`
	Chosen      string             `json:"chosen"`
	Reason      string             `json:"reason"`
	Skipped     []SkippedCandidate `json:"skipped,omitempty"`
}

// ResolveDetailed resolves the dependency tree like Resolve but additionally
// returns a flat list of Selection entries, one per resolved edge, describing
// why each version was chosen and which candidates were skipped.
func (r *Resolver) ResolveDetailed(packageName, constraint string) (*Node, []Selection, error) {
	rc, err := semver.ParseConstraint(constraint)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrInvalidConstraint, err)
	}
	var sel []Selection
	root, err := r.resolveNode(packageName, rc, nil, &sel)
	if err != nil {
		return nil, nil, err
	}
	return root, sel, nil
}

// selectDetailed picks the best candidate and records the rationale. It is
// the single source of truth for candidate selection shared by Resolve and
// ResolveDetailed.
func selectDetailed(candidates []*domain.Version, c semver.Constraint) (*domain.Version, string, []SkippedCandidate, bool) {
	var bestStable, bestPre *domain.Version
	var bestStableSV, bestPreSV *semver.Version
	var skipped []SkippedCandidate

	for _, v := range candidates {
		sv, err := semver.Parse(v.Version)
		if err != nil {
			skipped = append(skipped, SkippedCandidate{Version: v.Version, Reason: SkipConstraintMismatch})
			continue
		}
		if !c.Matches(sv) {
			skipped = append(skipped, SkippedCandidate{Version: v.Version, Reason: SkipConstraintMismatch})
			continue
		}
		if sv.IsPreRelease() {
			if bestPreSV == nil || semver.Compare(sv, *bestPreSV) > 0 {
				cp := sv
				bestPreSV = &cp
				bestPre = v
			}
		} else {
			if bestStableSV == nil || semver.Compare(sv, *bestStableSV) > 0 {
				cs := sv
				bestStableSV = &cs
				bestStable = v
			}
		}
	}

	// A stable version wins outright; pre-releases are only used as a
	// fallback and are reported as skipped when a stable exists.
	if bestStable != nil {
		reason := ReasonHighestStable
		for _, v := range candidates {
			sv, err := semver.Parse(v.Version)
			if err != nil || !c.Matches(sv) {
				continue
			}
			if sv.IsPreRelease() {
				skipped = append(skipped, SkippedCandidate{Version: v.Version, Reason: SkipPreRelease})
				continue
			}
			if semver.Compare(sv, *bestStableSV) < 0 {
				skipped = append(skipped, SkippedCandidate{Version: v.Version, Reason: SkipSuperseded})
			}
		}
		return bestStable, reason, skipped, true
	}

	if bestPre != nil {
		reason := ReasonPreReleaseFallback
		for _, v := range candidates {
			sv, err := semver.Parse(v.Version)
			if err != nil || !c.Matches(sv) || !sv.IsPreRelease() {
				continue
			}
			if semver.Compare(sv, *bestPreSV) < 0 {
				skipped = append(skipped, SkippedCandidate{Version: v.Version, Reason: SkipSuperseded})
			}
		}
		return bestPre, reason, skipped, true
	}

	return nil, "", nil, false
}
