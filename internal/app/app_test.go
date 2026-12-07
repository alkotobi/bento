package app

import (
	"context"
	"testing"
	"time"

	"bento/core/apperr"
	"bento/core/protocol"
	"bento/internal/database"
	"bento/internal/logx"
	"bento/internal/project"
)

// fixedClock keeps application behaviour deterministic in tests.
func fixedClock() project.Clock {
	return project.FixedClock{T: time.Unix(1_700_000_000, 0)}
}

// TestPingVerifies the host-independent call path end to end.
func TestPing(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	_, err := a.Transport().Call(context.Background(), protocol.NewRequest("r1", "system.ping", nil))
	if err != nil {
		t.Fatalf("call: %v", err)
	}
}

// TestCreateThenList verifies project.create followed by project.list round-trips
// a stored project through the transport.
func TestCreateThenList(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	tr := a.Transport()
	ctx := context.Background()

	create, err := tr.Call(ctx, protocol.NewRequest("r2", "project.create", map[string]any{"name": "Alpha"}))
	if err != nil || !create.OK {
		t.Fatalf("project.create failed: %v %+v", err, create)
	}
	p, ok := create.Result.(project.Project)
	if !ok {
		t.Fatalf("create result type = %T, want project.Project", create.Result)
	}
	if p.ID == "" || p.Name != "Alpha" {
		t.Fatalf("unexpected created project %#v", p)
	}

	list, err := tr.Call(ctx, protocol.NewRequest("r3", "project.list", nil))
	if err != nil || !list.OK {
		t.Fatalf("project.list failed: %v %+v", err, list)
	}
	projects, ok := list.Result.([]project.Project)
	if !ok {
		t.Fatalf("list result type = %T", list.Result)
	}
	if len(projects) != 1 || projects[0].Name != "Alpha" {
		t.Fatalf("unexpected list: %#v", projects)
	}
}

// TestCreateInvalidName verifies an empty name surfaces as an invalid_request
// failure rather than a transport error.
func TestCreateInvalidName(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	resp, err := a.Transport().Call(context.Background(),
		protocol.NewRequest("r4", "project.create", map[string]any{"name": "  "}))
	if err != nil {
		t.Fatalf("unexpected transport error: %v", err)
	}
	if resp.OK {
		t.Fatalf("expected failure")
	}
	if resp.Code != apperr.Code(apperr.ErrInvalidRequest) {
		t.Fatalf("code = %q, want invalid_request", resp.Code)
	}
}

func TestGUIAutomationInspectAndControl(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	tr := a.Transport()
	ctx := context.Background()

	setName, err := tr.Call(ctx, protocol.NewRequest("ui-1", "ui.control",
		map[string]any{"id": "project-name", "value": "Gamma"}))
	if err != nil || !setName.OK {
		t.Fatalf("set name: %v %+v", err, setName)
	}
	create, err := tr.Call(ctx, protocol.NewRequest("ui-2", "ui.control",
		map[string]any{"id": "project-create"}))
	if err != nil || !create.OK {
		t.Fatalf("create: %v %+v", err, create)
	}
	snapshot, err := tr.Call(ctx, protocol.NewRequest("ui-3", "ui.inspect", nil))
	if err != nil || !snapshot.OK {
		t.Fatalf("inspect: %v %+v", err, snapshot)
	}
	state, ok := snapshot.Result.(UISnapshot)
	if !ok {
		t.Fatalf("snapshot type = %T", snapshot.Result)
	}
	values := state.State
	if values["name"] != "" {
		t.Fatalf("name after create = %#v, want empty", values["name"])
	}
	projects, ok := values["projects"].([]project.Project)
	if !ok || len(projects) != 1 || projects[0].Name != "Gamma" {
		t.Fatalf("projects = %#v", values["projects"])
	}
}

func TestSQLiteDatabaseConnectSchemaAndClose(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	tr := a.Transport()
	ctx := context.Background()

	connect, err := tr.Call(ctx, protocol.NewRequest("db-1", "database.connect",
		map[string]any{"dsn": ":memory:", "mode": "managed"}))
	if err != nil || !connect.OK {
		t.Fatalf("database.connect failed: %v %+v", err, connect)
	}

	schema, err := tr.Call(ctx, protocol.NewRequest("db-2", "database.schema", nil))
	if err != nil || !schema.OK {
		t.Fatalf("database.schema failed: %v %+v", err, schema)
	}
	if got, ok := schema.Result.(database.Schema); !ok || len(got.Tables) != 0 {
		t.Fatalf("database.schema result = %#v", schema.Result)
	}

	closeResp, err := tr.Call(ctx, protocol.NewRequest("db-3", "database.close", nil))
	if err != nil || !closeResp.OK {
		t.Fatalf("database.close failed: %v %+v", closeResp, err)
	}

	closed, err := tr.Call(ctx, protocol.NewRequest("db-4", "database.schema", nil))
	if err != nil {
		t.Fatalf("database.schema transport error: %v", err)
	}
	if closed.OK || closed.Code != apperr.Code(apperr.ErrInvalidRequest) {
		t.Fatalf("closed database.schema = %+v", closed)
	}
}

// TestDatabaseEngineInjection verifies database.connect selects an injected
// provider by engine name instead of hardcoding SQLite.
func TestDatabaseEngineInjection(t *testing.T) {
	providers := database.NewRegistry()
	if err := providers.Register(database.NewFakeProvider()); err != nil {
		t.Fatalf("register fake provider: %v", err)
	}
	a := NewWithProviders(fixedClock(), logx.Nop{}, providers)
	tr := a.Transport()
	ctx := context.Background()

	engines, err := tr.Call(ctx, protocol.NewRequest("db-e0", "database.engines", nil))
	if err != nil || !engines.OK {
		t.Fatalf("database.engines failed: %v %+v", err, engines)
	}
	listed, ok := engines.Result.(map[string]any)
	if !ok {
		t.Fatalf("engines result type = %T", engines.Result)
	}
	if got, ok := listed["engines"].([]database.Engine); !ok || len(got) != 1 || got[0].Name != "fake" || !got[0].Capabilities.Transactions {
		t.Fatalf("engines = %#v", listed["engines"])
	}

	connect, err := tr.Call(ctx, protocol.NewRequest("db-e1", "database.connect",
		map[string]any{"engine": "fake"}))
	if err != nil || !connect.OK {
		t.Fatalf("database.connect fake failed: %v %+v", err, connect)
	}
	result, ok := connect.Result.(map[string]any)
	if !ok || result["engine"] != "fake" {
		t.Fatalf("connect result = %#v, want engine fake", connect.Result)
	}
	if capabilities, ok := result["capabilities"].(database.Capabilities); !ok || !capabilities.Transactions {
		t.Fatalf("connect capabilities = %#v", result["capabilities"])
	}

	schema, err := tr.Call(ctx, protocol.NewRequest("db-e2", "database.schema", nil))
	if err != nil || !schema.OK {
		t.Fatalf("database.schema fake failed: %v %+v", err, schema)
	}

	unknown, err := tr.Call(ctx, protocol.NewRequest("db-e3", "database.connect",
		map[string]any{"engine": "missing"}))
	if err != nil {
		t.Fatalf("unexpected transport error: %v", err)
	}
	if unknown.OK || unknown.Code != apperr.Code(apperr.ErrNotFound) {
		t.Fatalf("unknown engine connect = %+v, want not_found", unknown)
	}
}
