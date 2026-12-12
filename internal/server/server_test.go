package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nikolamirilo/mock-api/internal/store"
)

func TestResources(t *testing.T) {
	srv := New(store.New(), nil)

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
	srv := New(store.New(), nil)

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
		{"method not allowed", http.MethodPatch, "/api/json/users", http.StatusMethodNotAllowed, ""},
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
	srv := New(store.New(), nil)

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
