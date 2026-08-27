package service

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"testing"

	"semver-resolver/internal/feature"
)

func TestReportThreeVersionConflictConcurrentRequests(t *testing.T) {
	const requestCount = 4

	services := make([]*Service, requestCount)
	for i := range services {
		services[i] = newTestService(t)
		publishThreeVersionConflictGraph(t, services[i])
	}

	type result struct {
		request int
		report  *feature.Report
		err     error
	}

	start := make(chan struct{})
	results := make(chan result, requestCount)
	var ready sync.WaitGroup
	var finished sync.WaitGroup
	var calls atomic.Int32
	ready.Add(requestCount)
	finished.Add(requestCount)

	for i, svc := range services {
		go func(request int, svc *Service) {
			defer finished.Done()
			ready.Done()
			<-start
			calls.Add(1)
			report, err := svc.Report(context.Background(), ResolveInput{
				PackageName: "app",
				Constraint:  "1.0.0",
			})
			results <- result{request: request, report: report, err: err}
		}(i, svc)
	}

	ready.Wait()
	close(start)
	finished.Wait()
	close(results)

	if got := calls.Load(); got != requestCount {
		t.Fatalf("report calls = %d, want %d", got, requestCount)
	}

	resultCount := 0
	for got := range results {
		resultCount++
		if got.err != nil {
			t.Errorf("request %d report error: %v", got.request, got.err)
			continue
		}
		assertThreeVersionConflictReport(t, got.request, got.report)
	}
	if resultCount != requestCount {
		t.Fatalf("report results = %d, want %d", resultCount, requestCount)
	}
}

func publishThreeVersionConflictGraph(t *testing.T, svc *Service) {
	t.Helper()
	ctx := context.Background()

	for _, version := range []string{"1.0.0", "2.0.0", "3.0.0"} {
		mustPublish(t, svc, ctx, "d", version, nil)
	}
	for _, dependency := range []struct {
		name    string
		version string
	}{
		{name: "middle-one", version: "1.0.0"},
		{name: "middle-two", version: "2.0.0"},
		{name: "middle-three", version: "3.0.0"},
	} {
		mustPublish(t, svc, ctx, dependency.name, "1.0.0", []DependencyInput{{
			PackageName: "d",
			Constraint:  dependency.version,
		}})
	}
	mustPublish(t, svc, ctx, "app", "1.0.0", []DependencyInput{
		{PackageName: "middle-one", Constraint: "1.0.0"},
		{PackageName: "middle-two", Constraint: "1.0.0"},
		{PackageName: "middle-three", Constraint: "1.0.0"},
	})
}

func assertThreeVersionConflictReport(t *testing.T, request int, report *feature.Report) {
	t.Helper()
	if report == nil {
		t.Fatalf("request %d returned a nil report", request)
	}
	if report.PackageName != "app" || report.Constraint != "1.0.0" {
		t.Errorf("request %d report root = %s@%s, want app@1.0.0", request, report.PackageName, report.Constraint)
	}

	dEntries := map[string]int{}
	for _, entry := range report.Entries {
		if entry.PackageName == "d" {
			dEntries[fmt.Sprintf("%s=>%s", entry.Constraint, entry.Chosen)]++
		}
	}
	wantDEntries := map[string]int{
		"1.0.0=>1.0.0": 1,
		"2.0.0=>2.0.0": 1,
		"3.0.0=>3.0.0": 1,
	}
	if len(dEntries) != len(wantDEntries) ||
		dEntries["1.0.0=>1.0.0"] != 1 ||
		dEntries["2.0.0=>2.0.0"] != 1 ||
		dEntries["3.0.0=>3.0.0"] != 1 {
		t.Errorf("request %d d selections = %v, want %v", request, dEntries, wantDEntries)
	}

	if len(report.Conflicts) != 1 {
		t.Fatalf("request %d conflicts = %+v, want one d conflict", request, report.Conflicts)
	}
	conflict := report.Conflicts[0]
	versions := append([]string(nil), conflict.Versions...)
	constraints := append([]string(nil), conflict.Constraints...)
	sort.Strings(versions)
	sort.Strings(constraints)
	if conflict.PackageName != "d" || fmt.Sprint(versions) != "[1.0.0 2.0.0 3.0.0]" || fmt.Sprint(constraints) != "[1.0.0 2.0.0 3.0.0]" {
		t.Errorf("request %d conflict = %+v, sorted versions=%v constraints=%v", request, conflict, versions, constraints)
	}
}
