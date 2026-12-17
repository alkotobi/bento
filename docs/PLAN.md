# Bento Replacement — Development Plan

## 1. Project Goal

Build an open-source, cross-platform visual database application inspired by Bento.

Users should be able to:
- Connect to different database engines.
- Browse and manage records.
- Build data-backed applications through a RAD-style visual environment.
- Design forms visually.
- Create table views.
- Build record detail layouts.
- Create dashboards.
- Automate data operations and workflows with JavaScript.
- Customize layouts without programming.

Initial target: Desktop.

Future targets: Web, Android and iOS.

## 2. Technology Stack

| Component | Technology |
|---|---|
| Backend | Go |
| Frontend | Vue 3 |
| Language | TypeScript |
| Desktop host | NativeView |
| Layout storage | Versioned JSON |
| UI rendering | Custom Vue renderer |
| Database integration | Provider architecture |

## 3. Development Phases

### Phase 0 — Repository Foundation

Objective: Establish a clean development environment.

Tasks:
- Create repository structure.
- Configure Go project.
- Configure Vue and TypeScript.
- Integrate NativeView.
- Establish development and build commands.
- Configure formatting and testing.
- Create basic CI workflow.

Deliverable:
A minimal desktop application displaying a Vue interface.

Exit criteria:
- Go backend starts.
- Vue frontend renders.
- NativeView displays the application.
- Development workflow is documented.

### Phase 1 — Application Core

Objective: Establish the backend architecture.

Tasks:
- Define application service interfaces.
- Establish frontend/backend communication abstraction.
- Implement project management.
- Implement configuration management.
- Establish error handling.
- Add structured logging.

Deliverable:
A working application shell with frontend-to-backend communication.

Exit criteria:
- Frontend can call backend services.
- Errors are handled consistently.
- Backend remains independent of NativeView.

### Phase 1.5 — GUI/CLI Project Workflow

Status: The project list/create GUI and CLI workflow, local HTTP bridge, and
CLI GUI inspection/control are implemented. NativeView host validation remains
a separate pending spike.

Objective: Validate the shared-service architecture with one small workflow
before building database features.

Tasks:
- Build a thin Vue application shell with a project list and create-project flow.
- Add matching CLI operations for listing and creating projects, using the same
  application services as the GUI.
- Provide structured CLI output for AI agents and scripts.
- Let the CLI inspect the visible project screen and operate its controls using
  stable semantic identifiers and typed values.
- Verify that GUI actions and CLI commands observe the same project state and
  validation behavior.
- Keep the Vue service client behind the existing service boundary and use the
  local HTTP development bridge documented in ADR-006.
- In a separate NativeView spike, verify a minimal WebView host and the required
  host/backend communication before integrating NativeView into the application.

Deliverable:
A thin project-management GUI and equivalent CLI, with CLI inspection and
control of that GUI. NativeView capability findings are recorded separately.

Exit criteria:
- A user can list and create projects in the GUI and CLI.
- Both clients use the same application services, validation, and error mapping.
- CLI output for project operations is machine-readable.
- The CLI can inspect the visible project screen and operate its controls by
  semantic identifier; the GUI reflects the resulting state.
- NativeView integration is gated on a successful, separately documented host
  proof; the core remains independent of NativeView.

### Phase 2 — Database Engine

Objective: Connect the application to real databases.

Tasks:
- Define database provider interface.
- Implement connection management.
- Implement schema inspection.
- Retrieve tables and columns.
- Implement record queries.
- Implement create, update and delete operations.
- Implement transaction handling.
- Add capability detection.

Initial database:
SQLite is the accepted starting point (ADR-007).

MySQL is the second provider (ADR-013), validating that the abstraction supports more than one engine; PostgreSQL is deferred.

Deliverable:
A functional database browser.

Exit criteria:
- Connect to a database.
- Display tables.
- Browse records.
- Create and edit records.
- Handle database errors.
- Preserve external database safety.

### Phase 3 — Data Browser

Objective: Build the first useful user-facing feature.

Tasks:
- Table component.
- Column configuration.
- Sorting.
- Filtering.
- Pagination.
- Record selection.
- Record detail panel.
- Basic field formatting.

Deliverable:
A functional database management interface.

Exit criteria:
Users can browse, search, and edit database records without writing SQL for ordinary operations.

### Phase 3.5 — JavaScript Data and Workflow Automation

Status: The first data/workflow slice is implemented. `script.run` (backend),
`bento script run` (CLI), and the Vue script panel execute JavaScript through
the shared services with machine-readable `{value, logs}` results (ADR-014), so
the GUI and CLI both expose scripting. Script storage, triggers, richer resource
limits, external I/O, and the UI extension API remain deferred.

Objective: Automate data and workflows with JavaScript through the shared GUI/CLI service API.

Tasks:
- Define a documented JavaScript API over application services, not database
  driver handles or provider internals.
- Provide a script editor and support creating, managing, and running scripts
  from both the GUI and CLI.
- Provide machine-readable script inputs, results, and failures for AI agents.
- Apply the same validation and authorization rules as equivalent GUI and CLI
  operations.
- Decide the runtime, isolation, storage/versioning, triggers, resource limits,
  and external I/O permissions before implementation.
- Preserve a versioned extension point for later scripted component behavior
  and UI events; do not make it a dependency of this phase.

Deliverable: GUI/CLI scripts automate data and workflows through shared app services.

Exit criteria:
- A user can create and run a script from either interface.
- Scripts use documented app capabilities and return machine-readable results.
- Scripts follow the app's validation and authorization behavior.
- The selected runtime and its security/resource boundaries are documented in
  an ADR before any runtime dependency is added.
- The API has a documented extension path for future UI customization scripts.

### Phase 4 — Layout Engine

Objective: Create the foundation of the visual designer.

Tasks:
- Define versioned layout JSON.
- Define component schema.
- Define component properties.
- Implement component registry.
- Implement data bindings.
- Implement layout validation.
- Implement responsive layout rules.
- Build custom Vue renderer.

Deliverable:
A renderer capable of displaying layouts defined in JSON.

Exit criteria:
- Layouts can be loaded from JSON.
- Components render correctly.
- Data bindings work.
- Layout versions can be validated.
- The renderer is independent of the designer.

### Phase 5 — Visual Designer

Status: The designer UI is implemented on top of the layout engine and the
shared persistence services (ADR-015, ADR-016, ADR-017). The palette,
drag/drop with optional grid snapping, property and binding editing, and
undo/redo live in the Vue client and produce ordinary versioned layout
documents. Layouts and assets now persist in the active `.bento` project through
the durable project manager (ADR-009); project open/save/save-as/close connect
that bundle to the shared GUI and CLI services. Resize, preview, and layout
save/load use the same renderer and service boundaries.

Objective: Allow users to create interfaces visually.

Tasks:
- Component palette.
- Drag and drop.
- Free positioning.
- Optional grid snapping.
- Resize components.
- Edit component properties.
- Configure data bindings.
- Undo and redo.
- Save and load layouts.
- Preview mode.

Deliverable:
A working visual layout designer.

Exit criteria:
Users can create a layout visually, save it, reopen it, and render it using the same renderer used by the application.

### Phase 6 — Forms and Record Details

Status: Phase 6 implemented (ADR-019). Layout schema v3 carries a layout-root
action registry; a `field` input component binds record fields, declares
validation rules (`required`, length, range, pattern), and configures single-key
relationship lookups. Buttons reference actions by id. The Vue runtime opens a
saved layout with an optional record key, loads the record through
`database.records.list`, validates editable fields, tracks a dirty baseline, and
runs `navigate`, `form.save`/`form.cancel`, record create/update/delete, script,
and open-URL actions through the shared typed services. Media `asset://` sources
resolve to the HTTP `GET /assets/{id}` endpoint. Composite keys, many-to-many
relations, and server-side validation remain later work.

Objective: Build practical database applications.

Tasks:
- Form layouts.
- Input components.
- Validation rules.
- Create-record workflows.
- Edit-record workflows.
- Record detail layouts.
- Relationship fields.
- Save and cancel actions.

Deliverable:
Users can build functional forms connected to database records.

### Phase 7 — Dashboards and Advanced Views

Objective: Expand beyond basic forms and tables.

Tasks:
- Dashboard layouts.
- Charts.
- Summary components.
- Multiple data sources.
- Filters.
- Calculated fields.
- Reusable components.

Deliverable:
A flexible visual database application builder.

### Phase 8 — Project Management

Objective: Make applications portable and manageable.

Tasks:
- Define project format.
- Save application metadata.
- Store layouts.
- Store connection configurations securely.
- Import and export projects.
- Implement backups.
- Handle version migrations.

Deliverable:
Portable application projects.

### Phase 9 — Security and Production Readiness

Tasks:
- Credential protection.
- Permission model.
- Input validation.
- Database operation safeguards.
- Error reporting.
- Performance optimization.
- Automated testing.
- Documentation.
- Release packaging.

Deliverable:
A stable open-source desktop release.

### Phase 10 — Cross-Platform Expansion

Objective: Expand beyond desktop.

Evaluate:
- Web deployment.
- NativeView mobile support.
- Capacitor.
- Remote Go backend.
- Local mobile database support.
- Synchronization requirements.

Do not begin this phase until the desktop architecture and deployment model have been validated.

Deliverable:
A documented cross-platform strategy followed by implementation.

## 4. Development Priorities

### Cross-cutting CLI/GUI parity

Every user-facing capability must be available through both the GUI and CLI as
the feature is built. The CLI must support structured output for AI agents and
must be able to inspect and operate the running GUI through its explicit UI
automation contract. This requirement applies across the phases below; do not
ship a GUI-only feature.

Build in this order:

1. GUI/CLI project workflow and GUI control slice.
2. Database connectivity.
3. Database browser.
4. JavaScript data/workflow automation.
5. JSON layout engine.
6. Visual designer.
7. Forms.
8. Dashboards.
9. Project portability.
10. Production readiness.
11. Mobile and web expansion.

Do not attempt to build the entire application at once.

## 5. AI Agent Development Workflow

Use AI agents as implementation assistants, not autonomous architects.

For every task:

1. Read AGENTS.md.
2. Read the relevant architecture documentation.
3. Inspect the existing source code.
4. Identify the exact task and acceptance criteria.
5. Propose a short implementation plan.
6. Implement one coherent feature.
7. Write or update tests.
8. Run relevant tests and builds.
9. Review the changes.
10. Update documentation when necessary.

Rules:
- One major feature at a time.
- Avoid large unreviewed changes.
- Do not duplicate existing functionality.
- Do not change architecture without approval.
- Commit working milestones.
- Keep each task small enough to review.

## 6. Milestone Strategy

| Milestone | Result |
|---|---|
| M1 | Thin Vue project shell and project screen |
| M2 | Shared GUI/CLI project workflow and GUI inspection/control; NativeView proof runs separately |
| M3 | SQLite database browser |
| M4 | Functional table view |
| M5 | JavaScript data/workflow automation |
| M6 | JSON layout renderer |
| M7 | Visual designer prototype |
| M8 | Working form builder |
| M9 | Dashboard prototype |
| M10 | Portable projects |
| M11 | First stable desktop release |

## 7. Project Success Criteria

The project is successful when a non-programmer can:

1. Open the application.
2. Connect to a database.
3. Select a table.
4. Create a visual interface.
5. Arrange components.
6. Bind components to database fields.
7. Save the layout.
8. Reopen the project.
9. Use the resulting interface to manage records.

The long-term goal is to provide a flexible, open-source alternative to Bento-style visual database applications.

---

**Development principle:** Build a small, working application first. Expand its capabilities without sacrificing architectural simplicity.
