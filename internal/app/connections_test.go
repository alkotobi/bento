package app

import (
	"context"
	"path/filepath"
	"testing"

	"bento/core/apperr"
	"bento/core/protocol"
	"bento/internal/logx"
	"bento/internal/project"
)

// fakeSecrets resolves dsnRef values from an in-memory map for tests.
type fakeSecrets map[string]string

func (f fakeSecrets) Resolve(_ context.Context, ref string) (string, error) {
	if v, ok := f[ref]; ok {
		return v, nil
	}
	return "", apperr.Wrap(apperr.ErrCredentialUnavailable, "credential unavailable: "+ref, nil)
}

func TestProjectConnectionSaveListPersist(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	tr := a.Transport()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "demo.bento")

	save, err := tr.Call(ctx, protocol.NewRequest("c1", "project.connections.save", map[string]any{
		"name": "local", "engine": "sqlite", "dsnRef": "local-ref",
	}))
	if err != nil || !save.OK {
		t.Fatalf("save connection: %v %+v", err, save)
	}
	if _, err := tr.Call(ctx, protocol.NewRequest("c2", "project.saveAs", map[string]any{"path": path})); err != nil {
		t.Fatalf("save-as: %v", err)
	}
	if _, err := tr.Call(ctx, protocol.NewRequest("c3", "project.close", map[string]any{"force": true})); err != nil {
		t.Fatalf("close: %v", err)
	}
	if _, err := tr.Call(ctx, protocol.NewRequest("c4", "project.open", map[string]any{"path": path})); err != nil {
		t.Fatalf("open: %v", err)
	}
	list, err := tr.Call(ctx, protocol.NewRequest("c5", "project.connections.list", nil))
	if err != nil || !list.OK {
		t.Fatalf("list connections: %v %+v", err, list)
	}
	result := list.Result.(map[string]any)
	conns, ok := result["connections"].([]project.ConnectionConfig)
	if !ok || len(conns) != 1 || conns[0].Name != "local" || conns[0].DSNRef != "local-ref" {
		t.Fatalf("connections = %#v", result["connections"])
	}
}

func TestProjectConnectionConnectByRef(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	a.secrets = fakeSecrets{"local-ref": ":memory:"}
	tr := a.Transport()
	ctx := context.Background()

	if _, err := tr.Call(ctx, protocol.NewRequest("x1", "project.connections.save", map[string]any{
		"name": "local", "engine": "sqlite", "dsnRef": "local-ref",
	})); err != nil {
		t.Fatalf("save: %v", err)
	}
	connect, err := tr.Call(ctx, protocol.NewRequest("x2", "project.connections.connect", map[string]any{"name": "local"}))
	if err != nil || !connect.OK {
		t.Fatalf("connect: %v %+v", err, connect)
	}
	result := connect.Result.(map[string]any)
	if result["engine"] != "sqlite" || result["connection"] != "local" {
		t.Fatalf("connect result = %#v", result)
	}
	if _, leaked := result["dsn"]; leaked {
		t.Fatalf("connect result must not leak the resolved DSN: %#v", result)
	}
	schema, err := tr.Call(ctx, protocol.NewRequest("x3", "database.schema", nil))
	if err != nil || !schema.OK {
		t.Fatalf("schema after connect: %v %+v", err, schema)
	}
}

func TestProjectConnectionConnectMissingSecret(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	a.secrets = fakeSecrets{}
	tr := a.Transport()
	ctx := context.Background()

	if _, err := tr.Call(ctx, protocol.NewRequest("y1", "project.connections.save", map[string]any{
		"name": "local", "engine": "sqlite", "dsnRef": "missing",
	})); err != nil {
		t.Fatalf("save: %v", err)
	}
	connect, err := tr.Call(ctx, protocol.NewRequest("y2", "project.connections.connect", map[string]any{"name": "local"}))
	if err != nil {
		t.Fatalf("transport error: %v", err)
	}
	if connect.OK || connect.Code != apperr.Code(apperr.ErrCredentialUnavailable) {
		t.Fatalf("connect = %+v, want credential_unavailable", connect)
	}
}
