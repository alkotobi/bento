// Package script runs user-authored JavaScript data and workflow automation
// against injected application services (ADR-012, ADR-014). Scripts call the
// same request/response services the GUI and CLI use through [CallFunc]; they
// never reach provider internals or database driver handles. The package is
// host-independent: it carries no NativeView, transport, or database dependency.
package script

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dop251/goja"

	"bento/core/apperr"
)

// DefaultTimeout caps one script run so an accidental infinite loop cannot hang
// a caller. Callers may override it on [Runner.Timeout].
const DefaultTimeout = 5 * time.Second

// CallFunc invokes one application service method with JSON-friendly params and
// returns its result. A failed call must return an error so the script sees the
// same validation, authorization, and error behaviour as the GUI and CLI.
type CallFunc func(ctx context.Context, method string, params any) (any, error)

// HostError carries a service failure's stable code and human message across the
// JavaScript boundary. It lets [Runner] preserve the apperr classification a
// script's uncaught service error should surface with.
type HostError struct {
	// Code is the stable, transport-safe code from apperr.Code.
	Code string
	// Message is the human-readable failure description.
	Message string
}

// Error renders the host message so Go call sites can log it directly.
func (e *HostError) Error() string { return e.Message }

// Result is the machine-readable outcome of one script run: the script's final
// expression value (JSON-safe) and any console output it produced.
type Result struct {
	// Value is the script's completion value, or nil when it produced none.
	Value any `json:"value"`
	// Logs holds console output in call order; never nil, so JSON emits `[]`.
	Logs []string `json:"logs"`
}

// Runner executes JavaScript sources against an injected service bridge.
type Runner struct {
	// Call bridges script calls to application services; required.
	Call CallFunc
	// Timeout caps one run; zero uses [DefaultTimeout].
	Timeout time.Duration
}

// New returns a [Runner] over call with the default time limit.
func New(call CallFunc) *Runner { return &Runner{Call: call, Timeout: DefaultTimeout} }

// Run executes source and returns its machine-readable result. A non-nil error
// is always apperr-classifiable: script and service failures surface as
// [apperr.ErrInvalidRequest] or the mapped service sentinel, and a run that
// exceeds its time limit returns [apperr.ErrInvalidRequest].
func (r *Runner) Run(ctx context.Context, source string) (Result, error) {
	if r.Call == nil {
		return Result{}, apperr.Wrap(apperr.ErrInternal, "script runner has no service bridge", nil)
	}
	if strings.TrimSpace(source) == "" {
		return Result{}, apperr.Wrap(apperr.ErrInvalidRequest, "script source is required", nil)
	}

	vm := goja.New()
	logs := make([]string, 0)
	installConsole(vm, &logs)
	if err := r.installBento(ctx, vm); err != nil {
		return Result{}, err
	}

	runCtx, cancel := context.WithTimeout(ctx, r.timeout())
	defer cancel()
	done := make(chan struct{})
	go func() {
		select {
		case <-runCtx.Done():
			vm.Interrupt(runCtx.Err())
		case <-done:
		}
	}()
	value, err := vm.RunString(source)
	close(done)
	if err != nil {
		return Result{}, classify(ctx, runCtx, err)
	}
	if runCtx.Err() != nil {
		return Result{}, classify(ctx, runCtx, runCtx.Err())
	}

	result := Result{Logs: logs}
	if value != nil && !goja.IsUndefined(value) && !goja.IsNull(value) {
		plain, err := jsonSafe(value.Export())
		if err != nil {
			return Result{}, apperr.Wrap(apperr.ErrInvalidRequest, "script result is not JSON-serializable", err)
		}
		result.Value = plain
	}
	return result, nil
}

func (r *Runner) timeout() time.Duration {
	if r.Timeout <= 0 {
		return DefaultTimeout
	}
	return r.Timeout
}

// installBento defines the `bento` global: a thin, documented facade over the
// application services. Every method routes through the same bridge as call().
func (r *Runner) installBento(ctx context.Context, vm *goja.Runtime) error {
	bento := vm.NewObject()
	call := func(call goja.FunctionCall) goja.Value {
		method := call.Argument(0).String()
		var params any
		if len(call.Arguments) > 1 {
			params = exportArgument(call.Argument(1))
		}
		return r.invoke(vm, ctx, method, params)
	}

	methods := map[string]func(goja.FunctionCall) goja.Value{
		"call": call,
		"ping": func(goja.FunctionCall) goja.Value {
			return r.invoke(vm, ctx, "system.ping", nil)
		},
		"engines": func(goja.FunctionCall) goja.Value {
			return r.invoke(vm, ctx, "database.engines", nil)
		},
		"connect": func(fc goja.FunctionCall) goja.Value {
			params := map[string]any{"dsn": fc.Argument(0).String()}
			if engine := fc.Argument(1); !goja.IsUndefined(engine) && !goja.IsNull(engine) {
				params["engine"] = engine.String()
			}
			return r.invoke(vm, ctx, "database.connect", params)
		},
		"close": func(goja.FunctionCall) goja.Value {
			return r.invoke(vm, ctx, "database.close", nil)
		},
		"schema": func(goja.FunctionCall) goja.Value {
			return r.invoke(vm, ctx, "database.schema", nil)
		},
		"list": func(fc goja.FunctionCall) goja.Value {
			params := map[string]any{"table": fc.Argument(0).String()}
			if query, ok := exportArgument(fc.Argument(1)).(map[string]any); ok {
				for key, value := range query {
					params[key] = value
				}
			}
			return r.invoke(vm, ctx, "database.records.list", params)
		},
		"insert": func(fc goja.FunctionCall) goja.Value {
			return r.invoke(vm, ctx, "database.records.insert", map[string]any{
				"table": fc.Argument(0).String(), "fields": exportArgument(fc.Argument(1)),
			})
		},
		"update": func(fc goja.FunctionCall) goja.Value {
			return r.invoke(vm, ctx, "database.records.update", map[string]any{
				"table": fc.Argument(0).String(), "key": exportArgument(fc.Argument(1)), "changes": exportArgument(fc.Argument(2)),
			})
		},
		"delete": func(fc goja.FunctionCall) goja.Value {
			return r.invoke(vm, ctx, "database.records.delete", map[string]any{
				"table": fc.Argument(0).String(), "key": exportArgument(fc.Argument(1)),
			})
		},
		"transaction": func(fc goja.FunctionCall) goja.Value {
			return r.invoke(vm, ctx, "database.transaction", map[string]any{"ops": exportArgument(fc.Argument(0))})
		},
		"projects": func(goja.FunctionCall) goja.Value {
			return r.invoke(vm, ctx, "project.list", nil)
		},
		"createProject": func(fc goja.FunctionCall) goja.Value {
			return r.invoke(vm, ctx, "project.create", map[string]any{"name": fc.Argument(0).String()})
		},
	}
	for name, fn := range methods {
		if err := bento.Set(name, fn); err != nil {
			return apperr.Wrap(apperr.ErrInternal, "install bento."+name, err)
		}
	}
	if err := vm.Set("bento", bento); err != nil {
		return apperr.Wrap(apperr.ErrInternal, "install bento global", err)
	}
	return nil
}

// invoke calls one service and converts its result to a JavaScript value,
// throwing a coded error into the script when the service fails.
func (r *Runner) invoke(vm *goja.Runtime, ctx context.Context, method string, params any) goja.Value {
	result, err := r.Call(ctx, method, params)
	if err != nil {
		throwHostError(vm, err)
	}
	plain, err := jsonSafe(result)
	if err != nil {
		throwHostError(vm, &HostError{Code: apperr.Code(apperr.ErrInternal), Message: "service result is not JSON-serializable: " + err.Error()})
	}
	return vm.ToValue(plain)
}

// throwHostError throws a JavaScript Error carrying the service code, so a
// script may catch it by `err.code` or let [Runner.Run] map it back to apperr.
func throwHostError(vm *goja.Runtime, err error) {
	obj := vm.NewGoError(err)
	_ = obj.Set("code", codeOf(err))
	panic(obj)
}

// installConsole captures console.log output into logs for machine-readable
// results; no output escapes to the host process.
func installConsole(vm *goja.Runtime, logs *[]string) {
	console := vm.NewObject()
	record := func(call goja.FunctionCall) goja.Value {
		parts := make([]string, 0, len(call.Arguments))
		for _, arg := range call.Arguments {
			parts = append(parts, formatValue(arg))
		}
		*logs = append(*logs, strings.Join(parts, " "))
		return goja.Undefined()
	}
	_ = console.Set("log", record)
	_ = console.Set("error", record)
	_ = vm.Set("console", console)
}

// classify converts a goja run failure into an apperr-classified error, mapping a
// thrown coded service error back to its sentinel and a time-limit overrun to
// invalid_request.
func classify(ctx, runCtx context.Context, err error) error {
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return apperr.Wrap(apperr.ErrInvalidRequest, "script exceeded its time limit", nil)
	}
	if ctx.Err() != nil {
		return apperr.Wrap(apperr.ErrInvalidRequest, "script was cancelled", ctx.Err())
	}
	var host *HostError
	if errors.As(err, &host) {
		return apperr.Wrap(sentinel(host.Code), host.Message, nil)
	}
	var interrupted *goja.InterruptedError
	if errors.As(err, &interrupted) {
		return apperr.Wrap(apperr.ErrInvalidRequest, "script was interrupted", err)
	}
	var exception *goja.Exception
	if errors.As(err, &exception) {
		if thrown, ok := exception.Value().(*goja.Object); ok {
			code := thrown.Get("code")
			message := thrown.Get("message")
			if code != nil && !goja.IsUndefined(code) && message != nil && !goja.IsUndefined(message) {
				return apperr.Wrap(sentinel(code.String()), message.String(), nil)
			}
		}
		return apperr.Wrap(apperr.ErrInvalidRequest, "script error: "+exception.String(), nil)
	}
	return apperr.Wrap(apperr.ErrInvalidRequest, "script error: "+err.Error(), nil)
}

// sentinel maps a stable apperr code string back to its sentinel, defaulting to
// ErrInternal for an unknown code.
func sentinel(code string) error {
	switch code {
	case "invalid_request":
		return apperr.ErrInvalidRequest
	case "not_found":
		return apperr.ErrNotFound
	case "permission_denied":
		return apperr.ErrPermission
	default:
		return apperr.ErrInternal
	}
}

// codeOf returns the stable code for a host error.
func codeOf(err error) string {
	var host *HostError
	if errors.As(err, &host) {
		return host.Code
	}
	return apperr.Code(err)
}

// exportArgument converts a JavaScript argument to a JSON-friendly Go value,
// returning nil for undefined or null.
func exportArgument(value goja.Value) any {
	if value == nil || goja.IsUndefined(value) || goja.IsNull(value) {
		return nil
	}
	return value.Export()
}

// jsonSafe round-trips value through JSON so map/slice types and numbers reach
// scripts and callers in portable, comparable shapes.
func jsonSafe(value any) (any, error) {
	if value == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var plain any
	if err := json.Unmarshal(encoded, &plain); err != nil {
		return nil, err
	}
	return plain, nil
}

// formatValue renders one console argument: strings verbatim, everything else as
// compact JSON.
func formatValue(value goja.Value) string {
	if value == nil || goja.IsUndefined(value) {
		return "undefined"
	}
	if goja.IsNull(value) {
		return "null"
	}
	exported := value.Export()
	if text, ok := exported.(string); ok {
		return text
	}
	if encoded, err := json.Marshal(exported); err == nil {
		return string(encoded)
	}
	return fmt.Sprintf("%v", exported)
}
