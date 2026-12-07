package layout

import "testing"

func TestDefaultRegistryListsBuiltins(t *testing.T) {
	r := NewDefaultRegistry()
	got := r.List()
	want := []string{"heading", "text", "number", "date", "checkbox", "field", "image", "button", "divider"}
	if len(got) != len(want) {
		t.Fatalf("len(List()) = %d, want %d", len(got), len(want))
	}
	for i, name := range want {
		if got[i].Type != name {
			t.Fatalf("List()[%d].Type = %q, want %q", i, got[i].Type, name)
		}
	}
}

func TestRegistryGetBindableSchema(t *testing.T) {
	r := NewDefaultRegistry()
	schema, ok := r.Get("text")
	if !ok {
		t.Fatal("text schema not found")
	}
	if !schema.Bindable || schema.PrimaryProperty != "text" {
		t.Fatalf("text schema binding = %+v", schema)
	}
	if _, ok := r.Get("missing"); ok {
		t.Fatal("unknown type reported present")
	}
}

func TestRegistryRegisterRejectsMalformedSchemas(t *testing.T) {
	tests := []struct {
		name   string
		schema ComponentSchema
	}{
		{"empty type", ComponentSchema{}},
		{"duplicate property", ComponentSchema{Type: "x", Properties: []PropertySchema{{Key: "a", Type: PropString}, {Key: "a", Type: PropString}}}},
		{"enum without members", ComponentSchema{Type: "x", Properties: []PropertySchema{{Key: "a", Type: PropEnum}}}},
		{"bad bounds", ComponentSchema{Type: "x", Properties: []PropertySchema{{Key: "a", Type: PropNumber, Min: floatPtr(5), Max: floatPtr(1)}}}},
		{"undeclared primary", ComponentSchema{Type: "x", PrimaryProperty: "value"}},
		{"bindable without primary", ComponentSchema{Type: "x", Bindable: true}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := NewRegistry().Register(test.schema); err == nil {
				t.Fatalf("Register(%q) accepted a malformed schema", test.name)
			}
		})
	}
}

func TestRegistryRegisterRejectsDuplicates(t *testing.T) {
	r := NewRegistry()
	schema := ComponentSchema{Type: "widget", Properties: []PropertySchema{{Key: "label", Type: PropString}}}
	if err := r.Register(schema); err != nil {
		t.Fatalf("first Register: %v", err)
	}
	if err := r.Register(schema); err == nil {
		t.Fatal("duplicate Register accepted")
	}
}
