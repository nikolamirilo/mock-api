package store

import (
	"errors"
	"slices"
)

var ErrNotFound = errors.New("not found")

type Collection[T any] struct {
	items []T
	id    func(T) int
}

func newCollection[T any](items []T, id func(T) int) Collection[T] {
	return Collection[T]{items: items, id: id}
}

func (c Collection[T]) All() []T {
	return c.items
}

func (c Collection[T]) Get(id int) (T, error) {
	i := slices.IndexFunc(c.items, func(item T) bool { return c.id(item) == id })
	if i == -1 {
		var zero T
		return zero, ErrNotFound
	}
	return c.items[i], nil
}

// ID returns the ID of an item in the collection.
func (c Collection[T]) ID(item T) int {
	return c.id(item)
}
