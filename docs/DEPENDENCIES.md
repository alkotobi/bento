# Dependencies

Third-party (non-stdlib, non-internal) Go dependencies. Per AGENTS.md, no
package may add a dependency without an entry here and an ADR.

## Current

None. The Go module (`bento`) currently depends only on the standard library.

## Planned (not yet added)

- **modernc.org/sqlite** — pure-Go SQLite driver, the initial database engine
  (ADR-007). To be added together with the `internal/database` provider in
  Phase 2. Pure Go (no cgo): keeps provider tests and cross-compilation simple.

## Rules

- Add a new entry here only with a matching ADR.
- Record the version and license at introduction.
- Prefer the standard library and the existing downward-only internal packages
  before adding anything here.
