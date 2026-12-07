# Architecture

## 1. Overview

The application is a visual database platform inspired by Bento.

It separates the frontend, application logic, database providers,
and desktop host so that the application can eventually support
desktop, web, Android, and iOS.

## 2. High-level architecture

Vue 3 Frontend
    |
    v
Frontend Service Interface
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

## 3. Frontend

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

## 4. Backend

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

## 5. Database architecture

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

## 6. Data model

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

## 7. Layout engine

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

## 8. Responsive design

The layout model must support:
- Desktop
- Tablet
- Mobile

Responsive behavior should be part of the layout definition,
not added as an afterthought.

## 9. Deployment strategy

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

## 10. Database operating modes

Distinguish between:

### Managed projects
The application owns the project data and its structure.

### External databases
The application connects to an existing database.

External database access must be non-destructive by default.
Schema changes require explicit user approval.

## 11. Security

- Use parameterized SQL.
- Protect database credentials.
- Validate user input.
- Avoid exposing internal filesystem access.
- Apply authorization before sensitive operations.
- Do not execute arbitrary SQL without an explicit product policy.

## 12. Development principles

- Keep interfaces small.
- Avoid unnecessary dependencies.
- Prefer explicit dependency injection.
- Separate business logic from infrastructure.
- Test database providers independently.
- Document architectural changes through ADRs.
