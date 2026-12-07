# Bento Replacement — Development Plan

## 1. Project Goal

Build an open-source, cross-platform visual database application inspired by Bento.

Users should be able to:
- Connect to different database engines.
- Browse and manage records.
- Design forms visually.
- Create table views.
- Build record detail layouts.
- Create dashboards.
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
SQLite is a proposed starting point.

A second provider, potentially PostgreSQL, should validate that the abstraction supports more than one engine.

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

Build in this order:

1. Application foundation.
2. Database connectivity.
3. Database browser.
4. JSON layout engine.
5. Visual designer.
6. Forms.
7. Dashboards.
8. Project portability.
9. Production readiness.
10. Mobile and web expansion.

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
| M1 | Desktop application shell |
| M2 | Working Go communication |
| M3 | SQLite database browser |
| M4 | Functional table view |
| M5 | JSON layout renderer |
| M6 | Visual designer prototype |
| M7 | Working form builder |
| M8 | Dashboard prototype |
| M9 | Portable projects |
| M10 | First stable desktop release |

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