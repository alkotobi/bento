package layout

import "testing"

func TestResolveBreakpointDefaults(t *testing.T) {
	tests := []struct {
		width int
		want  string
	}{
		{0, "mobile"},
		{390, "mobile"},
		{767, "mobile"},
		{768, "tablet"},
		{1023, "tablet"},
		{1024, "desktop"},
		{5000, "desktop"},
	}
	for _, test := range tests {
		bp, ok := ResolveBreakpoint(DefaultBreakpoints(), test.width)
		if !ok {
			t.Fatalf("width %d resolved no breakpoint", test.width)
		}
		if bp.Name != test.want {
			t.Fatalf("width %d = %q, want %q", test.width, bp.Name, test.want)
		}
	}
}

func TestLayoutBreakpointsOrDefault(t *testing.T) {
	if got := (Layout{}).BreakpointsOrDefault(); len(got) != 3 {
		t.Fatalf("default breakpoints = %+v", got)
	}
	custom := []Breakpoint{{Name: "only", MinWidth: 0, MaxWidth: 0}}
	if got := (Layout{Breakpoints: custom}).BreakpointsOrDefault(); len(got) != 1 || got[0].Name != "only" {
		t.Fatalf("custom breakpoints = %+v", got)
	}
}

func TestComponentResolveAppliesOverride(t *testing.T) {
	base := Rect{X: 1, Y: 2, W: 3, H: 4}
	override := Rect{X: 10, Y: 20, W: 30, H: 40}
	hidden := false
	component := Component{
		Rect: base,
		Responsive: map[string]ResponsiveOverride{
			"mobile": {Rect: &override, Visible: &hidden},
		},
	}

	rect, visible := component.Resolve("mobile")
	if rect != override || visible {
		t.Fatalf("mobile resolve = %+v, %v; want %+v, false", rect, visible, override)
	}
	rect, visible = component.Resolve("desktop")
	if rect != base || !visible {
		t.Fatalf("desktop resolve = %+v, %v; want base, true", rect, visible)
	}
}

func TestComponentResolveKeepsBaseWithoutOverride(t *testing.T) {
	component := Component{Rect: Rect{W: 5, H: 6}}
	rect, visible := component.Resolve("tablet")
	if rect != component.Rect || !visible {
		t.Fatalf("resolve = %+v, %v", rect, visible)
	}
}
