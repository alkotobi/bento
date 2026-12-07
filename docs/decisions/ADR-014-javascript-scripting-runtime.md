# ADR-014: JavaScript scripting runtime and first data/workflow slice

## Status
Accepted

## Date
2026-12-08

## Context

ADR-012 accepted JavaScript as the user scripting language and deferred the
runtime, isolation, storage, triggers, resource limits, and external-I/O
decisions to a separate implementation ADR. It requires that any runtime
dependency be recorded in `docs/DEPENDENCIES.md` and backed by an ADR before it is
added. The next feature after a proven second database engine (MySQL, ADR-013) is
a small data/workflow scripting slice: run a script that calls the same
application services as the GUI and CLI and return machine-readable results.

## Options

### Option A: goja (pure-Go ECMAScript interpreter)
- Advantage: no cgo, embeds in the Go process, supports interruption from another
  goroutine, exposes no ambient filesystem/network APIs, MIT-licensed. Already
  available in the build cache.
- Disadvantage: ECMAScript coverage trails a full V8/Node runtime; no Node
  standard library or event loop unless added deliberately.

### Option B: Embed V8 via cgo
- Advantage: full modern JavaScript and familiar semantics.
- Disadvantage: cgo builds, a large native dependency, and a much larger
  isolation/security surface. Rejected for the first slice.

### Option C: External Node/runtime process
- Advantage: full Node ecosystem.
- Disadvantage: a separate process, IPC, and a broad host-capability surface to
  lock down. Deferred until external I/O is an explicit requirement.

## Decision

**goja** (`github.com/dop251/goja`, MIT) is the scripting runtime. Scripts run
in-process, synchronously, with **no ambient host capabilities**: no filesystem,
network, timers, module loader, or `require`. The only globals are a `bento`
facade and a captured `console`.

Every script service call flows through the application dispatcher, so scripts
inherit the same validation, authorization, read-only external-database gate, and
typed errors as the GUI and CLI. A service failure is thrown into the script as an
`Error` carrying a stable `code`; if uncaught, it surfaces with that code.
`console.log`/`console.error` output is captured into the result rather than
printed.

The first slice's API:

| Call | Service |
| --- | --- |
| `bento.call(method, params)` | any registered method |
| `bento.ping()` | `system.ping` |
| `bento.engines()` | `database.engines` |
| `bento.connect(dsn, engine?)` | `database.connect` |
| `bento.close()` | `database.close` |
| `bento.schema()` | `database.schema` |
| `bento.list(table, query?)` | `database.records.list` |
| `bento.insert(table, fields)` | `database.records.insert` |
| `bento.update(table, key, changes)` | `database.records.update` |
| `bento.delete(table, key)` | `database.records.delete` |
| `bento.transaction(ops)` | `database.transaction` |
| `bento.projects()` | `project.list` |
| `bento.createProject(name)` | `project.create` |

A run returns a machine-readable `Result`: `{ "value": <script completion
value>, "logs": [<console lines>] }`. The CLI exposes it as
`bento script run <source>|--file <path> [--json]`; the service is `script.run`.
Field names inside results follow the existing service JSON shape (for example
`Records`, `Fields`, `Name`, `Value`).

## Isolation and resource limits

- No filesystem, network, subprocess, module, or timer access is exposed.
- A run is bounded by a default **5 second** time limit (overridable on the
  runner); a context deadline or cancellation interrupts the interpreter.
- Service results cross the script boundary through JSON, so scripts only see
  portable data, never Go pointers, provider internals, or driver handles.

## Deferred

- Persistent script storage, versioning, project portability, and migration.
- Triggers: manual-only for now; scheduled and event-driven runs are not decided.
- Richer resource limits (memory, per-call budgets) and a full event loop /
  asynchronous API.
- Any external I/O capability, which requires its own decision and permission
  model.
- The versioned UI extension API (ADR-012).

## Consequences

### Positive

- Users and AI agents can automate data/workflow steps through documented,
  guarded application services with machine-readable results.
- No cgo and no Node dependency; tests stay fast and pure.
- The service boundary is reused unchanged, so scripting cannot drift from
  GUI/CLI behaviour.

### Negative

- goja's language coverage is smaller than a full V8/Node runtime.
- Scripts are synchronous with no event loop in this slice.

### Risks

- A hostile script can still consume CPU; the time limit is the only resource
  guard today. Add memory/CPU budgets before exposing untrusted scripts.

## Implementation impact

- `internal/script` — runtime, `bento` facade, result/log capture, error mapping.
- `internal/app` — registers `script.run` and bridges it to the dispatcher.
- `internal/cli` — adds `script run` with JSON output.
- `web/src/components/ScriptPanel.vue` — GUI editor/runner over `script.run`, so
  the GUI and CLI expose the same scripting capability (ADR-011).
- `docs/DEPENDENCIES.md` — records goja and its transitive modules.

## Reconsideration conditions

- Scripts need modern JavaScript features goja does not implement.
- Untrusted multi-tenant script execution requires stronger isolation than an
  in-process interpreter with a time limit.
- A concrete requirement for filesystem, network, or scheduled execution appears.
