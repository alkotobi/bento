package layout

import "testing"

// validLayout is the reference layout used across tests; it exercises a static
// heading and a field-bound text component.
func validLayout() Layout {
	return Layout{
		Version: CurrentVersion,
		Name:    "Person",
		Components: []Component{
			{ID: "title", Type: "heading", Rect: Rect{X: 0, Y: 0, W: 200, H: 40},
				Props: map[string]any{"text": "Person"}},
			{ID: "name", Type: "text", Rect: Rect{X: 0, Y: 48, W: 200, H: 24},
				Binding: &Binding{Source: BindingField, Field: "name"}},
		},
	}
}

func hasIssue(issues []Issue, code string) bool {
	for _, item := range issues {
		if item.Code == code {
			return true
		}
	}
	return false
}

func TestValidateAcceptsValidLayout(t *testing.T) {
	if issues := Validate(validLayout(), NewDefaultRegistry()); len(issues) != 0 {
		t.Fatalf("Validate(valid) = %+v, want none", issues)
	}
}

func TestValidateRejectsUnsupportedVersion(t *testing.T) {
	l := validLayout()
	l.Version = CurrentVersion + 1
	if issues := Validate(l, NewDefaultRegistry()); !hasIssue(issues, "unsupported_version") {
		t.Fatalf("issues = %+v, want unsupported_version", issues)
	}
}

func TestValidateChecksComponentIdentity(t *testing.T) {
	l := validLayout()
	l.Components[1].ID = ""
	if issues := Validate(l, NewDefaultRegistry()); !hasIssue(issues, "empty_component_id") {
		t.Fatalf("issues = %+v, want empty_component_id", issues)
	}

	l.Components[1].ID = "title"
	if issues := Validate(l, NewDefaultRegistry()); !hasIssue(issues, "duplicate_component_id") {
		t.Fatalf("issues = %+v, want duplicate_component_id", issues)
	}
}

func TestValidateRejectsUnknownComponentType(t *testing.T) {
	l := validLayout()
	l.Components[0].Type = "martian"
	if issues := Validate(l, NewDefaultRegistry()); !hasIssue(issues, "unknown_component_type") {
		t.Fatalf("issues = %+v, want unknown_component_type", issues)
	}
}

func TestValidateRejectsInvalidRect(t *testing.T) {
	l := validLayout()
	l.Components[0].Rect = Rect{X: -1, Y: 0, W: 0, H: 40}
	issues := Validate(l, NewDefaultRegistry())
	if !hasIssue(issues, "invalid_rect") {
		t.Fatalf("issues = %+v, want invalid_rect", issues)
	}
}

func TestValidateChecksPropertyRules(t *testing.T) {
	tests := []struct {
		name  string
		props map[string]any
		code  string
	}{
		{"unknown", map[string]any{"nope": 1}, "unknown_property"},
		{"wrong type", map[string]any{"text": 5}, "invalid_property_type"},
		{"wrong integer", map[string]any{"level": 2.5}, "invalid_property_type"},
		{"out of bounds", map[string]any{"level": 9}, "invalid_property_value"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := validLayout()
			l.Components[0].Props = test.props
			issues := Validate(l, NewDefaultRegistry())
			if !hasIssue(issues, test.code) {
				t.Fatalf("issues = %+v, want %s", issues, test.code)
			}
		})
	}
}

func TestValidateRejectsUnknownPropertiesAndBadEnums(t *testing.T) {
	l := validLayout()
	l.Components[1].Props = map[string]any{"align": "middle"}
	if issues := Validate(l, NewDefaultRegistry()); !hasIssue(issues, "invalid_property_value") {
		t.Fatalf("issues = %+v, want invalid_property_value for align", issues)
	}
}

func TestValidateChecksBindings(t *testing.T) {
	l := validLayout()
	l.Components[0].Type = "button"
	l.Components[0].Binding = &Binding{Source: BindingField, Field: "title"}
	if issues := Validate(l, NewDefaultRegistry()); !hasIssue(issues, "binding_not_supported") {
		t.Fatalf("issues = %+v, want binding_not_supported", issues)
	}

	l = validLayout()
	l.Components[1].Binding = &Binding{Source: BindingField}
	if issues := Validate(l, NewDefaultRegistry()); !hasIssue(issues, "invalid_binding") {
		t.Fatalf("issues = %+v, want invalid_binding for empty field", issues)
	}

	l = validLayout()
	l.Components[1].Binding = &Binding{Source: "mystery"}
	if issues := Validate(l, NewDefaultRegistry()); !hasIssue(issues, "invalid_binding") {
		t.Fatalf("issues = %+v, want invalid_binding for unknown source", issues)
	}
}

func TestValidateChecksResponsiveOverrides(t *testing.T) {
	l := validLayout()
	l.Components[0].Responsive = map[string]ResponsiveOverride{"watch": {Rect: &Rect{W: 10, H: 10}}}
	if issues := Validate(l, NewDefaultRegistry()); !hasIssue(issues, "unknown_breakpoint") {
		t.Fatalf("issues = %+v, want unknown_breakpoint", issues)
	}

	l = validLayout()
	l.Components[0].Responsive = map[string]ResponsiveOverride{"mobile": {Rect: &Rect{W: 0, H: 10}}}
	if issues := Validate(l, NewDefaultRegistry()); !hasIssue(issues, "invalid_rect") {
		t.Fatalf("issues = %+v, want invalid_rect for override", issues)
	}
}

func TestValidateChecksRequiredProperty(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(ComponentSchema{
		Type:       "required",
		Properties: []PropertySchema{{Key: "value", Type: PropString, Required: true}},
	}); err != nil {
		t.Fatalf("register: %v", err)
	}
	l := Layout{Version: CurrentVersion, Components: []Component{{ID: "a", Type: "required", Rect: Rect{W: 1, H: 1}}}}
	if issues := Validate(l, r); !hasIssue(issues, "missing_property") {
		t.Fatalf("issues = %+v, want missing_property", issues)
	}
}

func TestValidateChecksBreakpoints(t *testing.T) {
	valid := Layout{Version: CurrentVersion, Breakpoints: []Breakpoint{
		{Name: "small", MinWidth: 0, MaxWidth: 599},
		{Name: "large", MinWidth: 600, MaxWidth: 0},
	}}
	if issues := Validate(valid, NewDefaultRegistry()); len(issues) != 0 {
		t.Fatalf("Validate(valid breakpoints) = %+v, want none", issues)
	}

	gap := Layout{Version: CurrentVersion, Breakpoints: []Breakpoint{
		{Name: "small", MinWidth: 0, MaxWidth: 499},
		{Name: "large", MinWidth: 600, MaxWidth: 0},
	}}
	if issues := Validate(gap, NewDefaultRegistry()); !hasIssue(issues, "invalid_breakpoints") {
		t.Fatalf("issues = %+v, want invalid_breakpoints for gap", issues)
	}

	noOrigin := Layout{Version: CurrentVersion, Breakpoints: []Breakpoint{
		{Name: "large", MinWidth: 100, MaxWidth: 0},
	}}
	if issues := Validate(noOrigin, NewDefaultRegistry()); !hasIssue(issues, "invalid_breakpoints") {
		t.Fatalf("issues = %+v, want invalid_breakpoints for missing origin", issues)
	}
}

func TestValidateSortsIssuesDeterministically(t *testing.T) {
	l := validLayout()
	l.Version = 0
	l.Components[0].Rect = Rect{W: 0, H: 0}
	l.Components[1].ID = ""
	issues := Validate(l, NewDefaultRegistry())
	if len(issues) < 2 {
		t.Fatalf("expected several issues, got %+v", issues)
	}
	for i := 1; i < len(issues); i++ {
		prev, cur := issues[i-1], issues[i]
		if prev.Path > cur.Path || (prev.Path == cur.Path && prev.Code > cur.Code) {
			t.Fatalf("issues not sorted: %+v", issues)
		}
	}
}
