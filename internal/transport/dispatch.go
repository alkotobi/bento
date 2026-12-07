// Package transport carries protocol.Request/Response envelopes between a host
// (the Vue frontend, over a future NativeIpcTransport or HttpTransport) and the
// application services. Services register on a [Dispatcher] by method name and
// stay ignorant of the concrete channel; the dispatcher validates, routes, and
// maps typed errors to stable response codes (ADR-006).
package transport

import (
	"context"
	"sync"

	"bento/core/apperr"
	"bento/core/protocol"
	"bento/internal/logx"
)

// Handler is a single application service endpoint. It must validate req.Params
// itself and return a typed apperr error on failure so the dispatcher can map it
// to a stable code.
type Handler func(ctx context.Context, req protocol.Request) (any, error)

// Dispatcher maps method names to [Handler] and turns [protocol.Request]s into
// [protocol.Response]s with shared validation, error mapping, and panic safety.
type Dispatcher struct {
	// handlers is the method registry; guarded by mu for concurrent Register.
	handlers map[string]Handler
	mu       sync.RWMutex
	log      logx.Logger
}

// New returns a [Dispatcher] that logs through [logx.Nop].
func New() *Dispatcher {
	return NewWithLogger(logx.Nop{})
}

// NewWithLogger returns a [Dispatcher] that logs through the given logger.
func NewWithLogger(log logx.Logger) *Dispatcher {
	return &Dispatcher{handlers: map[string]Handler{}, log: log}
}

// Register adds a handler under method, rejecting an empty method, a nil handler,
// or a duplicate method.
func (d *Dispatcher) Register(method string, h Handler) error {
	if method == "" {
		return apperr.Wrap(apperr.ErrInvalidRequest, "empty method", nil)
	}
	if h == nil {
		return apperr.Wrap(apperr.ErrInvalidRequest, "nil handler", nil)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.handlers[method]; ok {
		return apperr.Wrap(apperr.ErrInvalidRequest, "duplicate method", nil)
	}
	d.handlers[method] = h
	return nil
}

// Handle routes req to its handler and returns a [protocol.Response]. It never
// returns a Go error: a missing method, a service error, and a panic all become
// fail responses, keeping classification with the service layer.
func (d *Dispatcher) Handle(ctx context.Context, req protocol.Request) (resp protocol.Response) {
	defer func() {
		if r := recover(); r != nil {
			d.log.Error("handler panic recovered", "method", req.Method, "panic", r)
			resp = protocol.NewFail(req.ID, apperr.Code(apperr.ErrInternal), "internal error")
		}
	}()

	d.mu.RLock()
	h, ok := d.handlers[req.Method]
	d.mu.RUnlock()
	if !ok {
		d.log.Info("unknown method", "method", req.Method)
		return protocol.NewFail(req.ID, apperr.Code(apperr.ErrInvalidRequest), "unknown method: "+req.Method)
	}

	result, err := h(ctx, req)
	if err != nil {
		return protocol.NewFail(req.ID, apperr.Code(err), err.Error())
	}
	return protocol.NewOK(req.ID, result)
}
