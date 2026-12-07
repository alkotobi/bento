package layout

import (
	"context"
	"strconv"
	"strings"
	"sync"

	"bento/core/apperr"
)

// Saved is a stored layout document with its store-assigned identifier and
// display name. The embedded Layout is returned verbatim so the designer and the
// renderer share one representation (ADR-016).
type Saved struct {
	// ID is the store-assigned identifier ("l1", "l2", ...) or a caller-supplied
	// one used to overwrite an existing layout.
	ID string `json:"id"`
	// Name mirrors Layout.Name so listings avoid decoding the full document.
	Name string `json:"name,omitempty"`
	// Layout is the validated layout document.
	Layout Layout `json:"layout"`
}

// Store persists validated layouts by id. Save validates against the component
// registry so only renderable documents are stored. The in-memory implementation
// is the Phase 5 source of truth; a durable, project-scoped backing store is a
// later swap behind this interface (ADR-016, ADR-009).
type Store interface {
	// Save validates doc, stores it under id (assigning a new id when id is
	// empty or blank), and returns the stored record. An existing id is
	// overwritten. An invalid document returns an [apperr.ErrInvalidRequest].
	Save(ctx context.Context, id string, doc Layout) (Saved, error)
	// Get returns the saved layout with id or [apperr.ErrNotFound].
	Get(ctx context.Context, id string) (Saved, error)
	// List returns all saved layouts in insertion order.
	List(ctx context.Context) ([]Saved, error)
	// Delete removes the saved layout with id or returns [apperr.ErrNotFound].
	Delete(ctx context.Context, id string) error
}

// memoryStore is the in-memory [Store]. It is safe for concurrent use.
type memoryStore struct {
	mu       sync.Mutex
	registry *Registry
	items    []Saved
	index    map[string]int
	seq      int
}

// NewMemoryStore returns an empty in-memory [Store] that validates saved layouts
// against registry. A nil registry falls back to [NewDefaultRegistry].
func NewMemoryStore(registry *Registry) Store {
	if registry == nil {
		registry = NewDefaultRegistry()
	}
	return &memoryStore{registry: registry, index: map[string]int{}}
}

// Save validates doc, assigns an id when none is supplied, and stores the
// record, overwriting any existing layout with the same id.
func (s *memoryStore) Save(_ context.Context, id string, doc Layout) (Saved, error) {
	doc = doc.Upgraded()
	if issues := Validate(doc, s.registry); len(issues) > 0 {
		return Saved{}, apperr.Wrap(apperr.ErrInvalidRequest, "invalid layout: "+IssueSummary(issues), nil)
	}
	id = strings.TrimSpace(id)

	s.mu.Lock()
	defer s.mu.Unlock()

	if id == "" {
		id = s.nextID()
	}
	saved := Saved{ID: id, Name: doc.Name, Layout: doc}
	if at, exists := s.index[id]; exists {
		s.items[at] = saved
		return saved, nil
	}
	s.index[id] = len(s.items)
	s.items = append(s.items, saved)
	return saved, nil
}

// Get returns the saved layout with id or [apperr.ErrNotFound].
func (s *memoryStore) Get(_ context.Context, id string) (Saved, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if at, ok := s.index[id]; ok {
		return s.items[at], nil
	}
	return Saved{}, apperr.Wrap(apperr.ErrNotFound, "layout not found: "+id, nil)
}

// List returns a copy of all saved layouts in insertion order.
func (s *memoryStore) List(_ context.Context) ([]Saved, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Saved, len(s.items))
	copy(out, s.items)
	return out, nil
}

// Delete removes the saved layout with id or returns [apperr.ErrNotFound].
func (s *memoryStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	at, ok := s.index[id]
	if !ok {
		return apperr.Wrap(apperr.ErrNotFound, "layout not found: "+id, nil)
	}
	s.items = append(s.items[:at], s.items[at+1:]...)
	delete(s.index, id)
	for i := at; i < len(s.items); i++ {
		s.index[s.items[i].ID] = i
	}
	return nil
}

// nextID returns the next unused sequential id. Callers must hold s.mu.
func (s *memoryStore) nextID() string {
	for {
		s.seq++
		id := "l" + strconv.Itoa(s.seq)
		if _, exists := s.index[id]; !exists {
			return id
		}
	}
}
