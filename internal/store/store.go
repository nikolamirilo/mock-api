// Package store holds the in-memory dummy data served by the API.
package store

import (
	"time"

	"github.com/nikolamirilo/mock-api/internal/model"
)

type Store struct {
	Users    Collection[model.User]
	Posts    Collection[model.Post]
	Comments Collection[model.Comment]
	Likes    Collection[model.Like]
	Messages Collection[model.Message]
}

func New() *Store {
	return &Store{
		Users:    newCollection(seedUsers(), func(u model.User) int { return u.ID }),
		Posts:    newCollection(seedPosts(), func(p model.Post) int { return p.ID }),
		Comments: newCollection(seedComments(), func(c model.Comment) int { return c.ID }),
		Likes:    newCollection(seedLikes(), func(l model.Like) int { return l.ID }),
		Messages: newCollection(seedMessages(), func(m model.Message) int { return m.ID }),
	}
}

func timestamp(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
}
