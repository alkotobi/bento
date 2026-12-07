package database

import (
	"context"
	"testing"

	"bento/core/apperr"
)

// TestRunTransactionRejectsInvalidBatches verifies empty and malformed batches
// fail as invalid requests before touching the connection. Commit and rollback
// behaviour is covered for every provider by runProviderConformance.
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
