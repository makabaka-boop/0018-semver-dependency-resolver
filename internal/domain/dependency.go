package domain

import "time"

// Dependency is a dependency declaration attached to a version.
type Dependency struct {
	ID          int64     `json:"id"`
	VersionID   int64     `json:"version_id"`
	PackageName string    `json:"package_name"`
	Constraint  string    `json:"constraint"`
	CreatedAt   time.Time `json:"created_at"`
}
