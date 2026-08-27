package domain

import "time"

// VersionState is the lifecycle state of a published version.
type VersionState string

const (
	// StateActive is the default state; versions participate in resolution.
	StateActive VersionState = "active"
	// StateYanked is the terminal state; versions do not participate in
	// resolution but remain visible in history.
	StateYanked VersionState = "yanked"
)

// Version is a semver version of a package.
type Version struct {
	ID          int64        `json:"id"`
	PackageID   int64        `json:"package_id"`
	PackageName string       `json:"package_name"`
	Version     string       `json:"version"`
	Major       int64        `json:"major"`
	Minor       int64        `json:"minor"`
	Patch       int64        `json:"patch"`
	PreRelease  string       `json:"pre_release,omitempty"`
	Build       string       `json:"build,omitempty"`
	State       VersionState `json:"state"`
	PublishedAt time.Time    `json:"published_at"`
	YankedAt    *time.Time   `json:"yanked_at,omitempty"`
}
