package app

import (
	"context"
	"testing"
	"time"

	"bento/core/apperr"
	"bento/core/protocol"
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
