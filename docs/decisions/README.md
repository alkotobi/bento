- # Architecture Decision Records
  
  This directory contains important technical and product decisions.
  
  Each significant architectural decision should have its own ADR.
  
  ## Status definitions
  
  - Proposed: Under consideration.
  - Accepted: Approved for implementation.
  - Rejected: Considered and rejected.
  - Superseded: Replaced by another decision.
  
  ## Decision register
  
  | ID      | Topic                                     | Status   |
  | ------- | ----------------------------------------- | -------- |
  | ADR-001 | Frontend technology                       | Accepted |
  | ADR-002 | Backend technology                        | Accepted |
  | ADR-003 | Layout storage format                     | Accepted |
  | ADR-004 | Database provider architecture            | Accepted |
  | ADR-005 | NativeView integration                    | Accepted |
  | ADR-006 | Backend communication                    | Accepted |
  | ADR-007 | Initial database engine                   | Accepted |
  | ADR-008 | Mobile deployment                         | Proposed |
  | ADR-009 | Project file format                       | Proposed |
  | ADR-010 | Synchronization strategy                  | Proposed |
  | ADR-011 | CLI/GUI capability parity and GUI control | Accepted |
  | ADR-012 | JavaScript scripting and RAD extensibility | Accepted |
  | ADR-013 | MySQL as the second database provider     | Accepted |
  | ADR-014 | JavaScript scripting runtime and first slice | Accepted |
  | ADR-015 | Layout engine and custom renderer        | Accepted |
  | ADR-016 | Layout persistence for the visual designer | Accepted |
  | ADR-017 | Visual designer UI and editing model     | Accepted |
  
  ## Current confirmed decisions
  
  ### Frontend
  Vue 3 + TypeScript.
  
  ### Backend
  Go.
  
  ### Desktop host
  NativeView.
  
  ### Layout model
  Versioned JSON.
  
  ### Layout designer
  Hybrid free positioning with optional grid snapping.
  
  ### Database architecture
  Multiple database engines through provider interfaces.
  
  ## Rules
  
  - Never silently change an accepted decision.
  - Explain alternatives before proposing a major change.
  - Record important trade-offs.
  - Update the register when an ADR changes status.
  - Do not create ADRs for trivial implementation details.
