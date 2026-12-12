// Package handler implements the HTTP handlers for the mock API resources.
package handler

import (
	"time"

	"github.com/nikolamirilo/mock-api/internal/model"
	"github.com/nikolamirilo/mock-api/internal/store"
	"github.com/nikolamirilo/mock-api/internal/webhook"
)

type Handler struct {
	store *store.Store
	hooks *webhook.Dispatcher
	now   func() time.Time

	users    resource[model.User]
	posts    resource[model.Post]
	comments resource[model.Comment]
	likes    resource[model.Like]
	messages resource[model.Message]
	webhooks resource[model.Webhook]
}

// New returns a Handler. hooks may be nil, in which case no webhook events are sent.
func New(s *store.Store, hooks *webhook.Dispatcher) *Handler {
	h := &Handler{
		store: s,
		hooks: hooks,
		now:   func() time.Time { return time.Now().UTC().Truncate(time.Second) },
	}
	h.users = resource[model.User]{name: "user", plural: "users", items: s.Users, validate: h.validateUser, prepare: prepareUser}
	h.posts = resource[model.Post]{name: "post", plural: "posts", items: s.Posts, validate: h.validatePost, prepare: preparePost}
	h.comments = resource[model.Comment]{name: "comment", plural: "comments", items: s.Comments, validate: h.validateComment, prepare: prepareComment}
	h.likes = resource[model.Like]{name: "like", plural: "likes", items: s.Likes, validate: h.validateLike, prepare: prepareLike}
	h.messages = resource[model.Message]{name: "message", plural: "messages", items: s.Messages, validate: h.validateMessage, prepare: prepareMessage}
	h.webhooks = resource[model.Webhook]{name: "webhook", plural: "webhooks", items: s.Webhooks, validate: validateWebhook, prepare: prepareWebhook, silent: true}
	return h
}

func (h *Handler) publish(event string, data any) {
	if h.hooks != nil {
		h.hooks.Publish(event, data)
	}
}
