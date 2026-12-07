package layout

// DefaultWidth is the viewport width used when a resolve request omits one; it
// lands in the default desktop breakpoint (ADR-015).
const DefaultWidth = 1024

// DefaultBreakpoints returns the standard responsive bands: mobile 0–767,
// tablet 768–1023, and desktop 1024 and wider (MaxWidth 0 is unbounded).
func DefaultBreakpoints() []Breakpoint {
	return []Breakpoint{
		{Name: "mobile", MinWidth: 0, MaxWidth: 767},
		{Name: "tablet", MinWidth: 768, MaxWidth: 1023},
		{Name: "desktop", MinWidth: 1024, MaxWidth: 0},
	}
}

// BreakpointsOrDefault returns the layout's breakpoints, falling back to
// [DefaultBreakpoints] when the layout declares none.
func (l Layout) BreakpointsOrDefault() []Breakpoint {
	if len(l.Breakpoints) == 0 {
		return DefaultBreakpoints()
	}
	return l.Breakpoints
}

// ResolveBreakpoint returns the breakpoint containing width, and whether one
// matched. Widths are inclusive at both ends and MaxWidth 0 is unbounded.
func ResolveBreakpoint(breakpoints []Breakpoint, width int) (Breakpoint, bool) {
	for _, bp := range breakpoints {
		if width >= bp.MinWidth && (bp.MaxWidth == 0 || width <= bp.MaxWidth) {
			return bp, true
		}
	}
	return Breakpoint{}, false
}

// Resolve merges the component's base rect/visibility with its override for the
// named breakpoint and reports the resulting visibility. A missing override
// leaves the base values unchanged.
func (c Component) Resolve(breakpoint string) (Rect, bool) {
	rect := c.Rect
	visible := c.Visible == nil || *c.Visible
	if override, ok := c.Responsive[breakpoint]; ok {
		if override.Rect != nil {
			rect = *override.Rect
		}
		if override.Visible != nil {
			visible = *override.Visible
		}
	}
	return rect, visible
}
