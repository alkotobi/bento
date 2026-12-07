package project

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"bento/core/apperr"
	"bento/internal/layout"
)

// Manager owns the single active project and its bundle lifecycle.
type Manager struct {
	mu     sync.Mutex
	clock  Clock
	active *activeProject
}

type activeProject struct {
	path     string
	doc      Document
	media    map[string][]byte
	readOnly bool
	lockFile *os.File
	dirty    bool
}

// NewManager creates a project manager with an active in-memory project. The
// seed project starts clean so the first create/open/close does not prompt; a
// project the user actually creates or edits is marked dirty.
func NewManager(clock Clock) *Manager {
	if clock == nil {
		clock = FixedClock{T: time.Now().UTC()}
	}
	m := &Manager{clock: clock}
	m.active = &activeProject{doc: newDocument("Untitled", clock.Now()), media: map[string][]byte{}, dirty: false}
	return m
}

// Status returns the active project info or not-found when none is active.
func (m *Manager) Status(_ context.Context) (Info, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return Info{}, apperr.Wrap(apperr.ErrNotFound, "no active project", nil)
	}
	return m.active.info(), nil
}

// Create starts a new unsaved in-memory active project.
func (m *Manager) Create(ctx context.Context, name string) (Info, error) {
	return m.CreateForce(ctx, name, true)
}

// CreateForce starts a new unsaved project; when force is false and the active project has unsaved changes it returns ErrUnsavedChanges.
func (m *Manager) CreateForce(_ context.Context, name string, force bool) (Info, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Info{}, apperr.Wrap(apperr.ErrInvalidRequest, "empty project name", nil)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.confirmReplaceLocked(force); err != nil {
		return Info{}, err
	}
	if err := m.closeLocked(); err != nil {
		return Info{}, err
	}
	doc := newDocument(name, m.clock.Now())
	m.active = &activeProject{doc: doc, media: map[string][]byte{}, dirty: true}
	return m.active.info(), nil
}

// Open loads a bundle and makes it the active project. A locked bundle opens read-only.
func (m *Manager) Open(ctx context.Context, path string) (Info, error) {
	return m.OpenForce(ctx, path, true)
}

// OpenForce loads a bundle and makes it active; when force is false and active project is dirty it errors.
func (m *Manager) OpenForce(_ context.Context, path string, force bool) (Info, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return Info{}, apperr.Wrap(apperr.ErrInvalidRequest, "project path is required", nil)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return Info{}, apperr.Wrap(apperr.ErrInvalidRequest, "invalid project path", err)
	}
	b, err := loadBundle(abs)
	if err != nil {
		return Info{}, err
	}
	// migrate in memory
	migratedFrom := b.doc.FormatVersion
	if err := Migrate(&b.doc); err != nil {
		return Info{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.confirmReplaceLocked(force); err != nil {
		return Info{}, err
	}
	if err := m.closeLocked(); err != nil {
		return Info{}, err
	}
	lock, readOnly, err := acquireLock(abs)
	if err != nil {
		return Info{}, err
	}
	ap := &activeProject{path: abs, doc: b.doc, media: b.media, readOnly: readOnly, lockFile: lock}
	// migrated docs become dirty so next save persists migration and can create .bak.
	ap.dirty = migratedFrom != b.doc.FormatVersion
	m.active = ap
	return ap.info(), nil
}

// Save writes the active project to its current path.
func (m *Manager) Save(_ context.Context) (Info, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return Info{}, apperr.Wrap(apperr.ErrNotFound, "no active project", nil)
	}
	if m.active.readOnly {
		return Info{}, apperr.Wrap(apperr.ErrReadOnly, "project is read-only", nil)
	}
	if m.active.path == "" {
		return Info{}, apperr.Wrap(apperr.ErrInvalidRequest, "project has no path; use save-as", nil)
	}
	if err := m.saveActiveLocked(m.active.path); err != nil {
		return Info{}, err
	}
	return m.active.info(), nil
}

// SaveAs writes the active project to path and adopts it.
func (m *Manager) SaveAs(_ context.Context, path string) (Info, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return Info{}, apperr.Wrap(apperr.ErrInvalidRequest, "project path is required", nil)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return Info{}, apperr.Wrap(apperr.ErrInvalidRequest, "invalid project path", err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active == nil {
		return Info{}, apperr.Wrap(apperr.ErrNotFound, "no active project", nil)
	}
	if m.active.readOnly {
		return Info{}, apperr.Wrap(apperr.ErrReadOnly, "project is read-only", nil)
	}
	// moving to a new path needs a lock on the destination
	if abs != m.active.path {
		lock, readOnly, err := acquireLock(abs)
		if err != nil {
			return Info{}, err
		}
		if readOnly {
			releaseLock(lock)
			return Info{}, apperr.Wrap(apperr.ErrReadOnly, "target project is read-only", nil)
		}
		// release old lock after acquiring new
		releaseLock(m.active.lockFile)
		m.active.lockFile = lock
		m.active.path = abs
		m.active.readOnly = false
	}
	if err := m.saveActiveLocked(abs); err != nil {
		return Info{}, err
	}
	return m.active.info(), nil
}

// Close releases the active project and its lock.
func (m *Manager) Close(ctx context.Context) error {
	return m.CloseForce(ctx, true)
}

// CloseForce releases the active project; when force is false and dirty it errors.
func (m *Manager) CloseForce(_ context.Context, force bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.confirmReplaceLocked(force); err != nil {
		return err
	}
	return m.closeLocked()
}

func (m *Manager) closeLocked() error {
	if m.active == nil {
		return nil
	}
	releaseLock(m.active.lockFile)
	m.active = nil
	return nil
}

func (m *Manager) confirmReplaceLocked(force bool) error {
	if m.active == nil || !m.active.dirty || force {
		return nil
	}
	return apperr.Wrap(apperr.ErrUnsavedChanges, "active project has unsaved changes", nil)
}

func (m *Manager) saveActiveLocked(path string) error {
	now := m.clock.Now().UTC().Format(time.RFC3339)
	m.active.doc.UpdatedAt = now
	if m.active.doc.CreatedAt == "" {
		m.active.doc.CreatedAt = now
	}
	m.active.doc.FormatVersion = CurrentFormatVersion
	if err := m.active.doc.validate(); err != nil {
		return err
	}
	b := bundle{doc: m.active.doc, media: copyMedia(m.active.media)}
	// first save of a migrated-on-open project keeps .bak of original if present.
	if err := maybeBackup(path, b.doc); err != nil {
		return err
	}
	if err := writeBundle(path, b); err != nil {
		return err
	}
	m.active.path = path
	m.active.dirty = false
	return nil
}

func maybeBackup(path string, doc Document) error {
	// Keep .bak only when replacing an existing file whose on-disk version differs.
	orig, err := loadBundle(path)
	if err != nil {
		if apperr.Is(err, apperr.ErrNotFound) {
			return nil
		}
		return nil // don't block save on unreadable backup source beyond load errors already surfaced on open
	}
	if orig.doc.FormatVersion == doc.FormatVersion {
		return nil
	}
	bak := path + ".bak"
	data, err := os.ReadFile(path)
	if err != nil {
		return apperr.Wrap(apperr.ErrInternal, "read project for backup", err)
	}
	if err := os.WriteFile(bak, data, 0o644); err != nil {
		return apperr.Wrap(apperr.ErrInternal, "write project backup", err)
	}
	return nil
}

func copyMedia(src map[string][]byte) map[string][]byte {
	out := make(map[string][]byte, len(src))
	for k, v := range src {
		cp := make([]byte, len(v))
		copy(cp, v)
		out[k] = cp
	}
	return out
}

func (a *activeProject) info() Info {
	id := a.path
	if id == "" {
		id = "active"
	}
	return Info{
		ID:            id,
		Name:          a.doc.Name,
		Path:          a.path,
		FormatVersion: a.doc.FormatVersion,
		ReadOnly:      a.readOnly,
		Dirty:         a.dirty,
		Layouts:       len(a.doc.Layouts),
		Assets:        len(a.doc.Assets),
		Connections:   len(a.doc.Connections),
		CreatedAt:     a.doc.CreatedAt,
	}
}

// LayoutStore returns a layout.Store backed by the active project.
func (m *Manager) LayoutStore(registry *layout.Registry) layout.Store {
	return &projectLayoutStore{m: m, registry: registry}
}
