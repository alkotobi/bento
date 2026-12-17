package layout

import "testing"

// fieldLayout returns a valid layout with one field component carrying props.
func fieldLayout(props map[string]any) Layout {
	return Layout{Version: CurrentVersion, Components: []Component{
		{ID: "value", Type: "field", Rect: Rect{X: 0, Y: 0, W: 200, H: 32}, Props: props},
	}}
}

func TestValidateAcceptsFieldRulesAndRelation(t *testing.T) {
	l := fieldLayout(map[string]any{
		"field":         "email",
		"label":         "Email",
		"required":      true,
		"minLength":     3,
		"maxLength":     120,
		"pattern":       `^[^@]+@[^@]+$`,
		"inputType":     "relation",
		"relationTable": "people",
		"relationLabel": "name",
	})
	if issues := Validate(l, NewDefaultRegistry()); len(issues) != 0 {
		t.Fatalf("Validate(rules) = %+v, want none", issues)
	}
}

func TestValidateRejectsBadFieldRules(t *testing.T) {
	cases := []struct {
		name  string
		props map[string]any
	}{
		{"bad pattern", map[string]any{"field": "email", "pattern": "[invalid"}},
		{"length range", map[string]any{"field": "email", "minLength": 10, "maxLength": 2}},
		{"value range", map[string]any{"field": "age", "min": 10, "max": 2}},
		{"negative length", map[string]any{"field": "email", "minLength": -1}},
		{"relation without table", map[string]any{"field": "owner", "inputType": "relation", "relationLabel": "name"}},
		{"relation without label", map[string]any{"field": "owner", "inputType": "relation", "relationTable": "people"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if issues := Validate(fieldLayout(tc.props), NewDefaultRegistry()); !hasIssue(issues, "invalid_field_rule") {
				t.Fatalf("issues = %+v, want invalid_field_rule", issues)
			}
		})
	}
}

func TestUpgradedNormalizesVersionTwo(t *testing.T) {
	l := Layout{Version: 2}
	if got := l.Upgraded().Version; got != CurrentVersion {
		t.Fatalf("Upgraded(v2).Version = %d, want %d", got, CurrentVersion)
	}
	l = fieldLayout(map[string]any{"field": "name"})
	l.Version = 2
	if issues := Validate(l, NewDefaultRegistry()); len(issues) != 0 {
		t.Fatalf("Validate(v2) = %+v, want none", issues)
	}
}
