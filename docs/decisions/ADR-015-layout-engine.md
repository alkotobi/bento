# ADR-015: Layout engine model, versioning, and renderer boundary

## Status
Accepted

## Date
2026-12-08

## Context

Phase 4 (docs/PLAN.md) needs the foundation of the visual designer: a versioned
layout format, component schema/properties, a component registry, data bindings,
layout validation, responsive rules, and a renderer that reads only JSON. The
designer arrives later (Phase 5) and must share the renderer, so nothing in this
phase may depend on designer state, drag-and-drop, or editing concerns.

docs/architecture.md §7–§9 already fixes the high-level shape: layouts are
versioned JSON, components/properties/bindings/responsive rules are separate
concepts, free positioning with optional snapping, and desktop/tablet/mobile
breakpoints. ADR-003 confirms versioned JSON as the storage format. What remains
is the concrete schema, where validation and responsive/binding resolution live,
and how the Vue renderer stays independent of the designer.

## Decision

### 1. Canonical model lives in Go, rendering lives in Vue

`internal/layout` defines the versioned model (`Layout`, `Component`, `Binding`,
`Breakpoint`, `Rect`), the component schema and registry, validation, responsive
resolution, and a resolved `RenderModel`. It imports only `core/apperr`.

The Vue renderer consumes a resolved `RenderModel`; it maps each node's `type` to
a registered Vue component. The renderer contains no layout parsing, validation,
or responsive logic, so it is a pure view over the model and cannot drift from
the canonical rules.

### 2. Layout JSON is explicitly versioned

`Layout.Version` must equal `layout.CurrentVersion` (1). A missing/older/newer
version is a validation issue (`unsupported_version`), not an implicit upgrade.
This makes version checks observable in tests, the CLI, and the GUI, and leaves
room for a future migration table without changing the wire shape.

### 3. Component schema is declarative and registry-validated

A `ComponentSchema` lists typed properties (`string`, `number`, `integer`,
`boolean`, `enum`, `color`), optional defaults, enum members, numeric bounds,
whether the component accepts a data binding, and its primary property (the one a
binding fills). The built-in registry (Phase 4) covers `heading`, `text`,
`number`, `date`, `checkbox`, `image`, `button`, and `divider`. Adding a component
is one schema entry plus its Vue node component; no shared code is special-cased.

Validation is strict: unknown types, duplicate ids, unknown properties, wrong
property types, out-of-range values, invalid rects, unknown breakpoints, and
invalid bindings are reported as structured `Issue`s. Unknown props are rejected
so typos surface early.

### 4. Data bindings are explicit and source-typed

A `Binding` has a source (`static` or `field`), an optional field name, and an
optional literal value. `field` bindings resolve against a caller-supplied record
map; `static` bindings return their literal. A binding fills the component's
primary property and is reported alongside it (`bound`, `value`) so callers can
distinguish bound and authored values. Only schema-declared bindable components
accept bindings.

Bindings deliberately reference data, not a database connection, keeping the
model transport- and provider-independent; callers supply the record.

### 5. Responsive rules are breakpoint overrides

Layouts carry ordered breakpoints (defaults: `mobile` 0–767, `tablet` 768–1023,
`desktop` 1024–∞). A component has a base rect and visibility plus per-breakpoint
`responsive` overrides for `rect` and `visible`. Resolution picks the breakpoint
containing the target width and merges the override over the base. Custom
breakpoints must cover the width axis contiguously from 0; otherwise validation
reports an issue. Override rects are whole rects (no partial field patching) to
keep the format unambiguous.

### 6. One resolution path for GUI and CLI

`layout.resolve` validates and returns a `RenderModel` for a width and record
data. The GUI renderer and `bento layout render` both use it, satisfying the
CLI/GUI parity rule (ADR-011) without duplicating responsive or binding logic in
TypeScript.

## Services and interfaces

| Service | Purpose |
| --- | --- |
| `layout.components` | Registry schemas plus the current version |
| `layout.validate` | `{valid, issues}` for a supplied layout |
| `layout.resolve` | Validated `RenderModel` for width + record data |

CLI: `bento layout components`, `bento layout validate <json|file>`, and
`bento layout render <json|file> [--width N] [--data <json>]`.

## Consequences

### Positive

- Designer and runtime will render through the same resolved model.
- Validation, responsive rules, and bindings live in one tested place.
- New components are additive: one schema plus one Vue node component.
- The GUI/CLI parity requirement is satisfied by the shared service.

### Negative / limitations

- The renderer is absolute-positioned; flow/grid layout is not part of Phase 4.
- Bindings target a single primary value; expressions, relationships, and
  computed fields are deferred.
- Only `rect` and `visible` can vary per breakpoint (not props).
- `layout.resolve` is a synchronous round-trip; live resize will later need
  debouncing or client-side breakpoint selection.

## Deferred

- Layout persistence, designer editing, undo/redo, drag-and-drop, snapping.
- Expression bindings, lists/repeaters, relationship fields, actions/events.
- Version migration table beyond a single supported version.
- Prop overrides and flow layouts per breakpoint.

## Implementation impact

- `internal/layout` — model, schemas/registry, validation, responsive + render.
- `internal/app` — registers `layout.*` services.
- `internal/cli` — `layout components|validate|render`.
- `web/src/service.ts` — typed layout contracts and service calls.
- `web/src/layout/*` — type→component registry, node components, renderer.
- `web/src/components/LayoutPreview.vue` — GUI load/validate/render panel.
