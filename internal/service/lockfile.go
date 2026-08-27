package service

import (
	"context"

	"semver-resolver/internal/feature"
)

// Lockfile generates a reproducible version pin list for a package.
func (s *Service) Lockfile(ctx context.Context, in ResolveInput) (*feature.Lockfile, error) {
	node, _, err := s.resolveCore(ctx, in.PackageName, in.Constraint)
	if err != nil {
		return nil, err
	}
	return s.lockfileAccumulator.Build(node), nil
}
