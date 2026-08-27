package feature

import (
	"semver-resolver/internal/resolver"
)

// BatchResolveResult holds the outcome of resolving a single root package as
// part of a batch operation.
type BatchResolveResult struct {
	PackageName string `json:"package_name"`
	Constraint  string `json:"constraint"`
	// Tree is the resolved dependency tree on success.
	Tree *resolver.Node `json:"tree,omitempty"`
	// Error is a non-nil string when this root failed to resolve.
	ErrorMessage string `json:"error,omitempty"`
}

// BatchResult is the combined outcome of a batch resolution request.
type BatchResult struct {
	Results []BatchResolveResult `json:"results"`
	// Succeeded is the number of roots that resolved successfully.
	Succeeded int `json:"succeeded"`
	// Failed is the number of roots that failed to resolve.
	Failed int `json:"failed"`
}
