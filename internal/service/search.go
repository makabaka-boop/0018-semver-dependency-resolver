package service

import (
	"context"

	"semver-resolver/internal/domain"
	"semver-resolver/internal/store"
)

// SearchPackagesInput is a package search request with pagination.
type SearchPackagesInput struct {
	Query   string
	Page    int
	PerPage int
}

// SearchVersionsInput is a version search request with filters and
// pagination.
type SearchVersionsInput struct {
	PackageName string
	State       string
	Version     string
	Page        int
	PerPage     int
}

// PageResult wraps a page of items together with pagination metadata.
type PageResult struct {
	Items     interface{} `json:"items"`
	Total     int         `json:"total"`
	Page      int         `json:"page"`
	PerPage   int         `json:"per_page"`
	PageCount int         `json:"page_count"`
}

const (
	defaultPerPage    = 20
	maxPerPage        = 100
	defaultPageNumber = 1
)

// SearchPackages searches packages by name substring with pagination.
func (s *Service) SearchPackages(ctx context.Context, in SearchPackagesInput) (*PageResult, error) {
	page, size := normalizePage(in.Page, in.PerPage)
	pkgs, total, err := s.store.SearchPackages(ctx, store.PackageFilter{Query: in.Query}, store.Pagination{
		Offset: (page - 1) * size,
		Limit:  size,
	})
	if err != nil {
		return nil, err
	}
	return newPageResult(pkgs, total, page, size), nil
}

// SearchVersions searches versions across packages with optional package and
// state filters, paginated newest-first.
func (s *Service) SearchVersions(ctx context.Context, in SearchVersionsInput) (*PageResult, error) {
	page, size := normalizePage(in.Page, in.PerPage)
	filter := store.VersionFilter{}
	if in.PackageName != "" && !domain.ValidPackageName(in.PackageName) {
		return nil, ErrInvalidPackage
	}
	filter.PackageName = in.PackageName
	filter.Version = in.Version
	if in.State != "" {
		state := domain.VersionState(in.State)
		if state != domain.StateActive && state != domain.StateYanked {
			return nil, ErrInvalidState
		}
		filter.State = state
	}
	versions, total, err := s.store.SearchVersions(ctx, filter, store.Pagination{
		Offset: (page - 1) * size,
		Limit:  size,
	})
	if err != nil {
		return nil, err
	}
	return newVersionPageResult(versions, total, page, size), nil
}

func normalizePage(page, perPage int) (int, int) {
	if page < 1 {
		page = defaultPageNumber
	}
	if perPage < 1 {
		perPage = defaultPerPage
	}
	if perPage > maxPerPage {
		perPage = maxPerPage
	}
	return page, perPage
}

func newPageResult(items interface{}, total, page, perPage int) *PageResult {
	pageCount := total / perPage
	if total%perPage != 0 {
		pageCount++
	}
	return &PageResult{
		Items:     items,
		Total:     total,
		Page:      page,
		PerPage:   perPage,
		PageCount: pageCount,
	}
}

func newVersionPageResult(items []*domain.Version, total, page, perPage int) *PageResult {
	pageCount := total / perPage
	if total%perPage != 0 {
		pageCount++
	}
	return &PageResult{
		Items:     items,
		Total:     total,
		Page:      page,
		PerPage:   perPage,
		PageCount: pageCount,
	}
}
