package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nikolamirilo/mock-api/internal/store"
)

func TestResources(t *testing.T) {
	srv := New(store.New())

	formats := map[string]string{
		"json": "application/json",
		"xml":  "application/xml",
		"csv":  "text/csv",
		"yaml": "application/yaml",
	}
	resources := []string{"users", "posts", "comments", "likes", "messages"}

	for format, contentType := range formats {
		for _, resource := range resources {
			for _, path := range []string{
				"/api/" + format + "/" + resource,
				"/api/" + format + "/" + resource + "/1",
			} {
				t.Run(path, func(t *testing.T) {
					rec := serve(srv, http.MethodGet, path)
					if rec.Code != http.StatusOK {
						t.Fatalf("status = %d; want %d", rec.Code, http.StatusOK)
					}
					if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, contentType) {
						t.Errorf("Content-Type = %q; want prefix %q", got, contentType)
					}
					if rec.Body.Len() == 0 {
						t.Error("empty body")
					}
				})
			}
		}
	}
}

func TestErrors(t *testing.T) {
	srv := New(store.New())

	tests := []struct {
		name     string
		method   string
		path     string
		status   int
		contains string
	}{
		{"unknown id", http.MethodGet, "/api/xml/users/999", http.StatusNotFound, "<message>user 999 not found</message>"},
		{"invalid id", http.MethodGet, "/api/json/posts/abc", http.StatusBadRequest, `"message": "id must be an integer"`},
		{"unknown format", http.MethodGet, "/api/toml/users", http.StatusNotFound, "unsupported format"},
		{"unknown resource", http.MethodGet, "/api/json/groups", http.StatusNotFound, ""},
		{"method not allowed", http.MethodPost, "/api/json/users", http.StatusMethodNotAllowed, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(srv, tt.method, tt.path)
			if rec.Code != tt.status {
				t.Errorf("status = %d; want %d", rec.Code, tt.status)
			}
			if !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("body %q does not contain %q", rec.Body.String(), tt.contains)
			}
		})
	}
}

func TestUtilityRoutes(t *testing.T) {
	srv := New(store.New())

	tests := []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/", http.StatusFound},
		{http.MethodGet, "/health", http.StatusOK},
		{http.MethodGet, "/swagger/doc.json", http.StatusOK},
		{http.MethodOptions, "/api/json/users", http.StatusNoContent},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			if rec := serve(srv, tt.method, tt.path); rec.Code != tt.status {
				t.Errorf("status = %d; want %d", rec.Code, tt.status)
			}
		})
	}
}

func serve(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestSimulation(t *testing.T) {
	srv := New(store.New())

	tests := []struct {
		name       string
		path       string
		status     int
		contains   string
		retryAfter string
	}{
		{"forced status json", "/api/json/users?status=503", http.StatusServiceUnavailable, `"message": "simulated service unavailable"`, ""},
		{"forced status xml", "/api/xml/posts/1?status=500", http.StatusInternalServerError, "<status>500</status>", ""},
		{"rate limit default retry", "/api/yaml/users?status=429", http.StatusTooManyRequests, "status: 429", "5"},
		{"rate limit custom retry", "/api/csv/likes?status=429&retry_after=30", http.StatusTooManyRequests, "429,simulated too many requests", "30"},
		{"fail_rate 1 defaults to 500", "/api/json/comments?fail_rate=1", http.StatusInternalServerError, "simulated internal server error", ""},
		{"fail_rate 0 never fails", "/api/json/comments?status=503&fail_rate=0", http.StatusOK, "", ""},
		{"invalid status", "/api/json/users?status=99", http.StatusBadRequest, "status must be", ""},
		{"invalid delay", "/api/xml/users?delay=1h", http.StatusBadRequest, "<message>delay must be between", ""},
		{"real 404 still works", "/api/json/users/999", http.StatusNotFound, "user 999 not found", ""},
		{"secure route checks auth before simulating", "/secure/api/json/users?status=429", http.StatusUnauthorized, "missing credentials", ""},
		{"simulation params are not list filters", "/api/json/users?delay=0&fail_rate=0", http.StatusOK, `"id": 1`, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(srv, http.MethodGet, tt.path)
			if rec.Code != tt.status {
				t.Errorf("status = %d; want %d", rec.Code, tt.status)
			}
			if !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("body %q does not contain %q", rec.Body.String(), tt.contains)
			}
			if got := rec.Header().Get("Retry-After"); got != tt.retryAfter {
				t.Errorf("Retry-After = %q; want %q", got, tt.retryAfter)
			}
		})
	}
}

func TestSimulationDelay(t *testing.T) {
	srv := New(store.New())
	start := time.Now()
	rec := serve(srv, http.MethodGet, "/api/json/users/1?delay=150ms")
	if elapsed := time.Since(start); elapsed < 150*time.Millisecond {
		t.Errorf("responded after %s; want at least 150ms", elapsed)
	}
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d; want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("X-Mock-Delay"); got != "150ms" {
		t.Errorf("X-Mock-Delay = %q; want 150ms", got)
	}
}

func TestSimulationDelayCancelled(t *testing.T) {
	srv := New(store.New())
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/json/users?delay=5s", nil).WithContext(ctx)
	start := time.Now()
	srv.ServeHTTP(httptest.NewRecorder(), req)
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("handler kept waiting %s after the client went away", elapsed)
	}
}
