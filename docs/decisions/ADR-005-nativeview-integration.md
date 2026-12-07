# ADR-005: NativeView integration

## Status
Accepted

## Date
2026-12-07

## Context

The desktop host embeds a WebView that renders the Vue frontend. Per
`docs/bento_mobile_ready_architecture.md` §3 the native host and the Go backend
communicate through a private local channel, "a practical first implementation is
a small C NativeView host plus a Go backend process", which avoids making the whole
Go application depend on cgo.

The open question for Phase 0/1 is how much NativeView coupling, if any, the Go
application core may accrue before the host itself is built.

## Options

### Option A: cgo direct embedding
Build a cgo host that loads the Go backend as a library.
- Advantage: one process.
- Disadvantage: couples the core to cgo, complicates cross-compilation and
  packaging, and blocks pure-Go tooling. Rejected for the first milestone.

### Option B: Separate C host process + separate Go backend process
A small C program (the NativeView host) renders the WebView and forwards IPC to a
Go backend process over the transport from ADR-006. The Go core imports no
NativeView type.
- Advantage: keeps the Go core pure and host-independent; the host is a thin,
  host-specific adapter; the same core later serves HTTP/remote.
- Disadvantage: two processes and one IPC channel to keep correct. Accepted.

## Decision

The Go application core is **independent of NativeView**. NativeView enters
through a host-specific adapter that talks to the core only over the
transport-independent protocol (ADR-006). The C host process and the Go backend
process are separate.

For **Phase 1** the host adapter is *not* built: it is out of scope. The core
and its tests must run with zero NativeView involvement (an in-memory transport
stands in for the desktop IPC). Building the C host is a subsequent milestone.

## Consequences

### Positive
- The core stays host-agnostic and testable without any native machinery.
- NativeView is a swappable transport, not an architectural assumption.
- Future HTTP/remote and native mobile hosts reuse the same core unchanged.

### Negative
- Until the C host exists, there is no runnable desktop window (acceptable; the
  Phase 1 exit criterion is "frontend can call backend services", not "a window
  renders").

### Risks
- NativeView's real capabilities (API surface, window/message plumbing) were not
  verified here. Per `AGENTS.md` we "do not assume unverified NativeView
  capabilities"; the host milestone must validate them against
  `nativeView/nativeView` before committing.

## Implementation impact

- No `internal/nativeview` or cgo code in `core` or application services.
- `internal/transport` provides a Transport abstraction and an in-memory
  implementation plus HTTP/RPC.
- `cmd/bento-desktop` imports the NativeView Go binding behind the
  `nativeview` build tag and hosts the built Vue frontend through the existing
  loopback HTTP bridge.
- NativeView remains a presentation adapter: it receives no direct database or
  project dependencies.

## Reconsideration conditions

- NativeView mobile support proves poor (ADR-008) and Capacitor/PWA wins.
- cgo embedding proves dramatically cheaper once NativeView is validated and the
  single-process benefit outweighs the packaging cost.
