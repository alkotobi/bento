package layout

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

// Issue is one layout validation problem. Path locates the offending part (for
// example "components[0].props.level"), Code is a stable machine-readable
// classification, and Message is human-readable.
type Issue struct {
	// Path locates the problem within the layout document.
	Path string `json:"path"`
	// Code is a stable classification such as "unknown_component_type".
	Code string `json:"code"`
	// Message explains the problem for a person.
	Message string `json:"message"`
}

// Validate checks a layout against the registry and returns the problems it
// finds, sorted by path then code for stable output. A nil result means the
// layout is valid (ADR-015).
func Validate(l Layout, r *Registry) []Issue {
	var issues []Issue
	if !supportedVersion(l.Version) {
		issues = append(issues, issue("version", "unsupported_version",
			fmt.Sprintf("layout version %d is not supported; expected %d through %d", l.Version, minVersion, CurrentVersion)))
	}
	issues = append(issues, validateActions("actions", l.Actions)...)

	if len(l.Breakpoints) > 0 {
		issues = append(issues, validateBreakpoints(l.Breakpoints)...)
	}
	breakpointNames := map[string]bool{}
	for _, bp := range l.BreakpointsOrDefault() {
		breakpointNames[bp.Name] = true
	}

	seen := make(map[string]bool, len(l.Components))
	for i, component := range l.Components {
		base := fmt.Sprintf("components[%d]", i)
		if component.ID == "" {
			issues = append(issues, issue(base+".id", "empty_component_id", "component id is required"))
		} else if seen[component.ID] {
			issues = append(issues, issue(base+".id", "duplicate_component_id", "duplicate component id: "+component.ID))
		} else {
			seen[component.ID] = true
		}

		schema, ok := r.Get(component.Type)
		if !ok {
			issues = append(issues, issue(base+".type", "unknown_component_type", "unknown component type: "+component.Type))
			continue
		}
		issues = append(issues, validateRect(base+".rect", component.Rect)...)
		issues = append(issues, validateProps(base, schema, component.Props)...)
		issues = append(issues, validateFieldProps(base, schema, component.Props)...)
		issues = append(issues, validateFieldRules(base, schema, component.Props)...)
		issues = append(issues, validateBinding(base+".binding", schema, component.Binding)...)
		issues = append(issues, validateActionRef(base, component, l.Actions)...)
		issues = append(issues, validateResponsive(base, component.Responsive, breakpointNames)...)
	}

	sort.SliceStable(issues, func(a, b int) bool {
		if issues[a].Path != issues[b].Path {
			return issues[a].Path < issues[b].Path
		}
		return issues[a].Code < issues[b].Code
	})
	return issues
}

// IssueSummary renders up to three issues as a single line for error messages.
func IssueSummary(issues []Issue) string {
	if len(issues) == 0 {
		return ""
	}
	const shown = 3
	parts := make([]string, 0, shown+1)
	for i, item := range issues {
		if i == shown {
			parts = append(parts, fmt.Sprintf("and %d more", len(issues)-shown))
			break
		}
		parts = append(parts, item.Path+": "+item.Message)
	}
	return strings.Join(parts, "; ")
}

// issue builds an Issue without repeating struct literals.
func issue(path, code, message string) Issue {
	return Issue{Path: path, Code: code, Message: message}
}

// validateRect reports a rect whose position is negative or whose size is not
// positive.
func validateRect(path string, rect Rect) []Issue {
	var issues []Issue
	if rect.X < 0 || rect.Y < 0 {
		issues = append(issues, issue(path, "invalid_rect", "position must be non-negative"))
	}
	if rect.W <= 0 || rect.H <= 0 {
		issues = append(issues, issue(path, "invalid_rect", "width and height must be positive"))
	}
	return issues
}

// validateProps checks authored properties against the schema's declarations and
// required rules.
func validateProps(base string, schema ComponentSchema, props map[string]any) []Issue {
	var issues []Issue
	byKey := make(map[string]PropertySchema, len(schema.Properties))
	for _, prop := range schema.Properties {
		byKey[prop.Key] = prop
	}
	for key, value := range props {
		path := base + ".props." + key
		prop, ok := byKey[key]
		if !ok {
			issues = append(issues, issue(path, "unknown_property", "unknown property for "+schema.Type+": "+key))
			continue
		}
		issues = append(issues, validateProp(path, prop, value)...)
	}
	for _, prop := range schema.Properties {
		if !prop.Required {
			continue
		}
		if _, ok := props[prop.Key]; !ok && prop.Default == nil {
			issues = append(issues, issue(base+".props."+prop.Key, "missing_property",
				"required property is missing: "+prop.Key))
		}
	}
	return issues
}

// validateProp checks one property value against its schema type and constraints.
func validateProp(path string, prop PropertySchema, value any) []Issue {
	switch prop.Type {
	case PropString, PropColor:
		if _, ok := value.(string); !ok {
			return []Issue{typeIssue(path, prop, value, "a string")}
		}
	case PropBoolean:
		if _, ok := value.(bool); !ok {
			return []Issue{typeIssue(path, prop, value, "a boolean")}
		}
	case PropNumber:
		number, ok := toFloat(value)
		if !ok {
			return []Issue{typeIssue(path, prop, value, "a number")}
		}
		return boundsIssues(path, prop, number)
	case PropInteger:
		number, ok := toFloat(value)
		if !ok || math.Trunc(number) != number {
			return []Issue{typeIssue(path, prop, value, "a whole number")}
		}
		return boundsIssues(path, prop, number)
	case PropEnum:
		text, ok := value.(string)
		if !ok {
			return []Issue{typeIssue(path, prop, value, "a string")}
		}
		for _, member := range prop.Enum {
			if text == member {
				return nil
			}
		}
		return []Issue{issue(path, "invalid_property_value",
			fmt.Sprintf("must be one of %s, got %q", strings.Join(prop.Enum, ", "), text))}
	}
	return nil
}

// typeIssue reports a value that does not match the property's type.
func typeIssue(path string, prop PropertySchema, value any, want string) Issue {
	return issue(path, "invalid_property_type",
		fmt.Sprintf("%s expects %s, got %T", prop.Key, want, value))
}

// boundsIssues reports a numeric value outside the schema's inclusive bounds.
func boundsIssues(path string, prop PropertySchema, number float64) []Issue {
	var issues []Issue
	if prop.Min != nil && number < *prop.Min {
		issues = append(issues, issue(path, "invalid_property_value",
			fmt.Sprintf("%s must be at least %g, got %g", prop.Key, *prop.Min, number)))
	}
	if prop.Max != nil && number > *prop.Max {
		issues = append(issues, issue(path, "invalid_property_value",
			fmt.Sprintf("%s must be at most %g, got %g", prop.Key, *prop.Max, number)))
	}
	return issues
}

// validateFieldProps requires the field component to name the record field it
// edits, since the host collects form values by field name (ADR-019).
func validateFieldProps(base string, schema ComponentSchema, props map[string]any) []Issue {
	if schema.Type != "field" {
		return nil
	}
	name, ok := props["field"].(string)
	if !ok || strings.TrimSpace(name) == "" {
		return []Issue{issue(base+".props.field", "missing_property", "field component requires a record field name")}
	}
	return nil
}

// validateFieldRules checks the cross-property constraints of a field component's
// validation rules and relationship configuration. Single-property types and
// bounds are already checked by [validateProps]; this checks the combinations:
// length and value ranges, a compilable pattern, and a complete relation lookup.
func validateFieldRules(base string, schema ComponentSchema, props map[string]any) []Issue {
	if schema.Type != "field" {
		return nil
	}
	var issues []Issue
	minLength, hasMinLength := intProp(props, "minLength")
	maxLength, hasMaxLength := intProp(props, "maxLength")
	if hasMinLength && minLength < 0 {
		issues = append(issues, issue(base+".props.minLength", "invalid_field_rule", "minLength must be non-negative"))
	}
	if hasMaxLength && maxLength < 0 {
		issues = append(issues, issue(base+".props.maxLength", "invalid_field_rule", "maxLength must be non-negative"))
	}
	if hasMinLength && hasMaxLength && maxLength > 0 && minLength > maxLength {
		issues = append(issues, issue(base+".props", "invalid_field_rule", "minLength must not exceed maxLength"))
	}

	min, hasMin := numberProp(props, "min")
	max, hasMax := numberProp(props, "max")
	if hasMin && hasMax && min > max {
		issues = append(issues, issue(base+".props", "invalid_field_rule", "min must not exceed max"))
	}

	if pattern, ok := props["pattern"].(string); ok && strings.TrimSpace(pattern) != "" {
		if _, err := regexp.Compile(pattern); err != nil {
			issues = append(issues, issue(base+".props.pattern", "invalid_field_rule",
				"pattern is not a valid regular expression: "+err.Error()))
		}
	}

	if input, _ := props["inputType"].(string); input == "relation" {
		if table, _ := props["relationTable"].(string); strings.TrimSpace(table) == "" {
			issues = append(issues, issue(base+".props.relationTable", "invalid_field_rule",
				"relation fields require a relationTable"))
		}
		if label, _ := props["relationLabel"].(string); strings.TrimSpace(label) == "" {
			issues = append(issues, issue(base+".props.relationLabel", "invalid_field_rule",
				"relation fields require a relationLabel"))
		}
	}
	return issues
}

// intProp reads an optional integer property, reporting whether it was present.
func intProp(props map[string]any, key string) (int, bool) {
	value, ok := props[key]
	if !ok || value == nil {
		return 0, false
	}
	number, ok := toFloat(value)
	return int(number), ok
}

// numberProp reads an optional numeric property, reporting whether it was present.
func numberProp(props map[string]any, key string) (float64, bool) {
	value, ok := props[key]
	if !ok || value == nil {
		return 0, false
	}
	return toFloat(value)
}

// validateActionRef checks that an action reference names a known action and is
// only used on a button (ADR-019).
func validateActionRef(base string, component Component, actions map[string]Action) []Issue {
	id := strings.TrimSpace(component.ActionID)
	if id == "" {
		if component.ActionID != "" {
			return []Issue{issue(base+".actionId", "invalid_action", "action id is required")}
		}
		return nil
	}
	if component.Type != "button" {
		return []Issue{issue(base+".actionId", "action_not_supported", component.Type+" does not support actions")}
	}
	if _, ok := actions[id]; !ok {
		return []Issue{issue(base+".actionId", "unknown_action", "unknown action id: "+id)}
	}
	return nil
}

// validateBinding checks that a binding targets a bindable component and has a
// valid source and field.
func validateBinding(path string, schema ComponentSchema, binding *Binding) []Issue {
	if binding == nil {
		return nil
	}
	if !schema.Bindable {
		return []Issue{issue(path, "binding_not_supported", schema.Type+" does not support data binding")}
	}
	switch binding.Source {
	case BindingStatic:
		return nil
	case BindingField:
		if binding.Field == "" {
			return []Issue{issue(path+".field", "invalid_binding", "field binding requires a field name")}
		}
		return nil
	case "":
		return []Issue{issue(path+".source", "invalid_binding", "binding source is required")}
	default:
		return []Issue{issue(path+".source", "invalid_binding", "unknown binding source: "+string(binding.Source))}
	}
}

// validateResponsive checks that overrides name known breakpoints and carry valid
// rects.
func validateResponsive(base string, responsive map[string]ResponsiveOverride, breakpointNames map[string]bool) []Issue {
	var issues []Issue
	for name, override := range responsive {
		path := base + ".responsive." + name
		if !breakpointNames[name] {
			issues = append(issues, issue(path, "unknown_breakpoint", "unknown breakpoint: "+name))
			continue
		}
		if override.Rect != nil {
			issues = append(issues, validateRect(path+".rect", *override.Rect)...)
		}
	}
	return issues
}

// validateBreakpoints checks that custom breakpoints are uniquely named and cover
// the width axis contiguously from 0 with one unbounded band.
func validateBreakpoints(breakpoints []Breakpoint) []Issue {
	var issues []Issue
	sorted := append([]Breakpoint(nil), breakpoints...)
	sort.SliceStable(sorted, func(a, b int) bool { return sorted[a].MinWidth < sorted[b].MinWidth })

	names := make(map[string]bool, len(sorted))
	zeroMin, unbounded := 0, 0
	for i, bp := range sorted {
		path := fmt.Sprintf("breakpoints[%d]", i)
		if bp.Name == "" {
			issues = append(issues, issue(path+".name", "invalid_breakpoints", "breakpoint name is required"))
		} else if names[bp.Name] {
			issues = append(issues, issue(path+".name", "invalid_breakpoints", "duplicate breakpoint name: "+bp.Name))
		} else {
			names[bp.Name] = true
		}
		if bp.MinWidth < 0 {
			issues = append(issues, issue(path+".minWidth", "invalid_breakpoints", "minWidth must be non-negative"))
		}
		if bp.MaxWidth != 0 && bp.MaxWidth < bp.MinWidth {
			issues = append(issues, issue(path+".maxWidth", "invalid_breakpoints", "maxWidth must be at least minWidth"))
		}
		if bp.MinWidth == 0 {
			zeroMin++
		}
		if bp.MaxWidth == 0 {
			unbounded++
		}
	}
	if zeroMin != 1 {
		issues = append(issues, issue("breakpoints", "invalid_breakpoints", "exactly one breakpoint must start at width 0"))
	}
	if unbounded != 1 {
		issues = append(issues, issue("breakpoints", "invalid_breakpoints", "exactly one breakpoint must be unbounded"))
	}
	if len(issues) > 0 {
		return issues
	}
	for i := 1; i < len(sorted); i++ {
		previous, current := sorted[i-1], sorted[i]
		if previous.MaxWidth == 0 {
			issues = append(issues, issue("breakpoints", "invalid_breakpoints", "the unbounded breakpoint must be last"))
			continue
		}
		if current.MinWidth != previous.MaxWidth+1 {
			issues = append(issues, issue("breakpoints", "invalid_breakpoints",
				fmt.Sprintf("breakpoint %q must start at width %d", current.Name, previous.MaxWidth+1)))
		}
	}
	if last := sorted[len(sorted)-1]; last.MaxWidth != 0 {
		issues = append(issues, issue("breakpoints", "invalid_breakpoints", "a breakpoint must remain unbounded above"))
	}
	return issues
}

// toFloat converts the numeric representations JSON and Go callers produce into
// a float64, reporting false for non-numbers.
func toFloat(value any) (float64, bool) {
	switch number := value.(type) {
	case int:
		return float64(number), true
	case int8:
		return float64(number), true
	case int16:
		return float64(number), true
	case int32:
		return float64(number), true
	case int64:
		return float64(number), true
	case uint:
		return float64(number), true
	case uint8:
		return float64(number), true
	case uint16:
		return float64(number), true
	case uint32:
		return float64(number), true
	case uint64:
		return float64(number), true
	case float32:
		return float64(number), true
	case float64:
		return number, true
	case json.Number:
		parsed, err := number.Float64()
		return parsed, err == nil
	default:
		return 0, false
	}
}
