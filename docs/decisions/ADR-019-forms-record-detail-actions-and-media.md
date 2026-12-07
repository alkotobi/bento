# ADR-019: Forms, record detail, actions, and media delivery

## Status
Accepted

## Date
2026-12-08

## Context

The layout engine (ADR-015), persistence (ADR-016), and designer (ADR-017) render
read-only primitives. Phase 6 needs editable forms, record-detail screens that
receive a record, button actions wired to application services, and a way for the
renderer to load stored media. These decisions were deferred because they change
the layout schema and add runtime behaviour that must stay consistent across the
GUI, the CLI, and the future NativeView host.

Two constraints shape the decision. First, layouts remain structured, versioned
JSON; no generated HTML or embedded handlers. Second, the renderer must not carry
business logic: it renders the resolved model and emits intents that the host
executes through the existing typed service contracts.

## Options

### A. Inline actions on component props

Each button carries its action object in `props`. Advantages: one place to author.
Disadvantages: duplicated definitions, no shared validation, harder to reference
the same action from a form and a list, and component props become a mixed bag of
presentation and behaviour.

### B. Layout-root action registry keyed by id

Layouts declare an `actions` map; components reference an action by `actionId`.
Advantages: reusable, one validation pass, a clear separation between presentation
and behaviour, and a natural place to add actions later without touching component
schemas. Disadvantages: one extra indirection and an id-reference integrity check.

### C. Server-side action handlers

Actions round-trip through a new backend command. Advantages: one execution path.
Disadvantages: interactive navigation and form state become network round-trips;
the renderer still needs local field values; overkill while there is a single
local service process.

## Decision

### 1. Actions live at the layout root and components reference them by id

A layout may declare `actions` as an object keyed by action id. A component may
set `actionId`; only buttons may reference an action in this slice. Validation
rejects unknown ids, duplicate/empty ids, and actions attached to non-button
components. The action registry is optional, so existing layouts stay valid.

### 2. The first action set

- `navigate` — switch to a saved layout id, carrying the current record context.
- `record.create` / `record.update` / `record.delete` — apply the layout's field
  inputs against a table through the existing record services.
- `script.run` — run the inline script source through the existing sandbox.
- `openUrl` — open an absolute `http`/`https` URL.

Record actions use a table name plus an optional `keyField` (default `id`) to
build the record key from the current context. Field components declare the
record `field` they edit, so a form's values are collected from the rendered
fields, not from position-specific wiring.

### 3. Layout schema bumps to version 2, and version 1 still loads

`CurrentVersion` becomes 2. `Validate` accepts version 1 and version 2; saving
normalizes a version 1 document to version 2, so the durable store only gains
new documents. New fields (`actions`, `actionId`, the `field` component) are
additive, and the render model echoes the source version.

### 4. Record detail is context, not a special component

A record-detail screen is an ordinary layout resolved with a record map. The host
holds a navigation context of `{ layoutId, recordId }`, loads the record through
the record services, and passes its fields as the resolve data. Bound primitives
render the detail; forms use `field` components. No bespoke detail container is
introduced.

### 5. Media is served over HTTP; `asset://` is a client alias

Stored assets are served by the local bridge at `GET /assets/{id}` with the
stored MIME type and `Cache-Control`. The Vue renderer rewrites `asset://<id>` to
that URL. This works in the browser and any WebView today and does not depend on
unverified NativeView custom-scheme support. The endpoint is loopback-only, like
`/rpc`; a production access token remains a later concern.

### 6. Action execution is host-side and uses typed services

The renderer emits `(actionId)` and field-value updates. The Vue runtime resolves
the action from the render model and calls the existing typed services
(`layout.get/resolve`, `database.records.*`, `script.run`). The backend gains no
action engine and no new business rules. A CLI action command is deferred until a
scripted runtime surface is needed.

## Consequences

### Positive

- Layouts stay declarative, versioned, and free of handlers or generated HTML.
- Actions are validated once and reusable; presentation and behaviour stay apart.
- Forms and detail screens reuse the existing resolver, bindings, and services.
- Version 1 documents keep loading; only saves move to version 2.
- Media works without guessing NativeView capabilities.

### Negative / limitations

- Record actions assume a single-column key (`keyField`, default `id`).
- Navigation is a simple layout/record switch; there is no history or router yet.
- `openUrl` is limited to absolute `http`/`https` URLs and opens in the host.
- `script.run` actions are inline source in this slice; stored scripts are later.
- The `/assets/{id}` endpoint has no authentication beyond loopback binding.

### Risks

- Composite keys and relations will need a richer action/key contract.
- Inline scripts in layouts widen the trust boundary; the existing sandbox and
  the future permission model remain the mitigation.

## Implementation impact

- `internal/layout/action.go` (new) — action model, types, validation.
- `internal/layout/layout.go`, `component.go`, `validate.go`, `render.go`,
  `store.go` — version 2, `actions`/`actionId`, the `field` schema, upgrades.
- `internal/project/layout_store.go` — upgrade-before-validate on save.
- `internal/app/media.go` (new), `internal/transport/http.go`,
  `cmd/bento-server/main.go` — `GET /assets/{id}`.
- `web/src/service.ts`, `web/src/layout/*`, `web/src/designer/*` — asset URLs,
  field node, action events, the runtime, and designer support.
- Tests under `internal/layout`, `internal/app`, `internal/transport`, and
  `web/src`.

## Reconsideration conditions

- NativeView confirms a stable custom-scheme API for media.
- A router or multi-screen navigation model is required.
- Actions need server-side audit, automation, or CLI parity.
- Record keys become composite or relations are introduced.
