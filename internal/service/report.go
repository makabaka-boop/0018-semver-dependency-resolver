package service

import (
	"context"

	"semver-resolver/internal/feature"
)

// Report generates a resolution report for a package, explaining every
// selection and skip decision.
func (s *Service) Report(ctx context.Context, in ResolveInput) (*feature.Report, error) {
	_, sel, err := s.resolveCore(ctx, in.PackageName, in.Constraint)
	if err != nil {
		return nil, err
	}
	return feature.NewReportContext(ctx, in.PackageName, in.Constraint, sel)
}
