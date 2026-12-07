# ADR-013: MySQL as the second database provider

## Status
Accepted

## Date
2026-12-08

## Context

ADR-007 fixed SQLite as the first database engine and named **PostgreSQL** as the
second provider that proves the provider interface is genuinely engine
independent (`docs/bento_mobile_ready_architecture.md` §7). Before implementing
the second provider, the owner chose **MySQL** instead of PostgreSQL as the next
engine. MySQL and MariaDB are common in the target audience's existing databases,
often alongside SQLite, so validating against MySQL covers a more frequently
encountered external schema first. PostgreSQL is deferred, not rejected.

## Options

### Option A: MySQL / MariaDB next (go-sql-driver/mysql)
- Advantage: pure-Go, `database/sql` compatible, widely used, and already the
  de-facto MySQL driver. Validates a networked, multi-user engine and the
  external read-only/write-gate path against real-world schemas.
- Disadvantage: dialect differences from SQLite (backtick identifiers, no
  `RETURNING`, `OFFSET` requires a `LIMIT`, text-protocol values scanned as
  `[]byte`) must be handled inside the provider.

### Option B: PostgreSQL next (ADR-007's original target)
- Advantage: strong SQL standard conformance, `RETURNING` support.
- Disadvantage: less aligned with the databases the owner actually needs first.
  Deferred to a later provider.

### Option C: Build both in one change
- Advantage: broader validation in one pass.
- Disadvantage: larger, riskier change; violates the small-reviewable-change
  guideline. Rejected.

## Decision

**MySQL is the second provider**, backed by
`github.com/go-sql-driver/mysql` v1.10.1 (pure Go, MPL-2.0). This **amends
ADR-007 in part**: PostgreSQL remains the intended *later* provider, but is no
longer the immediate next one.

The provider follows the shared [Connection] contract unchanged and passes the
same conformance suite as SQLite and the fake engine. MySQL-specific behaviour
(`information_schema` introspection, backtick quoting, key-based read-back after
`INSERT`, `LIMIT … OFFSET`, numeric normalization of text-protocol results) stays
inside `internal/database/mysql.go`.

## Testing strategy

Unit tests stay network-free (AGENTS.md): provider name, capabilities, registry,
identifier quoting, filter-operator mapping, and value normalization are asserted
without a server. The full conformance suite runs against a live server in a
separate, `integration`-tagged test that reads `BENTO_MYSQL_DSN` and creates a
scratch database per run. No credentials are committed.

## Consequences

### Positive
- Validates the abstraction against a networked engine and the external
  read-only gate on real schemas.
- Fills the "second real engine" gap without waiting on PostgreSQL.
- Keeps engine-specific SQL isolated to one file.

### Negative
- Adds a third-party driver dependency (recorded in `docs/DEPENDENCIES.md`).
- The integration test needs a reachable MySQL server and a DSN; it is excluded
  from the default network-free test run.

### Risks
- Numeric normalization maps MySQL text-protocol values back to Go numbers;
  `DECIMAL` is intentionally preserved as a string to avoid precision loss.
  Revisit if the UI needs numeric decimals.

## Implementation impact

- `internal/database/mysql.go` — new provider.
- `internal/database/sqlcommon.go` — shared SQL helpers (quoting, predicates,
  scan) extracted from the SQLite provider and parameterized by quote style.
- `internal/app` registers the MySQL provider in `DefaultProviders`.
- ADR-007 is marked superseded in part; the engine list in README/PLAN/docs now
  reads SQLite first, then MySQL.

## Reconsideration conditions

- PostgreSQL becomes a hard requirement before MySQL is used externally.
- A driver or licensing constraint makes go-sql-driver/mysql unsuitable.
