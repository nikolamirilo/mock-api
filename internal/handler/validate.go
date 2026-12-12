package handler

import (
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/nikolamirilo/mock-api/internal/model"
	"github.com/nikolamirilo/mock-api/internal/webhook"
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._]{3,30}$`)

const maxTextLength = 500

func (h *Handler) validateUser(u model.User) []string {
	var errs []string
	switch {
	case u.Username == "":
		errs = append(errs, "username is required")
	case !usernamePattern.MatchString(u.Username):
		errs = append(errs, "username must be 3-30 letters, digits, dots or underscores")
	}
	errs = requireText(errs, "name", u.Name)
	if u.Email == "" {
		errs = append(errs, "email is required")
	} else if addr, err := mail.ParseAddress(u.Email); err != nil || addr.Address != u.Email {
		errs = append(errs, "email must be a valid email address")
	}
	errs = nonNegative(errs, "followers", u.Followers)
	return errs
}

func (h *Handler) validatePost(p model.Post) []string {
	var errs []string
	errs = h.requireUser(errs, "userId", p.UserID)
	errs = requireText(errs, "content", p.Content)
	errs = nonNegative(errs, "likeCount", p.LikeCount)
	errs = nonNegative(errs, "commentCount", p.CommentCount)
	return errs
}

func (h *Handler) validateComment(c model.Comment) []string {
	var errs []string
	errs = h.requirePost(errs, "postId", c.PostID)
	errs = h.requireUser(errs, "userId", c.UserID)
	errs = requireText(errs, "body", c.Body)
	errs = nonNegative(errs, "likeCount", c.LikeCount)
	return errs
}

func (h *Handler) validateLike(l model.Like) []string {
	var errs []string
	errs = h.requirePost(errs, "postId", l.PostID)
	errs = h.requireUser(errs, "userId", l.UserID)
	return errs
}

func (h *Handler) validateMessage(m model.Message) []string {
	var errs []string
	errs = h.requireUser(errs, "senderId", m.SenderID)
	errs = h.requireUser(errs, "recipientId", m.RecipientID)
	if m.SenderID != 0 && m.SenderID == m.RecipientID {
		errs = append(errs, "senderId and recipientId must be different users")
	}
	errs = requireText(errs, "body", m.Body)
	return errs
}

func validateWebhook(w model.Webhook) []string {
	var errs []string
	if w.URL == "" {
		errs = append(errs, "url is required")
	} else if u, err := url.Parse(w.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs = append(errs, "url must be an absolute http or https URL")
	}
	for _, e := range w.Events {
		if !slices.Contains(webhookEventFilters, e) {
			errs = append(errs, fmt.Sprintf("unknown event %q, use one of: %s", e, strings.Join(webhookEventFilters, ", ")))
		}
	}
	return errs
}

// webhookEventFilters lists every value accepted in a webhook's events list.
var webhookEventFilters = func() []string {
	filters := []string{"*", "ping"}
	for _, r := range []string{"user", "post", "comment", "like", "message"} {
		filters = append(filters, r+".*", r+".created", r+".updated", r+".deleted")
	}
	return filters
}()

func (h *Handler) requireUser(errs []string, field string, id int) []string {
	return requireRef(errs, field, "user", id, func(id int) error { _, err := h.store.Users.Get(id); return err })
}

func (h *Handler) requirePost(errs []string, field string, id int) []string {
	return requireRef(errs, field, "post", id, func(id int) error { _, err := h.store.Posts.Get(id); return err })
}

func requireRef(errs []string, field, name string, id int, get func(int) error) []string {
	if id == 0 {
		return append(errs, field+" is required")
	}
	if get(id) != nil {
		return append(errs, fmt.Sprintf("%s %d does not exist", name, id))
	}
	return errs
}

func requireText(errs []string, field, value string) []string {
	switch {
	case strings.TrimSpace(value) == "":
		return append(errs, field+" is required")
	case len([]rune(value)) > maxTextLength:
		return append(errs, fmt.Sprintf("%s must be at most %d characters", field, maxTextLength))
	}
	return errs
}

func nonNegative(errs []string, field string, value int) []string {
	if value < 0 {
		return append(errs, field+" must not be negative")
	}
	return errs
}

// The prepare functions fill server-managed timestamps: createdAt (or sentAt) is kept from
// the stored item on update, and defaults to now on create.

func prepareUser(u model.User, old *model.User, now time.Time) model.User {
	u.CreatedAt = stamp(u.CreatedAt, old, func(o model.User) time.Time { return o.CreatedAt }, now)
	return u
}

func preparePost(p model.Post, old *model.Post, now time.Time) model.Post {
	p.CreatedAt = stamp(p.CreatedAt, old, func(o model.Post) time.Time { return o.CreatedAt }, now)
	if p.Tags == nil {
		p.Tags = []string{}
	}
	return p
}

func prepareComment(c model.Comment, old *model.Comment, now time.Time) model.Comment {
	c.CreatedAt = stamp(c.CreatedAt, old, func(o model.Comment) time.Time { return o.CreatedAt }, now)
	return c
}

func prepareLike(l model.Like, old *model.Like, now time.Time) model.Like {
	l.CreatedAt = stamp(l.CreatedAt, old, func(o model.Like) time.Time { return o.CreatedAt }, now)
	return l
}

func prepareMessage(m model.Message, old *model.Message, now time.Time) model.Message {
	m.SentAt = stamp(m.SentAt, old, func(o model.Message) time.Time { return o.SentAt }, now)
	return m
}

func prepareWebhook(w model.Webhook, old *model.Webhook, now time.Time) model.Webhook {
	w.CreatedAt = stamp(w.CreatedAt, old, func(o model.Webhook) time.Time { return o.CreatedAt }, now)
	if w.Secret == "" {
		if old != nil {
			w.Secret = old.Secret
		} else {
			w.Secret = webhook.NewSecret()
		}
	}
	if w.Events == nil {
		w.Events = []string{}
	}
	return w
}

func stamp[T any](given time.Time, old *T, get func(T) time.Time, now time.Time) time.Time {
	if old != nil {
		return get(*old)
	}
	if given.IsZero() {
		return now
	}
	return given.UTC()
}
