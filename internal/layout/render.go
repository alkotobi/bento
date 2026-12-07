package layout

import "strconv"

// RenderNode is one resolved component instance: schema defaults merged with
// authored props, a breakpoint-resolved rect and visibility, and the resolved
// binding value when one applied (ADR-015).
type RenderNode struct {
	// ID matches the source component id.
	ID string `json:"id"`
	// Type names the Vue node component to render.
	Type string `json:"type"`
	// Props are the effective property values (authored values over defaults,
	// with a binding's value in the primary property).
	Props map[string]any `json:"props"`
	// Rect is the resolved position and size in layout pixels.
	Rect Rect `json:"rect"`
	// Visible reports whether the component should be painted.
	Visible bool `json:"visible"`
	// Bound reports whether a data binding supplied the primary property.
	Bound bool `json:"bound"`
	// ActionID references the layout action a host runs on activation, when set.
	ActionID string `json:"actionId,omitempty"`
	// Value is the resolved binding value; meaningful only when Bound is true.
	Value any `json:"value,omitempty"`
}

// RenderModel is the validated, breakpoint-resolved document the Vue renderer
// displays. The renderer maps each node's Type to a component and paints it in
// Rect; it performs no layout, validation, or binding logic of its own.
type RenderModel struct {
	// Version echoes the source layout version.
	Version int `json:"version"`
	// Name echoes the source layout name.
	Name string `json:"name,omitempty"`
	// Breakpoint is the name of the breakpoint chosen for Width.
	Breakpoint string `json:"breakpoint"`
	// Width is the viewport width the layout was resolved against.
	Width int `json:"width"`
	// Actions is the layout's action registry for hosts that execute actions.
	Actions map[string]Action `json:"actions,omitempty"`
	// Nodes are the resolved components in source order.
	Nodes []RenderNode `json:"nodes"`
}

// ResolveOptions carries the runtime inputs for [Resolve].
type ResolveOptions struct {
	// Width is the target viewport width; zero selects [DefaultWidth].
	Width int
	// Data is the record map field bindings read from; it may be nil.
	Data map[string]any
}

// Resolve validates l and returns its render model for the requested width and
// data. It returns validation issues and an empty model when the layout is
// invalid, so callers never render an invalid document (ADR-015).
func Resolve(l Layout, registry *Registry, opts ResolveOptions) (RenderModel, []Issue) {
	if issues := Validate(l, registry); len(issues) > 0 {
		return RenderModel{}, issues
	}

	width := opts.Width
	if width <= 0 {
		width = DefaultWidth
	}
	breakpoint, ok := ResolveBreakpoint(l.BreakpointsOrDefault(), width)
	if !ok {
		return RenderModel{}, []Issue{issue("breakpoints", "no_matching_breakpoint",
			"no breakpoint contains width "+strconv.Itoa(width))}
	}

	model := RenderModel{
		Version:    l.Version,
		Name:       l.Name,
		Breakpoint: breakpoint.Name,
		Width:      width,
		Actions:    copyActions(l.Actions),
		Nodes:      make([]RenderNode, 0, len(l.Components)),
	}
	for _, component := range l.Components {
		schema, _ := registry.Get(component.Type)
		props := effectiveProps(schema, component.Props)
		rect, visible := component.Resolve(breakpoint.Name)
		node := RenderNode{
			ID:       component.ID,
			Type:     component.Type,
			Props:    props,
			Rect:     rect,
			Visible:  visible,
			ActionID: component.ActionID,
		}
		if value, ok := component.Binding.Resolve(opts.Data); ok {
			node.Bound = true
			node.Value = value
			if prop, ok := schemaProp(schema, schema.PrimaryProperty); ok {
				node.Props[schema.PrimaryProperty] = coerce(prop, value)
			}
		}
		model.Nodes = append(model.Nodes, node)
	}
	return model, nil
}

// effectiveProps merges schema defaults with authored props, coercing each value
// to the property's canonical Go type for predictable rendering.
func effectiveProps(schema ComponentSchema, authored map[string]any) map[string]any {
	props := make(map[string]any, len(schema.Properties)+len(authored))
	for _, prop := range schema.Properties {
		if prop.Default != nil {
			props[prop.Key] = coerce(prop, prop.Default)
		}
	}
	for key, value := range authored {
		if prop, ok := schemaProp(schema, key); ok {
			props[key] = coerce(prop, value)
			continue
		}
		props[key] = value
	}
	return props
}

// schemaProp returns the property schema for key.
func schemaProp(schema ComponentSchema, key string) (PropertySchema, bool) {
	if key == "" {
		return PropertySchema{}, false
	}
	for _, prop := range schema.Properties {
		if prop.Key == key {
			return prop, true
		}
	}
	return PropertySchema{}, false
}

// coerce normalizes a value to the canonical Go type for the property, leaving
// values that cannot be converted untouched.
func coerce(prop PropertySchema, value any) any {
	switch prop.Type {
	case PropInteger:
		if number, ok := toFloat(value); ok {
			return int(number)
		}
	case PropNumber:
		if number, ok := toFloat(value); ok {
			return number
		}
	case PropString, PropColor, PropEnum:
		if text, ok := value.(string); ok {
			return text
		}
	case PropBoolean:
		if flag, ok := value.(bool); ok {
			return flag
		}
	}
	return value
}
