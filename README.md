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
scripts/                   check helpers wired into `make check`
Makefile                  The gate: make check
```

## Where to start

- `docs/decisions/README.md` — ADR register. Several decisions are still
  **Proposed** and must be resolved (as ADRs) before the matching code is built.
- `docs/architecture.md` — module boundaries and the downward-only import rule.
