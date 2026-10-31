// Package server wires routes and middleware into a single http.Handler.
package server

import (
	"net/http"

	"github.com/nikolamirilo/mock-api/internal/handler"
	"github.com/nikolamirilo/mock-api/internal/store"
)

func New(s *store.Store) http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux, handler.New(s))
	return logRequests(cors(mux))
}
