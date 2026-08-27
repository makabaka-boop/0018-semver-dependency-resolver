package service

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestSearchPackagesResultsRemainIndependentAcrossPages(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	mustPublish(t, svc, ctx, "alpha-package", "1.0.0", nil)
	mustPublish(t, svc, ctx, "beta-package", "1.0.0", nil)

	first, err := svc.SearchPackages(ctx, SearchPackagesInput{
		Query:   "",
		Page:    1,
		PerPage: 1,
	})
	if err != nil {
		t.Fatalf("search first page: %v", err)
	}
	if first.Total != 2 || first.Page != 1 || first.PerPage != 1 || first.PageCount != 2 {
		t.Fatalf("first page metadata = %+v, want total=2 page=1 per_page=1 page_count=2", first)
	}
	firstItemsBefore, err := json.Marshal(first.Items)
	if err != nil {
		t.Fatalf("marshal first page items before second search: %v", err)
	}
	firstResultBefore, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("marshal first page result before second search: %v", err)
	}

	second, err := svc.SearchPackages(ctx, SearchPackagesInput{
		Query:   "",
		Page:    2,
		PerPage: 1,
	})
	if err != nil {
		t.Fatalf("search second page: %v", err)
	}
	if second.Total != 2 || second.Page != 2 || second.PerPage != 1 || second.PageCount != 2 {
		t.Fatalf("second page metadata = %+v, want total=2 page=2 per_page=1 page_count=2", second)
	}
	secondItems, err := json.Marshal(second.Items)
	if err != nil {
		t.Fatalf("marshal second page items: %v", err)
	}
	if bytes.Equal(firstItemsBefore, secondItems) {
		t.Fatalf("page 1 and page 2 returned the same package: %s", firstItemsBefore)
	}

	if first.Total != 2 || first.Page != 1 || first.PerPage != 1 || first.PageCount != 2 {
		t.Fatalf("retained first page metadata changed after second search: %+v", first)
	}
	firstResultAfter, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("marshal retained first page result after second search: %v", err)
	}
	if !bytes.Equal(firstResultBefore, firstResultAfter) {
		t.Errorf("retained first page changed after searching page 2\nbefore: %s\nafter:  %s", firstResultBefore, firstResultAfter)
	}
}
