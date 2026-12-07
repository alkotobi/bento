package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"bento/core/apperr"
	"bento/core/protocol"
	"bento/internal/app"
	"bento/internal/logx"
	"bento/internal/project"
)

func fixedClock() project.Clock {
	return project.FixedClock{T: time.Unix(1_700_000_000, 0)}
}

func TestCreateThenListJSON(t *testing.T) {
	a := app.New(fixedClock(), logx.Nop{})
	var stdout, stderr bytes.Buffer
	r := New(a.Transport(), &stdout, &stderr)

	if code := r.Run(context.Background(), []string{"project", "create", "Alpha", "--json"}); code != 0 {
		t.Fatalf("create exit code = %d, stderr=%q", code, stderr.String())
	}
	var created protocol.Response
	if err := json.Unmarshal(stdout.Bytes(), &created); err != nil {
		t.Fatalf("create JSON: %v", err)
	}
	if !created.OK {
		t.Fatalf("create response = %+v", created)
	}

	stdout.Reset()
	if code := r.Run(context.Background(), []string{"project", "list", "--json"}); code != 0 {
		t.Fatalf("list exit code = %d, stderr=%q", code, stderr.String())
	}
	var listed protocol.Response
	if err := json.Unmarshal(stdout.Bytes(), &listed); err != nil {
		t.Fatalf("list JSON: %v", err)
	}
	if !listed.OK {
		t.Fatalf("list response = %+v", listed)
	}
	result, ok := listed.Result.([]any)
	if !ok || len(result) != 1 {
		t.Fatalf("list result = %#v", listed.Result)
	}
}

func TestCreateInvalidNameReturnsStableCode(t *testing.T) {
	a := app.New(fixedClock(), logx.Nop{})
	var stdout, stderr bytes.Buffer
	r := New(a.Transport(), &stdout, &stderr)

	if code := r.Run(context.Background(), []string{"project", "create", "  ", "--json"}); code == 0 {
		t.Fatalf("invalid create returned success")
	}
	var failed protocol.Response
	if err := json.Unmarshal(stdout.Bytes(), &failed); err != nil {
		t.Fatalf("failure JSON: %v", err)
	}
	if failed.OK || failed.Code != apperr.Code(apperr.ErrInvalidRequest) {
		t.Fatalf("failure = %+v", failed)
	}
}

func TestHumanListIsReadable(t *testing.T) {
	a := app.New(fixedClock(), logx.Nop{})
	var stdout, stderr bytes.Buffer
	r := New(a.Transport(), &stdout, &stderr)
	if code := r.Run(context.Background(), []string{"project", "create", "Alpha"}); code != 0 {
		t.Fatalf("create exit code = %d, stderr=%q", code, stderr.String())
	}
	stdout.Reset()
	if code := r.Run(context.Background(), []string{"project", "list"}); code != 0 {
		t.Fatalf("list exit code = %d", code)
	}
	if got := stdout.String(); !strings.Contains(got, "p1") || !strings.Contains(got, "Alpha") {
		t.Fatalf("human list = %q", got)
	}
}

func TestGUIInspectAndControlCommands(t *testing.T) {
	a := app.New(fixedClock(), logx.Nop{})
	var stdout, stderr bytes.Buffer
	r := New(a.Transport(), &stdout, &stderr)

	if code := r.Run(context.Background(), []string{"ui", "control", "project-name", "Gamma", "--json"}); code != 0 {
		t.Fatalf("control exit code = %d, stderr=%q", code, stderr.String())
	}
	if code := r.Run(context.Background(), []string{"ui", "control", "project-create", "--json"}); code != 0 {
		t.Fatalf("create control exit code = %d, stderr=%q", code, stderr.String())
	}
	stdout.Reset()
	if code := r.Run(context.Background(), []string{"ui", "inspect", "--json"}); code != 0 {
		t.Fatalf("inspect exit code = %d, stderr=%q", code, stderr.String())
	}
	var envelope protocol.Response
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("inspect JSON: %v", err)
	}
	if !envelope.OK {
		t.Fatalf("inspect response = %+v", envelope)
	}
}

func TestSQLiteDatabaseCommands(t *testing.T) {
	a := app.New(fixedClock(), logx.Nop{})
	var stdout, stderr bytes.Buffer
	r := New(a.Transport(), &stdout, &stderr)

	if code := r.Run(context.Background(), []string{"database", "connect", ":memory:", "--mode", "managed", "--json"}); code != 0 {
		t.Fatalf("connect exit code = %d, stderr=%q", code, stderr.String())
	}
	stdout.Reset()
	if code := r.Run(context.Background(), []string{"database", "schema", "--json"}); code != 0 {
		t.Fatalf("schema exit code = %d, stderr=%q", code, stderr.String())
	}
	var envelope protocol.Response
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("schema JSON: %v", err)
	}
	if !envelope.OK {
		t.Fatalf("schema response = %+v", envelope)
	}
}
