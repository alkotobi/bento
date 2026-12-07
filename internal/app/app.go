// Package app wires the application services onto a transport dispatcher behind a
// single, host-independent entry point. It depends on no NativeView or other host
// (ADR-005): the same App is reachable through the in-memory transport now and a
// native IPC or HTTP transport later (ADR-006).
package app

import (
	"context"
	"encoding/json"

	"bento/core/apperr"
	"bento/core/protocol"
	"bento/internal/logx"
	"bento/internal/project"
	"bento/internal/transport"
)

// App is the transport-independent application backend.
type App struct {
	// log receives structured diagnostics.
	log logx.Logger
	// store is the project store the services operate on.
	store project.Store
	// d routes request methods to handlers.
	d *transport.Dispatcher
}

// New builds an App with a fresh in-memory project store and registers the
// Phase 1 service handlers.
func New(clock project.Clock, log logx.Logger) *App {
	a := &App{
		log:   log,
		store: project.NewMemoryStore(clock),
		d:     transport.NewWithLogger(log),
	}
	a.register()
	return a
}

// Dispatcher returns the underlying method registry, e.g. for adding tests-only
// handlers or inspecting registrations.
func (a *App) Dispatcher() *transport.Dispatcher { return a.d }

// Transport returns an in-memory [transport.Transport] over the App, the channel
// a host or test client uses to reach the services.
func (a *App) Transport() *transport.InMemoryTransport {
	return transport.NewInMemory(a.d)
}

// register wires the Phase 1 application methods onto the dispatcher.
func (a *App) register() {
	_ = a.d.Register("system.ping", a.handlePing)
	_ = a.d.Register("project.create", a.handleProjectCreate)
	_ = a.d.Register("project.list", a.handleProjectList)
}

// handlePing answers a liveness check.
func (a *App) handlePing(_ context.Context, _ protocol.Request) (any, error) {
	return map[string]bool{"pong": true}, nil
}

// handleProjectCreate decodes a {name} param and stores a new project.
func (a *App) handleProjectCreate(ctx context.Context, req protocol.Request) (any, error) {
	var p struct {
		Name string `json:"name"`
	}
	if err := decode(req.Params, &p); err != nil {
		return nil, err
	}
	created, err := a.store.Create(ctx, p.Name)
	if err != nil {
		return nil, err
	}
	return created, nil
}

// handleProjectList returns all stored projects in creation order.
func (a *App) handleProjectList(ctx context.Context, _ protocol.Request) (any, error) {
	return a.store.List(ctx)
}

// decode JSON-decodes request params of any supported shape (a Go value from the
// in-memory transport or a map from a wire transport) into out. A nil param
// decodes to a zero value.
func decode(params any, out any) error {
	b, err := json.Marshal(params)
	if err != nil {
		return apperr.Wrap(apperr.ErrInvalidRequest, "encode params", err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		return apperr.Wrap(apperr.ErrInvalidRequest, "decode params", err)
	}
	return nil
}
