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
	mux.HandleFunc("POST /api/{format}/users", h.CreateUser)
	mux.HandleFunc("GET /api/{format}/users/{id}", h.GetUser)
	mux.HandleFunc("PUT /api/{format}/users/{id}", h.ReplaceUser)
	mux.HandleFunc("DELETE /api/{format}/users/{id}", h.DeleteUser)

	mux.HandleFunc("GET /api/{format}/posts", h.ListPosts)
	mux.HandleFunc("POST /api/{format}/posts", h.CreatePost)
	mux.HandleFunc("GET /api/{format}/posts/{id}", h.GetPost)
	mux.HandleFunc("PUT /api/{format}/posts/{id}", h.ReplacePost)
	mux.HandleFunc("DELETE /api/{format}/posts/{id}", h.DeletePost)

	mux.HandleFunc("GET /api/{format}/comments", h.ListComments)
	mux.HandleFunc("POST /api/{format}/comments", h.CreateComment)
	mux.HandleFunc("GET /api/{format}/comments/{id}", h.GetComment)
	mux.HandleFunc("PUT /api/{format}/comments/{id}", h.ReplaceComment)
	mux.HandleFunc("DELETE /api/{format}/comments/{id}", h.DeleteComment)

	mux.HandleFunc("GET /api/{format}/likes", h.ListLikes)
	mux.HandleFunc("POST /api/{format}/likes", h.CreateLike)
	mux.HandleFunc("GET /api/{format}/likes/{id}", h.GetLike)
	mux.HandleFunc("PUT /api/{format}/likes/{id}", h.ReplaceLike)
	mux.HandleFunc("DELETE /api/{format}/likes/{id}", h.DeleteLike)

	mux.HandleFunc("GET /api/{format}/messages", h.ListMessages)
	mux.HandleFunc("POST /api/{format}/messages", h.CreateMessage)
	mux.HandleFunc("GET /api/{format}/messages/{id}", h.GetMessage)
	mux.HandleFunc("PUT /api/{format}/messages/{id}", h.ReplaceMessage)
	mux.HandleFunc("DELETE /api/{format}/messages/{id}", h.DeleteMessage)

	mux.HandleFunc("GET /api/{format}/webhooks", h.ListWebhooks)
	mux.HandleFunc("POST /api/{format}/webhooks", h.CreateWebhook)
	mux.HandleFunc("GET /api/{format}/webhooks/{id}", h.GetWebhook)
	mux.HandleFunc("PUT /api/{format}/webhooks/{id}", h.ReplaceWebhook)
	mux.HandleFunc("DELETE /api/{format}/webhooks/{id}", h.DeleteWebhook)
	mux.HandleFunc("POST /api/{format}/webhooks/{id}/ping", h.PingWebhook)
	mux.HandleFunc("GET /api/{format}/webhooks/{id}/deliveries", h.ListWebhookDeliveries)
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}
