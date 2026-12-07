// Package database defines the provider/adapter abstraction over database
// engines (ADR-007: SQLite first; ADR-013: MySQL as the second provider to
// prove the interface is genuinely engine-independent). Database-specific behaviour lives inside a
// provider; the application never assumes an engine supports every feature
// (see [Capabilities]).
//
// The package is host- and transport-independent: it carries no NativeView or
// protocol dependency, so it sits just above the pure core and is reused by the
// Phase 3 data browser unchanged.
package database

// OperatingMode distinguishes databases the application owns from external ones
// it merely attaches to (docs/architecture.md §10).
type OperatingMode int

// Operating modes.
const (
	// Managed means the application owns the schema and may create/alter it.
	Managed OperatingMode = iota
	// External means an existing schema; access is read-only by default and
	// write requires explicit, per-connection opt-in.
	External
)

// Config is the connection request a provider accepts.
type Config struct {
	// DSN is the engine-specific connection string (e.g. a file path or URL).
	DSN string
	// Mode selects managed vs external access.
	Mode OperatingMode
	// ReadOnly is forced true for external connections; a provider that accepts
	// writes must refuse unless AllowWrites is set.
	ReadOnly bool
	// AllowWrites opts an external connection into write operations.
	AllowWrites bool
}

// Capabilities declares which optional features a connection supports so callers
// degrade gracefully rather than assuming uniform behaviour.
type Capabilities struct {
	// Transactions reports whether nested/explicit transactions are supported.
	Transactions bool `json:"transactions"`
	// ParameterizedQueries reports whether prepared/params queries are used.
	ParameterizedQueries bool `json:"parameterizedQueries"`
	// SchemaEvolution reports whether the provider can create/alter schema.
	SchemaEvolution bool `json:"schemaEvolution"`
}

// Column is a single column's metadata.
type Column struct {
	// Name is the column name.
	Name string
	// Type is the provider-native type name (not normalized across engines).
	Type string
	// Nullable reports whether the column accepts NULL.
	Nullable bool
	// PrimaryKey reports whether the column is part of the primary key.
	PrimaryKey bool
	// Ordinal is the column position within its table (0-based).
	Ordinal int
}

// Table is a schema object's metadata.
type Table struct {
	// Name is the table name.
	Name string
	// Columns lists the table's columns in ordinal order.
	Columns []Column
}

// Schema is a database's structural snapshot.
type Schema struct {
	// Tables lists the tables the provider exposes.
	Tables []Table
}

// FilterOp is a single-column comparison operator used by query filters.
type FilterOp int

// Comparison operators.
const (
	// EQ matches equal values.
	EQ FilterOp = iota
	// NE matches non-equal values.
	NE
	// LT matches strictly-less values.
	LT
	// LTE matches less-or-equal values.
	LTE
	// GT matches strictly-greater values.
	GT
	// GTE matches greater-or-equal values.
	GTE
	// LIKE matches the provider's pattern/LIKE semantics.
	LIKE
)

// ColumnFilter is one predicate on a single column.
type ColumnFilter struct {
	// Column is the filter's column name.
	Column string
	// Op is the comparison operator.
	Op FilterOp
	// Value is the compared operand.
	Value any
}

// Sort is one ordering key.
type Sort struct {
	// Column is the sort's column name.
	Column string
	// Desc reverses the (ascending) order when true.
	Desc bool
}

// QuerySpec is a transportable record-read request: a filtered, sorted, paged
// selection from one table.
type QuerySpec struct {
	// Table is the table to read.
	Table string
	// Filters AND-combined single-column predicates.
	Filters []ColumnFilter
	// Sort lists ordering keys, applied in order.
	Sort []Sort
	// Limit caps the returned rows; zero means all.
	Limit int
	// Offset skips that many rows before Limit is applied.
	Offset int
}

// Field is a named value in a record, portable and JSON-friendly.
type Field struct {
	// Name is the column name.
	Name string
	// Value is the cell value (nil for NULL).
	Value any
}

// Record is one row as an ordered field list.
type Record struct {
	// Fields holds the record's values in column order.
	Fields []Field
}

// ResultSet is the outcome of a query: the columns returned plus the rows.
type ResultSet struct {
	// Columns describes the returned rows.
	Columns []Column
	// Records are the rows, each field-aligned to Columns.
	Records []Record
}
