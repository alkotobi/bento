package layout

import (
	"fmt"
	"sync"

	"bento/core/apperr"
)

// Registry holds the component schemas a layout may use. It is safe for
// concurrent reads and registration and returns schemas in registration order so
// callers (the CLI, the frontend) get deterministic output.
type Registry struct {
	mu      sync.RWMutex
	schemas map[string]ComponentSchema
	order   []string
}

// NewRegistry returns an empty component registry. Use [NewDefaultRegistry] for
// the built-in component set.
func NewRegistry() *Registry {
	return &Registry{schemas: map[string]ComponentSchema{}}
}

// NewDefaultRegistry returns a registry populated with the built-in Phase 4
// component schemas. It panics on a malformed built-in schema, which can only be
// a programming error in component.go.
func NewDefaultRegistry() *Registry {
	r := NewRegistry()
	for _, schema := range builtinSchemas() {
		if err := r.Register(schema); err != nil {
			panic(fmt.Sprintf("layout: invalid builtin schema %q: %v", schema.Type, err))
		}
	}
	return r
}

// Register adds a component schema, rejecting an empty type, a duplicate type, or
// a malformed schema. It returns an [apperr.ErrInvalidRequest]-classed error.
func (r *Registry) Register(schema ComponentSchema) error {
	if err := validateSchema(schema); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.schemas[schema.Type]; exists {
		return apperr.Wrap(apperr.ErrInvalidRequest, "duplicate component type: "+schema.Type, nil)
	}
	r.schemas[schema.Type] = schema
	r.order = append(r.order, schema.Type)
	return nil
}

// Get returns the schema for component type and whether it is registered.
func (r *Registry) Get(componentType string) (ComponentSchema, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	schema, ok := r.schemas[componentType]
	return schema, ok
}

// List returns a copy of the registered schemas in registration order.
func (r *Registry) List() []ComponentSchema {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]ComponentSchema, 0, len(r.order))
	for _, name := range r.order {
		out = append(out, r.schemas[name])
	}
	return out
}

// validateSchema rejects schemas a layout could not be validated against.
func validateSchema(schema ComponentSchema) error {
	if schema.Type == "" {
		return apperr.Wrap(apperr.ErrInvalidRequest, "component schema type is required", nil)
	}
	keys := make(map[string]bool, len(schema.Properties))
	for _, prop := range schema.Properties {
		if prop.Key == "" {
			return apperr.Wrap(apperr.ErrInvalidRequest, "component "+schema.Type+": property key is required", nil)
		}
		if keys[prop.Key] {
			return apperr.Wrap(apperr.ErrInvalidRequest, "component "+schema.Type+": duplicate property "+prop.Key, nil)
		}
		keys[prop.Key] = true
		if err := validatePropertySchema(prop); err != nil {
			return apperr.Wrap(apperr.ErrInvalidRequest, "component "+schema.Type+" property "+prop.Key, err)
		}
	}
	if schema.PrimaryProperty != "" && !keys[schema.PrimaryProperty] {
		return apperr.Wrap(apperr.ErrInvalidRequest,
			"component "+schema.Type+": primary property "+schema.PrimaryProperty+" is not declared", nil)
	}
	if schema.Bindable && schema.PrimaryProperty == "" {
		return apperr.Wrap(apperr.ErrInvalidRequest,
			"component "+schema.Type+": bindable schema needs a primary property", nil)
	}
	return nil
}

// validatePropertySchema rejects property schemas with inconsistent constraints.
func validatePropertySchema(prop PropertySchema) error {
	if prop.Type == PropEnum && len(prop.Enum) == 0 {
		return apperr.Wrap(apperr.ErrInvalidRequest, "enum property has no members", nil)
	}
	if prop.Min != nil && prop.Max != nil && *prop.Min > *prop.Max {
		return apperr.Wrap(apperr.ErrInvalidRequest, "min exceeds max", nil)
	}
	return nil
}
