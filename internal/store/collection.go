package store

import (
	"errors"
	"fmt"
	"slices"
	"sync"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
)

// ConflictError explains why a write was rejected. It matches ErrConflict with errors.Is.
type ConflictError struct {
	Reason string
}

func (e *ConflictError) Error() string { return e.Reason }

func (e *ConflictError) Is(target error) bool { return target == ErrConflict }

// Collection is a concurrency-safe, in-memory list of items keyed by an integer ID.
type Collection[T any] struct {
	mu     sync.RWMutex
	items  []T
	nextID int

	id    func(T) int
	setID func(T, int) T
	// conflict reports why b cannot be stored next to a, or "" when they can coexist.
	conflict func(a, b T) string
}

func newCollection[T any](items []T, id func(T) int, setID func(T, int) T, conflict func(a, b T) string) *Collection[T] {
	c := &Collection[T]{items: items, id: id, setID: setID, conflict: conflict, nextID: 1}
	for _, item := range items {
		c.nextID = max(c.nextID, id(item)+1)
	}
	return c
}

// ID returns the ID of item.
func (c *Collection[T]) ID(item T) int {
	return c.id(item)
}

func (c *Collection[T]) All() []T {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return slices.Clone(c.items)
}

func (c *Collection[T]) Get(id int) (T, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	i := c.index(id)
	if i == -1 {
		var zero T
		return zero, ErrNotFound
	}
	return c.items[i], nil
}

// Create stores item. An item with ID 0 gets the next free ID; an item with an ID that is
// already taken, or that conflicts with a stored item, is rejected with a *ConflictError.
func (c *Collection[T]) Create(item T) (T, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	id := c.id(item)
	if id == 0 {
		id = c.nextID
		item = c.setID(item, id)
	} else if c.index(id) != -1 {
		var zero T
		return zero, &ConflictError{Reason: fmt.Sprintf("id %d already exists", id)}
	}
	if err := c.checkConflicts(item, -1); err != nil {
		var zero T
		return zero, err
	}
	c.items = append(c.items, item)
	c.nextID = max(c.nextID, id+1)
	return item, nil
}

// Replace swaps the item with the given ID for the result of build, which receives the
// stored item. The ID of the new item is forced to id.
func (c *Collection[T]) Replace(id int, build func(old T) T) (T, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var zero T
	i := c.index(id)
	if i == -1 {
		return zero, ErrNotFound
	}
	item := c.setID(build(c.items[i]), id)
	if err := c.checkConflicts(item, i); err != nil {
		return zero, err
	}
	c.items[i] = item
	return item, nil
}

// Delete removes the item with the given ID and returns it.
func (c *Collection[T]) Delete(id int) (T, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	i := c.index(id)
	if i == -1 {
		var zero T
		return zero, ErrNotFound
	}
	item := c.items[i]
	c.items = slices.Delete(c.items, i, i+1)
	return item, nil
}

func (c *Collection[T]) index(id int) int {
	return slices.IndexFunc(c.items, func(item T) bool { return c.id(item) == id })
}

func (c *Collection[T]) checkConflicts(item T, skip int) error {
	if c.conflict == nil {
		return nil
	}
	for i, existing := range c.items {
		if i == skip {
			continue
		}
		if reason := c.conflict(existing, item); reason != "" {
			return &ConflictError{Reason: reason}
		}
	}
	return nil
}
