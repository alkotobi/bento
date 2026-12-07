package project

import (
	"context"
	"path/filepath"
	"testing"

	"bento/core/apperr"
)

func TestSeedProjectIsClean(t *testing.T) {
	mgr := NewManager(testClock())
	info, err := mgr.Status(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if info.Dirty {
		t.Fatalf("seed project should not be dirty: %+v", info)
	}
}

func TestCloseGuardUnsavedChanges(t *testing.T) {
	ctx := context.Background()
	mgr := NewManager(testClock())
	if _, err := mgr.Create(ctx, "Dirty"); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := mgr.CloseForce(ctx, false); !apperr.Is(err, apperr.ErrUnsavedChanges) {
		t.Fatalf("close without force err=%v, want unsaved_changes", err)
	}
	if err := mgr.CloseForce(ctx, true); err != nil {
		t.Fatalf("close force: %v", err)
	}
	if _, err := mgr.Status(ctx); !apperr.Is(err, apperr.ErrNotFound) {
		t.Fatalf("status after close err=%v, want not_found", err)
	}
}

func TestCreateGuardAfterSave(t *testing.T) {
	ctx := context.Background()
	mgr := NewManager(testClock())
	if _, err := mgr.Create(ctx, "Saved"); err != nil {
		t.Fatalf("create: %v", err)
	}
	path := filepath.Join(t.TempDir(), "saved.bento")
	if _, err := mgr.SaveAs(ctx, path); err != nil {
		t.Fatalf("save-as: %v", err)
	}
	// A clean project may be replaced without force.
	if _, err := mgr.CreateForce(ctx, "Next", false); err != nil {
		t.Fatalf("create over clean project: %v", err)
	}
	if _, err := mgr.CreateForce(ctx, "Again", false); !apperr.Is(err, apperr.ErrUnsavedChanges) {
		t.Fatalf("create over dirty project err=%v, want unsaved_changes", err)
	}
}

func TestOpenGuardUnsavedChanges(t *testing.T) {
	ctx := context.Background()
	mgr := NewManager(testClock())
	if _, err := mgr.Create(ctx, "Saved"); err != nil {
		t.Fatalf("create: %v", err)
	}
	path := filepath.Join(t.TempDir(), "saved.bento")
	if _, err := mgr.SaveAs(ctx, path); err != nil {
		t.Fatalf("save-as: %v", err)
	}
	// Make the active project dirty.
	if _, err := mgr.CreateForce(ctx, "Dirty", true); err != nil {
		t.Fatalf("create dirty: %v", err)
	}
	if _, err := mgr.OpenForce(ctx, path, false); !apperr.Is(err, apperr.ErrUnsavedChanges) {
		t.Fatalf("open without force err=%v, want unsaved_changes", err)
	}
	opened, err := mgr.OpenForce(ctx, path, true)
	if err != nil || opened.Name != "Saved" {
		t.Fatalf("open force: %v %+v", err, opened)
	}
}
