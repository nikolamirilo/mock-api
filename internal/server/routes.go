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

	mux.HandleFunc("GET /api/{format}/users", h.ListUsers)
	mux.HandleFunc("GET /api/{format}/users/{id}", h.GetUser)
	mux.HandleFunc("GET /api/{format}/posts", h.ListPosts)
	mux.HandleFunc("GET /api/{format}/posts/{id}", h.GetPost)
	mux.HandleFunc("GET /api/{format}/comments", h.ListComments)
	mux.HandleFunc("GET /api/{format}/comments/{id}", h.GetComment)
	mux.HandleFunc("GET /api/{format}/likes", h.ListLikes)
	mux.HandleFunc("GET /api/{format}/likes/{id}", h.GetLike)
	mux.HandleFunc("GET /api/{format}/messages", h.ListMessages)
	mux.HandleFunc("GET /api/{format}/messages/{id}", h.GetMessage)
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}
