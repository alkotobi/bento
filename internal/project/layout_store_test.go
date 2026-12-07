package project

import (
	"context"
	"path/filepath"
	"testing"

	"bento/core/apperr"
	"bento/internal/layout"
)

func TestManagerLayoutStoreScopedToActiveProject(t *testing.T) {
	ctx := context.Background()
	mgr := NewManager(testClock())
	if _, err := mgr.Create(ctx, "Demo"); err != nil {
		t.Fatalf("create: %v", err)
	}
	store := mgr.LayoutStore(layout.NewDefaultRegistry())
	doc := layout.Layout{Version: layout.CurrentVersion, Name: "Main", Components: []layout.Component{{ID: "t", Type: "text", Rect: layout.Rect{W: 1, H: 1}}}}
	saved, err := store.Save(ctx, "", doc)
	if err != nil {
		t.Fatalf("save layout: %v", err)
	}
	got, err := store.Get(ctx, saved.ID)
	if err != nil || got.Name != "Main" {
		t.Fatalf("get: %v %+v", err, got)
	}
	path := filepath.Join(t.TempDir(), "demo.bento")
	if _, err := mgr.SaveAs(ctx, path); err != nil {
		t.Fatalf("save project: %v", err)
	}
	if err := mgr.Close(ctx); err != nil {
		t.Fatalf("close: %v", err)
	}
	if _, err := store.List(ctx); !apperr.Is(err, apperr.ErrNotFound) {
		t.Fatalf("expected no active project, got %v", err)
	}
	if _, err := mgr.Open(ctx, path); err != nil {
		t.Fatalf("open: %v", err)
	}
	list, err := store.List(ctx)
	if err != nil || len(list) != 1 || list[0].ID != saved.ID {
		t.Fatalf("list after reopen: %v %+v", err, list)
	}
}
