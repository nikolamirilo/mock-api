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
		method  string
		path    string
		handler http.HandlerFunc
	}{
		{"GET", "/api/{format}/users", h.ListUsers},
		{"POST", "/api/{format}/users", h.CreateUser},
		{"GET", "/api/{format}/users/{id}", h.GetUser},
		{"PUT", "/api/{format}/users/{id}", h.ReplaceUser},
		{"DELETE", "/api/{format}/users/{id}", h.DeleteUser},

		{"GET", "/api/{format}/posts", h.ListPosts},
		{"POST", "/api/{format}/posts", h.CreatePost},
		{"GET", "/api/{format}/posts/{id}", h.GetPost},
		{"PUT", "/api/{format}/posts/{id}", h.ReplacePost},
		{"DELETE", "/api/{format}/posts/{id}", h.DeletePost},

		{"GET", "/api/{format}/comments", h.ListComments},
		{"POST", "/api/{format}/comments", h.CreateComment},
		{"GET", "/api/{format}/comments/{id}", h.GetComment},
		{"PUT", "/api/{format}/comments/{id}", h.ReplaceComment},
		{"DELETE", "/api/{format}/comments/{id}", h.DeleteComment},

		{"GET", "/api/{format}/likes", h.ListLikes},
		{"POST", "/api/{format}/likes", h.CreateLike},
		{"GET", "/api/{format}/likes/{id}", h.GetLike},
		{"PUT", "/api/{format}/likes/{id}", h.ReplaceLike},
		{"DELETE", "/api/{format}/likes/{id}", h.DeleteLike},

		{"GET", "/api/{format}/messages", h.ListMessages},
		{"POST", "/api/{format}/messages", h.CreateMessage},
		{"GET", "/api/{format}/messages/{id}", h.GetMessage},
		{"PUT", "/api/{format}/messages/{id}", h.ReplaceMessage},
		{"DELETE", "/api/{format}/messages/{id}", h.DeleteMessage},

		{"GET", "/api/{format}/webhooks", h.ListWebhooks},
		{"POST", "/api/{format}/webhooks", h.CreateWebhook},
		{"GET", "/api/{format}/webhooks/{id}", h.GetWebhook},
		{"PUT", "/api/{format}/webhooks/{id}", h.ReplaceWebhook},
		{"DELETE", "/api/{format}/webhooks/{id}", h.DeleteWebhook},
		{"POST", "/api/{format}/webhooks/{id}/ping", h.PingWebhook},
		{"GET", "/api/{format}/webhooks/{id}/deliveries", h.ListWebhookDeliveries},
	}

	for _, d := range data {
		// Failure and latency simulation (delay, status, fail_rate, retry_after).
		wrapped := handler.Simulate(d.handler, nil)
		// Open route, no credentials needed.
		mux.HandleFunc(d.method+" "+d.path, wrapped)
		// Same route behind a Bearer token or API key check. Auth runs first,
		// so a missing credential is a 401 before any simulated failure.
		mux.HandleFunc(d.method+" /secure"+d.path, handler.RequireAuth(wrapped))
	}
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}
