package database

import (
	"context"
	"testing"

	"bento/core/apperr"
)

// TestRunTransactionCommitsOpsInOrder verifies a batch runs in order and reports
// one result per operation.
func TestRunTransactionCommitsOpsInOrder(t *testing.T) {
	ctx := context.Background()
	c := openTestConnection(t, Config{Mode: Managed})

	results, err := RunTransaction(ctx, c, []TxOp{
		{Kind: TxInsert, Table: "people", Fields: []Field{
			{Name: "id", Value: int64(1)},
			{Name: "name", Value: "Ada"},
		}},
		{Kind: TxUpdate, Table: "people",
			Key:     []Field{{Name: "id", Value: int64(1)}},
			Changes: []Field{{Name: "name", Value: "Ada Lovelace"}}},
	})
	if err != nil {
		t.Fatalf("RunTransaction: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %#v", results)
	}
	if results[0].Kind != TxInsert || results[0].Record == nil {
		t.Fatalf("insert result = %#v", results[0])
	}
	if results[1].Kind != TxUpdate || results[1].Affected != 1 {
		t.Fatalf("update result = %#v", results[1])
	}

	list, err := c.ListRecords(ctx, QuerySpec{Table: "people"})
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	if len(list.Records) != 1 || list.Records[0].Fields[1].Value != "Ada Lovelace" {
		t.Fatalf("records = %#v", list.Records)
	}
}

// TestRunTransactionRollsBackOnFailure verifies a failing op discards the whole
// batch, leaving no partial writes.
func TestRunTransactionRollsBackOnFailure(t *testing.T) {
	ctx := context.Background()
	c := openTestConnection(t, Config{Mode: Managed})

	_, err := RunTransaction(ctx, c, []TxOp{
		{Kind: TxInsert, Table: "people", Fields: []Field{{Name: "id", Value: int64(1)}}},
		{Kind: TxDelete, Table: "missing", Key: []Field{{Name: "id", Value: int64(1)}}},
	})
	if !apperr.Is(err, apperr.ErrNotFound) {
		t.Fatalf("RunTransaction error = %v, want not_found", err)
	}
	list, err := c.ListRecords(ctx, QuerySpec{Table: "people"})
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	if len(list.Records) != 0 {
		t.Fatalf("transaction leaked %d records", len(list.Records))
	}
}

// TestRunTransactionRejectsInvalidBatches verifies empty and malformed batches
// fail as invalid requests before touching the connection.
func TestRunTransactionRejectsInvalidBatches(t *testing.T) {
	c := openTestConnection(t, Config{Mode: Managed})
	tests := []struct {
		name string
		ops  []TxOp
	}{
		{name: "empty", ops: nil},
		{name: "unknown kind", ops: []TxOp{{Kind: "upsert", Table: "people"}}},
		{name: "update without key", ops: []TxOp{{Kind: TxUpdate, Table: "people", Changes: []Field{{Name: "name", Value: "x"}}}}},
		{name: "delete without key", ops: []TxOp{{Kind: TxDelete, Table: "people"}}},
	}
	for _, test := range tests {
		if _, err := RunTransaction(context.Background(), c, test.ops); !apperr.Is(err, apperr.ErrInvalidRequest) {
			t.Fatalf("%s: error = %v, want invalid_request", test.name, err)
		}
	}
}
