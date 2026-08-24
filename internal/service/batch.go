package service

import (
	"context"

	"semver-resolver/internal/feature"
	"semver-resolver/internal/resolver"
)

// BatchInput describes a single root package to resolve as part of a batch.
type BatchInput struct {
	PackageName string `json:"package_name"`
	Constraint  string `json:"constraint"`
}

// ResolveBatch resolves multiple root packages in a single request. Each root
// is resolved independently; failures are captured per-entry rather than
// aborting the whole batch.
func (s *Service) ResolveBatch(ctx context.Context, roots []BatchInput) (*feature.BatchResult, error) {
	if len(roots) == 0 {
		return nil, ErrNoRoots
	}
	result := &feature.BatchResult{
		Results: make([]feature.BatchResolveResult, 0, len(roots)),
	}
	workspace := resolver.NewWorkspace()
	for _, root := range roots {
		workspace.Reset()
		entry := feature.BatchResolveResult{
			PackageName: root.PackageName,
			Constraint:  root.Constraint,
		}
		node, _, err := s.resolveCoreWithWorkspace(ctx, root.PackageName, root.Constraint, workspace)
		if err != nil {
			entry.ErrorMessage = err.Error()
			result.Failed++
		} else {
			entry.Tree = node
			result.Succeeded++
		}
		result.Results = append(result.Results, entry)
	}
	return result, nil
}
