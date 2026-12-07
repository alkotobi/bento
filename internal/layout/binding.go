package layout

// BindingSource names where a component's bound value comes from (ADR-015).
type BindingSource string

const (
	// BindingStatic uses the binding's literal Value.
	BindingStatic BindingSource = "static"
	// BindingField reads a named entry from the caller-supplied record data.
	BindingField BindingSource = "field"
)

// Binding connects a component's primary property to a data source. A field
// binding resolves against a record map supplied by the caller; a static binding
// returns its literal. Bindings reference data, never a database connection, so
// the model stays transport- and provider-independent (ADR-015).
type Binding struct {
	// Source selects the binding kind.
	Source BindingSource `json:"source"`
	// Field is the record key read by a field binding.
	Field string `json:"field,omitempty"`
	// Value is the literal returned by a static binding.
	Value any `json:"value,omitempty"`
}

// Resolve returns the binding's value and whether it produced one. A nil binding,
// an unknown source, or a missing field yields false. The data map may be nil for
// static bindings.
func (b *Binding) Resolve(data map[string]any) (any, bool) {
	if b == nil {
		return nil, false
	}
	switch b.Source {
	case BindingStatic:
		return b.Value, true
	case BindingField:
		if data == nil {
			return nil, false
		}
		value, ok := data[b.Field]
		return value, ok
	default:
		return nil, false
	}
}
