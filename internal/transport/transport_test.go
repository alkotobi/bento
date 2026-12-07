package transport

import (
	"context"
	"testing"

	"bento/core/protocol"
)

// TestInMemoryCall verifies the in-memory transport answers through the
// dispatcher it wraps, making "the frontend can call a backend service"
// deterministic and free of any network or clock.
func TestInMemoryCall(t *testing.T) {
	d := New()
	_ = d.Register("system.ping", pingHandler)

	tr := NewInMemory(d)
	resp, err := tr.Call(context.Background(), protocol.NewRequest("r1", "system.ping", nil))
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if !resp.OK || resp.ID != "r1" {
		t.Fatalf("unexpected response %+v", resp)
	}

	// A routed failure surfaces as a populated fail response, not a transport
	// error, keeping classification with the service layer (ADR-006).
	resp, err = tr.Call(context.Background(), protocol.NewRequest("r2", "no.such", nil))
	if err != nil {
		t.Fatalf("call returned transport error: %v", err)
	}
	if resp.OK {
		t.Fatalf("expected a fail response for the unknown method")
	}
}
