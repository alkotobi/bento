# ADR-016: Layout persistence for the visual designer

## Status
Accepted

## Date
2026-12-08

## Context

Phase 4 delivered the client-driven layout engine: `layout.validate` and
`layout.resolve` accept a layout document inline and return a validated or
resolved result (ADR-015). There is no way to store a layout, so the Phase 5
visual designer cannot save an edited layout or reopen it. The designer's core
promise — create a layout, save it, reopen it, and render it with the same
renderer — needs a persistence boundary first.

Phase 5 also has to keep the GUI/CLI parity rule (ADR-011): whatever the
designer can do through the GUI must be reachable by the CLI. Persistence is the
smallest, most testable slice of that requirement and does not depend on the
drag-and-drop or grid-snapping decisions the designer UI still needs.

The durable project file format (ADR-009) and synchronization (ADR-010) remain
Proposed, so this decision deliberately does not pick a file layout. It defines
a transport-independent store and an in-memory implementation that a durable
backing store can later replace behind the same interface.

## Decision

### 1. Persistence is a validated store in `internal/layout`

Add a `layout.Store` interface with a memory implementation, mirroring
`project.Store`. `Save` validates the document against the same component
registry the render path uses, so only renderable layouts are stored; an invalid
document is rejected as `invalid_request` with the aggregated issue summary. The
store keeps `layout` free of host, transport, and designer dependencies.

### 2. A saved layout is an id, a name, and the versioned document

`layout.Saved` carries a store-assigned `id` (`l1`, `l2`, …), the document's
`name` echoed for quick listing, and the full `Layout`. Callers may pass an
explicit id to overwrite an existing saved layout; an empty id assigns the next
sequential one. Listing returns records in insertion order for deterministic
output.

### 3. Four services, one shared path for GUI and CLI

| Service | Purpose |
| --- | --- |
| `layout.save` | Validate and store (or overwrite) a layout |
| `layout.get` | Return one saved layout or `not_found` |
| `layout.list` | Return all saved layouts in insertion order |
| `layout.delete` | Remove a saved layout or `not_found` |

CLI: `bento layout save <json|file> [--id ID]`, `layout get <id>`,
`layout list`, `layout delete <id>`. The Vue service client exposes the same
methods with typed contracts, so the designer saves and reopens through the same
services the CLI calls.

### 4. Storage is in-memory for now

The memory store is the Phase 5 source of truth so the designer and CLI can be
built and tested without choosing the project file format. Durable persistence,
per-project association, and version migration stay deferred until ADR-009 is
accepted; the `Store` interface is the seam those changes plug into.

## Consequences

### Positive

- The designer can save and reopen layouts through tested, shared services.
- Invalid layouts are rejected at the boundary, so a broken document cannot be
  persisted and later fail to render.
- The transport-independent store keeps the core independent of NativeView and
  leaves a single seam for durable persistence.

### Negative / limitations

- Saved layouts are lost when the process exits until ADR-009 lands.
- Layouts are not yet scoped to a project; the store is global to the app.
- Overwriting with an explicit id replaces the whole document; there is no
  revision history or undo beyond the designer's own buffer.

## Deferred

- Durable/project-scoped storage and migration (ADR-009, ADR-010).
- Drag-and-drop, grid snapping, and property editing in the designer UI.
- Revision history, conflict detection, and multi-user synchronization.

## Implementation impact

- `internal/layout/store.go` — `Saved`, `Store`, and the memory implementation.
- `internal/app` — registers `layout.save|get|list|delete`; owns the store.
- `internal/cli` — `layout save|get|list|delete`.
- `web/src/service.ts` — typed persistence contracts and calls.
