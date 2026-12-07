# ADR-011: CLI/GUI capability parity and GUI control

## Status
Accepted

## Date
2026-12-07

## Context

Bento must serve people through a graphical interface and AI agents through a
command-line interface. The interfaces must expose the same application
capabilities, and an agent using the CLI must also be able to inspect and
operate a running GUI session. The existing architecture already has a
host-independent Go application and a transport-neutral request/response
protocol, which provide a base for shared application services.

## Decision

Treat the CLI and GUI as first-class clients of the same application services.
Every user-facing operation available in the GUI must have a CLI equivalent.
Both clients use the same validation, authorization, and error handling rules;
the CLI must not implement a second copy of application behavior.

The CLI also provides a distinct GUI-control interface for a running desktop
session. It can inspect the visible interface as structured state and operate
controls by stable semantic identifiers with typed values. The GUI exposes this
interface through an explicit automation contract. The CLI does not rely on
screen coordinates or private frontend component details.

AI-facing CLI commands provide structured machine-readable output in addition
to human-readable output. Command names, input schemas, and output schemas are
versioned or otherwise kept stable for scripts and agents.

## Consequences

### Positive

- GUI and CLI behavior stays aligned because both call the same services.
- AI agents can perform application work without relying on visual automation.
- Agents can still inspect and operate the live GUI when the task depends on its
  current visible state or interaction flow.
- The GUI automation contract can evolve separately from database and project
  business logic.

### Negative

- Every new user-facing feature needs a CLI command and a structured result
  contract.
- Live GUI inspection and control add an interface that needs explicit scoping
  and access control.

## Deferred implementation decisions

- Full CLI syntax and command grouping beyond the initial project list/create
  and GUI inspect/control workflow.
- Whether a CLI command runs embedded or connects to a background application
  process.
- How a CLI discovers and authenticates to a running GUI session.
- The exact UI state schema and set of supported interactions.
- The development transport used to connect the Vue shell to Go, and how UI
  automation commands are carried over the transport boundary.

Resolve these details before integrating a production desktop host or
GUI-automation transport. The Phase 1.5 slice can proceed with the project
workflow and a documented development transport choice.

## Phase 1.5 implementation

The project-screen automation contract is exposed through `ui.inspect` and
`ui.control` application methods. Both use the normal protocol transport.

The development HTTP bridge adds:

- `ui.inspect` returns the `project` screen, stable control metadata, and state.
- `ui.control` accepts `{id, value}` and operates `project-name` or
  `project-create` by semantic identifier.
- The Vue screen polls `ui.inspect` and updates its name and project list.
- The CLI connects to the running development server with `--server URL`.

Example:

```text
bento ui inspect --server http://127.0.0.1:8787 --json
bento ui control project-name Delta --server http://127.0.0.1:8787 --json
bento ui control project-create --server http://127.0.0.1:8787 --json
```
