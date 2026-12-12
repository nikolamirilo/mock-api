// Package server wires routes and middleware into a single http.Handler.
package server

import (
	"net/http"

	"github.com/nikolamirilo/mock-api/internal/handler"
	"github.com/nikolamirilo/mock-api/internal/store"
	"github.com/nikolamirilo/mock-api/internal/webhook"
)

// New returns the API handler. hooks may be nil to turn webhook delivery off.
func New(s *store.Store, hooks *webhook.Dispatcher) http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux, handler.New(s, hooks))
	return logRequests(cors(mux))
}
