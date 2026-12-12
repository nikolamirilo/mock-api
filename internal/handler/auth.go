package handler

import (
	"net/http"
	"strings"

	"github.com/nikolamirilo/mock-api/internal/render"
)

// Fixed credentials for the protected /secure/api routes. They are public on
// purpose: the point is to let clients exercise their auth handling, not to
// protect any data.
const (
	ValidToken     = "mock-valid-token"
	ForbiddenToken = "mock-forbidden-token"
	ValidAPIKey    = "mock-valid-key"
	ForbiddenKey   = "mock-forbidden-key"

	APIKeyHeader = "X-API-Key"
)

type authResult int

const (
	authMissing authResult = iota
	authInvalid
	authForbidden
	authOK
)

// RequireAuth wraps a data handler so that it only answers requests that carry
// a valid Bearer token or API key. Errors come back in the requested format:
//
//   - no credentials:                401 with WWW-Authenticate
//   - unknown token or key:          401 with WWW-Authenticate (error="invalid_token")
//   - forbidden token or key:        403
//   - valid token or key:            the wrapped handler runs
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, ok := render.Lookup(r.PathValue("format"))
		if !ok {
			// Let the handler report the unsupported format.
			next(w, r)
			return
		}

		switch checkAuth(r) {
		case authMissing:
			w.Header().Set("WWW-Authenticate", `Bearer realm="mock-api"`)
			writeError(w, f, http.StatusUnauthorized, "missing credentials: send an Authorization: Bearer token or an "+APIKeyHeader+" header")
		case authInvalid:
			w.Header().Set("WWW-Authenticate", `Bearer realm="mock-api", error="invalid_token"`)
			writeError(w, f, http.StatusUnauthorized, "invalid credentials")
		case authForbidden:
			writeError(w, f, http.StatusForbidden, "credentials do not grant access to this resource")
		default:
			next(w, r)
		}
	}
}

func checkAuth(r *http.Request) authResult {
	if h := r.Header.Get("Authorization"); h != "" {
		scheme, token, found := strings.Cut(h, " ")
		if !found || !strings.EqualFold(scheme, "Bearer") {
			return authInvalid
		}
		switch strings.TrimSpace(token) {
		case ValidToken:
			return authOK
		case ForbiddenToken:
			return authForbidden
		default:
			return authInvalid
		}
	}

	if key := r.Header.Get(APIKeyHeader); key != "" {
		switch key {
		case ValidAPIKey:
			return authOK
		case ForbiddenKey:
			return authForbidden
		default:
			return authInvalid
		}
	}

	return authMissing
}
