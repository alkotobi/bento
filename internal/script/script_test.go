package script

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"bento/core/apperr"
)

// recordingBridge records the last call and returns canned result/error.
type recordingBridge struct {
	method string
	params any
	result any
	err    error
	calls  int
}

func (b *recordingBridge) call(_ context.Context, method string, params any) (any, error) {
	b.calls++
	b.method = method
	b.params = params
	return b.result, b.err
}

func TestRunReturnsValueAndLogs(t *testing.T) {
	bridge := &recordingBridge{}
	result, err := New(bridge.call).Run(context.Background(),
		`console.log('hello', {n: 1}); ({ok: true, count: 2})`)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := map[string]any{"ok": true, "count": float64(2)}
	if !reflect.DeepEqual(result.Value, want) {
		t.Fatalf("value = %#v, want %#v", result.Value, want)
	}
	if len(result.Logs) != 1 || result.Logs[0] != `hello {"n":1}` {
		t.Fatalf("logs = %#v", result.Logs)
	}
}

func TestCallBridgesServices(t *testing.T) {
	bridge := &recordingBridge{result: map[string]any{"pong": true}}
	if _, err := New(bridge.call).Run(context.Background(), `bento.call('system.ping')`); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if bridge.method != "system.ping" || bridge.params != nil {
		t.Fatalf("call = %q %#v", bridge.method, bridge.params)
	}
}

func TestListConvenienceMergesQuery(t *testing.T) {
	bridge := &recordingBridge{result: map[string]any{}}
	if _, err := New(bridge.call).Run(context.Background(), `bento.list('people', {limit: 5})`); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if bridge.method != "database.records.list" {
		t.Fatalf("method = %q", bridge.method)
	}
	params, ok := bridge.params.(map[string]any)
	if !ok || params["table"] != "people" || params["limit"] != int64(5) {
		t.Fatalf("params = %#v", bridge.params)
	}
}

func TestHostErrorMapsToSentinel(t *testing.T) {
	bridge := &recordingBridge{err: &HostError{Code: "not_found", Message: "no such table: people"}}
	_, err := New(bridge.call).Run(context.Background(), `bento.call('database.schema')`)
	if !apperr.Is(err, apperr.ErrNotFound) {
		t.Fatalf("error = %v, want not_found", err)
	}
	if !strings.Contains(err.Error(), "no such table") {
		t.Fatalf("error message = %q", err.Error())
	}
}

func TestScriptCanCatchServiceError(t *testing.T) {
	bridge := &recordingBridge{err: &HostError{Code: "permission_denied", Message: "read-only"}}
	result, err := New(bridge.call).Run(context.Background(),
		`try { bento.call('database.records.insert') } catch (e) { e.code }`)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Value != "permission_denied" {
		t.Fatalf("value = %#v, want permission_denied", result.Value)
	}
}

func TestSyntaxErrorIsInvalidRequest(t *testing.T) {
	_, err := New((&recordingBridge{}).call).Run(context.Background(), `function (`)
	if !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("error = %v, want invalid_request", err)
	}
}

func TestEmptySourceIsInvalidRequest(t *testing.T) {
	_, err := New((&recordingBridge{}).call).Run(context.Background(), "   ")
	if !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("error = %v, want invalid_request", err)
	}
}

func TestNonSerializableResultIsInvalidRequest(t *testing.T) {
	_, err := New((&recordingBridge{}).call).Run(context.Background(), `function () {}`)
	if !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("error = %v, want invalid_request", err)
	}
}

func TestRunnerRequiresBridge(t *testing.T) {
	if _, err := (&Runner{}).Run(context.Background(), "1"); !apperr.Is(err, apperr.ErrInternal) {
		t.Fatalf("error = %v, want internal", err)
	}
}

func TestClassifyTimeout(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer cancel()
	if err := classify(context.Background(), ctx, context.DeadlineExceeded); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("error = %v, want invalid_request", err)
	}
}
