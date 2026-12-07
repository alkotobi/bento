# ADR-012: JavaScript scripting and RAD extensibility

## Status
Accepted (data/workflow slice implemented per ADR-014; UI scripting still deferred)

## Date
2026-12-07

## Context

Bento is intended to be a RAD-style environment for building data-backed apps,
with visual design for people and a CLI for AI agents. Delphi RAD Studio is a
product reference for the rapid app development experience, not a technology
choice. Users want JavaScript scripting, starting with data and workflow
automation, while keeping the option to customize UI behavior with scripts
later.

## Decision

JavaScript is the user scripting language. The initial scripting capability
covers data operations and multi-step workflows through documented application
services. Scripts use the same validation, authorization, and error behavior as
the GUI and CLI; they do not access provider internals or database driver
handles.

Users can create, manage, and run scripts from both the GUI and CLI. Script
inputs, results, and failures have machine-readable forms suitable for AI
agents.

UI customization is a later extension of the scripting system. The architecture
must preserve a versioned UI extension surface for scripted component behavior
and UI event handling, without making the initial data/workflow scripts depend
on the visual designer.

## Consequences

### Positive

- Users can automate app workflows without duplicating database-specific logic.
- AI agents can author and run scripts through the same capabilities available
  to people.
- The product can grow from a visual database into a RAD-style app builder with
  scripted customization.

### Negative

- User-authored code requires explicit execution, permission, and resource
  boundaries.
- The scripting API becomes a compatibility surface that needs versioning and
  documentation.

## Deferred implementation decisions

- JavaScript runtime and isolation mechanism; record any runtime dependency in
  `docs/DEPENDENCIES.md` and an implementation ADR before adding it.
- Script storage, versioning, project portability, and migration behavior.
- Whether scripts run manually, in response to app events, on a schedule, or
  through a combination of those triggers.
- Resource limits, cancellation, logging, and error presentation.
- External network, filesystem, and other host capabilities granted to scripts.
- The versioned UI extension API, including its supported component and event
  hooks.

Resolve the relevant decisions before implementing the script runtime. Keep the
first implementation focused on data and workflow automation.
