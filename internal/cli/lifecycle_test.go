package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"bento/core/apperr"
	"bento/core/protocol"
	"bento/internal/app"
	"bento/internal/logx"
)

// runCLICapture runs args with --json and returns the exit code and decoded
// envelope without failing the test, so failure cases can be asserted.
func runCLICapture(t *testing.T, r *Runner, args ...string) (int, protocol.Response) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	r.stdout = &stdout
	r.stderr = &stderr
	code := r.Run(context.Background(), append(args, "--json"))
	var resp protocol.Response
	if err := json.Unmarshal(stdout.Bytes(), &resp); err != nil {
		t.Fatalf("decode %v: %v (stderr=%q)", args, err, stderr.String())
	}
	return code, resp
}

func TestProjectLifecycleCommandsAndForce(t *testing.T) {
	a := app.New(fixedClock(), logx.Nop{})
	var stdout, stderr bytes.Buffer
	r := New(a.Transport(), &stdout, &stderr)
	path := filepath.Join(t.TempDir(), "demo.bento")

	if code, resp := runCLICapture(t, r, "project", "create", "Alpha"); code != 0 || !resp.OK {
		t.Fatalf("create: code=%d resp=%+v", code, resp)
	}
	if code, resp := runCLICapture(t, r, "project", "save-as", path); code != 0 || !resp.OK {
		t.Fatalf("save-as: code=%d resp=%+v", code, resp)
	}
	if code, resp := runCLICapture(t, r, "project", "save"); code != 0 || !resp.OK {
		t.Fatalf("save: code=%d resp=%+v", code, resp)
	}
	if code, resp := runCLICapture(t, r, "project", "close"); code != 0 || !resp.OK {
		t.Fatalf("close clean: code=%d resp=%+v", code, resp)
	}
	if code, resp := runCLICapture(t, r, "project", "open", path); code != 0 || !resp.OK {
		t.Fatalf("open: code=%d resp=%+v", code, resp)
	}

	// A freshly created project is dirty, so open refuses without --force.
	if code, resp := runCLICapture(t, r, "project", "create", "Beta"); code != 0 || !resp.OK {
		t.Fatalf("create beta: code=%d resp=%+v", code, resp)
	}
	code, resp := runCLICapture(t, r, "project", "open", path)
	if code == 0 || resp.OK || resp.Code != apperr.Code(apperr.ErrUnsavedChanges) {
		t.Fatalf("open dirty: code=%d resp=%+v, want unsaved_changes", code, resp)
	}
	if code, resp := runCLICapture(t, r, "project", "open", path, "--force"); code != 0 || !resp.OK {
		t.Fatalf("open force: code=%d resp=%+v", code, resp)
	}

	// Close also guards unsaved changes unless --force is passed.
	if code, resp := runCLICapture(t, r, "project", "create", "Gamma"); code != 0 || !resp.OK {
		t.Fatalf("create gamma: code=%d resp=%+v", code, resp)
	}
	code, resp = runCLICapture(t, r, "project", "close")
	if code == 0 || resp.OK || resp.Code != apperr.Code(apperr.ErrUnsavedChanges) {
		t.Fatalf("close dirty: code=%d resp=%+v, want unsaved_changes", code, resp)
	}
	if code, resp := runCLICapture(t, r, "project", "close", "--force"); code != 0 || !resp.OK {
		t.Fatalf("close force: code=%d resp=%+v", code, resp)
	}
}

func TestProjectConnectionsCommands(t *testing.T) {
	a := app.New(fixedClock(), logx.Nop{})
	var stdout, stderr bytes.Buffer
	r := New(a.Transport(), &stdout, &stderr)

	if code, resp := runCLICapture(t, r, "project", "connections", "save", "local", "--engine", "sqlite", "--dsn-ref", "local-ref"); code != 0 || !resp.OK {
		t.Fatalf("save connection: code=%d resp=%+v", code, resp)
	}
	if code, resp := runCLICapture(t, r, "project", "connections", "list"); code != 0 || !resp.OK {
		t.Fatalf("list connections: code=%d resp=%+v", code, resp)
	}
	code, resp := runCLICapture(t, r, "project", "connections", "connect", "local")
	if code == 0 || resp.OK || resp.Code != apperr.Code(apperr.ErrCredentialUnavailable) {
		t.Fatalf("connect without secret: code=%d resp=%+v, want credential_unavailable", code, resp)
	}
	if code, resp := runCLICapture(t, r, "project", "connections", "delete", "local"); code != 0 || !resp.OK {
		t.Fatalf("delete connection: code=%d resp=%+v", code, resp)
	}
}
