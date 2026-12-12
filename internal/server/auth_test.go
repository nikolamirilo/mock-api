package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nikolamirilo/mock-api/internal/handler"
	"github.com/nikolamirilo/mock-api/internal/store"
)

func TestSecureRoutes(t *testing.T) {
	srv := New(store.New(), nil)

	tests := []struct {
		name          string
		path          string
		header        string
		value         string
		status        int
		contains      string
		wantChallenge bool
	}{
		{"no credentials", "/secure/api/json/users", "", "", http.StatusUnauthorized, `"message": "missing credentials`, true},
		{"valid bearer", "/secure/api/json/users", "Authorization", "Bearer " + handler.ValidToken, http.StatusOK, `"username"`, false},
		{"bearer scheme is case-insensitive", "/secure/api/json/users/1", "Authorization", "bearer " + handler.ValidToken, http.StatusOK, `"id": 1`, false},
		{"invalid bearer", "/secure/api/json/users", "Authorization", "Bearer nope", http.StatusUnauthorized, "invalid credentials", true},
		{"wrong scheme", "/secure/api/json/users", "Authorization", "Basic " + handler.ValidToken, http.StatusUnauthorized, "invalid credentials", true},
		{"forbidden bearer", "/secure/api/xml/posts", "Authorization", "Bearer " + handler.ForbiddenToken, http.StatusForbidden, "<status>403</status>", false},
		{"valid api key", "/secure/api/csv/comments", handler.APIKeyHeader, handler.ValidAPIKey, http.StatusOK, "id", false},
		{"invalid api key", "/secure/api/yaml/likes", handler.APIKeyHeader, "nope", http.StatusUnauthorized, "status: 401", true},
		{"forbidden api key", "/secure/api/json/messages/1", handler.APIKeyHeader, handler.ForbiddenKey, http.StatusForbidden, `"status": 403`, false},
		{"auth checked before 404", "/secure/api/json/users/999", "", "", http.StatusUnauthorized, "missing credentials", true},
		{"404 after auth", "/secure/api/json/users/999", handler.APIKeyHeader, handler.ValidAPIKey, http.StatusNotFound, "user 999 not found", false},
		{"unknown format", "/secure/api/toml/users", "", "", http.StatusNotFound, "unsupported format", false},
		{"open route ignores credentials", "/api/json/users", "Authorization", "Bearer nope", http.StatusOK, `"username"`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.header != "" {
				req.Header.Set(tt.header, tt.value)
			}
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Errorf("status = %d; want %d", rec.Code, tt.status)
			}
			if !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("body %q does not contain %q", rec.Body.String(), tt.contains)
			}
			if got := rec.Header().Get("WWW-Authenticate") != ""; got != tt.wantChallenge {
				t.Errorf("WWW-Authenticate present = %v; want %v", got, tt.wantChallenge)
			}
		})
	}
}

func TestCORSAllowsAuthHeaders(t *testing.T) {
	rec := serve(New(store.New(), nil), http.MethodOptions, "/secure/api/json/users")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d; want %d", rec.Code, http.StatusNoContent)
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "Authorization") {
		t.Errorf("Access-Control-Allow-Headers = %q; want it to name Authorization", got)
	}
}
