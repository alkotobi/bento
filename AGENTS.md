# AGENTS.md

# Project
An open-source, Bento-inspired visual database application.

## 0. The Ten Commandments (read this if you read nothing else)

1. **[HARD] No file exceeds 1000 lines.** Target ≤ 800. Split before you hit 800.
2. **[HARD] One responsibility per file, one purpose per package.** If you need "and" to describe it, split it.
3. **[HARD] Dependencies point downward only** (. `core` imports nothing internal.
4. **[HARD] No behavior change without a test.** Write or update the test in the same change.
5. **[HARD] No network, no clock, no randomness, no filesystem in unit tests** unless injected and faked.
6. **[HARD] Adding a site = adding one extractor file + its test + fixtures.** Never edit shared code to special-case a site.
7. **[HARD] Never swallow errors.** Return them, wrapped with context, using typed sentinels .
8. **[HARD] Every exported identifier has a doc comment** that states purpose, inputs, outputs, errors.
9. **[SOFT] Small, reviewable changes.** One logical change per commit, ≤ 400 changed lines where possible.
10. **[SOFT] When uncertain, ask or write an ADR  — do not invent requirements.**

---

## 1. How an AI Agent Must Work (the workflow)

Follow this loop for **every** task. Do not skip steps.

```
 1. UNDERSTAND   read AGENTS.md, the relevant spec section, and the files you will touch
 2. PLAN         write a short plan (≤ 10 lines): files to add/change, tests to add, risks
 3. TEST FIRST   add/modify a failing test that expresses the requirement
 4. IMPLEMENT    smallest change that makes the test pass
 5. REFACTOR     remove duplication, improve names, re-check size limits
 6. VERIFY       run `make check` (must pass) — fix everything before continuing
 7. DOCUMENT     update docs/CHANGELOG/doc-comments affected by the change
 8. REPORT       summarize: what changed, why, tests added, anything unresolved
```

### 1.1 Mandatory pre-flight (before editing any file)

- Run `make check-size` to see current file sizes. Do not start work in a file already > 800 lines without splitting it first.
- Locate existing helpers (`internal/extractor/helpers.go`, `internal/httpx`, etc.) — **search before you write**. Duplicate code is a defect.
- Identify the **narrowest package** where the change belongs . If none fits, propose a new package in your plan; do not dump into `core` or `util`.

### 1.2 Mandatory post-flight

- `make check` passes (fmt, vet, lint, size, imports, tests with `-race`).
- No new TODO without an issue reference (`TODO(#123): ...`).
- No commented-out code, no debug prints, no leftover temp files.
- `git diff --stat` reviewed: nothing unrelated is modified.

### 1.3 What an agent MUST NOT do

- **MUST NOT** run destructive commands (`rm -rf` outside `./tmp` or `./dist`, `git push --force`, `git reset --hard` on shared branches, dropping caches of other projects).
- **MUST NOT** modify `go.mod` to add a dependency without an ADR  and an entry in `docs/DEPENDENCIES.md`.
- **MUST NOT** disable, skip, or weaken a test/lint rule to make a build pass. Fix the cause. Skipped tests require `t.Skip("reason + issue #")`.
- **MUST NOT** change this file (`AGENTS.md`) or CI config except in a change whose sole purpose is that; get human approval.
- **MUST NOT** fabricate APIs, flags, URLs, or site behavior. If unsure how a website works, capture a real response fixture or ask.
- **MUST NOT** bypass DRM or add DRM-circumvention code . Refuse such tasks.
- **MUST NOT** commit secrets, cookies, tokens, personal data, or real account identifiers. Scrub fixtures .
- **MUST NOT** make network calls to third-party sites from tests (only `httptest` servers and fixtures).
- **MUST NOT** leave the repo in a non-compiling state between commits.

### 1.4 When to stop and ask the human

Stop and ask when: the spec is ambiguous or contradictory; a change needs a new dependency; a change crosses 3+ packages; a public interface  must change; a legal/ToS-sensitive feature is requested; tests cannot be written deterministically.

## Technology

- Backend: Go
- Desktop host: NativeView
- Frontend: Vue 3 + TypeScript
- Layout model: versioned JSON
- Rendering: custom Vue renderer
- Database support: provider/adapter architecture

## Product scope
The application supports:
- Visual form designer
- Table views
- Record detail layouts
- Dashboards
- Multiple database engines
- Responsive layouts for future mobile and web support

The designer supports free positioning with optional grid snapping.

## Architecture rules
1. Keep the Go application core independent of NativeView.
2. Keep Vue independent of Go implementation details.
3. Communicate through typed service contracts.
4. Isolate database-specific behavior inside providers.
5. Store layouts as structured, versioned JSON, never generated HTML.
6. Use the same renderer for preview and runtime.
7. Keep schema, components, and layouts as separate concepts.
8. Design layouts for desktop, tablet, and mobile.
9. External databases are non-destructive by default.
10. Always use parameterized database queries.

## Coding rules
- Inspect existing code before modifying it.
- Follow existing project conventions.
- Prefer simple, explicit solutions.
- Avoid unnecessary abstractions and dependencies.
- Keep packages and components focused.
- Add tests for new behavior.
- Do not silently introduce breaking changes.
- Never modify user data or external schemas without approval.
- Do not assume unverified NativeView capabilities.

## Decision rules
The following decisions are not finalized unless explicitly documented:
- NativeView host and Go process arrangement
- IPC mechanism
- Database implementation order
- Mobile application strategy
- Project file format
- Synchronization
- Authentication
- Licensing
- Third-party UI and drag-and-drop libraries

Do not make these decisions independently. Document alternatives and ask the owner.

## Before implementation
1. Inspect relevant files and existing functionality.
2. Identify affected interfaces and data formats.
3. Prepare a short implementation plan.
4. Ask questions if a product decision is unclear.

## Before completion
1. Format changed files.
2. Run relevant tests and builds.
3. Review the changes for unrelated modifications.
4. Update affected documentation.
5. Report what changed and what was tested.

## Documentation
Read relevant documentation under `docs/` before implementing features that depend on it.

Keep detailed architecture, specifications, and technical decisions out of this file.

## Final report
Include:
- What changed
- Important files modified
- Tests performed and results
- Remaining limitations or decisions
