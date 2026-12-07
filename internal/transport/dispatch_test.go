package transport

import (
	"context"
	"testing"

	"bento/core/apperr"
	"bento/core/protocol"
)

// pingHandler ignores params and returns a fixed payload.
func pingHandler(_ context.Context, _ protocol.Request) (any, error) {
	return map[string]bool{"pong": true}, nil
}

// notFoundHandler demonstrates a service error mapped to its stable code.
func notFoundHandler(_ context.Context, _ protocol.Request) (any, error) {
	return nil, apperr.Wrap(apperr.ErrNotFound, "no such project", nil)
}

// panickingHandler proves Handle recovers panics instead of crashing.
func panickingHandler(_ context.Context, _ protocol.Request) (any, error) {
	panic("boom")
}

// TestUnknownMethod verifies an unregistered method fails with invalid_request.
func TestUnknownMethod(t *testing.T) {
	d := New()
	resp := d.Handle(context.Background(), protocol.NewRequest("r1", "no.such", nil))
	if resp.OK {
		t.Fatalf("expected failure")
	}
	if resp.Code != apperr.Code(apperr.ErrInvalidRequest) {
		t.Fatalf("code = %q, want invalid_request", resp.Code)
	}
	if resp.ID != "r1" {
		t.Fatalf("id = %q, want r1", resp.ID)
	}
}

// TestKnownMethodRoundTrip verifies a registered handler runs and its result is
// echoed on a successful response.
func TestKnownMethodRoundTrip(t *testing.T) {
	d := New()
	if err := d.Register("system.ping", pingHandler); err != nil {
		t.Fatalf("register: %v", err)
	}
	resp := d.Handle(context.Background(), protocol.NewRequest("req-001", "system.ping", nil))
	if !resp.OK {
		t.Fatalf("expected OK, got %+v", resp)
	}
	if resp.Code != "" {
		t.Fatalf("unexpected code %q on success", resp.Code)
	}
	pong, ok := resp.Result.(map[string]bool)
	if !ok || !pong["pong"] {
		t.Fatalf("bad result: %#v", resp.Result)
	}
}

// TestErrorMapped verifies a service error becomes a fail response carrying the
// sentinel's stable code and a human message.
func TestErrorMapped(t *testing.T) {
	d := New()
	_ = d.Register("project.get", notFoundHandler)
	resp := d.Handle(context.Background(), protocol.NewRequest("r2", "project.get", nil))
	if resp.OK || resp.Code != "not_found" {
		t.Fatalf("expected not_found fail, got %+v", resp)
	}
	if resp.Result != nil {
		t.Fatalf("error response leaked a result: %#v", resp.Result)
	}
}

// TestPanicRecovered verifies a panicking handler is recovered and reported as an
// internal failure rather than crashing the process.
func TestPanicRecovered(t *testing.T) {
	d := New()
	_ = d.Register("boom", panickingHandler)
	resp := d.Handle(context.Background(), protocol.NewRequest("r3", "boom", nil))
	if resp.OK {
		t.Fatalf("expected failure")
	}
	if resp.Code != apperr.Code(apperr.ErrInternal) {
		t.Fatalf("code = %q, want internal", resp.Code)
	}
}

// TestRegisterErrors verifies duplicate and method-less handlers are rejected.
func TestRegisterErrors(t *testing.T) {
	d := New()
	if err := d.Register("a.b", pingHandler); err != nil {
		t.Fatalf("first register: %v", err)
	}
	if err := d.Register("a.b", pingHandler); err == nil {
		t.Fatal("expected duplicate-register error")
	}
	if err := d.Register("", pingHandler); err == nil {
		t.Fatal("expected empty-method error")
	}
	if err := d.Register("a.b", nil); err == nil {
		t.Fatal("expected nil-handler error")
	}
}
