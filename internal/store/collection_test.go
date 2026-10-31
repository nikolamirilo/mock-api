package store

import (
	"errors"
	"testing"
)

func TestCollectionGet(t *testing.T) {
	c := newCollection([]string{"a", "bb", "ccc"}, func(s string) int { return len(s) })

	got, err := c.Get(2)
	if err != nil || got != "bb" {
		t.Errorf("Get(2) = %q, %v; want %q, nil", got, err, "bb")
	}

	if _, err := c.Get(9); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get(9) error = %v; want ErrNotFound", err)
	}
}

func TestNewSeedsUniqueIDs(t *testing.T) {
	s := New()
	assertUniqueIDs(t, "users", s.Users)
	assertUniqueIDs(t, "posts", s.Posts)
	assertUniqueIDs(t, "comments", s.Comments)
	assertUniqueIDs(t, "likes", s.Likes)
	assertUniqueIDs(t, "messages", s.Messages)
}

func assertUniqueIDs[T any](t *testing.T, name string, c Collection[T]) {
	t.Helper()
	if len(c.All()) == 0 {
		t.Errorf("%s: no seed data", name)
	}
	seen := make(map[int]bool)
	for _, item := range c.All() {
		id := c.id(item)
		if seen[id] {
			t.Errorf("%s: duplicate id %d", name, id)
		}
		seen[id] = true
	}
}
