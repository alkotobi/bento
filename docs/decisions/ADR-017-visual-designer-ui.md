# ADR-017: Visual designer UI boundaries and editing model

## Status
Accepted

## Date
2026-12-08

## Context

Phase 5 (docs/PLAN.md) needs a working visual designer on top of the layout
engine (ADR-015) and its persistence services (ADR-016). ADR-016 deliberately
deferred drag-and-drop, grid snapping, and property editing until the editing
model was decided. The designer must build layouts that the existing
`layout.validate`/`layout.resolve` path accepts, so its output cannot drift from
the canonical model.

The editing surface also has to stay testable without a browser, a network, or a
live backend. The layout engine owns validation, bindings, and responsive
resolution; the renderer owns presentation. The designer needs a third role:
transient editing state (selection, grid, undo/redo) that is neither persisted
nor part of the render model.

## Options

### Option A — Editing logic inside Vue components

Advantages: few files, direct access to component state.
Disadvantages: snapping and history become untestable except through mounted
components; behaviour leaks across components; easy to duplicate.

### Option B — A framework-independent editing store plus thin Vue views

Advantages: snapping, mutation, and undo/redo are pure and unit-testable; views
stay declarative; the same operations can later back a CLI or scripted authoring
surface.
Disadvantages: one more module and a small amount of plumbing.

### Option C — Server-driven editing (every edit round-trips through Go)

Advantages: one authoritative model.
Disadvantages: drag feedback needs a network round-trip; the designer would
depend on the transport for pointer moves; overkill while ADR-009 is unset.

## Decision

### 1. A TypeScript editing store, separate from the renderer

Add `web/src/designer/model.ts` and `web/src/designer/store.ts`. The model holds
pure helpers (grid snapping, rect clamping, schema defaults, id allocation,
design-surface render nodes). The `DesignerStore` holds the working `Layout`,
selection, grid/snap settings, and undo/redo history. It depends only on the
typed service contracts, not on Vue rendering or the transport.

The store is `reactive` so views observe it, but every mutation is a plain method
that a unit test can call directly. This satisfies the "same operations, one
place" rule without coupling history to component lifecycles.

### 2. Snapping is an editing concern, not a model concern

Grid size (default 8) and a snap toggle live in the store. Snapping rounds
positions and sizes to the grid and clamps coordinates to non-negative values
and a minimum size of one pixel. Snapping never enters the layout JSON: a snapped
layout is ordinary integer rects, so the engine, CLI, and renderer stay unaware
of the designer.

Free positioning remains the default; snapping is optional and can be disabled
per session (docs/architecture.md §8).

### 3. Snapshot undo/redo with one history entry per gesture

Undo/redo stores whole-layout snapshots (structured clones) with a bounded
history. Discrete edits (add, delete, property change, binding change) record one
entry. Pointer drags and resizes call `beginGesture()`, stream `dragRect()`
updates without history, and record a single entry on `endGesture()`, so an
entire drag undoes as one step. Layout names are not part of history.

### 4. The design surface reuses node components; preview reuses the engine

`DesignerCanvas` positions components from their base rects and renders each one
with the shared `rendererFor(type)` node component, so authoring shows the same
primitives as runtime. It does not implement bindings or responsive resolution.
Preview mode calls the existing `layout.resolve` service and renders through
`LayoutRenderer`, so preview and runtime share one path.

### 5. The designer only produces standard layout documents

Every save goes through `layout.save`, which validates against the same registry
the renderer uses (ADR-016). The designer cannot store a document the engine would
refuse, and the CLI can inspect, validate, and render exactly what the GUI saved.

## Consequences

### Positive

- Snapping, mutation, and undo/redo are unit-testable without mounting Vue.
- The renderer stays free of editing concerns, and editing stays free of
  validation/binding logic.
- Designer output is a normal versioned layout, preserving GUI/CLI parity.
- Undo granularity matches user intent (one entry per drag).

### Negative / limitations

- The working layout is client-side; concurrent editors are not reconciled
  (deferred with ADR-010).
- Text property edits record one history entry per input event; a future pass may
  coalesce them.
- The design surface shows authored props, not live bound data; bindings are
  previewed through `layout.resolve`, not on the editing surface.
- Grid snapping applies to integer rects only; there is no alignment/guide system.

### Risks

- Snapshot history is memory-bound on very large layouts; the bounded history
  limit mitigates this.

## Implementation impact

- `web/src/designer/model.ts` — snapping, clamping, defaults, id allocation.
- `web/src/designer/store.ts` — working layout, selection, grid, gestures, undo/redo.
- `web/src/components/DesignerPalette.vue` — component palette and drag source.
- `web/src/components/DesignerCanvas.vue` — free-positioned editing surface.
- `web/src/components/PropertyEditor.vue` — rect, props, visibility, binding edits.
- `web/src/components/LayoutDesigner.vue` — toolbar, save/load, preview orchestration.
- `web/src/App.vue`, `web/src/style.css` — mount and style the designer.
- Tests under `web/src/designer/` and `web/src/components/`.

## Reconsideration conditions

- ADR-009/ADR-010 land and layouts become project-scoped and synchronized.
- Multiple simultaneous editors or conflict detection are required.
- A command/event model is needed for scripted authoring or collaborative undo.
