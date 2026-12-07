package database

import (
	"context"
	"testing"

	"bento/core/apperr"
)

func TestMySQLProviderRegistryAndCapabilities(t *testing.T) {
	p := NewMySQLProvider()
	if p.Name() != "mysql" {
		t.Fatalf("Name = %q, want mysql", p.Name())
	}
	caps := p.Capabilities()
	if !caps.Transactions || !caps.ParameterizedQueries || !caps.SchemaEvolution {
		t.Fatalf("Capabilities = %#v, want full", caps)
	}
	r := NewRegistry()
	if err := r.Register(p); err != nil {
		t.Fatalf("Register MySQL: %v", err)
	}
	got, err := r.Get("mysql")
	if err != nil || got != p {
		t.Fatalf("Get MySQL = %v, %v", got, err)
	}
}

func TestMySQLProviderRequiresDSN(t *testing.T) {
	if _, err := NewMySQLProvider().Open(context.Background(), Config{}); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("Open without DSN error = %v, want invalid_request", err)
	}
}

func TestMySQLIdentifierQuoting(t *testing.T) {
	if got := quoteMySQLIdentifier("people"); got != "`people`" {
		t.Fatalf("quote = %q, want `people`", got)
	}
	if got := quoteMySQLIdentifier("we`ird"); got != "`we``ird`" {
		t.Fatalf("escaped quote = %q, want `we``ird`", got)
	}
}

func TestFilterOpSQL(t *testing.T) {
	cases := map[FilterOp]string{EQ: "=", NE: "!=", LT: "<", LTE: "<=", GT: ">", GTE: ">=", LIKE: "LIKE"}
	for op, want := range cases {
		got, ok := filterOpSQL(op)
		if !ok || got != want {
			t.Fatalf("filterOpSQL(%d) = %q, %v; want %q, true", op, got, ok, want)
		}
	}
	if _, ok := filterOpSQL(FilterOp(99)); ok {
		t.Fatal("filterOpSQL accepted an unknown operator")
	}
}

func TestNormalizeMySQLValue(t *testing.T) {
	cases := []struct {
		typeName string
		value    any
		want     any
	}{
		{"int", []byte("37"), int64(37)},
		{"bigint", []byte("42"), int64(42)},
		{"double", []byte("1.5"), 1.5},
		{"varchar", []byte("Ada"), "Ada"},
		{"decimal", []byte("10.25"), "10.25"},
		{"int", int64(7), int64(7)},
	}
	for _, tc := range cases {
		if got := normalizeMySQLValue(tc.typeName, tc.value); got != tc.want {
			t.Fatalf("normalizeMySQLValue(%q, %v) = %#v, want %#v", tc.typeName, tc.value, got, tc.want)
		}
	}
}

func TestPrimaryKeyHelpers(t *testing.T) {
	columns := []Column{
		{Name: "id", PrimaryKey: true},
		{Name: "name"},
	}
	if got := singlePrimaryKey(columns); got != "id" {
		t.Fatalf("singlePrimaryKey = %q, want id", got)
	}
	key := primaryKeyFields(columns, []Field{{Name: "id", Value: int64(1)}, {Name: "name", Value: "Ada"}})
	if len(key) != 1 || key[0].Name != "id" {
		t.Fatalf("primaryKeyFields = %#v", key)
	}
	if got := primaryKeyFields(columns, []Field{{Name: "name", Value: "Ada"}}); got != nil {
		t.Fatalf("primaryKeyFields without PK = %#v, want nil", got)
	}
	composite := []Column{{Name: "a", PrimaryKey: true}, {Name: "b", PrimaryKey: true}}
	if got := singlePrimaryKey(composite); got != "" {
		t.Fatalf("singlePrimaryKey(composite) = %q, want empty", got)
	}
}
