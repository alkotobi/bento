# Architecture

## 1. Overview

The application is a Bento-inspired visual database and RAD-style app builder.
Users compose data-backed applications from visual components, data bindings,
layouts, and workflows, then use the resulting applications through the GUI,
the CLI, and later UI scripting extensions.

It separates the frontend, application logic, database providers,
and desktop host so that the application can eventually support
desktop, web, Android, and iOS.

## 2. High-level architecture

Vue 3 Frontend
    |
    v
Shared Application Service Interface <---- CLI
    |
    v
Transport Adapter
    |
    v
Go Application Services
    |
    v
Database Provider Interface
    |
    v
Database Engine

NativeView provides the initial desktop WebView host.

The transport layer must not be tightly coupled to NativeView.
This allows future HTTP-based communication.

The GUI and CLI are peer clients of the same application services. Every
user-facing operation available in the GUI must have a CLI equivalent. The CLI
also has a UI-control surface for inspecting and operating a running GUI session;
that surface describes controls by stable semantic identifiers rather than
screen coordinates. These are separate contracts: application commands expose
product capabilities, while UI-control commands inspect and manipulate the
currently rendered interface.

CLI output must support a structured machine-readable format as well as a
human-readable format. The command names and output schema are stable interfaces
for AI agents and scripts. The CLI and GUI must follow the same validation,
authorization, and error behavior by calling the same application services.

## 3. CLI and GUI clients

The CLI is a first-class client for AI agents and scripts. It must be able to
perform every user-facing application operation available through the GUI,
including database browsing and editing, view configuration, layout design,
forms, and dashboards as those features are implemented.

The CLI additionally connects to a running GUI session to:

- Inspect the visible interface and expose its actionable controls and state.
- Operate controls through semantic identifiers and typed values.
- Report action results and updated interface state in a structured format.

The GUI owns rendering and presentation. The CLI's GUI-control commands use an
explicit frontend automation contract; they do not duplicate business logic or
depend on coordinates, labels alone, or private component internals. The initial
project workflow exposes `project list`, `project create`, `project status`,
`project open`, `project save`, `project save-as`, `project close`, saved
connections (`project connections ...`), `ui inspect`, and `ui control` CLI
operations. The development GUI uses the local HTTP bridge
recorded in ADR-006. NativeView process discovery and its production GUI-control
transport remain to be implemented.

## 4. Frontend

Technology:
- Vue 3
- TypeScript
- Composition API

Responsibilities:
- Application interface
- Visual designer
- Table views
- Form rendering
- Record navigation
- Dashboard rendering
- User interaction

The frontend must not contain database-specific logic.

It communicates with the backend through typed interfaces.

## 5. Backend

Technology:
- Go

Responsibilities:
- Application services
- Project management
- Database connections
- Schema inspection
- Query execution
- Record operations
- Validation
- Layout management

The Go core must remain independent of the desktop host.

## 6. Database architecture

Use a provider interface to support different database engines.

Each provider handles:
- Connection management
- Schema introspection
- Table and column metadata
- Data types
- Query execution
- Transactions
- Database capabilities

Database-specific behavior must remain inside its provider.

The application should not assume that every database supports
the same features.

Start with a simple provider implementation and validate the
abstraction against additional database engines.

## 7. Data model

Keep these concepts separate:

### Database schema
Tables, columns, relationships, indexes, and constraints.

### Component definitions
Available visual elements such as:
- Text
- Number
- Date
- Image
- Checkbox
- Select
- Relationship
- Button

### Layout definitions
Position, dimensions, styling, bindings, and responsive rules.

### Application metadata
Projects, views, permissions, and configuration.

## 8. Layout engine

Layouts are stored as versioned JSON documents.

The layout engine supports:
- Free positioning
- Optional grid snapping
- Component properties
- Data bindings
- Responsive behavior
- Layout validation

The designer and runtime must use the same rendering engine.

Never store generated HTML as the authoritative layout format.

The canonical model lives in Go (`internal/layout`): it validates documents,
resolves data bindings, applies responsive overrides for a target width, and
produces a `RenderModel`. The Vue client renders that model with a custom
component registry instead of interpreting raw layout JSON at runtime. The same
path is exposed through the `layout.components`, `layout.validate`, and
`layout.resolve` services, and through the `bento layout` CLI commands. See
ADR-015 for the model, versioning, and registry contracts.

Validated layouts are persisted through `layout.save|get|list|delete`, backed by
the active project's durable bundle (ADR-009) via the `layout.Store` seam
(ADR-016). Storage sits behind the same transport-independent service boundary,
so the designer and CLI save and reopen layouts the same way.

## 9. Responsive design

The layout model must support:
- Desktop
- Tablet
- Mobile

Responsive behavior should be part of the layout definition,
not added as an afterthought.

Breakpoints are named width ranges declared on the layout. The default ranges are
mobile (0-767), tablet (768-1023), and desktop (1024 and up, unbounded); a
document may override them, but custom ranges must cover the width axis
contiguously from zero. Components may override their rectangle and visibility
per breakpoint, and the backend resolves the effective geometry before the
renderer sees it.

## 10. Deployment strategy

Initial target:
- Desktop application
- NativeView host
- Go backend

Future possibilities:
- Web application
- Android application
- iOS application

Mobile deployment strategy remains undecided.

Possible approaches include:
- NativeView mobile host
- Capacitor
- Remote backend through HTTPS

Do not implement a mobile strategy before validating its
technical and operational requirements.

## 11. Database operating modes

Distinguish between:

### Managed projects
The application owns the project data and its structure.

### External databases
The application connects to an existing database.

External database access must be non-destructive by default.
Schema changes require explicit user approval.

## 12. Security

- Use parameterized SQL.
- Protect database credentials.
- Validate user input.
- Avoid exposing internal filesystem access.
- Apply authorization before sensitive operations.
- Do not execute arbitrary SQL without an explicit product policy.

## 13. Development principles

- Keep interfaces small.
- Avoid unnecessary dependencies.
- Prefer explicit dependency injection.
- Separate business logic from infrastructure.
- Test database providers independently.
- Document architectural changes through ADRs.

## 14. JavaScript scripting and RAD extensibility

JavaScript is the user scripting language. The first scripting scope is data and
workflow automation: scripts call documented application services for
validation, authorization, and database operations. Scripts do not bypass
providers or access database drivers directly.

The GUI and CLI both create, manage, and run these scripts through the same
application service surface. Script inputs, results, and failures have
machine-readable representations so scripts can participate in AI-driven
workflows.

Keep the scripting API separate from the runtime and host. A later, versioned UI
extension API can let scripts customize component behavior and respond to UI
events. The initial scripting release does not depend on UI customization, but
its service and extension boundaries must leave room for it.

The JavaScript runtime, isolation mechanism, script storage/versioning,
invocation triggers, resource limits, and external I/O permissions require
explicit decisions before implementation. No runtime dependency is selected by
this architecture section.
