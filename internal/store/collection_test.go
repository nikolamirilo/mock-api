package store

import (
	"errors"
	"testing"
)

func TestCollectionGet(t *testing.T) {
	c := newCollection([]string{"a", "bb", "ccc"}, func(s string) int { return len(s) }, nil, nil)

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

func assertUniqueIDs[T any](t *testing.T, name string, c *Collection[T]) {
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

type item struct {
	ID   int
	Name string
}

func newItems() *Collection[item] {
	return newCollection([]item{{1, "a"}, {2, "b"}},
		func(i item) int { return i.ID },
		func(i item, id int) item { i.ID = id; return i },
		func(a, b item) string {
			if a.Name == b.Name {
				return "name " + b.Name + " is taken"
			}
			return ""
		})
}

func TestCollectionCreate(t *testing.T) {
	c := newItems()

	got, err := c.Create(item{Name: "c"})
	if err != nil || got.ID != 3 {
		t.Fatalf("Create = %+v, %v; want id 3", got, err)
	}
	if _, err := c.Create(item{ID: 2, Name: "x"}); !errors.Is(err, ErrConflict) {
		t.Errorf("Create with taken id: err = %v; want ErrConflict", err)
	}
	if _, err := c.Create(item{Name: "a"}); !errors.Is(err, ErrConflict) {
		t.Errorf("Create with taken name: err = %v; want ErrConflict", err)
	}
	if got, _ := c.Create(item{ID: 10, Name: "j"}); got.ID != 10 {
		t.Errorf("Create with free id: id = %d; want 10", got.ID)
	}
	if got, _ := c.Create(item{Name: "k"}); got.ID != 11 {
		t.Errorf("Create after explicit id: id = %d; want 11", got.ID)
	}
}

func TestCollectionReplace(t *testing.T) {
	c := newItems()

	got, err := c.Replace(1, func(old item) item { return item{ID: 99, Name: old.Name + "!"} })
	if err != nil || got != (item{1, "a!"}) {
		t.Errorf("Replace = %+v, %v; want {1 a!}", got, err)
	}
	if _, err := c.Replace(1, func(item) item { return item{Name: "b"} }); !errors.Is(err, ErrConflict) {
		t.Errorf("Replace with taken name: err = %v; want ErrConflict", err)
	}
	if _, err := c.Replace(1, func(item) item { return item{Name: "a!"} }); err != nil {
		t.Errorf("Replace keeping own name: err = %v; want nil", err)
	}
	if _, err := c.Replace(7, func(i item) item { return i }); !errors.Is(err, ErrNotFound) {
		t.Errorf("Replace missing: err = %v; want ErrNotFound", err)
	}
}

func TestCollectionDelete(t *testing.T) {
	c := newItems()

	if got, err := c.Delete(1); err != nil || got.Name != "a" {
		t.Errorf("Delete = %+v, %v", got, err)
	}
	if _, err := c.Get(1); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get after Delete: err = %v; want ErrNotFound", err)
	}
	if _, err := c.Delete(1); !errors.Is(err, ErrNotFound) {
		t.Errorf("second Delete: err = %v; want ErrNotFound", err)
	}
	if got, _ := c.Create(item{Name: "c"}); got.ID != 3 {
		t.Errorf("Create after Delete reused id %d; want 3", got.ID)
	}
}

func TestNewReturnsIndependentStores(t *testing.T) {
	a, b := New(), New()
	if _, err := a.Users.Delete(1); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Users.Get(1); err != nil {
		t.Errorf("deleting from one store changed another: %v", err)
	}
}
