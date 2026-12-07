package protocol

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestNewRequestPinsVersion ensures new requests carry the current protocol
// version and copy the caller-supplied fields unchanged.
type listParams struct {
	Limit int `json:"limit"`
}

func TestNewRequestPinsVersion(t *testing.T) {
	req := NewRequest("req-001", "database.records.list", listParams{Limit: 50})

	if req.Version != ProtocolVersion {
		t.Fatalf("version = %d, want %d", req.Version, ProtocolVersion)
	}
	if req.ID != "req-001" {
		t.Fatalf("id = %q, want %q", req.ID, "req-001")
	}
	if req.Method != "database.records.list" {
		t.Fatalf("method = %q", req.Method)
	}
	if p, ok := req.Params.(listParams); !ok || p.Limit != 50 {
		t.Fatalf("params not copied: %#v", req.Params)
	}
}

// TestRoundTrip verifies the envelope survives JSON (de)serialization, which is
// how both the IPC and HTTP transports will wire it.
func TestRoundTrip(t *testing.T) {
	req := NewRequest("req-001", "database.records.list", listParams{Limit: 50})
	src, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	var got Request
	if err := json.Unmarshal(src, &got); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if got.ID != req.ID || got.Method != req.Method || got.Version != req.Version {
		t.Fatalf("round trip mismatch: got %+v", got)
	}

	resp := NewOK("req-001", map[string]int{"total": 0})
	if !resp.OK || resp.Version != ProtocolVersion {
		t.Fatalf("unexpected OK response %+v", resp)
	}
	enc, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	var back Response
	if err := json.Unmarshal(enc, &back); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if !back.OK || back.ID != "req-001" {
		t.Fatalf("round trip mismatch: got %+v", back)
	}
}

// TestErrCarriesMessage verifies failure responses keep the request id and error.
func TestErrCarriesMessage(t *testing.T) {
	resp := NewErr("req-002", "invalid table")
	if resp.OK {
		t.Fatalf("expected OK=false")
	}
	if resp.ID != "req-002" || resp.Error != "invalid table" {
		t.Fatalf("bad error response %+v", resp)
	}
}

// TestFailCarriesCode verifies the failure code round-trips and is omitted when
// absent, so the wire shape is unchanged for code-less responses.
func TestFailCarriesCode(t *testing.T) {
	resp := NewFail("req-003", "invalid_request", "bad param")
	if resp.OK || resp.Code != "invalid_request" || resp.Error != "bad param" {
		t.Fatalf("bad fail response %+v", resp)
	}

	enc, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal fail: %v", err)
	}
	var back Response
	if err := json.Unmarshal(enc, &back); err != nil {
		t.Fatalf("unmarshal fail: %v", err)
	}
	if back.Code != "invalid_request" {
		t.Fatalf("code not round-tripped: %+v", back)
	}

	// A code-less error response must omit the field on the wire.
	plain, err := json.Marshal(NewErr("req-004", "boom"))
	if err != nil {
		t.Fatalf("marshal err: %v", err)
	}
	if strings.Contains(string(plain), "code") {
		t.Fatalf("plain error leaked a code field: %s", plain)
	}
}
