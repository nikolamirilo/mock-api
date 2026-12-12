// Package store holds the in-memory dummy data served by the API.
package store

import (
	"fmt"
	"strings"
	"time"

	"github.com/nikolamirilo/mock-api/internal/model"
)

type Store struct {
	Users    *Collection[model.User]
	Posts    *Collection[model.Post]
	Comments *Collection[model.Comment]
	Likes    *Collection[model.Like]
	Messages *Collection[model.Message]
	Webhooks *Collection[model.Webhook]
}

// New returns a store filled with the seed data. Every call returns a fresh, independent copy.
func New() *Store {
	return &Store{
		Users: newCollection(seedUsers(),
			func(u model.User) int { return u.ID },
			func(u model.User, id int) model.User { u.ID = id; return u },
			userConflict),
		Posts: newCollection(seedPosts(),
			func(p model.Post) int { return p.ID },
			func(p model.Post, id int) model.Post { p.ID = id; return p },
			nil),
		Comments: newCollection(seedComments(),
			func(c model.Comment) int { return c.ID },
			func(c model.Comment, id int) model.Comment { c.ID = id; return c },
			nil),
		Likes: newCollection(seedLikes(),
			func(l model.Like) int { return l.ID },
			func(l model.Like, id int) model.Like { l.ID = id; return l },
			likeConflict),
		Messages: newCollection(seedMessages(),
			func(m model.Message) int { return m.ID },
			func(m model.Message, id int) model.Message { m.ID = id; return m },
			nil),
		Webhooks: newCollection([]model.Webhook{},
			func(w model.Webhook) int { return w.ID },
			func(w model.Webhook, id int) model.Webhook { w.ID = id; return w },
			nil),
	}
}

func userConflict(a, b model.User) string {
	switch {
	case strings.EqualFold(a.Username, b.Username):
		return fmt.Sprintf("username %q is already taken", b.Username)
	case strings.EqualFold(a.Email, b.Email):
		return fmt.Sprintf("email %q is already taken", b.Email)
	}
	return ""
}

func likeConflict(a, b model.Like) string {
	if a.PostID == b.PostID && a.UserID == b.UserID {
		return fmt.Sprintf("user %d already likes post %d", b.UserID, b.PostID)
	}
	return ""
}

func timestamp(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
}
