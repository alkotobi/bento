package database

import (
	"context"
	"fmt"

	"bento/core/apperr"
)

// TxOpKind names a record operation inside an atomic batch.
type TxOpKind string

// Supported transaction operation kinds.
const (
	// TxInsert inserts Fields into Table and yields the stored Record.
	TxInsert TxOpKind = "insert"
	// TxUpdate applies Changes to the row(s) matched by Key and yields a count.
	TxUpdate TxOpKind = "update"
	// TxDelete removes the row(s) matched by Key and yields a count.
	TxDelete TxOpKind = "delete"
)

// TxOp is one transportable record operation in an atomic batch. Which fields
// are meaningful depends on Kind: insert uses Fields, update uses Key and
// Changes, and delete uses Key.
type TxOp struct {
	// Kind selects the operation (insert, update, or delete).
	Kind TxOpKind `json:"kind"`
	// Table is the target table.
	Table string `json:"table"`
	// Fields are the columns to insert (insert only).
	Fields []Field `json:"fields,omitempty"`
	// Key identifies the row(s) to update or delete.
	Key []Field `json:"key,omitempty"`
	// Changes are the new column values (update only).
	Changes []Field `json:"changes,omitempty"`
}

// TxOpResult is the outcome of one [TxOp]. Record is set for inserts; Affected
// is set for updates and deletes.
type TxOpResult struct {
	// Kind echoes the operation kind.
	Kind TxOpKind `json:"kind"`
	// Record is the stored row (insert only).
	Record *Record `json:"record,omitempty"`
	// Affected is the number of rows changed (update/delete only).
	Affected int `json:"affected"`
}

// RunTransaction executes ops in order inside one transaction on c via
// [Connection.Tx]. On success it returns one result per op; on the first failure
// every change is rolled back and the operation's (typed) error is returned. It
// returns [apperr.ErrInvalidRequest] for an empty batch, an unknown kind, or a
// connection without transaction support.
func RunTransaction(ctx context.Context, c Connection, ops []TxOp) ([]TxOpResult, error) {
	if len(ops) == 0 {
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "transaction requires at least one operation", nil)
	}
	if !c.Capabilities().Transactions {
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "connection does not support transactions", nil)
	}
	for i, op := range ops {
		if err := validateOp(i, op); err != nil {
			return nil, err
		}
	}
	results := make([]TxOpResult, 0, len(ops))
	err := c.Tx(ctx, func(txCtx context.Context, tx Connection) error {
		for _, op := range ops {
			result, err := runOp(txCtx, tx, op)
			if err != nil {
				return err
			}
			results = append(results, result)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

// validateOp rejects malformed operations before any work starts so a bad batch
// never partially runs.
func validateOp(index int, op TxOp) error {
	switch op.Kind {
	case TxInsert:
		if op.Table == "" {
			return apperr.Wrap(apperr.ErrInvalidRequest, fmt.Sprintf("operation %d: insert requires a table", index), nil)
		}
	case TxUpdate:
		if op.Table == "" {
			return apperr.Wrap(apperr.ErrInvalidRequest, fmt.Sprintf("operation %d: update requires a table", index), nil)
		}
		if len(op.Key) == 0 {
			return apperr.Wrap(apperr.ErrInvalidRequest, fmt.Sprintf("operation %d: update requires a key", index), nil)
		}
		if len(op.Changes) == 0 {
			return apperr.Wrap(apperr.ErrInvalidRequest, fmt.Sprintf("operation %d: update requires changes", index), nil)
		}
	case TxDelete:
		if op.Table == "" {
			return apperr.Wrap(apperr.ErrInvalidRequest, fmt.Sprintf("operation %d: delete requires a table", index), nil)
		}
		if len(op.Key) == 0 {
			return apperr.Wrap(apperr.ErrInvalidRequest, fmt.Sprintf("operation %d: delete requires a key", index), nil)
		}
	default:
		return apperr.Wrap(apperr.ErrInvalidRequest, fmt.Sprintf("operation %d: unknown kind %q", index, op.Kind), nil)
	}
	return nil
}

// runOp performs one validated operation against tx.
func runOp(ctx context.Context, tx Connection, op TxOp) (TxOpResult, error) {
	switch op.Kind {
	case TxInsert:
		record, err := tx.InsertRecord(ctx, op.Table, op.Fields)
		if err != nil {
			return TxOpResult{}, err
		}
		return TxOpResult{Kind: op.Kind, Record: &record}, nil
	case TxUpdate:
		affected, err := tx.UpdateRecord(ctx, op.Table, op.Key, op.Changes)
		if err != nil {
			return TxOpResult{}, err
		}
		return TxOpResult{Kind: op.Kind, Affected: affected}, nil
	case TxDelete:
		affected, err := tx.DeleteRecord(ctx, op.Table, op.Key)
		if err != nil {
			return TxOpResult{}, err
		}
		return TxOpResult{Kind: op.Kind, Affected: affected}, nil
	default:
		return TxOpResult{}, apperr.Wrap(apperr.ErrInvalidRequest, "unknown kind "+string(op.Kind), nil)
	}
}
