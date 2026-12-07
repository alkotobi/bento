// Package project owns project management: the [Project] value and a [Store]
// that creates, lists, and fetches them. The in-memory implementation is the
// Phase 1 source of truth; a persistent backing store is a later swap.
package project

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"

	"bento/core/apperr"
)

// Clock supplies timestamps so creation time is injectable and deterministic.
type Clock interface {
	// Now returns the current time.
	Now() time.Time
}

// FixedClock is a Clock returning a single fixed time, for tests.
type FixedClock struct{ T time.Time }

// Now returns T.
func (c FixedClock) Now() time.Time { return c.T }

// Project is a named, timestamped application container.
type Project struct {
	// ID is the store-assigned identifier ("p1", "p2", ...).
	ID string
	// Name is the user-supplied project name.
	Name string
	// CreatedAt is the creation timestamp from the store's clock.
	CreatedAt time.Time
}

// Store creates, lists, and fetches projects.
type Store interface {
	// Create validates name, assigns the next id and timestamp, and stores it.
	Create(ctx context.Context, name string) (Project, error)
	// Get returns the project with id or [apperr.ErrNotFound].
	Get(ctx context.Context, id string) (Project, error)
	// List returns all projects in creation order.
	List(ctx context.Context) ([]Project, error)
}

// memoryStore is the Phase 1 [Store]. It is safe for concurrent use.
type memoryStore struct {
	mu    sync.Mutex
	items []Project
	clock Clock
	seq   int
}

// NewMemoryStore returns an empty in-memory [Store] using clock for timestamps.
func NewMemoryStore(clock Clock) Store {
	return &memoryStore{clock: clock}
}

// Create validates name, assigns the next sequential id and the clock's time, and
// stores the project.
func (s *memoryStore) Create(_ context.Context, name string) (Project, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Project{}, apperr.Wrap(apperr.ErrInvalidRequest, "empty project name", nil)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	p := Project{
		ID:        "p" + strconv.Itoa(s.seq),
		Name:      name,
		CreatedAt: s.clock.Now(),
	}
	s.items = append(s.items, p)
	return p, nil
}

// Get returns the project with id or [apperr.ErrNotFound].
func (s *memoryStore) Get(_ context.Context, id string) (Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.items {
		if p.ID == id {
			return p, nil
		}
	}
	return Project{}, apperr.Wrap(apperr.ErrNotFound, "project not found", nil)
}

// List returns a copy of all projects in creation order.
func (s *memoryStore) List(_ context.Context) ([]Project, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Project, len(s.items))
	copy(out, s.items)
	return out, nil
}
