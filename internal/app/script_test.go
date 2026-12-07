package app

import (
	"context"
	"testing"

	"bento/core/apperr"
	"bento/core/protocol"
	"bento/internal/logx"
	"bento/internal/script"
)

// TestScriptRunExecutesWorkflow runs a small data/workflow script through the
// shared services and checks the machine-readable result.
func TestScriptRunExecutesWorkflow(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	source := `
		bento.createProject('Scripted');
		const projects = bento.projects();
		console.log('projects', projects.length);
		({count: projects.length, name: projects[0].Name});
	`
	resp, err := a.Transport().Call(context.Background(),
		protocol.NewRequest("s1", "script.run", map[string]any{"source": source}))
	if err != nil || !resp.OK {
		t.Fatalf("script.run = %v %+v", err, resp)
	}
	result, ok := resp.Result.(script.Result)
	if !ok {
		t.Fatalf("result type = %T, want script.Result", resp.Result)
	}
	value, ok := result.Value.(map[string]any)
	if !ok {
		t.Fatalf("value = %#v", result.Value)
	}
	if value["name"] != "Scripted" || value["count"] != float64(1) {
		t.Fatalf("value = %#v", value)
	}
	if len(result.Logs) != 1 || result.Logs[0] != "projects 1" {
		t.Fatalf("logs = %#v", result.Logs)
	}
}

// TestScriptRunMapsServiceError checks an uncaught service failure surfaces with
// the same stable code it would through the GUI or CLI.
func TestScriptRunMapsServiceError(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	resp, err := a.Transport().Call(context.Background(),
		protocol.NewRequest("s2", "script.run", map[string]any{"source": `bento.list('missing')`}))
	if err != nil {
		t.Fatalf("transport error: %v", err)
	}
	if resp.OK {
		t.Fatalf("expected failure, got %+v", resp)
	}
	if resp.Code != apperr.Code(apperr.ErrInvalidRequest) {
		t.Fatalf("code = %q, want invalid_request", resp.Code)
	}
}

// TestScriptRunRequiresSource rejects an empty script before running anything.
func TestScriptRunRequiresSource(t *testing.T) {
	a := New(fixedClock(), logx.Nop{})
	resp, err := a.Transport().Call(context.Background(),
		protocol.NewRequest("s3", "script.run", map[string]any{"source": "  "}))
	if err != nil {
		t.Fatalf("transport error: %v", err)
	}
	if resp.OK || resp.Code != apperr.Code(apperr.ErrInvalidRequest) {
		t.Fatalf("response = %+v, want invalid_request", resp)
	}
}
