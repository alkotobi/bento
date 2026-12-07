package project

import (
	"context"
	"strings"

	"bento/core/apperr"
)

// ListConnections returns the active project's stored non-secret connection
// configs in insertion order. It returns not-found when no project is active.
func (m *Manager) ListConnections(_ context.Context) ([]ConnectionConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ap, err := m.activeReadable()
	if err != nil {
		return nil, err
	}
	out := make([]ConnectionConfig, len(ap.doc.Connections))
	copy(out, ap.doc.Connections)
	return out, nil
}

// GetConnection returns the stored config named name, or not-found when the
// active project has no such connection.
func (m *Manager) GetConnection(_ context.Context, name string) (ConnectionConfig, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return ConnectionConfig{}, apperr.Wrap(apperr.ErrInvalidRequest, "connection name is required", nil)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	ap, err := m.activeReadable()
	if err != nil {
		return ConnectionConfig{}, err
	}
	idx := connectionIndex(ap.doc.Connections, name)
	if idx < 0 {
		return ConnectionConfig{}, apperr.Wrap(apperr.ErrNotFound, "connection not found: "+name, nil)
	}
	return ap.doc.Connections[idx], nil
}

// SaveConnection stores or replaces a non-secret connection config keyed by
// name and marks the project dirty. Only the config shape (name, engine, mode,
// allowWrites, dsnRef) is persisted; the DSN itself is resolved from the keyring
// at connect time and never written to the bundle.
func (m *Manager) SaveConnection(_ context.Context, cfg ConnectionConfig) (ConnectionConfig, error) {
	cfg, err := normalizeConnection(cfg)
	if err != nil {
		return ConnectionConfig{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	ap, err := m.activeWritable()
	if err != nil {
		return ConnectionConfig{}, err
	}
	if idx := connectionIndex(ap.doc.Connections, cfg.Name); idx >= 0 {
		ap.doc.Connections[idx] = cfg
	} else {
		ap.doc.Connections = append(ap.doc.Connections, cfg)
	}
	ap.dirty = true
	return cfg, nil
}

// DeleteConnection removes the config named name and marks the project dirty.
func (m *Manager) DeleteConnection(_ context.Context, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return apperr.Wrap(apperr.ErrInvalidRequest, "connection name is required", nil)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	ap, err := m.activeWritable()
	if err != nil {
		return err
	}
	idx := connectionIndex(ap.doc.Connections, name)
	if idx < 0 {
		return apperr.Wrap(apperr.ErrNotFound, "connection not found: "+name, nil)
	}
	ap.doc.Connections = append(ap.doc.Connections[:idx], ap.doc.Connections[idx+1:]...)
	ap.dirty = true
	return nil
}

func connectionIndex(list []ConnectionConfig, name string) int {
	for i, c := range list {
		if strings.TrimSpace(c.Name) == name {
			return i
		}
	}
	return -1
}

// normalizeConnection trims fields and defaults/validates the mode so stored
// configs are canonical. It rejects empty names/engines and unknown modes.
func normalizeConnection(cfg ConnectionConfig) (ConnectionConfig, error) {
	cfg.Name = strings.TrimSpace(cfg.Name)
	cfg.Engine = strings.TrimSpace(cfg.Engine)
	cfg.DSNRef = strings.TrimSpace(cfg.DSNRef)
	cfg.Mode = strings.ToLower(strings.TrimSpace(cfg.Mode))
	if cfg.Name == "" {
		return ConnectionConfig{}, apperr.Wrap(apperr.ErrInvalidRequest, "connection name is required", nil)
	}
	if cfg.Engine == "" {
		return ConnectionConfig{}, apperr.Wrap(apperr.ErrInvalidRequest, "connection engine is required", nil)
	}
	switch cfg.Mode {
	case "":
		cfg.Mode = "managed"
	case "managed", "external":
	default:
		return ConnectionConfig{}, apperr.Wrap(apperr.ErrInvalidRequest, "unknown database mode: "+cfg.Mode, nil)
	}
	return cfg, nil
}
