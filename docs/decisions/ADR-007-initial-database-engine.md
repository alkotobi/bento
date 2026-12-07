# ADR-007: Initial database engine

## Status
Accepted (amended in part by ADR-013: the second engine is MySQL, not PostgreSQL)

## Date
2026-12-07

## Context

`docs/bento_mobile_ready_architecture.md` §7 and `docs/architecture.md` §5 call
for a provider/adapter architecture over databases, starting from one engine and
validating the abstraction with a second. The decision needed before Phase 2 is
which engine is first and which driver backs it.

## Options

### Option A: SQLite first, pure-Go driver (modernc.org/sqlite)
- Advantage: no cgo → portable builds and simple provider tests; SQLite is an
  ideal local, embeddable engine and matches the "managed project" mode.
- Disadvantage: adds a third-party dependency (recorded in `docs/DEPENDENCIES.md`
  in Phase 2, per AGENTS.md); must be validated for the project's workload.

### Option B: SQLite first, cgo driver (mattn/go-sqlite3)
- Advantage: mature, well-known driver.
- Disadvantage: pulls cgo into the provider test matrix and complicates
  cross-compilation. Rejected for the first milestone while the provider is
  validated.

### Option C: PostgreSQL first
- Advantage: exercises a networked, multi-user engine early.
- Disadvantage: heavier setup; the local/offline "managed project" use case is
  better served by an embeddable engine. Deferred as the second engine.

## Decision

**SQLite first**, backed by a **pure-Go driver** (Option A). SQLite serves the
local, offline "managed project" operating mode and is trivially embeddable.
A second provider — **PostgreSQL** — is the validation target that proves the
provider interface is genuinely database-independent, per §7.

> **Amendment (ADR-013):** the second provider implemented next is **MySQL**;
> PostgreSQL is deferred to a later provider. The reasoning and the MySQL-specific
> implementation are recorded in ADR-013.

This is a Phase 2 decision. The driver dependency is **not** added in Phase 1;
it is introduced together with `docs/DEPENDENCIES.md` when the provider is
implemented.

## Consequences

### Positive
- cgo-free initial build; provider tests stay pure and fast.
- Matches the offline-first local use case.
- A clear, second engine is already chosen to validate the abstraction.

### Negative
- A dependency is deferred but inevitable; its version and license must be
  reviewed at introduction.

### Risks
- Pure-Go SQLite performance and feature coverage (e.g. extensions) may not
  match a cgo build for later workloads; revisit if profiling shows a problem.

## Implementation impact

- Phase 2 adds `internal/database` with a `Provider` interface and a `sqlite`
  provider plus a `postgres` provider; the driver dependency lands then.
- No Phase 1 code depends on any database engine.

## Reconsideration conditions

- A non-SQLite engine is a hard requirement for the first release.
- A cgo-free driver fails to meet a performance or feature requirement that a
  cgo driver or server engine would, and the cross-compilation cost is accepted.
