package project

import (
	"context"
	"strings"

	"bento/core/apperr"
	"bento/internal/layout"
)

type projectLayoutStore struct {
	m        *Manager
	registry *layout.Registry
}

func (s *projectLayoutStore) Save(_ context.Context, id string, doc layout.Layout) (layout.Saved, error) {
	doc = doc.Upgraded()
	reg := s.registry
	if reg == nil {
		reg = layout.NewDefaultRegistry()
	}
	if issues := layout.Validate(doc, reg); len(issues) > 0 {
		return layout.Saved{}, apperr.Wrap(apperr.ErrInvalidRequest, "invalid layout: "+layout.IssueSummary(issues), nil)
	}
	id = strings.TrimSpace(id)
	s.m.mu.Lock()
	defer s.m.mu.Unlock()
	ap, err := s.m.activeWritable()
	if err != nil {
		return layout.Saved{}, err
	}
	if id == "" {
		id = ap.doc.nextLayoutID()
	}
	saved := layout.Saved{ID: id, Name: doc.Name, Layout: doc}
	if idx := ap.doc.layoutIndex(id); idx >= 0 {
		ap.doc.Layouts[idx] = saved
	} else {
		ap.doc.Layouts = append(ap.doc.Layouts, saved)
	}
	ap.dirty = true
	return saved, nil
}

func (s *projectLayoutStore) Get(_ context.Context, id string) (layout.Saved, error) {
	s.m.mu.Lock()
	defer s.m.mu.Unlock()
	ap, err := s.m.activeReadable()
	if err != nil {
		return layout.Saved{}, err
	}
	idx := ap.doc.layoutIndex(id)
	if idx < 0 {
		return layout.Saved{}, apperr.Wrap(apperr.ErrNotFound, "layout not found: "+id, nil)
	}
	return ap.doc.Layouts[idx], nil
}

func (s *projectLayoutStore) List(_ context.Context) ([]layout.Saved, error) {
	s.m.mu.Lock()
	defer s.m.mu.Unlock()
	ap, err := s.m.activeReadable()
	if err != nil {
		return nil, err
	}
	out := make([]layout.Saved, len(ap.doc.Layouts))
	copy(out, ap.doc.Layouts)
	return out, nil
}

func (s *projectLayoutStore) Delete(_ context.Context, id string) error {
	s.m.mu.Lock()
	defer s.m.mu.Unlock()
	ap, err := s.m.activeWritable()
	if err != nil {
		return err
	}
	idx := ap.doc.layoutIndex(id)
	if idx < 0 {
		return apperr.Wrap(apperr.ErrNotFound, "layout not found: "+id, nil)
	}
	ap.doc.Layouts = append(ap.doc.Layouts[:idx], ap.doc.Layouts[idx+1:]...)
	ap.dirty = true
	return nil
}

func (m *Manager) activeReadable() (*activeProject, error) {
	if m.active == nil {
		return nil, apperr.Wrap(apperr.ErrNotFound, "no active project", nil)
	}
	return m.active, nil
}

func (m *Manager) activeWritable() (*activeProject, error) {
	ap, err := m.activeReadable()
	if err != nil {
		return nil, err
	}
	if ap.readOnly {
		return nil, apperr.Wrap(apperr.ErrReadOnly, "project is read-only", nil)
	}
	return ap, nil
}
