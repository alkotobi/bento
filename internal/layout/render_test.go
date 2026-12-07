package layout

import "testing"

func nodeByID(t *testing.T, model RenderModel, id string) RenderNode {
	t.Helper()
	for _, node := range model.Nodes {
		if node.ID == id {
			return node
		}
	}
	t.Fatalf("node %q not found in model %+v", id, model.Nodes)
	return RenderNode{}
}

func TestResolveMergesDefaultsAndAppliesBinding(t *testing.T) {
	model, issues := Resolve(validLayout(), NewDefaultRegistry(), ResolveOptions{
		Width: 1280,
		Data:  map[string]any{"name": "Ada Lovelace"},
	})
	if len(issues) != 0 {
		t.Fatalf("Resolve issues = %+v", issues)
	}
	if model.Breakpoint != "desktop" || model.Width != 1280 || model.Version != CurrentVersion {
		t.Fatalf("model header = %+v", model)
	}

	title := nodeByID(t, model, "title")
	if title.Props["text"] != "Person" {
		t.Fatalf("title text = %#v", title.Props["text"])
	}
	if level, ok := title.Props["level"].(int); !ok || level != 2 {
		t.Fatalf("title level = %#v, want int 2", title.Props["level"])
	}

	name := nodeByID(t, model, "name")
	if !name.Bound || name.Value != "Ada Lovelace" {
		t.Fatalf("name binding = %+v", name)
	}
	if name.Props["text"] != "Ada Lovelace" {
		t.Fatalf("bound text = %#v", name.Props["text"])
	}
	if name.Props["align"] != "left" {
		t.Fatalf("default align = %#v", name.Props["align"])
	}
}

func TestResolveSelectsBreakpointByWidth(t *testing.T) {
	tests := []struct {
		width int
		want  string
	}{
		{0, "desktop"},
		{390, "mobile"},
		{800, "tablet"},
		{1024, "desktop"},
	}
	for _, test := range tests {
		model, issues := Resolve(validLayout(), NewDefaultRegistry(), ResolveOptions{Width: test.width})
		if len(issues) != 0 {
			t.Fatalf("width %d issues = %+v", test.width, issues)
		}
		if model.Breakpoint != test.want {
			t.Fatalf("width %d breakpoint = %q, want %q", test.width, model.Breakpoint, test.want)
		}
	}
	if model, _ := Resolve(validLayout(), NewDefaultRegistry(), ResolveOptions{}); model.Width != DefaultWidth {
		t.Fatalf("default width = %d, want %d", model.Width, DefaultWidth)
	}
}

func TestResolveStaticBinding(t *testing.T) {
	l := validLayout()
	l.Components = append(l.Components, Component{
		ID:      "fixed",
		Type:    "text",
		Rect:    Rect{W: 10, H: 10},
		Binding: &Binding{Source: BindingStatic, Value: "Hello"},
	})
	model, issues := Resolve(l, NewDefaultRegistry(), ResolveOptions{Width: 1024})
	if len(issues) != 0 {
		t.Fatalf("issues = %+v", issues)
	}
	fixed := nodeByID(t, model, "fixed")
	if !fixed.Bound || fixed.Value != "Hello" || fixed.Props["text"] != "Hello" {
		t.Fatalf("static binding = %+v", fixed)
	}
}

func TestResolveMissingFieldLeavesValueUnbound(t *testing.T) {
	model, issues := Resolve(validLayout(), NewDefaultRegistry(), ResolveOptions{Width: 1024})
	if len(issues) != 0 {
		t.Fatalf("issues = %+v", issues)
	}
	name := nodeByID(t, model, "name")
	if name.Bound {
		t.Fatalf("expected unbound node, got %+v", name)
	}
	if name.Props["text"] != "" {
		t.Fatalf("unbound text = %#v, want empty", name.Props["text"])
	}
}

func TestResolveAppliesResponsiveVisibility(t *testing.T) {
	hidden := false
	visible := true
	l := validLayout()
	l.Components[0].Visible = &hidden
	l.Components[0].Responsive = map[string]ResponsiveOverride{
		"mobile": {Rect: &Rect{X: 1, Y: 1, W: 100, H: 20}, Visible: &visible},
	}

	mobile, _ := Resolve(l, NewDefaultRegistry(), ResolveOptions{Width: 390})
	if node := nodeByID(t, mobile, "title"); !node.Visible || node.Rect.W != 100 {
		t.Fatalf("mobile node = %+v", node)
	}
	desktop, _ := Resolve(l, NewDefaultRegistry(), ResolveOptions{Width: 1200})
	if node := nodeByID(t, desktop, "title"); node.Visible {
		t.Fatalf("desktop node = %+v, want hidden", node)
	}
}

func TestResolveRejectsInvalidLayout(t *testing.T) {
	l := validLayout()
	l.Version = 0
	model, issues := Resolve(l, NewDefaultRegistry(), ResolveOptions{Width: 1024})
	if len(issues) == 0 {
		t.Fatal("expected validation issues")
	}
	if len(model.Nodes) != 0 {
		t.Fatalf("invalid layout produced nodes: %+v", model.Nodes)
	}
}

func TestResolveCoercesAuthorAndBindingTypes(t *testing.T) {
	l := Layout{
		Version: CurrentVersion,
		Components: []Component{
			{ID: "count", Type: "number", Rect: Rect{W: 10, H: 10},
				Props: map[string]any{"value": float64(3), "decimals": float64(1)}},
			{ID: "age", Type: "number", Rect: Rect{W: 10, H: 10},
				Binding: &Binding{Source: BindingField, Field: "age"}},
		},
	}
	model, issues := Resolve(l, NewDefaultRegistry(), ResolveOptions{Width: 1024, Data: map[string]any{"age": float64(36)}})
	if len(issues) != 0 {
		t.Fatalf("issues = %+v", issues)
	}
	count := nodeByID(t, model, "count")
	if value, ok := count.Props["value"].(float64); !ok || value != 3 {
		t.Fatalf("value = %#v", count.Props["value"])
	}
	if decimals, ok := count.Props["decimals"].(int); !ok || decimals != 1 {
		t.Fatalf("decimals = %#v", count.Props["decimals"])
	}
	age := nodeByID(t, model, "age")
	if value, ok := age.Props["value"].(float64); !ok || value != 36 {
		t.Fatalf("bound value = %#v", age.Props["value"])
	}
}

func TestBindingResolve(t *testing.T) {
	if _, ok := (*Binding)(nil).Resolve(nil); ok {
		t.Fatal("nil binding resolved")
	}
	if value, ok := (&Binding{Source: BindingStatic, Value: 7}).Resolve(nil); !ok || value != 7 {
		t.Fatalf("static resolve = %v, %v", value, ok)
	}
	if value, ok := (&Binding{Source: BindingField, Field: "x"}).Resolve(map[string]any{"x": "y"}); !ok || value != "y" {
		t.Fatalf("field resolve = %v, %v", value, ok)
	}
	if _, ok := (&Binding{Source: BindingField, Field: "x"}).Resolve(nil); ok {
		t.Fatal("field binding resolved nil data")
	}
	if _, ok := (&Binding{Source: "unknown"}).Resolve(nil); ok {
		t.Fatal("unknown source resolved")
	}
}
