package layout

import (
	"context"
	"testing"

	"bento/core/apperr"
)

// validLayout returns a minimal layout that passes validation.
func storeDoc(name string) Layout {
	return Layout{Version: CurrentVersion, Name: name, Components: []Component{
		{ID: "title", Type: "text", Rect: Rect{W: 100, H: 20}},
	}}
}

// TestStoreSaveAssignsSequentialIDs verifies generated ids are stable and the
// name and document are preserved.
func TestStoreSaveAssignsSequentialIDs(t *testing.T) {
	s := NewMemoryStore(nil)
	ctx := context.Background()

	first, err := s.Save(ctx, "", storeDoc("First"))
	if err != nil {
		t.Fatalf("save 1: %v", err)
	}
	second, err := s.Save(ctx, "", storeDoc("Second"))
	if err != nil {
		t.Fatalf("save 2: %v", err)
	}
	if first.ID != "l1" || second.ID != "l2" {
		t.Fatalf("ids = %q, %q; want l1, l2", first.ID, second.ID)
	}
	if first.Name != "First" || second.Name != "Second" {
		t.Fatalf("names = %q, %q", first.Name, second.Name)
	}
	if first.Layout.Components[0].ID != "title" {
		t.Fatalf("layout not stored: %+v", first.Layout)
	}
}

// TestStoreSaveRejectsInvalid verifies an invalid document is not stored and is
// reported as an invalid request.
func TestStoreSaveRejectsInvalid(t *testing.T) {
	s := NewMemoryStore(nil)
	invalid := Layout{Version: 99}
	if _, err := s.Save(context.Background(), "", invalid); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("want invalid request, got %v", err)
	}
	list, err := s.List(context.Background())
	if err != nil || len(list) != 0 {
		t.Fatalf("invalid layout was stored: %v %v", list, err)
	}
}

// TestStoreSaveOverwritesExistingID verifies an explicit id replaces the stored
// document without growing the list.
func TestStoreSaveOverwritesExistingID(t *testing.T) {
	s := NewMemoryStore(nil)
	ctx := context.Background()

	if _, err := s.Save(ctx, "main", storeDoc("Before")); err != nil {
		t.Fatalf("save: %v", err)
	}
	updated, err := s.Save(ctx, "main", storeDoc("After"))
	if err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	if updated.ID != "main" || updated.Name != "After" {
		t.Fatalf("overwrite result = %+v", updated)
	}
	list, err := s.List(ctx)
	if err != nil || len(list) != 1 || list[0].Name != "After" {
		t.Fatalf("list after overwrite = %+v, %v", list, err)
	}
}

// TestStoreGetFoundAndMissing verifies Get returns a stored layout and a
// not-found error for an unknown id.
func TestStoreGetFoundAndMissing(t *testing.T) {
	s := NewMemoryStore(nil)
	ctx := context.Background()
	saved, err := s.Save(ctx, "", storeDoc("Alpha"))
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := s.Get(ctx, saved.ID)
	if err != nil || got.ID != saved.ID {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	if _, err := s.Get(ctx, "no-such"); !apperr.Is(err, apperr.ErrNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
}

// TestStoreListIsInsertionOrder verifies List preserves insertion order.
func TestStoreListIsInsertionOrder(t *testing.T) {
	s := NewMemoryStore(nil)
	ctx := context.Background()
	_, _ = s.Save(ctx, "b", storeDoc("B"))
	_, _ = s.Save(ctx, "a", storeDoc("A"))
	list, err := s.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 || list[0].ID != "b" || list[1].ID != "a" {
		t.Fatalf("unexpected list order: %+v", list)
	}
}

// TestStoreDelete verifies Delete removes a layout, reports missing ids, and
// keeps the index consistent for the remaining entries.
func TestStoreDelete(t *testing.T) {
	s := NewMemoryStore(nil)
	ctx := context.Background()
	if _, err := s.Save(ctx, "keep", storeDoc("Keep")); err != nil {
		t.Fatalf("save keep: %v", err)
	}
	if _, err := s.Save(ctx, "drop", storeDoc("Drop")); err != nil {
		t.Fatalf("save drop: %v", err)
	}
	if err := s.Delete(ctx, "drop"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.Get(ctx, "drop"); !apperr.Is(err, apperr.ErrNotFound) {
		t.Fatalf("deleted layout still present: %v", err)
	}
	if got, err := s.Get(ctx, "keep"); err != nil || got.ID != "keep" {
		t.Fatalf("survivor lookup = %+v, %v", got, err)
	}
	if err := s.Delete(ctx, "drop"); !apperr.Is(err, apperr.ErrNotFound) {
		t.Fatalf("want not found on second delete, got %v", err)
	}
}
