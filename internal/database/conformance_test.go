package database

import (
	"context"
	"testing"

	"bento/core/apperr"
)

// conformanceTable is the seed schema every provider conformance run requires.
func conformanceTable() Table {
	return Table{
		Name: "people",
		Columns: []Column{
			{Name: "id", Type: "INTEGER", PrimaryKey: true, Ordinal: 0},
			{Name: "name", Type: "TEXT", Ordinal: 1},
			{Name: "age", Type: "INTEGER", Ordinal: 2},
		},
	}
}

// runProviderConformance exercises the shared [Connection] and transaction
// contract against one provider. open must return a fresh connection with the
// [conformanceTable] already seeded for the requested mode, and register its own
// cleanup via t.Cleanup. Every provider must pass unchanged, which is how the
// abstraction is kept honest as engines are added.
func runProviderConformance(t *testing.T, open func(t *testing.T, mode OperatingMode) Connection) {
	t.Run("SchemaAndCRUD", func(t *testing.T) {
		ctx := context.Background()
		c := open(t, Managed)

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

		affected, err = c.DeleteRecord(ctx, "people", []Field{{Name: "id", Value: int64(1)}})
		if err != nil || affected != 1 {
			t.Fatalf("DeleteRecord = %d, %v", affected, err)
		}
	})

	t.Run("ListFiltersSortsAndPages", func(t *testing.T) {
		ctx := context.Background()
		c := open(t, Managed)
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
	})

	t.Run("MissingTableIsNotFound", func(t *testing.T) {
		c := open(t, Managed)
		if _, err := c.DeleteRecord(context.Background(), "missing", nil); !apperr.Is(err, apperr.ErrNotFound) {
			t.Fatalf("error = %v, want not_found", err)
		}
	})

	t.Run("ExternalWriteGate", func(t *testing.T) {
		ctx := context.Background()
		c := open(t, External)
		if _, err := c.InsertRecord(ctx, "people", []Field{{Name: "name", Value: "Ada"}}); !apperr.Is(err, apperr.ErrPermission) {
			t.Fatalf("InsertRecord error = %v, want permission_denied", err)
		}
		if _, err := c.UpdateRecord(ctx, "people", nil, nil); !apperr.Is(err, apperr.ErrPermission) {
			t.Fatalf("UpdateRecord error = %v, want permission_denied", err)
		}
		if _, err := c.DeleteRecord(ctx, "people", nil); !apperr.Is(err, apperr.ErrPermission) {
			t.Fatalf("DeleteRecord error = %v, want permission_denied", err)
		}
	})

	t.Run("TxRollsBackOnError", func(t *testing.T) {
		ctx := context.Background()
		c := open(t, Managed)
		err := c.Tx(ctx, func(ctx context.Context, tx Connection) error {
			if _, err := tx.InsertRecord(ctx, "people", []Field{{Name: "id", Value: int64(1)}, {Name: "name", Value: "Ada"}}); err != nil {
				return err
			}
			return apperr.Wrap(apperr.ErrInvalidRequest, "abort", nil)
		})
		if !apperr.Is(err, apperr.ErrInvalidRequest) {
			t.Fatalf("Tx error = %v, want invalid_request", err)
		}
		assertRowCount(t, c, 0)
	})

	t.Run("RunTransactionCommits", func(t *testing.T) {
		ctx := context.Background()
		c := open(t, Managed)
		results, err := RunTransaction(ctx, c, []TxOp{
			{Kind: TxInsert, Table: "people", Fields: []Field{{Name: "id", Value: int64(1)}, {Name: "name", Value: "Ada"}}},
			{Kind: TxUpdate, Table: "people", Key: []Field{{Name: "id", Value: int64(1)}}, Changes: []Field{{Name: "name", Value: "Ada Lovelace"}}},
		})
		if err != nil {
			t.Fatalf("RunTransaction: %v", err)
		}
		if len(results) != 2 || results[0].Record == nil || results[1].Affected != 1 {
			t.Fatalf("results = %#v", results)
		}
		result, err := c.ListRecords(ctx, QuerySpec{Table: "people"})
		if err != nil {
			t.Fatalf("ListRecords: %v", err)
		}
		if len(result.Records) != 1 || result.Records[0].Fields[1].Value != "Ada Lovelace" {
			t.Fatalf("records = %#v", result.Records)
		}
	})

	t.Run("RunTransactionRollsBack", func(t *testing.T) {
		ctx := context.Background()
		c := open(t, Managed)
		_, err := RunTransaction(ctx, c, []TxOp{
			{Kind: TxInsert, Table: "people", Fields: []Field{{Name: "id", Value: int64(1)}, {Name: "name", Value: "Ada"}}},
			{Kind: TxDelete, Table: "missing", Key: []Field{{Name: "id", Value: int64(1)}}},
		})
		if !apperr.Is(err, apperr.ErrNotFound) {
			t.Fatalf("RunTransaction error = %v, want not_found", err)
		}
		assertRowCount(t, c, 0)
	})
}

// assertRowCount fails unless the conformance table has want rows.
func assertRowCount(t *testing.T, c Connection, want int) {
	t.Helper()
	result, err := c.ListRecords(context.Background(), QuerySpec{Table: "people"})
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	if len(result.Records) != want {
		t.Fatalf("row count = %d, want %d", len(result.Records), want)
	}
}
