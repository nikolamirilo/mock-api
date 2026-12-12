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

	mux.HandleFunc("GET /api/{format}/users", handler.Simulate(h.ListUsers, nil))
	mux.HandleFunc("GET /api/{format}/users/{id}", handler.Simulate(h.GetUser, nil))
	mux.HandleFunc("GET /api/{format}/posts", handler.Simulate(h.ListPosts, nil))
	mux.HandleFunc("GET /api/{format}/posts/{id}", handler.Simulate(h.GetPost, nil))
	mux.HandleFunc("GET /api/{format}/comments", handler.Simulate(h.ListComments, nil))
	mux.HandleFunc("GET /api/{format}/comments/{id}", handler.Simulate(h.GetComment, nil))
	mux.HandleFunc("GET /api/{format}/likes", handler.Simulate(h.ListLikes, nil))
	mux.HandleFunc("GET /api/{format}/likes/{id}", handler.Simulate(h.GetLike, nil))
	mux.HandleFunc("GET /api/{format}/messages", handler.Simulate(h.ListMessages, nil))
	mux.HandleFunc("GET /api/{format}/messages/{id}", handler.Simulate(h.GetMessage, nil))
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}
