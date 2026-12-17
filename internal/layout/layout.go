// Package layout defines the versioned, transport-independent layout model that
// the JSON layout engine validates and renders (docs/architecture.md §8,
// ADR-015). Layouts describe positioned components with typed properties, data
// bindings, and responsive overrides; the package carries no host, transport, or
// designer dependency so the same model feeds the CLI, the GUI, and the future
// visual designer.
//
// The package imports only core/apperr (downward-only dependencies). Rendering
// itself lives in the Vue frontend, which consumes the resolved RenderModel this
// package produces.
package layout

// CurrentVersion is the layout JSON schema version this engine writes. Version 2
// adds layout actions, component action references, and the field component.
// Version 3 adds field validation rules, relationship-field configuration, and
// the form.save/form.cancel actions. The engine still accepts older documents
// and upgrades them on save.
const CurrentVersion = 3

// minVersion is the oldest layout schema version the engine accepts. A layout
// outside [minVersion, CurrentVersion] is rejected by [Validate] with an
// unsupported_version issue.
const minVersion = 1

// supportedVersion reports whether v is a layout schema version this engine can
// read.
func supportedVersion(v int) bool { return v >= minVersion && v <= CurrentVersion }

// Rect is a component's absolute position and size in layout pixels.
type Rect struct {
	// X is the left offset in pixels.
	X int `json:"x"`
	// Y is the top offset in pixels.
	Y int `json:"y"`
	// W is the width in pixels.
	W int `json:"w"`
	// H is the height in pixels.
	H int `json:"h"`
}

// Breakpoint is a named viewport-width band used to resolve responsive
// overrides. Widths are inclusive at both ends; MaxWidth 0 means unbounded
// above (ADR-015).
type Breakpoint struct {
	// Name identifies the breakpoint (for example "desktop").
	Name string `json:"name"`
	// MinWidth is the smallest viewport width, in pixels, in the band.
	MinWidth int `json:"minWidth"`
	// MaxWidth is the largest viewport width in the band, or 0 when unbounded.
	MaxWidth int `json:"maxWidth"`
}

// ResponsiveOverride adjusts one component for a single breakpoint. A nil field
// leaves the base value unchanged; an override rect is always a whole rect
// (ADR-015).
type ResponsiveOverride struct {
	// Rect replaces the component's base rect when non-nil.
	Rect *Rect `json:"rect,omitempty"`
	// Visible replaces the component's base visibility when non-nil.
	Visible *bool `json:"visible,omitempty"`
}

// Component is one positioned element in a layout. Props are validated against
// the component schema; Binding, when present, fills the schema's primary
// property; Responsive holds per-breakpoint overrides.
type Component struct {
	// ID is a layout-unique identifier used to reference the component.
	ID string `json:"id"`
	// Type names a registered component schema (for example "text").
	Type string `json:"type"`
	// Props are authored property values validated against the schema.
	Props map[string]any `json:"props,omitempty"`
	// Rect is the component's base position and size.
	Rect Rect `json:"rect"`
	// Visible is the base visibility; nil means visible.
	Visible *bool `json:"visible,omitempty"`
	// Binding optionally fills the component's primary property from data.
	Binding *Binding `json:"binding,omitempty"`
	// ActionID references a layout action a host runs when the component is
	// activated. Only buttons may reference an action (ADR-019).
	ActionID string `json:"actionId,omitempty"`
	// Responsive maps breakpoint names to overrides applied during resolution.
	Responsive map[string]ResponsiveOverride `json:"responsive,omitempty"`
}

// Layout is a versioned, renderable interface document: positioned components,
// optional custom breakpoints, and a display name.
type Layout struct {
	// Version is the schema version; it must equal [CurrentVersion].
	Version int `json:"version"`
	// Name is an optional human-readable layout name.
	Name string `json:"name,omitempty"`
	// Breakpoints overrides the default responsive bands when non-empty.
	Breakpoints []Breakpoint `json:"breakpoints,omitempty"`
	// Actions is the optional layout-root action registry components reference by
	// id (ADR-019).
	Actions map[string]Action `json:"actions,omitempty"`
	// Components are the layout's positioned elements.
	Components []Component `json:"components"`
}

// Upgraded returns a copy of l normalized to [CurrentVersion] when it carries an
// older supported version. Unknown or newer versions are returned unchanged so
// [Validate] can report them (ADR-019).
func (l Layout) Upgraded() Layout {
	if l.Version >= minVersion && l.Version < CurrentVersion {
		l.Version = CurrentVersion
	}
	return l
}
