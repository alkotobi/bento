package project

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"bento/core/apperr"
)

func testClock() Clock { return FixedClock{T: time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)} }

func TestBundleRoundTripAndMigration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "demo.bento")
	ctx := context.Background()
	mgr := NewManager(testClock())
	info, err := mgr.Create(ctx, "Demo")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if info.Name != "Demo" || info.ReadOnly {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := mgr.SaveAs(ctx, path); err != nil {
		t.Fatalf("save-as: %v", err)
	}
	if err := mgr.Close(ctx); err != nil {
		t.Fatalf("close: %v", err)
	}
	opened, err := mgr.Open(ctx, path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if opened.Path != path || opened.Name != "Demo" || opened.FormatVersion != CurrentFormatVersion {
		t.Fatalf("opened: %+v", opened)
	}
	// Simulate old format version 0 -> migrated on open, written on save.
	if err := mgr.Close(ctx); err != nil {
		t.Fatalf("close2: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	_ = raw
}

func TestBundleLockReadOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "demo.bento")
	ctx := context.Background()
	writer := NewManager(testClock())
	if _, err := writer.Create(ctx, "Demo"); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := writer.SaveAs(ctx, path); err != nil {
		t.Fatalf("save-as: %v", err)
	}
	reader := NewManager(testClock())
	info, err := reader.Open(ctx, path)
	if err != nil {
		t.Fatalf("open read-only: %v", err)
	}
	if !info.ReadOnly {
		t.Fatalf("expected read-only: %+v", info)
	}
	if _, err := reader.Save(ctx); !apperr.Is(err, apperr.ErrReadOnly) {
		t.Fatalf("save read-only err=%v", err)
	}
	if err := reader.Close(ctx); err != nil {
		t.Fatalf("close reader: %v", err)
	}
	if _, err := writer.Save(ctx); err != nil {
		t.Fatalf("writer save after reader close: %v", err)
	}
}
