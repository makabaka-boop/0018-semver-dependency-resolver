package service

import (
	"context"
	"errors"
	"fmt"
)

// Package-level error kinds mapped to HTTP statuses by the HTTP layer.
var (
	ErrInvalidVersion     = errors.New("invalid semantic version")
	ErrInvalidConstraint  = errors.New("invalid version constraint")
	ErrInvalidPackage     = errors.New("invalid package name")
	ErrSelfDependency     = errors.New("dependency must not reference its own package")
	ErrNotFound           = errors.New("resource not found")
	ErrConflict           = errors.New("conflict")
	ErrDuplicateVersion   = errors.New("version already published")
	ErrAlreadyYanked      = errors.New("version already yanked")
	ErrCyclicDependency   = errors.New("cyclic dependency detected")
	ErrConstraintConflict = errors.New("no version satisfies constraint")
	ErrPackageNotFound    = errors.New("package not found")
	ErrVersionNotFound    = errors.New("version not found")
	ErrNoRoots            = errors.New("batch resolve requires at least one root")
	ErrInvalidState       = errors.New("invalid version state")
	// ErrRequestCanceled signals that the request context was canceled before
	// resolution could complete. It wraps context.Canceled so callers can
	// detect the standard request cancellation via errors.Is while still
	// recognizing the domain error kind.
	ErrRequestCanceled = fmt.Errorf("%w: request canceled", context.Canceled)
)
