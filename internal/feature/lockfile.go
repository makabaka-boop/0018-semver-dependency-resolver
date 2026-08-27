// Package feature implements higher-level business capabilities built on top
// of the resolver: lockfiles, resolution reports, batch resolution and search
// result models. Types here are plain data carried between the service and
// HTTP layers.
package feature

import (
	"sort"
	"time"

	"semver-resolver/internal/resolver"
)

// LockEntry pins a single package to a concrete version for reproducible
// builds.
type LockEntry struct {
	PackageName string `json:"package_name"`
	Version     string `json:"version"`
}

// Lockfile is an ordered, de-duplicated list of the packages resolved in a
// dependency tree, mapping each package name to exactly one pinned version.
type Lockfile struct {
	GeneratedAt time.Time   `json:"generated_at"`
	Entries     []LockEntry `json:"entries"`
}

// NewLockfile flattens a resolved dependency tree into a deterministic
// lockfile. The root node is included.
func NewLockfile(root *resolver.Node) *Lockfile {
	seen := map[string]bool{}
	entries := []LockEntry{}
	var walk func(n *resolver.Node)
	walk = func(n *resolver.Node) {
		if n == nil || seen[n.PackageName] {
			return
		}
		seen[n.PackageName] = true
		entries = append(entries, LockEntry{PackageName: n.PackageName, Version: n.Version})
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)

	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].PackageName < entries[j].PackageName
	})
	return &Lockfile{
		GeneratedAt: time.Now().UTC().Truncate(time.Microsecond),
		Entries:     entries,
	}
}
