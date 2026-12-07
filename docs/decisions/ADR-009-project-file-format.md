# ADR-009: Project file format and durable store

## Status
Accepted

## Date
2026-12-08

## Context

Phase 1 established the `project.Store` seam and Phase 4–5 established the
`layout.Store` seam; both are in-memory, global-to-the-app, and process-local.
ADR-016 and ADR-017 explicitly defer "durable / project-scoped storage and
version migration" to this decision, and `database.connect` currently takes an
inline `DSN` that is never persisted.

docs/architecture.md already fixes the high-level shape: layouts are versioned
JSON, external databases are non-destructive by default, the canonical model
lives in Go behind a transport-independent store, and the designer/runtime share
the renderer. What remains open is the on-disk artifact: its container, what it
holds, how secrets are handled, and how it plugs into the existing `Store` seams
without breaking GUI/CLI parity (ADR-011).

This decision defines the single-writer durable project. Multi-writer
synchronization and mobile support are out of scope, and authentication remains
Phase 9.

## Decision

The decision is a set of ten related sub-decisions. The owner has decided the
format-defining items and the review items recorded in the body; alternatives
are kept for context.

### 1. Container format — one self-contained ZIP bundle

One `<name>.bento` file per project: a ZIP archive whose root holds
`project.json` (the canonical, versioned document) and `media/<id>.<ext>` for
referenced asset bytes (#10). `project.json` carries a top-level `formatVersion`.
This extends the "versioned JSON, never HTML" rule to the project document,
keeps the document inspectable/extractable with any ZIP+text tool, and makes the
whole artifact portable and self-contained.

- Alternative A: a plain directory bundle. Rejected for portability: users copy
  one file, not a tree; the ZIP is the same layout in an archive.
- Alternative B: a single JSON document with media referenced outside it.
  Rejected: not self-contained; export would need a second container.
- Alternative C: a single binary or SQLite blob. Rejected: no inspectable document
  members, not diffable as text, and the project file itself is not a user
  database.

### 2. Top-level version and a migration chain

A single integer `formatVersion` in the bundle's `project.json`, starting at 1,
plus a `Migrate(from, to)` function chain (one step per bump). Phase 8's "version
migrations" reuse this chain rather than inventing a second one. On open, the
loader validates `formatVersion` and runs the chain **in memory**; an unknown
newer version is refused (`unsupported_format_version`), never silently misread.
The migrated document is written only on the next save, and the first save of a
migrated project keeps a `.bak` of the original bundle.

- Alternative: per-subtree versions. Rejected: coordination cost with no benefit
  while the project is one artifact and single-writer.

### 3. Layouts are project-scoped

Saved layouts nest under the project in the bundle's `project.json`, keyed by the
store-assigned id (`"layouts": [ { "id": "l1", ...document } ]`), which unblocks
ADR-016's deferred "per-project association". The file-backed `layout.Store`
returns only its project's layouts, so the `memoryStore` seam swaps cleanly.

- Alternative: a global layouts directory referenced by the project. Rejected:
  duplicates the global store and reintroduces the scoping gap ADR-016 punted.

### 4. Connection configuration persists, but not the live secret

The project stores the **non-secret shape** of each connection: engine name,
connection name, mode, and allow-writes, plus a `dsnRef` pointer. The DSN
(which may carry a password) is resolved at connect time from the OS keyring via
`dsnRef` (see #5). This keeps `database.connect`'s ad-hoc behavior portable
without writing a credential into the project.

- Alternative: store the full DSN inline. Rejected: a project would then carry a
  live secret, contradicting the non-destructive principle and the secret scan.

### 5. Credential security — secrets live only in the OS keyring

A connection's `dsnRef` is a key into the operating-system keyring / secret
store (macOS Keychain, Windows Credential Manager, Secret Service). At connect
time the core resolves `dsnRef` there; the project file itself is committed-safe
and never contains a secret. If no keyring entry exists, the connect fails with
a typed `credential_unavailable` error rather than failing silently.

- Alternative: an environment variable named by `dsnRef`. Rejected by the owner:
  env vars leak into process listings, shells, and CI logs.
- Alternative: a git-ignored credentials sidecar. Rejected by the owner: one more
  unencrypted secret on disk to protect.
- Alternative: plaintext-in-file. Rejected: commits a live password.

### 6. The project holds a database reference, not the database bytes

The connection config references the database (a file path or DSN template), not
an embedded copy. This keeps ADR-013 engines (SQLite, MySQL) portable and the
project openable without copying or, worse, mutating a user's data — preserving
the non-destructive-by-default commandment.

- Alternative: embed the SQLite DB in the project. Rejected: couples a portable
  app to one engine's storage and risks destructive writes to user data.

### 7. One active project: explicit open/save/save-as/close, atomic writes

A file-backed store implements the transport-independent `project.Store` and
`layout.Store` seams for exactly one active project at a time. Lifecycle:
`project.open <path>` loads and migrates and replaces any current project;
`project.create` starts an in-memory project that is not on disk; `project.save`
writes the active project to its current path (requiring `save-as` when it has
none); `project.save-as <path>` writes and adopts a new path; `project.close`
releases the project and its lock. When the active project has unsaved changes,
`open`, `close`, and `create` prompt for confirmation; declining leaves it
active. GUI/CLI parity (ADR-011) is preserved through
`bento project open|create|save|save-as|close`. The lifecycle services return
typed errors (`read_only`, `credential_unavailable`,
`unsupported_format_version`, `migration_failed`, `media_not_found`) rather than
bare strings. Writes are **atomic**: build a temp bundle in the target directory
and `rename` over the target, so a crash never leaves a half-written project.

- Alternative: autosave on every change. Rejected as the default: surprising and
  hard to reason about for a single-writer; can be layered on later.
- Alternative: in-place overwrite. Rejected: not crash-safe.

### 8. Portable, deterministic, scrubbed serialization

`project.json` is serialized deterministically for a given document state
(stable key order, UTF-8, trailing newline) so it diffs cleanly and is
export/import-friendly (Phase 8). Timestamps (`createdAt`, `updatedAt`) are
persisted as RFC3339 UTC and are part of that state: a save that changes
`updatedAt` legitimately changes the bytes. The ZIP wrapper is written with
sorted member order and normalized entry timestamps so the whole artifact is
reproducible; the canonical diff target is the extracted `project.json`. The
serializer scrubs any secret field before writing. Unknown top-level
fields/sections are preserved across load and save after known fields are
validated, so an older build round-trips data written by a newer one.
`scripts/scan_secrets.sh` currently scans only Go/TS/Vue/JS/C sources, not JSON,
so it must be extended to extract and scan the bundle's `project.json` in this
work — an inline secret in a project file must fail the build.

- Alternative: emit raw and rely on `.gitignore`. Rejected: a single overlooked
  credential leaks; the scan enforces scrubbing instead.

### 9. One writer; additional openers are read-only

This ADR defines a **single-writer durable project**. A writer holds an advisory
lock for the session (a `<name>.bento.lock` sidecar next to the bundle, which
survives the temp+rename replacement of the bundle itself). The sidecar is only
a lock target: acquiring the advisory lock is the signal, so a leftover file from
a crash does not by itself force read-only. A second opener that cannot acquire
the lock opens the project **read-only**: it can read layouts and media but
`project.save`/`save-as` return a typed `read_only` error. Closing the writer
releases the lock.

Multi-writer concurrency, conflict detection, and synchronization remain
deferred to a later synchronization decision; the lock only prevents silent
last-write-wins.

- Alternative: refuse the second opener outright (`already_open`). Rejected by
  the owner: read-only inspection is useful and safe.
- Alternative: no lock (last-write-wins). Rejected: silent data loss.

### 10. Image/attachment storage — the project holds a reference, not the bytes

Today the `image` component's `src` is a bare string and a `field` binding only
reads a key from the caller-supplied record map (ADR-015 `binding.go`), so an
attachment has nowhere durable to live. The project document holds metadata and a
reference, never the bytes; bytes live in the bundle's `media/` (same principle
as #6).

**(a) A `MediaStore` seam, mirroring `project.Store` / `layout.Store`.**
Transport-independent and swappable. The default implementation stores blobs
inside the bundle as `media/<id>.<ext>`, so the project is self-contained. Later
adapters (an encrypted store, an S3-compatible remote) plug in behind the same
interface; ADR-009 does not pick among them.

| Method | Purpose |
| --- | --- |
| `Put(id, bytes, meta)` | Store one blob; `sizeBytes`/`mime` captured into the manifest |
| `Get(id)` | Return the bytes or `not_found` |
| `List()` | Return the manifest rows in insertion order |

**(b) A non-secret `assets` section in the bundle's `project.json`.** Asset ids
are sequential (`m1`, `m2`, ...), there is no content dedupe, and `id` is also
the `media/` member id. Each row is metadata plus that reference, **never the
bytes**:

```
"assets": [
  { "id": "m1", "kind": "image|file", "mime": "image/png",
    "sizeBytes": 4096, "name": "hero.png", "createdAt": "<ts>" }
]
```

**(c) A small `src` scheme for the `image` component.** After any binding is
applied, the resulting `src` value is interpreted as: 1) an `asset://<id>`
reference → looked up in `assets`, then read from the bundle's `MediaStore`;
2) anything else → a literal external URL, relative path, or a URL supplied by a
`field` binding. For `asset://`, Go's `layout.resolve` rewrites `src` to a
**media URL** served by the transport adapter's read-only media endpoint; the Vue
client loads that URL directly and never accesses bundle bytes. CLI rendering
resolves the same lookup to a local path. The transport adapter owns the base
URL, so the scheme is identical across hosts (ADR-006).

- Alternative A: embed bytes as a base64 data-URI inline in `project.json`.
  Rejected: blows up the diffable artifact, breaks determinism (#8), and ties
  portability to the container.
- Alternative B: store blobs inside the app's own SQLite as `BLOB`.
  Rejected: same reason as #6 — couples a portable project to one engine and
  risks destructive writes to user data.
- Alternative C: a companion `attachment` component (a list of asset refs)
  alongside the single `image` component. **Deferred** to a later phase; the
  `src` scheme above is enough to render `image` and unblocks Phase 6 forms.

## Consequences

### Positive
- One durable artifact replaces three in-memory seams (`project.Store`,
  `layout.Store`, and ad-hoc `database.connect`) behind the same interfaces, so
  no call site changes shape.
- Projects become openable, closable, portable, and commit-safe, unblocking
  Phase 6–8 workflows (save/reopen a built app, export/import, migrations).
- The migration chain and the secret path are designed once, ahead of Phase 9,
  rather than bolted on.

### Negative / limitations
- Single-writer only: one writer holds the lock; other openers are read-only.
  Sync is out of scope.
- Credentials are keyring-only (owner choice); if the OS has no usable keyring or
  the `dsnRef` entry is missing, connect fails with `credential_unavailable`.
- Every save rewrites the whole bundle, so cost grows with media size; the inner
  `project.json` is the diffable artifact, not the ZIP bytes.

### Risks
- A cross-platform keyring library is a new dependency; it must be recorded in
  `docs/DEPENDENCIES.md` before implementation.
- ZIP compression/entry metadata can vary between writers; the writer normalizes
  entry order and timestamps to keep the bundle reproducible.
- The `dsnRef` convention is new; only Go resolves it, and the Vue client
  receives resolved media URLs rather than keyring access (typed contracts,
  ADR-006).

## Deferred
- Multi-writer concurrency, conflict detection, and synchronization → later
  synchronization decision.
- Mobile project layout → later mobile decision.
- Authentication and the permission model → Phase 9.
- Engine selection and capabilities → ADR-007 / ADR-013.
- Layout document schema and versioning → ADR-015.
- Media size/MIME limits, filename sanitization, and automatic GC → later
  phases; deletion is explicit.
- Non-default `MediaStore` adapters (encrypted / remote) and a dedicated
  `attachment` component → later phases; the `asset://` scheme lets both land
  without changing the project format.

## Reconsideration conditions
- Bundle size or ZIP reproducibility becomes a problem → revisit #1 (directory
  bundle vs ZIP).
- Multi-user or cloud sync is required → revisit #9 (sync is out of scope).
- No cross-platform keyring can be supported → revisit #5 (keyring-only).
- A second writer must coexist → revisit #9 (read-only openers).

## Implementation impact
- `internal/project` — ZIP-backed `Store`: read/write the bundle's
  `project.json` + `media/`; a durable document with `formatVersion`, nested
  `layouts`, connection configs, assets, and `createdAt`/`updatedAt`; `Migrate`
  chain; atomic temp+rename; sidecar session lock; read-only mode; secret
  resolution via `dsnRef` in the OS keyring.
- `internal/layout` — the project-scoped layout store behind the ADR-016 seam;
  `layout.resolve` rewrites `asset://` to a media URL.
- `internal/app` — `project.open|create|save|save-as|close` services owning the
  single active project and lock; `database.connect` resolves `dsnRef` via the
  keyring; `asset list|get|put|delete` services.
- `internal/cli` — `bento project open|create|save|save-as|close` and asset
  commands for GUI/CLI parity (ADR-011).
- `web/src/service.ts` — typed `project.*` contracts mirroring the CLI.
- transport adapter — a read-only media endpoint backing `asset://` URLs; the
  base URL is host-supplied (HTTP bridge today, NativeView later).
- `internal/media` — the `MediaStore` seam plus the ZIP-backed default.
- `web/src/layout/nodes/ImageNode.vue` — loads the media URL produced by
  `layout.resolve`; no client-side bundle access.
- `scripts/scan_secrets.sh` — extract and scan the bundle's `project.json`.
- `docs/DEPENDENCIES.md` — record the cross-platform keyring library.
- Tests — bundle round-trip, migration, lock/read-only, media URL resolution,
  and secret-scan coverage.
