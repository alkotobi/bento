package project

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bento/core/apperr"
)

func TestConnectionCRUD(t *testing.T) {
	ctx := context.Background()
	mgr := NewManager(testClock())
	if _, err := mgr.Create(ctx, "Demo"); err != nil {
		t.Fatalf("create: %v", err)
	}
	saved, err := mgr.SaveConnection(ctx, ConnectionConfig{Name: "local", Engine: "sqlite", DSNRef: "local-ref"})
	if err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if saved.Mode != "managed" || saved.DSNRef != "local-ref" {
		t.Fatalf("unexpected normalized connection: %+v", saved)
	}
	conns, err := mgr.ListConnections(ctx)
	if err != nil || len(conns) != 1 || conns[0].Name != "local" {
		t.Fatalf("list: %v %+v", err, conns)
	}
	got, err := mgr.GetConnection(ctx, "local")
	if err != nil || got.Engine != "sqlite" {
		t.Fatalf("get: %v %+v", err, got)
	}
	// Replace by name rather than appending.
	if _, err := mgr.SaveConnection(ctx, ConnectionConfig{Name: "local", Engine: "sqlite", Mode: "external", AllowWrites: true}); err != nil {
		t.Fatalf("replace: %v", err)
	}
	conns, _ = mgr.ListConnections(ctx)
	if len(conns) != 1 || conns[0].Mode != "external" || !conns[0].AllowWrites {
		t.Fatalf("replace result: %+v", conns)
	}
	if err := mgr.DeleteConnection(ctx, "local"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := mgr.GetConnection(ctx, "local"); !apperr.Is(err, apperr.ErrNotFound) {
		t.Fatalf("get after delete err=%v, want not_found", err)
	}
}

func TestConnectionValidation(t *testing.T) {
	ctx := context.Background()
	mgr := NewManager(testClock())
	if _, err := mgr.Create(ctx, "Demo"); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := mgr.SaveConnection(ctx, ConnectionConfig{Engine: "sqlite"}); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("missing name err=%v", err)
	}
	if _, err := mgr.SaveConnection(ctx, ConnectionConfig{Name: "x"}); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("missing engine err=%v", err)
	}
	if _, err := mgr.SaveConnection(ctx, ConnectionConfig{Name: "x", Engine: "sqlite", Mode: "other"}); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("bad mode err=%v", err)
	}
}

func TestConnectionPersistsWithoutDSN(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "demo.bento")
	mgr := NewManager(testClock())
	if _, err := mgr.Create(ctx, "Demo"); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := mgr.SaveConnection(ctx, ConnectionConfig{Name: "local", Engine: "sqlite", DSNRef: "keyring-ref"}); err != nil {
		t.Fatalf("save connection: %v", err)
	}
	if _, err := mgr.SaveAs(ctx, path); err != nil {
		t.Fatalf("save-as: %v", err)
	}
	doc := readBundleProjectJSON(t, path)
	if !strings.Contains(doc, `"dsnRef": "keyring-ref"`) {
		t.Fatalf("project.json missing dsnRef:\n%s", doc)
	}
	if strings.Contains(doc, `"dsn"`) {
		t.Fatalf("project.json must not carry a DSN field:\n%s", doc)
	}
	if err := mgr.Close(ctx); err != nil {
		t.Fatalf("close: %v", err)
	}
	if _, err := mgr.Open(ctx, path); err != nil {
		t.Fatalf("open: %v", err)
	}
	conns, err := mgr.ListConnections(ctx)
	if err != nil || len(conns) != 1 || conns[0].DSNRef != "keyring-ref" {
		t.Fatalf("reopened connections: %v %+v", err, conns)
	}
}

func readBundleProjectJSON(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read bundle: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	for _, f := range zr.File {
		if f.Name != documentName {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open member: %v", err)
		}
		defer func() { _ = rc.Close() }()
		b, err := io.ReadAll(rc)
		if err != nil {
			t.Fatalf("read member: %v", err)
		}
		return string(b)
	}
	t.Fatalf("project.json not found in bundle")
	return ""
}
