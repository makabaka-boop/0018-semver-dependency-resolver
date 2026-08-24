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

// Workspace holds temporary storage used while dependency trees are built.
// Callers resolving several independent roots can reset and reuse one
// workspace to reduce allocation churn between resolutions.
type Workspace struct {
	childRefs []*Node
}

const defaultChildCapacity = 16

// NewWorkspace creates an empty parsing workspace.
func NewWorkspace() *Workspace {
	return &Workspace{
		childRefs: make([]*Node, 0, defaultChildCapacity),
	}
}

// Reset prepares the workspace for another independent resolution.
func (w *Workspace) Reset() {
	if w == nil {
		return
	}
	w.childRefs = w.childRefs[:0]
}

// takeChildren allocates an independent slice to hold the child references
// for one node. The slice must not alias the workspace's own storage, because
// resolved nodes are returned to callers and may outlive the workspace across
// several independent resolutions in a batch; aliasing would let a later
// resolution overwrite an earlier node's children in place.
func (w *Workspace) takeChildren(count int) []*Node {
	if count == 0 {
		return nil
	}
	return make([]*Node, count)
}

// Resolver resolves dependency trees from stored version data.
type Resolver struct {
	// versionsByPackage maps package name -> all active versions.
	versionsByPackage map[string][]*domain.Version
	// depsByVersion maps version ID -> dependencies.
	depsByVersion map[int64][]*domain.Dependency
	// workspace supplies child-reference storage while graph nodes are built.
	workspace *Workspace
}

// New builds a Resolver from the provided version and dependency slices.
func New(versions []*domain.Version, deps []*domain.Dependency) *Resolver {
	return NewWithWorkspace(versions, deps, nil)
}

// NewWithWorkspace builds a Resolver using caller-provided temporary storage.
func NewWithWorkspace(versions []*domain.Version, deps []*domain.Dependency, workspace *Workspace) *Resolver {
	if workspace == nil {
		workspace = NewWorkspace()
	}
	r := &Resolver{
		versionsByPackage: map[string][]*domain.Version{},
		depsByVersion:     map[int64][]*domain.Dependency{},
		workspace:         workspace,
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
