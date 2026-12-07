package transport

import (
	"context"

	"bento/core/protocol"
)

// Transport is a transport-independent application channel (ADR-006). The Vue
// front end calls [Call] without knowing whether the reply crosses an in-memory
// channel, a native IPC pipe, or an HTTP connection; only the implementation
// differs.
type Transport interface {
	// Call sends req and returns the matching response. A routed service
	// failure is returned in the response (OK=false), not as an error.
	Call(ctx context.Context, req protocol.Request) (protocol.Response, error)
	// Close releases any resources the transport holds.
	Close() error
}

// InMemoryTransport answers calls by invoking a [Dispatcher] in-process. It is
// the deterministic, network-free transport used in tests and embedded single
// process hosts.
type InMemoryTransport struct {
	d *Dispatcher
}

// NewInMemory wraps a dispatcher as an [InMemoryTransport].
func NewInMemory(d *Dispatcher) *InMemoryTransport {
	return &InMemoryTransport{d: d}
}

// Call delegates to the wrapped dispatcher synchronously.
func (t *InMemoryTransport) Call(ctx context.Context, req protocol.Request) (protocol.Response, error) {
	return t.d.Handle(ctx, req), nil
}

// Close is a no-op for the in-memory transport.
func (t *InMemoryTransport) Close() error { return nil }
