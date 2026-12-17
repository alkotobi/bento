# bento

An open-source, Bento-inspired visual database and rapid application development environment for building data-backed apps.

- **Backend:** Go
- **Product model:** RAD-style visual app building, with a GUI for people and a
  capability-matched CLI for AI agents
- **Frontend:** Vue 3 + TypeScript (planned)
- **Desktop host:** NativeView (planned)
- **Layouts:** versioned JSON, rendered by one shared Vue renderer
- **Databases:** provider/adapter architecture (SQLite and MySQL, more engines later)

See [`docs/bento_mobile_ready_architecture.md`](docs/bento_mobile_ready_architecture.md)
for the roadmap and [`AGENTS.md`](AGENTS.md) for the hard rules every change must
obey.

## Quick start

```bash
make check      # fmt + vet + size + downward-only imports + secret scan + test -race
make build      # go build ./...
make test-race  # unit tests with the race detector
make integration-mysql  # provider conformance against a throwaway MySQL server
```

`make integration-mysql` uses `BENTO_MYSQL_DSN` when set (for example in CI);
otherwise it starts an isolated `mysqld` under `./tmp`, runs the suite, and
removes it. The same suite also runs against MySQL in the `mysql-integration`
CI workflow.

Project commands use the same application services as the GUI:

```bash
go run ./cmd/bento project list
go run ./cmd/bento project create "My Project"
go run ./cmd/bento project list --json
go run ./cmd/bento project status --json
go run ./cmd/bento project save-as ./my-project.bento --json
go run ./cmd/bento project save --json
go run ./cmd/bento project open ./my-project.bento --force --json
go run ./cmd/bento project close --force --json
go run ./cmd/bento project connections save local --engine sqlite --dsn-ref local-ref --json
go run ./cmd/bento project connections list --json
go run ./cmd/bento project connections connect local --json
go run ./cmd/bento script run "bento.ping()" --json
go run ./cmd/bento layout components --json
go run ./cmd/bento layout validate '{"version":1,"components":[]}' --json
go run ./cmd/bento layout render ./layout.json --width 390 --data '{"name":"Ada"}' --json
go run ./cmd/bento layout save ./layout.json --id main --json
go run ./cmd/bento layout list --json
go run ./cmd/bento layout get main --json
go run ./cmd/bento layout delete main --json
```

Project lifecycle commands guard unsaved changes: `open`, `create`, and `close`
return `unsaved_changes` unless `--force` is passed. Saved connections store only
the non-secret shape (name/engine/mode/allowWrites/`dsnRef`); the DSN lives in the
OS keyring and is resolved at connect time, never written to the bundle.

Layouts and connections persist inside the active `.bento` project (ADR-009), so
saving then reopening the project keeps them. Point the CLI at a running server
with `--server http://127.0.0.1:8787` to drive the same live project across
commands; a CLI run without `--server` uses its own in-process project.

Run the Vue project shell and local HTTP bridge:

```bash
go run ./cmd/bento-server
npm --prefix web run dev
```

Run the same GUI in NativeView:

```bash
make desktop
```

Inspect and operate the running project screen through stable controls:

```bash
go run ./cmd/bento ui inspect --server http://127.0.0.1:8787 --json
go run ./cmd/bento ui control project-name "CLI Project" --server http://127.0.0.1:8787 --json
go run ./cmd/bento ui control project-create --server http://127.0.0.1:8787 --json
```

The Go module is `bento`. The shared, versioned request/response envelope lives
in `core/protocol`; the CLI and Vue project shell call the same application
services through the protocol.

## Layout

```
AGENTS.md                  Hard rules + the agent workflow (read first)
docs/                      Architecture, mobile plan, ADRs, feature specs
core/                      Application core; imports nothing internal
  protocol/                  Versioned request/response envelope
  apperr/                    Typed error sentinels + stable codes
internal/                  Application services; may import core
  app/                        Host-independent service wiring (system + project)
  project/                   Project lifecycle, durable .bento bundles, and assets
  layout/                    Versioned layout model, registry, bindings, responsive, store
  transport/                 Dispatcher + in-memory transport
  logx/                      Minimal structured-logging surface
  cli/                         Shared CLI command runner (project, database, script, layout)
web/src/
  service.ts                 Typed transport + shared service client
  layout/                    Custom Vue renderer, node components, registry, sample
  designer/                  Editing model: snapping, schema defaults, undo/redo store
  components/                Database, script, layout, and designer panels
cmd/                            Thin executable entry points
scripts/                   check helpers wired into `make check`
Makefile                  The gate: make check
```

## Status

- **Repository foundation** in place: Go module, `make check` gate, and
  `core/protocol`. The NativeView host remains planned.
- **Phase 1 (application core)** done: typed errors, a dispatcher with an
  in-memory transport, the project store, and a host-independent `App`. The
  GUI and CLI can build on the same application services (ADR-005/006/011).
- **Phase 1.5 CLI slice** done: project list/create commands share the
  transport-independent app services and emit human-readable or JSON results.
- **Phase 1.5 GUI slice** done: the Vue project workflow uses the shared HTTP
  bridge and CLI inspection/control.
- **Phase 2 SQLite slice** in progress: the pure-Go provider and shared
  database connect/schema/record services are wired to the CLI and Vue browser;
  both clients can create, edit, and delete records.
- **Phase 2 engine + transaction slice** done: `database.connect` selects an
  engine through the provider registry (CLI `--engine`, Vue engine field), and
  `database.transaction` runs batched record operations atomically through the
  CLI and the Vue batch-edit workflow.
- **Phase 2 capability hardening** done: `database.engines` discovery exposes
  each engine's capabilities, the Vue browser disables batch edits when
  transactions are unsupported, and a shared provider conformance suite runs the
  same contract against the fake, SQLite, and MySQL engines.
- **Phase 2 MySQL slice** done: the MySQL provider (ADR-013) passes the shared
  conformance suite against a live server, proving the abstraction over a
  networked engine.
- **Phase 3.5 scripting slice** done: `script.run`, `bento script run`, and the
  Vue script panel execute user JavaScript that calls the shared services
  (ADR-012/ADR-014) and return `{value, logs}` with stable error codes; no
  filesystem, network, or timers are exposed.
- **MySQL proof** done: `make integration-mysql` stands up a throwaway server and
  runs the shared conformance suite; the `mysql-integration` CI workflow does the
  same against a service container.
- **Phase 4 layout engine** done: versioned layout JSON, a nine-component schema
  registry, static/field bindings, validation, and breakpoint-resolved rendering
  are shared through `layout.components|validate|resolve`, `bento layout`, and a
  custom Vue renderer (ADR-015).
- **Phase 5 persistence slice** done: `layout.save|get|list|delete` validate and
  persist layouts inside the active `.bento` project, exposed through
  `bento layout save|get|list|delete` and the typed Vue service client (ADR-016).
  Project open/save/save-as/close and asset storage use the same durable bundle
  manager (ADR-009).
- **Phase 5 designer slice** done: a component palette, drag/drop with optional
  grid snapping, resize, property and binding editing, undo/redo, and save/load
  over the persistence services, with preview through the shared renderer
  (ADR-017). The editing model is a framework-independent TypeScript store.
- **ADR-009 UX parity + connections** done: the Vue shell exposes project
  open/save/save-as/close/status with dirty-change prompts, and the CLI exposes
  the same lifecycle with `--force` plus stable `unsaved_changes` errors.
  Projects persist non-secret connection configs
  (`project.connections.save|list|delete|connect`); only `dsnRef` is stored and
  the DSN is resolved from the OS keyring at connect time.
- **Phase 6 forms** done (ADR-019): layout schema v3 adds a layout-root action
  registry, a `field` input component, `actionId` references on buttons,
  declarative validation rules, and single-key relationship lookups. The Vue
  runtime loads a saved layout plus an optional record key, feeds record data
  into bindings, validates editable fields, tracks a dirty baseline, and runs
  `navigate`, `form.save`/`form.cancel`, record create/update/delete, script, and
  open-URL actions through the shared typed services. Media uses `asset://`
  aliases served by the HTTP `GET /assets/{id}` endpoint.
- **Next:** composite keys, many-to-many relations, and server-side validation.
  Expand scripting with persistence, triggers, and resource limits; PostgreSQL
  is deferred to a later provider.

## Where to start

- `docs/decisions/README.md` — ADR register. Several decisions are still
  **Proposed** and must be resolved (as ADRs) before the matching code is built.
- `docs/architecture.md` — module boundaries and the downward-only import rule.
- `docs/decisions/ADR-011-cli-gui-parity-and-control.md` — shared CLI/GUI
  capabilities and CLI control of the live GUI.
- `docs/decisions/ADR-012-javascript-scripting-and-rad-extensibility.md` —
  JavaScript data/workflow automation and future UI scripting.
