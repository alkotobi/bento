# Mobile-Ready Architecture Plan

## Go + NativeView + Vue 3 Bento Replacement

**Document status:** Architecture direction\
**Initial target:** Desktop\
**Future targets:** Android, iOS, and Web\
**Core principle:** Build the application so its business logic, data
model, layout definitions, and Vue UI can be reused across platforms.

------------------------------------------------------------------------

## 1. Product direction

The project is an open-source, Bento-inspired visual database
application.

The confirmed technology choices are:

-   **Backend:** Go
-   **Desktop host:** NativeView
-   **Frontend:** Vue 3 + TypeScript
-   **Designer:** Hybrid canvas --- free positioning with optional grid
    snapping
-   **Product scope:** Forms, table views, record-detail layouts, and
    dashboards
-   **Rendering:** Custom Vue renderer driven by JSON definitions
-   **Database strategy:** Multiple database engines through
    provider/adapter interfaces

The initial release should focus on desktop. Mobile and web should be
enabled by architectural decisions made now, not by implementing all
platforms immediately.

## 2. Target deployment architecture

``` text
                 Shared Vue 3 application
      Forms | Tables | Dashboards | Records | Settings
                           |
                  Transport abstraction
                           |
          +----------------+----------------+
          |                |                |
     Desktop host     Mobile host       Web browser
      NativeView      Capacitor /       PWA / Web
     macOS/Win/Linux  NativeView*
          |                |                |
          +----------------+----------------+
                           |
                  Go application core
           Services | Permissions | Projects
          Database | Records | Sync | Assets
                           |
                 Database provider layer
       SQLite | PostgreSQL | MySQL | SQL Server | ...
```

\* NativeView's repository lists Android and iOS WebView support. Reuse
it on mobile only after verifying the required lifecycle, packaging,
native permissions, and platform integration. Capacitor is a practical
alternative mobile host.

### Architectural boundary

The Go application core must not depend on desktop window APIs or
NativeView-specific types.

The frontend must not depend directly on Go implementation details. It
should communicate through a documented, versioned application protocol.

This allows the same Vue application and Go services to be hosted in
different ways.

## 3. Desktop, mobile, and web strategies

### Desktop

-   NativeView hosts the WebView and native windows.
-   Go runs as the local application backend.
-   Go can connect to local SQLite databases and configured external
    databases.
-   The native host and Go backend communicate through a private local
    IPC channel.

A practical first implementation is a small C NativeView host plus a Go
backend process. This avoids making the whole Go application dependent
on cgo. A direct cgo integration can be evaluated later.

### Mobile

Two mobile operating modes should be considered.

**Local/offline mode**

-   Go runs as an embedded or bundled application backend, subject to
    platform feasibility.
-   SQLite stores local data.
-   The application can work without a network connection.
-   Synchronization can be added as a separate capability.

**Connected mode**

-   The Vue mobile app communicates with a remote Go server over HTTPS.
-   The server connects to the actual databases.
-   Authentication, authorization, and project access are enforced
    server-side.
-   Database credentials are never exposed to the mobile frontend.

Do not assume the desktop process model can be copied unchanged to iOS
or Android. Validate how Go is built, packaged, started, and kept alive
on each target platform before committing to local mobile execution.

### Web

-   Vue runs in a normal browser.
-   It communicates with a remote Go server over HTTPS.
-   The server owns database connections and authorization.
-   A PWA can provide installability and selected offline features.

A web deployment is not the same as exposing a desktop application's
local database connections to a browser.

## 4. Mobile technology options

### Option A: Capacitor

Potentially the simplest path to native Android and iOS packaging while
reusing Vue.

Advantages:

-   Reuses the Vue application.
-   Provides a native mobile application container.
-   Plugin ecosystem for camera, files, notifications, and other device
    features.
-   Can communicate with a remote Go API.

Considerations:

-   Requires a mobile-specific host and plugin integration.
-   Native features must be tested on both Android and iOS.
-   Local Go execution is a separate engineering problem; Capacitor does
    not automatically provide it.

Project: https://capacitorjs.com/\
Repository: https://github.com/ionic-team/capacitor

### Option B: Extend NativeView

NativeView is a C library for embedding platform WebViews. Its
repository lists macOS WKWebView, Windows WebView2, Linux WebKitGTK,
Android System WebView, and iOS WKWebView support.

Advantages:

-   Potentially one host abstraction across desktop and mobile.
-   Reuses the existing NativeView integration.
-   Avoids adopting a second WebView container if its mobile support
    meets the project's needs.

Considerations:

-   Verify mobile packaging, lifecycle, permissions, file access,
    keyboard handling, and app-store requirements.
-   The project may need additional native host code and
    platform-specific work.
-   Go-to-NativeView integration remains a separate concern.

Repository: https://github.com/GroupMerhab/nativeView

### Option C: Progressive Web App

Advantages:

-   No separate native application is required.
-   Reuses the Vue frontend.
-   Suitable for remote, multi-user deployments.
-   Can support selected offline caching and installation.

Considerations:

-   Browser and operating-system restrictions apply.
-   Background work, filesystem access, and native integrations vary by
    platform.
-   Offline database synchronization needs explicit design.

### Recommendation

Do not choose the mobile host prematurely. Keep the Vue application and
Go services independent of the host, then run a short technical
evaluation of NativeView mobile support versus Capacitor when mobile
development becomes a real milestone.

## 5. Shared application architecture

Organize the Go backend into a reusable application core and
host-specific adapters.

Suggested conceptual modules:

  Module             Responsibility
  ------------------ ------------------------------------------------
  Project            Projects, project files, settings, migrations
  Database           Connections, providers, schema inspection
  Records            CRUD, filtering, sorting, pagination
  Designer           Layout definitions, editing, validation
  Renderer support   Component metadata and layout validation
  Dashboard          Charts, cards, metrics, widgets
  Assets             Images, attachments, file references
  Identity           Users, sessions, authentication, permissions
  Sync               Replication, conflict handling, offline queues
  IPC/API            Commands, events, request validation

The same business services should be callable from a desktop IPC adapter
and a remote HTTP/API adapter.

Avoid placing application logic in NativeView callbacks or Vue
components.

## 6. Transport abstraction

Define application commands independently of the transport.

For example, a frontend service should call an application method such
as:

``` ts
interface AppTransport {
  request<T>(
    method: string,
    params?: unknown
  ): Promise<T>;

  subscribe(
    event: string,
    handler: (payload: unknown) => void
  ): () => void;
}
```

Implement separate transports:

-   `NativeIpcTransport` for the desktop host.
-   `HttpTransport` for remote web and mobile use.
-   Optionally, a local transport for tests.

The UI should not need to know whether a request goes through NativeView
IPC or HTTPS.

### Versioned message envelope

Example request:

``` json
{
  "version": 1,
  "id": "req-001",
  "method": "database.records.list",
  "params": {
    "connectionId": "local-db",
    "table": "customers",
    "limit": 50,
    "offset": 0
  }
}
```

Example response:

``` json
{
  "version": 1,
  "id": "req-001",
  "ok": true,
  "result": {
    "records": [],
    "total": 0
  }
}
```

Use separate event messages for asynchronous notifications. Validate
every request in Go. Never trust identifiers, permissions, table names,
or query parameters merely because they came from the local frontend.

## 7. Database architecture

Use a provider/adapter architecture rather than exposing one ORM's
assumptions throughout the application.

The provider layer should cover:

-   Connection lifecycle.
-   Schema inspection.
-   Native type metadata.
-   Record reading and writing.
-   Parameterized queries.
-   Transactions.
-   Pagination and sorting.
-   Relationships and constraints where supported.
-   Capability discovery.
-   Database-specific error mapping.

Distinguish two operating modes:

### Managed project

The application owns the schema and can create tables, fields, indexes,
and relationships. Schema changes should be versioned and migrated.

### External database

The application inspects an existing schema. Default to read-only access
until the user explicitly enables write operations. Do not silently
modify external schemas.

Start with SQLite, then add MySQL to test that the provider
abstraction is genuinely database-independent; PostgreSQL is deferred.

## 8. Responsive layout model

The visual designer uses a hybrid model:

-   Free positioning is supported.
-   Grid snapping is optional.
-   Elements can be resized.
-   Containers can contain nested components.
-   Overlapping elements can be allowed where appropriate.
-   Responsive rules adapt layouts to different screen sizes.

Do not make a grid library's internal data structure the permanent
project format. Maintain an application-owned layout model.

Example:

``` json
{
  "responsive": {
    "desktop": {
      "columns": 12,
      "layout": "free"
    },
    "tablet": {
      "columns": 8,
      "layout": "grid"
    },
    "mobile": {
      "columns": 1,
      "layout": "stack"
    }
  }
}
```

The same component definitions and data bindings should be rendered
differently according to the active breakpoint.

### Responsive behavior

  -----------------------------------------------------------------------
  Target                              Typical presentation
  ----------------------------------- -----------------------------------
  Desktop                             Multi-column forms, sidebars,
                                      detailed tables

  Tablet                              Reduced columns, collapsible panels

  Mobile                              Single-column forms, compact
                                      navigation, card-based record lists
  -----------------------------------------------------------------------

Avoid simply shrinking a desktop layout to fit a phone. Define
mobile-specific layout behavior and allow designers to override it.

## 9. Layout and component definitions

Keep three concepts independent:

1.  **Database schema:** tables, columns, types, relationships.
2.  **Layout definition:** placement, size, containers, styles,
    breakpoints.
3.  **Component definition:** behavior, supported properties,
    data-binding rules.

Persist layouts as versioned JSON, not generated HTML.

The custom Vue renderer should be used by both the designer preview and
the real application. This prevents the preview from behaving
differently from the published layout.

A component registry may include:

-   Text, number, date, checkbox.
-   Image and attachment.
-   Relationship and linked-record selector.
-   Table and list.
-   Chart and dashboard widgets.
-   Containers, tabs, sections, and panels.

## 10. Security and data protection

-   Never expose arbitrary database credentials to the frontend.
-   Validate every IPC and HTTP request in Go.
-   Use parameterized database queries.
-   Enforce authorization in the Go backend, not only in Vue.
-   Restrict local IPC endpoints to the application user/process.
-   Keep secrets out of layout and project files.
-   Define a secure credential-storage abstraction for each platform.
-   Treat file access as a capability with explicit permissions.
-   Use HTTPS for remote connections.
-   Design remote authentication and session handling before multi-user
    deployment.

For offline synchronization, do not assume that copying SQLite files
between devices is a safe synchronization strategy. Design record-level
synchronization, versioning, and conflict resolution explicitly.

## 11. Development roadmap

  ------------------------------------------------------------------------
  Phase                           Estimated duration Outcome
  --------------------- ---------------------------- ---------------------
  1\. Desktop                                2 weeks NativeView, Go, Vue
  foundation                                         integration

  2\. Database engine                     3--4 weeks Schema and record
                                                     browser

  3\. Visual designer                     4--5 weeks Forms and layout
                                                     editor

  4\. Table layouts                       2--3 weeks Spreadsheet-style
                                                     views

  5\. Relationships                       3--4 weeks Linked records

  6\. Dashboards                          3--4 weeks Dashboard designer

  7\. Project                             2--3 weeks Save, backup, export
  management                                         

  8\. Stabilization                       3--4 weeks Tests, packaging,
                                                     release

  9\. Mobile evaluation                   1--2 weeks NativeView vs
                                                     Capacitor proof of
                                                     concept

  10\. Mobile                        To be estimated Android/iOS
  implementation                                     application

  11\. Remote server                 To be estimated Multi-device and
  and sync                                           collaborative
                                                     operation
  ------------------------------------------------------------------------

These are rough solo-development estimates and may overlap. Mobile local
execution, synchronization, and multi-user collaboration require
separate technical validation.

## 12. Architectural rules to adopt now

1.  Go owns business logic and application data.
2.  Vue owns presentation and designer interactions.
3.  NativeView owns desktop WebView hosting and native-window
    integration.
4.  The application core must not depend on a desktop host.
5.  The frontend communicates through a transport-independent protocol.
6.  JSON is the persistent format for layouts and project metadata.
7.  The same Vue component registry powers design preview and runtime
    rendering.
8.  Database-specific details stay inside providers.
9.  Responsive behavior is part of the layout model from version one.
10. Local and remote execution are different deployment modes of the
    same application services.
11. Host-specific functionality is exposed through small capability
    interfaces.
12. Every shared contract is versioned and tested.

------------------------------------------------------------------------

## 13. Immediate implementation priorities

Before implementing mobile, establish these foundations during desktop
development:

-   [ ] Go application core separated from desktop host.
-   [ ] NativeView integration isolated behind an adapter.
-   [ ] Versioned JSON request/response protocol.
-   [ ] Vue transport interface with Native IPC implementation.
-   [ ] Layout JSON schema with responsive breakpoints.
-   [ ] Custom Vue component registry and renderer.
-   [ ] Database provider interface.
-   [ ] SQLite provider and MySQL proof of concept.
-   [ ] Project metadata and layout versioning.
-   [ ] Automated tests for shared contracts.

### First mobile proof of concept

When the desktop application is stable:

1.  Build a minimal mobile shell using Capacitor.
2.  Load the existing Vue application.
3.  Connect it to a remote Go test server.
4.  Display a real record list and record-detail form.
5.  Test camera/file access and authentication.
6.  Test responsive layouts on Android and iOS.
7.  Separately investigate local Go + SQLite execution on each platform.
8.  Decide whether to use Capacitor or extend NativeView for production
    mobile hosting.

## 14. Final recommendation

Build the desktop product first, but make its core portable from the
beginning.

The best long-term architecture is:

-   One Vue application.
-   One reusable Go application core.
-   Multiple host adapters.
-   Multiple database providers.
-   A versioned, responsive JSON layout format.
-   Optional local and remote execution.

This avoids rewriting the product when mobile arrives, while keeping the
first release focused and achievable for a solo developer using AI
coding agents.
