package server

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "github.com/nikolamirilo/mock-api/docs"
	"github.com/nikolamirilo/mock-api/internal/handler"
)

func addRoutes(mux *http.ServeMux, h *handler.Handler) {
	mux.Handle("GET /{$}", http.RedirectHandler("/swagger/index.html", http.StatusFound))
	mux.HandleFunc("GET /health", health)
	mux.Handle("GET /swagger/", httpSwagger.Handler())

	data := []struct {
		path    string
		handler http.HandlerFunc
	}{
		{"/api/{format}/users", h.ListUsers},
		{"/api/{format}/users/{id}", h.GetUser},
		{"/api/{format}/posts", h.ListPosts},
		{"/api/{format}/posts/{id}", h.GetPost},
		{"/api/{format}/comments", h.ListComments},
		{"/api/{format}/comments/{id}", h.GetComment},
		{"/api/{format}/likes", h.ListLikes},
		{"/api/{format}/likes/{id}", h.GetLike},
		{"/api/{format}/messages", h.ListMessages},
		{"/api/{format}/messages/{id}", h.GetMessage},
	}

	for _, d := range data {
		// Failure and latency simulation (delay, status, fail_rate, retry_after).
		wrapped := handler.Simulate(d.handler, nil)
		// Open route, no credentials needed.
		mux.HandleFunc("GET "+d.path, wrapped)
		// Same data behind a Bearer token or API key check. Auth runs first,
		// so a missing credential is a 401 before any simulated failure.
		mux.HandleFunc("GET /secure"+d.path, handler.RequireAuth(wrapped))
	}
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}
