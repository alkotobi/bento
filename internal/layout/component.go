package layout

// PropertyType is the value kind a component property schema accepts.
type PropertyType string

// Supported property types (ADR-015).
const (
	// PropString accepts text.
	PropString PropertyType = "string"
	// PropNumber accepts any finite number.
	PropNumber PropertyType = "number"
	// PropInteger accepts whole numbers only.
	PropInteger PropertyType = "integer"
	// PropBoolean accepts true or false.
	PropBoolean PropertyType = "boolean"
	// PropEnum accepts one of the schema's Enum members.
	PropEnum PropertyType = "enum"
	// PropColor accepts a CSS color string.
	PropColor PropertyType = "color"
)

// PropertySchema describes one editable component property: its key, display
// label, value type, and optional constraints.
type PropertySchema struct {
	// Key is the property name used in Component.Props and JSON.
	Key string `json:"key"`
	// Label is the human-readable property name.
	Label string `json:"label"`
	// Type is the accepted value kind.
	Type PropertyType `json:"type"`
	// Required reports whether authors must supply a value; a Default satisfies
	// the requirement.
	Required bool `json:"required,omitempty"`
	// Default is applied during resolution when the author omits the property.
	Default any `json:"default,omitempty"`
	// Enum lists the accepted members of an enum property, in display order.
	Enum []string `json:"enum,omitempty"`
	// Min is the inclusive lower bound for numeric properties.
	Min *float64 `json:"min,omitempty"`
	// Max is the inclusive upper bound for numeric properties.
	Max *float64 `json:"max,omitempty"`
}

// ComponentSchema is the declarative contract for a component type: the
// properties it accepts, whether it can be bound to data, and which property a
// binding fills (ADR-015).
type ComponentSchema struct {
	// Type is the unique component type key.
	Type string `json:"type"`
	// Label is the human-readable component name.
	Label string `json:"label"`
	// Description explains what the component renders.
	Description string `json:"description,omitempty"`
	// Properties lists the accepted properties in display order.
	Properties []PropertySchema `json:"properties"`
	// PrimaryProperty is the property a binding fills; empty when not bindable.
	PrimaryProperty string `json:"primaryProperty,omitempty"`
	// Bindable reports whether the component accepts a data binding.
	Bindable bool `json:"bindable,omitempty"`
}

// builtinSchemas returns the Phase 4 component schemas: the visual primitives a
// layout can place. Adding a component is one entry here plus its Vue node
// component (ADR-015).
func builtinSchemas() []ComponentSchema {
	return []ComponentSchema{
		{
			Type:            "heading",
			Label:           "Heading",
			Description:     "A section heading with a level.",
			PrimaryProperty: "text",
			Bindable:        true,
			Properties: []PropertySchema{
				{Key: "text", Label: "Text", Type: PropString, Required: true, Default: "Heading"},
				{Key: "level", Label: "Level", Type: PropInteger, Default: 2, Min: floatPtr(1), Max: floatPtr(6)},
			},
		},
		{
			Type:            "text",
			Label:           "Text",
			Description:     "A paragraph of text.",
			PrimaryProperty: "text",
			Bindable:        true,
			Properties: []PropertySchema{
				{Key: "text", Label: "Text", Type: PropString, Default: ""},
				{Key: "align", Label: "Align", Type: PropEnum, Default: "left", Enum: []string{"left", "center", "right"}},
			},
		},
		{
			Type:            "number",
			Label:           "Number",
			Description:     "A numeric value with an optional label.",
			PrimaryProperty: "value",
			Bindable:        true,
			Properties: []PropertySchema{
				{Key: "value", Label: "Value", Type: PropNumber, Default: float64(0)},
				{Key: "label", Label: "Label", Type: PropString, Default: ""},
				{Key: "decimals", Label: "Decimals", Type: PropInteger, Default: 2, Min: floatPtr(0), Max: floatPtr(6)},
			},
		},
		{
			Type:            "date",
			Label:           "Date",
			Description:     "A date or date-time value with an optional label.",
			PrimaryProperty: "value",
			Bindable:        true,
			Properties: []PropertySchema{
				{Key: "value", Label: "Value", Type: PropString, Default: ""},
				{Key: "label", Label: "Label", Type: PropString, Default: ""},
				{Key: "format", Label: "Format", Type: PropEnum, Default: "date", Enum: []string{"date", "datetime"}},
			},
		},
		{
			Type:            "checkbox",
			Label:           "Checkbox",
			Description:     "A boolean indicator with a label.",
			PrimaryProperty: "checked",
			Bindable:        true,
			Properties: []PropertySchema{
				{Key: "checked", Label: "Checked", Type: PropBoolean, Default: false},
				{Key: "label", Label: "Label", Type: PropString, Default: ""},
			},
		},
		{
			Type:            "field",
			Label:           "Field",
			Description:     "An editable record field for forms, with optional validation and relationship rules.",
			PrimaryProperty: "value",
			Bindable:        true,
			Properties: []PropertySchema{
				{Key: "field", Label: "Record field", Type: PropString, Required: true, Default: ""},
				{Key: "label", Label: "Label", Type: PropString, Default: ""},
				{Key: "inputType", Label: "Input type", Type: PropEnum, Default: "text", Enum: []string{"text", "number", "date", "checkbox", "select", "textarea", "relation"}},
				{Key: "value", Label: "Value", Type: PropString, Default: ""},
				{Key: "options", Label: "Options (comma separated)", Type: PropString, Default: ""},
				{Key: "placeholder", Label: "Placeholder", Type: PropString, Default: ""},
				{Key: "required", Label: "Required", Type: PropBoolean, Default: false},
				{Key: "minLength", Label: "Min length", Type: PropInteger, Default: 0, Min: floatPtr(0)},
				{Key: "maxLength", Label: "Max length", Type: PropInteger, Default: 0, Min: floatPtr(0)},
				{Key: "min", Label: "Min value", Type: PropNumber},
				{Key: "max", Label: "Max value", Type: PropNumber},
				{Key: "pattern", Label: "Pattern (regex)", Type: PropString, Default: ""},
				{Key: "relationTable", Label: "Relation table", Type: PropString, Default: ""},
				{Key: "relationValue", Label: "Relation value field", Type: PropString, Default: "id"},
				{Key: "relationLabel", Label: "Relation label field", Type: PropString, Default: ""},
			},
		},
		{
			Type:            "image",
			Label:           "Image",
			Description:     "An image displayed with a fit mode.",
			PrimaryProperty: "src",
			Bindable:        true,
			Properties: []PropertySchema{
				{Key: "src", Label: "Source", Type: PropString, Default: ""},
				{Key: "alt", Label: "Alt text", Type: PropString, Default: ""},
				{Key: "fit", Label: "Fit", Type: PropEnum, Default: "cover", Enum: []string{"cover", "contain"}},
			},
		},
		{
			Type:        "button",
			Label:       "Button",
			Description: "A labelled action button (actions are wired in a later phase).",
			Properties: []PropertySchema{
				{Key: "label", Label: "Label", Type: PropString, Default: "Button"},
				{Key: "variant", Label: "Variant", Type: PropEnum, Default: "primary", Enum: []string{"primary", "secondary"}},
			},
		},
		{
			Type:        "divider",
			Label:       "Divider",
			Description: "A horizontal or vertical rule.",
			Properties: []PropertySchema{
				{Key: "thickness", Label: "Thickness", Type: PropInteger, Default: 1, Min: floatPtr(1), Max: floatPtr(8)},
			},
		},
	}
}

// floatPtr returns a pointer to v, for schema numeric bounds.
func floatPtr(v float64) *float64 { return &v }
