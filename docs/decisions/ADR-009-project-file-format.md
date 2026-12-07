# ADR-009: Project file format and durable store

## Status
Proposed (recommended option recorded; awaiting owner acceptance)

## Date
2026-12-08

## Context

Phase 1 established the `project.Store` seam and Phase 4–5 established the
`layout.Store` seam; both are in-memory, global-to-the-app, and process-local.
ADR-016 and ADR-017 explicitly defer "durable / project-scoped storage and
version migration" to this decision, and `database.connect` currently takes an
inline `DSN` that is never persisted.

docs/architecture.md already fixes the high-level shape: layouts are versioned
JSON (ADR-003), external databases are non-destructive by default, the canonical
model lives in Go behind a transport-independent store, and the designer/runtime
share the renderer. What remains open is the on-disk artifact: its container,
what it holds, how secrets are handled, and how it plugs into the existing
`Store` seams without breaking GUI/CLI parity (ADR-011).

This decision defines the single-writer durable project. Multi-writer
synchronization, mobile, and authentication are out of scope and remain owned by
ADR-010, ADR-008, and Phase 9 respectively.

## Decision

The decision is a set of nine related sub-decisions. For each, the **recommended**
option is recorded; alternatives are listed so the owner can override any one on
review.

### 1. Container format — one self-describing JSON file

One `bento.json` per project, holding a top-level `formatVersion`. This extends
ADR-003's "versioned JSON, never HTML" rule to the whole project, keeps the
artifact openable with any text tool, and stays serializable by the Go core and
the Vue client alike.

- Alternative A: a directory bundle (`project.json` + `layouts/` + assets).
  Rejected for now: more moving parts before sync exists; revisit if projects
  grow binary assets (ADR-010 / Phase 8 export).
- Alternative B: a binary or SQLite blob. Rejected: opaque, not diffable, and the
  project file itself is not a user database.

### 2. Top-level version and a migration chain

A single integer `formatVersion` plus a `Migrate(from, to)` function chain (one
step per bump). Phase 8's "version migrations" and ADR-010 reuse this chain
rather than inventing a second one. On open, the loader validates
`formatVersion` and runs the chain; an unknown newer version is refused, never
silently misread.

- Alternative: per-subtree versions. Rejected: coordination cost with no benefit
  while the project is one artifact and single-writer.

### 3. Layouts are project-scoped

Saved layouts nest under the project, keyed by the store-assigned id
(`"layouts": [ { "id": "l1", ...document } ]`), which unblocks ADR-016's
deferred "per-project association". The file-backed `layout.Store` returns only
its project's layouts, so the `memoryStore` seam swaps cleanly.

- Alternative: a global layouts directory referenced by the project. Rejected:
  duplicates the global store and reintroduces the scoping gap ADR-016 punted.

### 4. Connection configuration persists, but not the live secret

The project stores the **non-secret shape** of each connection: engine name,
connection name, mode, and allow-writes, plus a `dsnRef` pointer. The DSN
(which may carry a password) is resolved at connect time from a separate source
(see #5). This keeps `database.connect`'s ad-hoc behavior portable without
writing a credential into the project.

- Alternative: store the full DSN inline. Rejected: a project would then carry a
  live secret, contradicting the non-destructive principle and the secret scan.

### 5. Credential security — secrets live outside the project file

Secrets are read from a separate, non-committed source at connect time, in
priority: 1) the operating-system keyring / secret store, 2) an environment
variable named by `dsnRef`, 3) a per-project `credentials` sidecar that is
git-ignored. The project file itself is committed-safe and scrubbed of secrets.
This pre-figures Phase 9 "credential protection" without blocking the file
format.

- Alternative: plaintext-in-file. Rejected: commits a live password.
- Alternative: reference-only (no resolution path). Rejected: connect would need
  an out-of-band convention per user.

### 6. The project holds a database reference, not the database bytes

The connection config references the database (a file path or DSN template), not
an embedded copy. This keeps ADR-013 engines (SQLite, MySQL) portable and the
project openable without copying or, worse, mutating a user's data — preserving
the non-destructive-by-default commandment.

- Alternative: embed the SQLite DB in the project. Rejected: couples a portable
  app to one engine's storage and risks destructive writes to user data.

### 7. Explicit open/save on a new durable store, with atomic writes

Add a file-backed `Store` implementing the existing transport-independent
`project.Store` and `layout.Store` interfaces. Lifecycle is explicit:
`project.open <path>` loads and migrates, `project.save` writes. GUI/CLI parity
(ADR-011) is preserved: the same `save`/`open` services back both
`bento project save|open`. Writes are **atomic**: serialize to a temp file and
`rename` over the target, so a crash never leaves a half-written project.

- Alternative: autosave on every change. Rejected as the default: surprising and
  hard to reason about for a single-writer; can be layered on later.
- Alternative: in-place overwrite. Rejected: not crash-safe.

### 8. Portable, deterministic, scrubbed serialization

Serialization is deterministic (stable key order) so projects diff cleanly and
are export/import-friendly (Phase 8). The serializer scrubs any secret field
before writing, and `scripts/scan_secrets.sh` is the gate that stays green — a
project with an inline secret fails the build.

- Alternative: emit raw and rely on `.gitignore`. Rejected: a single overlooked
  credential leaks; the scan enforces scrubbing instead.

### 9. Single-writer scope

ADR-009 defines a **single-writer durable project** only. Multi-writer
concurrency, conflict detection, and synchronization are deferred to ADR-010.
Atomic temp+rename (in #7) is enough for one writer; locking and sync are not in
scope.

### 10. Image/attachment storage — the project holds a reference, not the bytes

Today the `image` component's `src` is a bare string and a `field` binding only
reads a key from the caller-supplied record map (ADR-015 `binding.go`), so an
attachment has nowhere durable to live. Two new pieces plus a new seam are added,
on the same principle as #6 (reference, never bytes).

**(a) A `MediaStore` seam, mirroring `project.Store` / `layout.Store`.**
Transport-independent and swappable, with a single default implementation:
local disk at `~/.config/bento/projects/<projectId>/media/<id>.<ext>`.
Later adapters (an encrypted store a la Mcloud, an S3-compatible remote) plug in
behind the same interface; ADR-009 does not pick among them.

| Method | Purpose |
| --- | --- |
| `Put(id, bytes, meta)` | Store one blob; `sizeBytes`/`mime` captured into the manifest |
| `Get(id)` | Return the bytes or `not_found` |
| `List()` | Return the manifest rows in insertion order |

**(b) A non-secret `assets` section in the project file.** Each row is metadata
plus a reference, **never the bytes**:

```
"assets": [
  { "id": "m1", "kind": "image|file", "mime": "image/png",
    "sizeBytes": 4096, "name": "hero.png", "createdAt": "<ts>",
    "ref": "<media-store id>" }
]
```

**(c) A small `src` scheme for the `image` component.** `src` resolves in this
order: 1) an `asset://<id>` reference → looked up in `assets`, then fetched by
`MediaStore`; 2) a `field` binding → still a literal/key, for record-supplied
URLs; 3) a bare value → treated as an external URL/relative path. Both the Go
core (preview, CLI) and the Vue client (`web/src/services/media.ts`) must
resolve the scheme identically (ADR-006 typed contract).

- Alternative A: embed bytes as a base64 data-URI inline in the project JSON.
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
- The migration chain and the secret path are designed once, ahead of ADR-010
  and Phase 9, rather than bolted on.

### Negative / limitations
- Single-writer only: two processes writing one project will race; sync is
  ADR-010.
- Credentials need an external source (keyring/env/sidecar) to exist; a user
  with none set gets a connect-time error, not silent failure.
- The file format is one JSON document; large asset sets would need the
  directory-bundle alternative (#1, Alternative A).
- The default `MediaStore` is local disk, so a project that *references* assets
  is not self-contained until the media directory is exported alongside it;
  export/import (Phase 8) must carry that directory too.

### Risks
- An external keyring is platform-dependent; the env/sidecar fallbacks keep the
  format usable where no keyring exists.
- The `dsnRef` convention is new; both the Go core and the Vue client must
  resolve it the same way (mitigated by shared typed contracts, ADR-006).

## Deferred
- Multi-writer concurrency, conflict detection, and synchronization → ADR-010.
- Mobile project layout → ADR-008.
- Authentication and the permission model → Phase 9.
- Engine selection and capabilities → ADR-004 / ADR-007 / ADR-013.
- Layout document schema and versioning → ADR-003 / ADR-015.
- Non-default `MediaStore` adapters (encrypted / remote) and a dedicated
  `attachment` component → later phases; the `asset://` scheme lets both land
  without changing the project format.

## Reconsideration conditions
- Assets become first-class (images, templates) → revisit #1 (directory bundle).
- Multi-user or cloud sync is required → revisit #9 (sync is ADR-010).
- No cross-platform keyring can be agreed → revisit #5 (sidecar-first).
- A second writer must coexist before ADR-010 → escalate #9.

## Implementation impact
- `internal/project` — file-backed `Store` implementing the existing interface;
  a durable `Project` document with `formatVersion`, nested `layouts`, and
  connection configs; `Migrate` chain; atomic temp+rename write; secret
  scrubbing on save, secret resolution on open.
- `internal/layout` — the file-backed layout store scoped to a project (#3),
  swapping in behind the ADR-016 seam.
- `internal/app` — `project.open|save` services (with `project.delete`/`list` as
  needed), owning the chosen store; `database.connect` resolves `dsnRef` for
  credentials (#4/#5).
- `internal/cli` — `bento project open|save` for GUI/CLI parity (ADR-011).
- `web/src/service.ts` — typed `project.open|save` contracts mirroring the CLI.
- `scripts/scan_secrets.sh` — verify a saved project stays scrubbed.
- `internal/media` — the `MediaStore` seam plus the local-disk implementation.
- `internal/app` / `internal/cli` — `asset list|get` services and the `assets`
  section writer/reader on save/open, for parity with `database.connect`.
- `web/src/services/media.ts` — `asset://`/`field`/bare-value resolution for
  `ImageNode.vue`, sharing the typed contract with the Go path.
