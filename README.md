# bento

An open-source, Bento-inspired visual database application.

- **Backend:** Go
- **Frontend:** Vue 3 + TypeScript (planned)
- **Desktop host:** NativeView (planned)
- **Layouts:** versioned JSON, rendered by one shared Vue renderer
- **Databases:** provider/adapter architecture (SQLite first, then PostgreSQL)

See [`docs/bento_mobile_ready_architecture.md`](docs/bento_mobile_ready_architecture.md)
for the roadmap and [`AGENTS.md`](AGENTS.md) for the hard rules every change must
obey.

## Quick start

```bash
make check      # fmt + vet + size + downward-only imports + secret scan + test -race
make build      # go build ./...
make test-race  # unit tests with the race detector
```

The Go module is `bento`. The first real code is `core/protocol`, the transport-
independent, versioned request/response envelope shared by the host and the
frontend.

## Layout

```
AGENTS.md                  Hard rules + the agent workflow (read first)
docs/                      Architecture, mobile plan, ADRs, feature specs
core/                      Application core; imports nothing internal
  protocol/                  Versioned request/response envelope
  apperr/                    Typed error sentinels + stable codes
internal/                  Application services; may import core
  app/                        Host-independent service wiring (system + project)
  project/                   Project management (Store, in-memory)
  transport/                 Dispatcher + in-memory transport
  logx/                      Minimal structured-logging surface
scripts/                   check helpers wired into `make check`
Makefile                  The gate: make check
```

## Status

- **Phase 0 (foundation)** done: Go module, `make check` gate, `core/protocol`.
- **Phase 1 (application core)** done: typed errors, a dispatcher with an
  in-memory transport, the project store, and a host-independent `App`. The
  frontend can now call backend services over `App.Transport()` (ADR-005/006).
- Next: Phase 2 — the database provider architecture (ADR-007: SQLite first).

## Where to start

- `docs/decisions/README.md` — ADR register. Several decisions are still
  **Proposed** and must be resolved (as ADRs) before the matching code is built.
- `docs/architecture.md` — module boundaries and the downward-only import rule.
