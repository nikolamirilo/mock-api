// Package handler implements the HTTP handlers for the mock API resources.
package handler

import "github.com/nikolamirilo/mock-api/internal/store"

type Handler struct {
	store *store.Store
}

func New(s *store.Store) *Handler {
	return &Handler{store: s}
}
