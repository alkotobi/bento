package database

import (
	"context"
	"testing"

	"bento/core/apperr"
)

func openSQLiteTestConnection(t *testing.T, cfg Config) Connection {
	t.Helper()
	p := NewSQLiteProvider()
	c, err := p.Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Open SQLite: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestSQLiteProviderSchemaAndCRUD(t *testing.T) {
	ctx := context.Background()
	c := openSQLiteTestConnection(t, Config{DSN: ":memory:", Mode: Managed})
	sqlite := c.(*sqliteConnection)

	if _, err := sqlite.db.ExecContext(ctx, "CREATE TABLE people (id INTEGER PRIMARY KEY, name TEXT NOT NULL, age INTEGER)"); err != nil {
		t.Fatalf("create table: %v", err)
	}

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
		t.Fatalf("inserted record = %#v", record)
	}

	affected, err := c.UpdateRecord(ctx, "people",
		[]Field{{Name: "id", Value: int64(1)}},
		[]Field{{Name: "age", Value: int64(37)}})
	if err != nil || affected != 1 {
		t.Fatalf("UpdateRecord = %d, %v", affected, err)
	}

	result, err := c.ListRecords(ctx, QuerySpec{
		Table:   "people",
		Filters: []ColumnFilter{{Column: "name", Op: EQ, Value: "Ada"}},
		Sort:    []Sort{{Column: "age", Desc: true}},
	})
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	if len(result.Records) != 1 || result.Records[0].Fields[2].Value != int64(37) {
		t.Fatalf("records = %#v", result.Records)
	}

	affected, err = c.DeleteRecord(ctx, "people", []Field{{Name: "id", Value: int64(1)}})
	if err != nil || affected != 1 {
		t.Fatalf("DeleteRecord = %d, %v", affected, err)
	}
}

func TestSQLiteExternalConnectionRejectsWrites(t *testing.T) {
	c := openSQLiteTestConnection(t, Config{DSN: ":memory:", Mode: External})
	if _, err := c.InsertRecord(context.Background(), "people", nil); !apperr.Is(err, apperr.ErrPermission) {
		t.Fatalf("InsertRecord error = %v, want permission_denied", err)
	}
	if _, err := c.UpdateRecord(context.Background(), "people", nil, nil); !apperr.Is(err, apperr.ErrPermission) {
		t.Fatalf("UpdateRecord error = %v, want permission_denied", err)
	}
	if _, err := c.DeleteRecord(context.Background(), "people", nil); !apperr.Is(err, apperr.ErrPermission) {
		t.Fatalf("DeleteRecord error = %v, want permission_denied", err)
	}
}

func TestSQLiteProviderRegistryAndPing(t *testing.T) {
	p := NewSQLiteProvider()
	r := NewRegistry()
	if err := r.Register(p); err != nil {
		t.Fatalf("Register SQLite: %v", err)
	}
	got, err := r.Get("sqlite")
	if err != nil || got != p {
		t.Fatalf("Get SQLite = %v, %v", got, err)
	}
	c, err := p.Open(context.Background(), Config{DSN: ":memory:", Mode: Managed})
	if err != nil {
		t.Fatalf("Open SQLite: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if err := c.Ping(context.Background()); err != nil {
		t.Fatalf("Ping SQLite: %v", err)
	}
}

func TestSQLiteTransactionRollback(t *testing.T) {
	ctx := context.Background()
	c := openSQLiteTestConnection(t, Config{DSN: ":memory:", Mode: Managed})
	sqlite := c.(*sqliteConnection)
	if _, err := sqlite.db.ExecContext(ctx, "CREATE TABLE people (id INTEGER PRIMARY KEY, name TEXT)"); err != nil {
		t.Fatalf("create table: %v", err)
	}

	err := c.Tx(ctx, func(txCtx context.Context, tx Connection) error {
		if _, err := tx.InsertRecord(txCtx, "people", []Field{{Name: "id", Value: int64(1)}, {Name: "name", Value: "Ada"}}); err != nil {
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
