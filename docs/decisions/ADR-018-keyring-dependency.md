# ADR-018: Cross-platform keyring dependency for DSN secrets

## Status
Accepted

## Date
2026-12-08

## Context

ADR-009 requires database DSN secrets to be resolved from the OS keyring via a
`dsnRef`, never stored in the project bundle. The initial slice used a macOS
`security` CLI fallback and an unavailable default elsewhere. The project needs a
cross-platform library so the same secret resolution contract works on macOS,
Windows, and Linux.

## Decision

Use `github.com/zalando/go-keyring` as the `SecretStore` backend.

- It provides a small API (`Get`/`Set`/`Delete`) over macOS Keychain, Windows
  Credential Manager, and Linux Secret Service/dbus.
- The dependency is isolated behind `internal/project.SecretStore`; application
  services never import the library directly.
- Missing entries map to `credential_unavailable` (typed error), not silent
  fallback.
- The project bundle still stores only `dsnRef`, never secret values.

Alternatives considered:
- Keep macOS-only CLI + unavailable elsewhere: rejected because ADR-009 defines a
  cross-platform keyring contract and the owner selected cross-platform support.
- `github.com/99designs/keyring`: rejected for now as heavier and broader than
  the needed secret lookup surface.

## Consequences

- Adds one Go dependency and transitive platform packages; recorded in
  `docs/DEPENDENCIES.md`.
- Linux support depends on a working Secret Service provider; absence surfaces as
  `credential_unavailable`.
- Secret-setting UX/CLI can be added later; this ADR covers resolution only.

## Implementation impact

- `internal/project` keyring-backed `SecretStore`.
- `docs/DEPENDENCIES.md` entry.
- Tests use an injected fake `SecretStore`; no real keyring access in tests.
