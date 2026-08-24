package resolver

import (
	"errors"
	"fmt"

	"semver-resolver/internal/semver"
)

// ErrCycle is returned when the dependency graph contains a cycle.
var ErrCycle = errors.New("cyclic dependency detected")

// ErrNoCandidate is returned when no candidate version satisfies a constraint.
var ErrNoCandidate = errors.New("no candidate version satisfies constraint")

// ErrInvalidConstraint wraps a constraint parse failure.
var ErrInvalidConstraint = errors.New("invalid constraint")

// Resolve resolves the dependency tree for the given package and constraint.
func (r *Resolver) Resolve(packageName, constraint string) (*Node, error) {
	rc, err := semver.ParseConstraint(constraint)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidConstraint, err)
	}
	root, err := r.resolveNode(packageName, rc, nil, nil)
	if err != nil {
		return nil, err
	}
	return root, nil
}

// resolveNode resolves a single package under a constraint, recursively
// expanding its declared dependencies. When acc is non-nil, selection details
// are appended for each resolved edge.
func (r *Resolver) resolveNode(packageName string, c semver.Constraint, stack []string, acc *[]Selection) (*Node, error) {
	for _, p := range stack {
		if p == packageName {
			return nil, fmt.Errorf("%w: %s", ErrCycle, packageName)
		}
	}
	stack = append(stack, packageName)

	candidates := r.versionsByPackage[packageName]
	if len(candidates) == 0 {
		return nil, fmt.Errorf("%w: package %q has no active versions", ErrNoCandidate, packageName)
	}
	dv, reason, skipped, ok := selectDetailed(candidates, c)
	if !ok {
		return nil, fmt.Errorf("%w: package %q has no version matching %q", ErrNoCandidate, packageName, c.String())
	}

	if acc != nil {
		*acc = append(*acc, Selection{
			PackageName: packageName,
			Constraint:  c.String(),
			Chosen:      dv.Version,
			Reason:      reason,
			Skipped:     skipped,
		})
	}

	dependencies := r.depsByVersion[dv.ID]
	children := r.workspace.takeChildren(len(dependencies))
	node := &Node{
		PackageName: packageName,
		Version:     dv.Version,
		Selected:    true,
		Children:    children,
	}

	for i, dep := range dependencies {
		dc, err := semver.ParseConstraint(dep.Constraint)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid stored constraint %q", ErrInvalidConstraint, dep.Constraint)
		}
		child, err := r.resolveNode(dep.PackageName, dc, stack, acc)
		if err != nil {
			return nil, err
		}
		children[i] = child
	}
	return node, nil
}
