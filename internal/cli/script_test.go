package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"bento/core/protocol"
	"bento/internal/app"
	"bento/internal/logx"
)

// TestScriptRunCommand runs an inline script and decodes its machine-readable
// result from the CLI JSON envelope.
func TestScriptRunCommand(t *testing.T) {
	a := app.New(fixedClock(), logx.Nop{})
	r := New(a.Transport(), &bytes.Buffer{}, &bytes.Buffer{})

	var result struct {
		Value any      `json:"value"`
		Logs  []string `json:"logs"`
	}
	decodeCLIResult(t, runCLIJSON(t, r, "script", "run", "console.log('hi'); 2 + 3"), &result)
	if result.Value != float64(5) {
		t.Fatalf("value = %#v, want 5", result.Value)
	}
	if len(result.Logs) != 1 || result.Logs[0] != "hi" {
		t.Fatalf("logs = %#v", result.Logs)
	}
}

// TestScriptRunCommandError checks a failing script exits non-zero with the
// service's stable code in the JSON envelope.
func TestScriptRunCommandError(t *testing.T) {
	a := app.New(fixedClock(), logx.Nop{})
	var stdout, stderr bytes.Buffer
	r := New(a.Transport(), &stdout, &stderr)
	code := r.Run(context.Background(), []string{"script", "run", "bento.list('missing')", "--json"})
	if code == 0 {
		t.Fatalf("exit code = 0, stdout=%q", stdout.String())
	}
	var response protocol.Response
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.OK || response.Code != "invalid_request" {
		t.Fatalf("response = %+v, want invalid_request", response)
	}
}
