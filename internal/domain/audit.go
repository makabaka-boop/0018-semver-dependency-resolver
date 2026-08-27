package domain

import "time"

// AuditAction identifies the kind of mutation recorded in the audit log.
type AuditAction string

const (
	// ActionPublish records a version publication.
	ActionPublish AuditAction = "publish"
	// ActionYank records a version withdrawal.
	ActionYank AuditAction = "yank"
	// ActionUpdate records a generic update.
	ActionUpdate AuditAction = "update"
)

// AuditLog is an immutable record of a mutation.
type AuditLog struct {
	ID          int64       `json:"id"`
	Action      AuditAction `json:"action"`
	PackageName string      `json:"package_name"`
	Version     string      `json:"version"`
	Actor       string      `json:"actor"`
	Detail      string      `json:"detail"`
	CreatedAt   time.Time   `json:"created_at"`
}
