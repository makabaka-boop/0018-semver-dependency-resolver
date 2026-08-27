package resolver

import (
	"semver-resolver/internal/domain"
)

// Node is a node in the resolved dependency tree.
type Node struct {
	PackageName string  `json:"package_name"`
	Version     string  `json:"version"`
	Selected    bool    `json:"selected"`
	Children    []*Node `json:"children,omitempty"`
}

// Resolver resolves dependency trees from stored version data.
type Resolver struct {
	// versionsByPackage maps package name -> all active versions.
	versionsByPackage map[string][]*domain.Version
	// depsByVersion maps version ID -> dependencies.
	depsByVersion map[int64][]*domain.Dependency
}

// New builds a Resolver from the provided version and dependency slices.
func New(versions []*domain.Version, deps []*domain.Dependency) *Resolver {
	r := &Resolver{
		versionsByPackage: map[string][]*domain.Version{},
		depsByVersion:     map[int64][]*domain.Dependency{},
	}
	for _, v := range versions {
		if !v.IsActive() {
			continue
		}
		r.versionsByPackage[v.PackageName] = append(r.versionsByPackage[v.PackageName], v)
	}
	for _, d := range deps {
		r.depsByVersion[d.VersionID] = append(r.depsByVersion[d.VersionID], d)
	}
	return r
}
