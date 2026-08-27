package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

type blockingResponseWriter struct {
	header         http.Header
	writeStarted   chan struct{}
	releaseWrite   chan struct{}
	writeCompleted chan struct{}
	startOnce      sync.Once
	completeOnce   sync.Once

	mu         sync.Mutex
	statusCode int
	writeCalls int
	body       bytes.Buffer
}

func newBlockingResponseWriter() *blockingResponseWriter {
	return &blockingResponseWriter{
		header:         make(http.Header),
		writeStarted:   make(chan struct{}),
		releaseWrite:   make(chan struct{}),
		writeCompleted: make(chan struct{}),
	}
}

func (w *blockingResponseWriter) Header() http.Header {
	return w.header
}

func (w *blockingResponseWriter) WriteHeader(statusCode int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.statusCode == 0 {
		w.statusCode = statusCode
	}
}

func (w *blockingResponseWriter) Write(p []byte) (int, error) {
	w.startOnce.Do(func() { close(w.writeStarted) })
	<-w.releaseWrite

	w.mu.Lock()
	if w.statusCode == 0 {
		w.statusCode = http.StatusOK
	}
	w.writeCalls++
	n, err := w.body.Write(p)
	w.mu.Unlock()

	w.completeOnce.Do(func() { close(w.writeCompleted) })
	return n, err
}

func (w *blockingResponseWriter) snapshot() (int, int, []byte) {
	w.mu.Lock()
	defer w.mu.Unlock()
	body := append([]byte(nil), w.body.Bytes()...)
	return w.statusCode, w.writeCalls, body
}

func TestSearchPackagesResponseLifecycle(t *testing.T) {
	h := newTestRouter(t)
	publishSeed(t, h)

	tests := []struct {
		name    string
		perPage int
	}{
		{name: "per_page_1", perPage: 1},
		{name: "per_page_10", perPage: 10},
		{name: "per_page_100", perPage: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/v1/search/packages?per_page="+strconv.Itoa(tt.perPage), nil)
			writer := newBlockingResponseWriter()
			serveReturned := make(chan struct{})

			var serveWG sync.WaitGroup
			serveWG.Add(1)
			go func() {
				defer serveWG.Done()
				h.ServeHTTP(writer, req)
				close(serveReturned)
			}()

			select {
			case <-writer.writeStarted:
			case <-time.After(2 * time.Second):
				close(writer.releaseWrite)
				t.Fatal("response body Write did not start")
			}

			returnedBeforeRelease := false
			select {
			case <-serveReturned:
				returnedBeforeRelease = true
			case <-time.After(250 * time.Millisecond):
			}

			close(writer.releaseWrite)

			select {
			case <-writer.writeCompleted:
			case <-time.After(2 * time.Second):
				t.Fatal("response body Write did not complete after release")
			}
			select {
			case <-serveReturned:
			case <-time.After(2 * time.Second):
				t.Fatal("ServeHTTP did not return after response body Write completed")
			}
			serveWG.Wait()

			if returnedBeforeRelease {
				t.Errorf("ServeHTTP returned while response body Write was still blocked for per_page=%d", tt.perPage)
			}

			statusCode, writeCalls, body := writer.snapshot()
			if statusCode != http.StatusOK {
				t.Errorf("status = %d, want %d", statusCode, http.StatusOK)
			}
			if got := writer.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if writeCalls != 1 {
				t.Errorf("response body Write calls = %d, want 1", writeCalls)
			}

			var response struct {
				Page    int `json:"page"`
				PerPage int `json:"per_page"`
				Total   int `json:"total"`
			}
			if err := json.Unmarshal(body, &response); err != nil {
				t.Fatalf("response body is not complete JSON: %v; body=%q", err, body)
			}
			if response.Page != 1 {
				t.Errorf("page = %d, want 1", response.Page)
			}
			if response.PerPage != tt.perPage {
				t.Errorf("per_page = %d, want %d", response.PerPage, tt.perPage)
			}
			if response.Total != 2 {
				t.Errorf("total = %d, want 2", response.Total)
			}
		})
	}
}
