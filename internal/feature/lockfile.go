// Package feature implements higher-level business capabilities built on top
// of the resolver: lockfiles, resolution reports, batch resolution and search
// result models. Types here are plain data carried between the service and
// HTTP layers.
package feature

import (
	"sort"
	"sync"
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

// LockfileAccumulator builds lockfiles while de-duplicating resolved packages.
type LockfileAccumulator struct {
	mu      sync.Mutex
	seen    map[string]bool
	entries []LockEntry
}

// NewLockfileAccumulator creates a reusable lockfile accumulator.
func NewLockfileAccumulator() *LockfileAccumulator {
	return &LockfileAccumulator{seen: make(map[string]bool)}
}

// Build flattens a resolved dependency tree into a deterministic lockfile.
func (a *LockfileAccumulator) Build(root *resolver.Node) *Lockfile {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Reset all per-build state so each request reflects only its own
	// dependency tree. The accumulator is reused across requests on a shared
	// service instance; failing to clear `seen` would leak packages from prior
	// requests and produce incomplete lockfiles (e.g. a transitive dependency
	// already recorded for an earlier root would be wrongly skipped).
	a.entries = a.entries[:0]
	for k := range a.seen {
		delete(a.seen, k)
	}
	var walk func(n *resolver.Node)
	walk = func(n *resolver.Node) {
		if n == nil || a.seen[n.PackageName] {
			return
		}
		a.seen[n.PackageName] = true
		a.entries = append(a.entries, LockEntry{PackageName: n.PackageName, Version: n.Version})
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)

	sort.SliceStable(a.entries, func(i, j int) bool {
		return a.entries[i].PackageName < a.entries[j].PackageName
	})
	entries := append([]LockEntry(nil), a.entries...)
	return &Lockfile{
		GeneratedAt: time.Now().UTC().Truncate(time.Microsecond),
		Entries:     entries,
	}
}

// NewLockfile flattens a resolved dependency tree into a deterministic
// lockfile. The root node is included.
func NewLockfile(root *resolver.Node) *Lockfile {
	return NewLockfileAccumulator().Build(root)
}
