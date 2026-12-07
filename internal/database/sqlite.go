package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"

	_ "modernc.org/sqlite"

	"bento/core/apperr"
)

// sqliteProvider opens SQLite connections.
type sqliteProvider struct{}

// NewSQLiteProvider returns the pure-Go SQLite provider.
func NewSQLiteProvider() Provider { return &sqliteProvider{} }

// Name is the registry key for the SQLite engine.
func (*sqliteProvider) Name() string { return "sqlite" }

// Capabilities reports SQLite features used by the provider.
func (*sqliteProvider) Capabilities() Capabilities {
	return Capabilities{Transactions: true, ParameterizedQueries: true, SchemaEvolution: true}
}

// Open opens a SQLite database or an in-memory database.
func (*sqliteProvider) Open(ctx context.Context, cfg Config) (Connection, error) {
	if strings.TrimSpace(cfg.DSN) == "" {
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "SQLite DSN is required", nil)
	}
	db, err := sql.Open("sqlite", cfg.DSN)
	if err != nil {
		return nil, apperr.Wrap(apperr.ErrInternal, "open SQLite", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, apperr.Wrap(apperr.ErrInternal, "ping SQLite", err)
	}
	return &sqliteConnection{db: db, cfg: cfg}, nil
}

// Close releases provider-wide resources. SQLite uses per-connection databases.
func (*sqliteProvider) Close() error { return nil }

type sqliteConnection struct {
	db     *sql.DB
	tx     *sql.Tx
	cfg    Config
	mu     sync.RWMutex
	closed bool
}

func (c *sqliteConnection) Ping(ctx context.Context) error {
	c.mu.RLock()
	closed := c.closed
	c.mu.RUnlock()
	if closed {
		return apperr.Wrap(apperr.ErrInternal, "connection closed", nil)
	}
	if c.tx != nil {
		return nil
	}
	if err := c.db.PingContext(ctx); err != nil {
		return apperr.Wrap(apperr.ErrInternal, "ping SQLite", err)
	}
	return nil
}

func (c *sqliteConnection) Capabilities() Capabilities {
	return Capabilities{Transactions: true, ParameterizedQueries: true, SchemaEvolution: true}
}

func (c *sqliteConnection) Schema(ctx context.Context) (Schema, error) {
	if err := c.ensureOpen(); err != nil {
		return Schema{}, err
	}
	rows, err := c.query(ctx, "SELECT name FROM sqlite_schema WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		return Schema{}, apperr.Wrap(apperr.ErrInternal, "list SQLite tables", err)
	}

	names := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			return Schema{}, apperr.Wrap(apperr.ErrInternal, "scan SQLite table name", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return Schema{}, apperr.Wrap(apperr.ErrInternal, "iterate SQLite tables", err)
	}
	if err := rows.Close(); err != nil {
		return Schema{}, apperr.Wrap(apperr.ErrInternal, "close SQLite table list", err)
	}

	schema := Schema{}
	for _, name := range names {
		columns, err := c.tableColumns(ctx, name)
		if err != nil {
			return Schema{}, err
		}
		schema.Tables = append(schema.Tables, Table{Name: name, Columns: columns})
	}
	return schema, nil
}

func (c *sqliteConnection) tableColumns(ctx context.Context, table string) ([]Column, error) {
	rows, err := c.query(ctx, "PRAGMA table_info("+quoteIdentifier(table)+")")
	if err != nil {
		return nil, apperr.Wrap(apperr.ErrInternal, "inspect SQLite table "+table, err)
	}
	defer rows.Close()
	columns := make([]Column, 0)
	for rows.Next() {
		var ordinal, pk int
		var name, typ string
		var notNull int
		var defaultValue any
		if err := rows.Scan(&ordinal, &name, &typ, &notNull, &defaultValue, &pk); err != nil {
			return nil, apperr.Wrap(apperr.ErrInternal, "scan SQLite column", err)
		}
		columns = append(columns, Column{Name: name, Type: typ, Nullable: notNull == 0 && pk == 0, PrimaryKey: pk > 0, Ordinal: ordinal})
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Wrap(apperr.ErrInternal, "iterate SQLite columns", err)
	}
	return columns, nil
}

func (c *sqliteConnection) ListRecords(ctx context.Context, q QuerySpec) (ResultSet, error) {
	if err := c.ensureOpen(); err != nil {
		return ResultSet{}, err
	}
	columns, err := c.tableColumns(ctx, q.Table)
	if err != nil {
		return ResultSet{}, err
	}
	if len(columns) == 0 {
		return ResultSet{}, apperr.Wrap(apperr.ErrNotFound, "no such table: "+q.Table, nil)
	}
	for _, filter := range q.Filters {
		if !hasColumn(columns, filter.Column) {
			return ResultSet{}, apperr.Wrap(apperr.ErrInvalidRequest, "unknown column: "+filter.Column, nil)
		}
	}
	for _, sort := range q.Sort {
		if !hasColumn(columns, sort.Column) {
			return ResultSet{}, apperr.Wrap(apperr.ErrInvalidRequest, "unknown column: "+sort.Column, nil)
		}
	}

	var clauses []string
	var args []any
	for _, filter := range q.Filters {
		op, ok := sqliteFilterOp(filter.Op)
		if !ok {
			return ResultSet{}, apperr.Wrap(apperr.ErrInvalidRequest, "unsupported filter operator", nil)
		}
		clauses = append(clauses, quoteIdentifier(filter.Column)+" "+op+" ?")
		args = append(args, filter.Value)
	}
	query := "SELECT * FROM " + quoteIdentifier(q.Table)
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	if len(q.Sort) > 0 {
		orders := make([]string, 0, len(q.Sort))
		for _, sort := range q.Sort {
			order := quoteIdentifier(sort.Column)
			if sort.Desc {
				order += " DESC"
			}
			orders = append(orders, order)
		}
		query += " ORDER BY " + strings.Join(orders, ", ")
	}
	if q.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, q.Limit)
	} else if q.Offset > 0 {
		query += " LIMIT -1"
	}
	if q.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, q.Offset)
	}

	rows, err := c.query(ctx, query, args...)
	if err != nil {
		return ResultSet{}, apperr.Wrap(apperr.ErrInternal, "query SQLite records", err)
	}
	defer rows.Close()
	records := make([]Record, 0)
	for rows.Next() {
		values := make([]any, len(columns))
		dest := make([]any, len(columns))
		for i := range values {
			dest[i] = &values[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return ResultSet{}, apperr.Wrap(apperr.ErrInternal, "scan SQLite record", err)
		}
		fields := make([]Field, len(columns))
		for i, column := range columns {
			fields[i] = Field{Name: column.Name, Value: values[i]}
		}
		records = append(records, Record{Fields: fields})
	}
	if err := rows.Err(); err != nil {
		return ResultSet{}, apperr.Wrap(apperr.ErrInternal, "iterate SQLite records", err)
	}
	return ResultSet{Columns: columns, Records: records}, nil
}

func (c *sqliteConnection) InsertRecord(ctx context.Context, table string, fields []Field) (Record, error) {
	if err := enforceWriteGate(c.cfg); err != nil {
		return Record{}, err
	}
	if err := c.ensureOpen(); err != nil {
		return Record{}, err
	}
	columns, err := c.tableColumns(ctx, table)
	if err != nil {
		return Record{}, err
	}
	if len(columns) == 0 {
		return Record{}, apperr.Wrap(apperr.ErrNotFound, "no such table: "+table, nil)
	}
	names, args, err := fieldValues(columns, fields)
	if err != nil {
		return Record{}, err
	}
	query := "INSERT INTO " + quoteIdentifier(table)
	if len(names) == 0 {
		query += " DEFAULT VALUES"
	} else {
		placeholders := make([]string, len(names))
		for i := range placeholders {
			placeholders[i] = "?"
		}
		query += " (" + strings.Join(names, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ")"
	}
	query += " RETURNING *"
	rows, err := c.query(ctx, query, args...)
	if err != nil {
		return Record{}, apperr.Wrap(apperr.ErrInternal, "insert SQLite record", err)
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return Record{}, apperr.Wrap(apperr.ErrInternal, "insert SQLite record", err)
		}
		return Record{}, apperr.Wrap(apperr.ErrInternal, "SQLite insert returned no record", nil)
	}
	record, err := scanRecord(rows, columns)
	if err != nil {
		return Record{}, err
	}
	return record, nil
}

func (c *sqliteConnection) UpdateRecord(ctx context.Context, table string, key, changes []Field) (int, error) {
	if err := enforceWriteGate(c.cfg); err != nil {
		return 0, err
	}
	if err := c.ensureOpen(); err != nil {
		return 0, err
	}
	columns, err := c.tableColumns(ctx, table)
	if err != nil {
		return 0, err
	}
	if len(columns) == 0 {
		return 0, apperr.Wrap(apperr.ErrNotFound, "no such table: "+table, nil)
	}
	changeNames, changeArgs, err := fieldValues(columns, changes)
	if err != nil {
		return 0, err
	}
	if len(changeNames) == 0 {
		return 0, apperr.Wrap(apperr.ErrInvalidRequest, "update requires changes", nil)
	}
	set := make([]string, len(changeNames))
	for i, name := range changeNames {
		set[i] = name + " = ?"
	}
	args := append([]any{}, changeArgs...)
	where, whereArgs, err := keyPredicate(columns, key)
	if err != nil {
		return 0, err
	}
	args = append(args, whereArgs...)
	result, err := c.exec(ctx, "UPDATE "+quoteIdentifier(table)+" SET "+strings.Join(set, ", ")+" WHERE "+where, args...)
	if err != nil {
		return 0, apperr.Wrap(apperr.ErrInternal, "update SQLite record", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, apperr.Wrap(apperr.ErrInternal, "read SQLite affected rows", err)
	}
	return int(affected), nil
}

func (c *sqliteConnection) DeleteRecord(ctx context.Context, table string, key []Field) (int, error) {
	if err := enforceWriteGate(c.cfg); err != nil {
		return 0, err
	}
	if err := c.ensureOpen(); err != nil {
		return 0, err
	}
	columns, err := c.tableColumns(ctx, table)
	if err != nil {
		return 0, err
	}
	if len(columns) == 0 {
		return 0, apperr.Wrap(apperr.ErrNotFound, "no such table: "+table, nil)
	}
	where, args, err := keyPredicate(columns, key)
	if err != nil {
		return 0, err
	}
	result, err := c.exec(ctx, "DELETE FROM "+quoteIdentifier(table)+" WHERE "+where, args...)
	if err != nil {
		return 0, apperr.Wrap(apperr.ErrInternal, "delete SQLite record", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, apperr.Wrap(apperr.ErrInternal, "read SQLite affected rows", err)
	}
	return int(affected), nil
}

func (c *sqliteConnection) Tx(ctx context.Context, fn TxFunc) (err error) {
	if c.tx != nil {
		return apperr.Wrap(apperr.ErrInvalidRequest, "nested SQLite transactions are not supported", nil)
	}
	if err := c.ensureOpen(); err != nil {
		return err
	}
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return apperr.Wrap(apperr.ErrInternal, "begin SQLite transaction", err)
	}
	txConn := &sqliteConnection{tx: tx, cfg: c.cfg}
	defer func() {
		if recovered := recover(); recovered != nil {
			_ = tx.Rollback()
			err = apperr.Wrap(apperr.ErrInternal, fmt.Sprintf("SQLite transaction panic: %v", recovered), nil)
		}
	}()
	if err := fn(ctx, txConn); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return apperr.Wrap(apperr.ErrInternal, "commit SQLite transaction", err)
	}
	return nil
}

func (c *sqliteConnection) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	c.mu.Unlock()
	if c.tx != nil {
		return c.tx.Rollback()
	}
	return c.db.Close()
}

func (c *sqliteConnection) ensureOpen() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.closed {
		return apperr.Wrap(apperr.ErrInternal, "connection closed", nil)
	}
	return nil
}

func (c *sqliteConnection) query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if c.tx != nil {
		return c.tx.QueryContext(ctx, query, args...)
	}
	return c.db.QueryContext(ctx, query, args...)
}

func (c *sqliteConnection) exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if c.tx != nil {
		return c.tx.ExecContext(ctx, query, args...)
	}
	return c.db.ExecContext(ctx, query, args...)
}

func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func hasColumn(columns []Column, name string) bool {
	for _, column := range columns {
		if column.Name == name {
			return true
		}
	}
	return false
}

func sqliteFilterOp(op FilterOp) (string, bool) {
	switch op {
	case EQ:
		return "=", true
	case NE:
		return "!=", true
	case LT:
		return "<", true
	case LTE:
		return "<=", true
	case GT:
		return ">", true
	case GTE:
		return ">=", true
	case LIKE:
		return "LIKE", true
	default:
		return "", false
	}
}

func fieldValues(columns []Column, fields []Field) ([]string, []any, error) {
	names := make([]string, 0, len(fields))
	args := make([]any, 0, len(fields))
	for _, field := range fields {
		if !hasColumn(columns, field.Name) {
			return nil, nil, apperr.Wrap(apperr.ErrInvalidRequest, "unknown column: "+field.Name, nil)
		}
		names = append(names, quoteIdentifier(field.Name))
		args = append(args, field.Value)
	}
	return names, args, nil
}

func keyPredicate(columns []Column, key []Field) (string, []any, error) {
	names, args, err := fieldValues(columns, key)
	if err != nil {
		return "", nil, err
	}
	if len(names) == 0 {
		return "1 = 1", nil, nil
	}
	clauses := make([]string, len(names))
	for i, name := range names {
		clauses[i] = name + " = ?"
	}
	return strings.Join(clauses, " AND "), args, nil
}

func scanRecord(rows *sql.Rows, columns []Column) (Record, error) {
	values := make([]any, len(columns))
	dest := make([]any, len(columns))
	for i := range values {
		dest[i] = &values[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return Record{}, apperr.Wrap(apperr.ErrInternal, "scan inserted SQLite record", err)
	}
	fields := make([]Field, len(columns))
	for i, column := range columns {
		fields[i] = Field{Name: column.Name, Value: values[i]}
	}
	return Record{Fields: fields}, nil
}
