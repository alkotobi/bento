package database

import (
	"context"
	"sort"
	"sync"

	"bento/core/apperr"
)

// TxFunc runs a unit of work inside a transaction.
type TxFunc func(ctx context.Context, tx Connection) error

// Connection is an open handle to one database. Every method takes a context and
// returns a typed [apperr]-wrapped error. A connection is a [TxFunc] scope:
// inside a transaction, the same methods operate on the transactional view.
type Connection interface {
	// Ping verifies the connection is alive.
	Ping(ctx context.Context) error
	// Capabilities declares the features this connection supports.
	Capabilities() Capabilities
	// Schema returns the structural snapshot.
	Schema(ctx context.Context) (Schema, error)
	// ListRecords reads a filtered, sorted, paged slice of one table.
	ListRecords(ctx context.Context, q QuerySpec) (ResultSet, error)
	// InsertRecord stores a new row and returns the stored record (with any
	// generated values).
	InsertRecord(ctx context.Context, table string, fields []Field) (Record, error)
	// UpdateRecord mutates the row identified by key with changes and returns the
	// number of rows affected.
	UpdateRecord(ctx context.Context, table string, key, changes []Field) (int, error)
	// DeleteRecord removes the row identified by key and returns rows affected.
	DeleteRecord(ctx context.Context, table string, key []Field) (int, error)
	// Tx runs fn on a transactional view, committing on success and rolling back
	// on error or panic.
	Tx(ctx context.Context, fn TxFunc) error
	// Close releases the connection.
	Close() error
}

// Provider opens [Connection]s for one engine.
type Provider interface {
	// Name is the registry key for this engine (e.g. "sqlite").
	Name() string
	// Capabilities is the engine's static capability set.
	Capabilities() Capabilities
	// Open returns a new connection.
	Open(ctx context.Context, cfg Config) (Connection, error)
	// Close releases any provider-wide resources.
	Close() error
}

// Registry maps engine names to providers.
type Registry struct {
	mu sync.RWMutex
	m  map[string]Provider
}

// NewRegistry returns an empty [Registry].
func NewRegistry() *Registry {
	return &Registry{m: map[string]Provider{}}
}

// Register adds a provider under its name, rejecting empty or duplicate names.
func (r *Registry) Register(p Provider) error {
	if p == nil {
		return apperr.Wrap(apperr.ErrInvalidRequest, "nil provider", nil)
	}
	name := p.Name()
	if name == "" {
		return apperr.Wrap(apperr.ErrInvalidRequest, "empty provider name", nil)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.m[name]; ok {
		return apperr.Wrap(apperr.ErrInvalidRequest, "duplicate provider: "+name, nil)
	}
	r.m[name] = p
	return nil
}

// Engine is a registered provider's name and static capabilities, suitable for
// discovery by clients that must adapt to engine differences.
type Engine struct {
	// Name is the registry key clients pass to connect.
	Name string `json:"name"`
	// Capabilities is the engine's feature set.
	Capabilities Capabilities `json:"capabilities"`
}

// Engines returns the registered engines sorted by name. The result is a
// snapshot, safe to use after later registrations.
func (r *Registry) Engines() []Engine {
	r.mu.RLock()
	defer r.mu.RUnlock()
	engines := make([]Engine, 0, len(r.m))
	for name, provider := range r.m {
		engines = append(engines, Engine{Name: name, Capabilities: provider.Capabilities()})
	}
	sort.Slice(engines, func(i, j int) bool { return engines[i].Name < engines[j].Name })
	return engines
}

// Get returns the provider registered under name, or [apperr.ErrNotFound].
func (r *Registry) Get(name string) (Provider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.m[name]
	if !ok {
		return nil, apperr.Wrap(apperr.ErrNotFound, "unknown provider: "+name, nil)
	}
	return p, nil
}

// enforceWriteGate reports the error to return when an external connection
// attempts a write without opt-in. Providers call this at each write path.
func enforceWriteGate(cfg Config) error {
	if cfg.Mode == External && !cfg.AllowWrites {
		return apperr.Wrap(apperr.ErrPermission, "external connection is read-only", nil)
	}
	return nil
}
