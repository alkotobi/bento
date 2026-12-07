# Dependencies

Third-party (non-stdlib, non-internal) Go dependencies. Per AGENTS.md, no
package may add a dependency without an entry here and an ADR.

## Current

`modernc.org/sqlite` v1.64.0 — pure-Go SQLite driver for the initial database
provider (ADR-007). It keeps provider tests and cross-compilation cgo-free.

`github.com/GroupMerhab/nativeView/bindings/go` v0.0.0 (sibling workspace
replace) — macOS desktop WebView host binding (ADR-005). The binding uses cgo
and requires a built `libnativeview`; it is not imported by the host-independent
Bento core.

### Frontend development dependencies

Declared in `web/package.json`:

- `vue` — component framework.
- `vite` and `@vitejs/plugin-vue` — frontend build and development server.
- `typescript` and `vue-tsc` — TypeScript checking.
- `vitest`, `jsdom`, and `@vue/test-utils` — deterministic component tests.

## Planned (not yet added)
None.

## Rules

- Add a new entry here only with a matching ADR.
- Record the version and license at introduction.
- Prefer the standard library and the existing downward-only internal packages
  before adding anything here.
