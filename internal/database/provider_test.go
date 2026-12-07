package database

import (
	"context"
	"testing"

	"bento/core/apperr"
)

func testTable() Table {
	return Table{
		Name: "people",
		Columns: []Column{
			{Name: "id", Type: "INTEGER", PrimaryKey: true, Ordinal: 0},
			{Name: "name", Type: "TEXT", Ordinal: 1},
			{Name: "age", Type: "INTEGER", Ordinal: 2},
		},
	}
}

func openTestConnection(t *testing.T, cfg Config) Connection {
	t.Helper()
	c, err := NewFakeProvider().Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	c.(*fakeConn).SchemaTable(testTable())
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestRegistryRegisterGetAndRejectDuplicates(t *testing.T) {
	r := NewRegistry()
	p := NewFakeProvider()
	if err := r.Register(p); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if got, err := r.Get("fake"); err != nil || got != p {
		t.Fatalf("Get = %v, %v", got, err)
	}
	if err := r.Register(p); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("duplicate error = %v, want invalid_request", err)
	}
	if _, err := r.Get("missing"); !apperr.Is(err, apperr.ErrNotFound) {
		t.Fatalf("missing error = %v, want not_found", err)
	}
}

func TestRegistryRejectsNilAndEmptyProvider(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(nil); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("nil error = %v, want invalid_request", err)
	}
	if err := r.Register(&emptyNameProvider{}); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("empty name error = %v, want invalid_request", err)
	}
}

type emptyNameProvider struct{}

func (*emptyNameProvider) Name() string               { return "" }
func (*emptyNameProvider) Capabilities() Capabilities { return Capabilities{} }
func (*emptyNameProvider) Open(context.Context, Config) (Connection, error) {
	return nil, nil
}
func (*emptyNameProvider) Close() error { return nil }

func TestSchemaAndRecordCRUD(t *testing.T) {
	ctx := context.Background()
	c := openTestConnection(t, Config{Mode: Managed})

	schema, err := c.Schema(ctx)
	if err != nil {
		t.Fatalf("Schema: %v", err)
	}
	if len(schema.Tables) != 1 || schema.Tables[0].Name != "people" {
		t.Fatalf("schema = %#v", schema)
	}

	record, err := c.InsertRecord(ctx, "people", []Field{
		{Name: "id", Value: int64(1)},
		{Name: "name", Value: "Ada"},
		{Name: "age", Value: int64(36)},
	})
	if err != nil {
		t.Fatalf("InsertRecord: %v", err)
	}
	if len(record.Fields) != 3 || record.Fields[1].Value != "Ada" {
		t.Fatalf("record = %#v", record)
	}

	affected, err := c.UpdateRecord(ctx, "people",
		[]Field{{Name: "id", Value: int64(1)}},
		[]Field{{Name: "age", Value: int64(37)}})
	if err != nil || affected != 1 {
		t.Fatalf("UpdateRecord = %d, %v", affected, err)
	}

	result, err := c.ListRecords(ctx, QuerySpec{Table: "people"})
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	if len(result.Records) != 1 || result.Records[0].Fields[2].Value != int64(37) {
		t.Fatalf("records = %#v", result.Records)
	}

	affected, err = c.DeleteRecord(ctx, "people",
		[]Field{{Name: "id", Value: int64(1)}})
	if err != nil || affected != 1 {
		t.Fatalf("DeleteRecord = %d, %v", affected, err)
	}
}

func TestDeleteMissingTableIsNotFound(t *testing.T) {
	c := openTestConnection(t, Config{Mode: Managed})
	if _, err := c.DeleteRecord(context.Background(), "missing", nil); !apperr.Is(err, apperr.ErrNotFound) {
		t.Fatalf("error = %v, want not_found", err)
	}
}

func TestListRecordsFiltersSortsAndPages(t *testing.T) {
	ctx := context.Background()
	c := openTestConnection(t, Config{Mode: Managed})
	for _, fields := range [][]Field{
		{{Name: "id", Value: 1}, {Name: "name", Value: "Bea"}, {Name: "age", Value: 30}},
		{{Name: "id", Value: 2}, {Name: "name", Value: "Ada"}, {Name: "age", Value: 40}},
		{{Name: "id", Value: 3}, {Name: "name", Value: "Ada"}, {Name: "age", Value: 20}},
	} {
		if _, err := c.InsertRecord(ctx, "people", fields); err != nil {
			t.Fatalf("InsertRecord: %v", err)
		}
	}

	result, err := c.ListRecords(ctx, QuerySpec{
		Table:   "people",
		Filters: []ColumnFilter{{Column: "age", Op: GTE, Value: 20}},
		Sort:    []Sort{{Column: "name"}, {Column: "age", Desc: true}},
		Offset:  1,
		Limit:   2,
	})
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	if len(result.Records) != 2 {
		t.Fatalf("record count = %d, want 2", len(result.Records))
	}
	if got := result.Records[0].Fields[1].Value; got != "Ada" {
		t.Fatalf("first name = %v, want Ada", got)
	}
}

func TestExternalConnectionRejectsWrites(t *testing.T) {
	ctx := context.Background()
	c := openTestConnection(t, Config{Mode: External})
	if _, err := c.InsertRecord(ctx, "people", []Field{{Name: "name", Value: "Ada"}}); !apperr.Is(err, apperr.ErrPermission) {
		t.Fatalf("InsertRecord error = %v, want permission_denied", err)
	}
	if _, err := c.UpdateRecord(ctx, "people", nil, nil); !apperr.Is(err, apperr.ErrPermission) {
		t.Fatalf("UpdateRecord error = %v, want permission_denied", err)
	}
	if _, err := c.DeleteRecord(ctx, "people", nil); !apperr.Is(err, apperr.ErrPermission) {
		t.Fatalf("DeleteRecord error = %v, want permission_denied", err)
	}
}

func TestTransactionRollback(t *testing.T) {
	ctx := context.Background()
	c := openTestConnection(t, Config{Mode: Managed})
	err := c.Tx(ctx, func(ctx context.Context, tx Connection) error {
		if _, err := tx.InsertRecord(ctx, "people", []Field{{Name: "id", Value: 1}}); err != nil {
			return err
		}
		return apperr.Wrap(apperr.ErrInvalidRequest, "abort", nil)
	})
	if !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("Tx error = %v, want invalid_request", err)
	}
	result, err := c.ListRecords(ctx, QuerySpec{Table: "people"})
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	if len(result.Records) != 0 {
		t.Fatalf("transaction leaked %d records", len(result.Records))
	}
}
