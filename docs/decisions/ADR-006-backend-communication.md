# ADR-006: Backend communication

## Status
Accepted

## Date
2026-12-07

## Context

`docs/architecture.md` §2 and `docs/bento_mobile_ready_architecture.md` §6 require
the frontend to call Go services through a **transport-independent, versioned
message protocol**. The same business services must be reachable from a desktop
IPC adapter and a remote HTTP/API adapter. The UI must not know which transport
carries a request.

`core/protocol` already defines the envelope (`Request`/`Response` with a
`ProtocolVersion`). This ADR decides the *transport* and the *dispatch* layer
around it, so Phase 1 can ship "frontend can call backend services" without a
native host.

## Options

### Option A: Native callback / cgo bridge
Frontend-to-Go calls become cgo calls or NativeView message callbacks.
- Advantage: low latency.
- Disadvantage: couples the protocol to a host; cannot serve web/remote; breaks
  the "independent from NativeView" requirement. Rejected.

### Option B: Versioned envelope over a pluggable Transport
A single application layer decodes `protocol.Request`, dispatches to a registered
service, and returns a `protocol.Response`. Concrete transports implement one
interface:
- `InMemoryTransport` for deterministic tests,
- `NativeIpcTransport` (a private local loopback channel) for the desktop host,
- `HttpTransport` for web/remote.
- Advantage: one service surface, many hosts; trivially testable and extensible.
- Disadvantage: a dispatch registry and an interface to maintain. Accepted.

## Decision

Adopt **Option B**. The application defines a small transport/dispatch
abstraction:

- `Transport` interface: one in, one out, over `protocol.Request`/`Response`.
- A `Dispatcher` maps a `method` string to a `Handler`; it performs shared
  validation and maps typed errors (from `core/apperr`) to the response's
  `Code` and `Error` fields. Services are registered on the dispatcher, not on
  a transport.
- The desktop host's private local loopback channel and the remote HTTP endpoint
  are separate adapters over the same dispatcher. The Phase 1 deliverable
  ships only `InMemoryTransport` plus the dispatcher; native IPC and HTTP come
  as later transport adapters.

`protocol.Response` gains an optional `Code` field (transport-safe, `omitempty`,
backwards compatible). `ProtocolVersion` is **not** bumped for this additive
field, per `core/protocol`'s versioning note. Bump the version only when the wire
shape changes incompatibly.

The UI calls an application method by `method` name; it never references a
transport. A private local channel is restricted to the application user/process
(loopback only). Every request is validated in Go; a request is never trusted
merely because it came from the local frontend.

## Consequences

### Positive
- One service layer serves desktop, web, and remote without duplication.
- Services are pure functions of a `Request`; deterministic and unit-testable.
- Adding a host = adding a transport adapter, never touching services.

### Negative
- Method routing is by string until per-call typed request/response types are
  added (a Phase 5+ ergonomic, not a correctness gap).
- Error code mapping must be documented so the frontend can act on `Code`.

### Risks
- A loopback channel must stay unexported from other processes; the host adapter
  (future) owns that restriction, not the core.
- An unbounded handler set or missing validation can leak data; the dispatcher
  must validate every method's params and reject unknown methods.

## Implementation impact

- `internal/transport`: `Transport`, `Dispatcher`, `Handler`, `InMemoryTransport`,
 and `HTTPHandler`.
- `core/apperr`: typed error sentinels + stable `Code` mapping consumed by the
  dispatcher.
- `core/protocol`: add `Code` to `Response`.
- `internal/app`: wires services onto a dispatcher and exposes a
  host-independent `Handle(ctx, req) Response` entry point.
- `cmd/bento-server`: loopback-only HTTP development server for the Vue shell.
- Future desktop scope: `NativeIpcTransport` for the NativeView host.

## Phase 1.5 development transport

The Vue shell uses a local HTTP bridge selected for the first GUI slice:

- `POST /rpc` carries a `protocol.Request` envelope and returns a
  `protocol.Response`.
- `GET /healthz` provides a local readiness check.
- Vite proxies `/rpc` to `127.0.0.1:8787`.
- The server binds loopback only; it is not an external API.
- NativeView integration will add its own adapter and must not change the
  application handlers or Vue service contract.

## Reconsideration conditions

- A higher-level per-call typed API replaces string methods before they
  proliferate (consider a generated registry).
- A different loopback mechanism (Unix socket vs. TCP 127.0.0.1 vs. pipe) is
  chosen for the desktop host; that is a host-adapter decision, not a re-decision
  of this protocol.
