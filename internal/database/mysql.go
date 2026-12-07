package database

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"sync"

	_ "github.com/go-sql-driver/mysql"

	"bento/core/apperr"
)

// mysqlProvider opens MySQL/MariaDB connections over the wire protocol using the
// pure-Go go-sql-driver/mysql driver.
type mysqlProvider struct{}

// NewMySQLProvider returns the MySQL provider. It is the second real engine,
// proving the provider abstraction is engine-independent (ADR-013).
func NewMySQLProvider() Provider { return &mysqlProvider{} }

// Name is the registry key for the MySQL engine.
func (*mysqlProvider) Name() string { return "mysql" }

// Capabilities reports the MySQL features used by the provider.
func (*mysqlProvider) Capabilities() Capabilities {
	return Capabilities{Transactions: true, ParameterizedQueries: true, SchemaEvolution: true}
}

// Open dials a MySQL server using the engine DSN
// (e.g. "user:pass@tcp(host:3306)/db?parseTime=false"). It pings once so a bad
// DSN or unreachable server fails here rather than on the first query.
func (*mysqlProvider) Open(ctx context.Context, cfg Config) (Connection, error) {
	if strings.TrimSpace(cfg.DSN) == "" {
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "MySQL DSN is required", nil)
	}
	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return nil, apperr.Wrap(apperr.ErrInternal, "open MySQL", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, apperr.Wrap(apperr.ErrInternal, "ping MySQL", err)
	}
	return &mysqlConnection{db: db, cfg: cfg}, nil
}

// Close releases provider-wide resources. MySQL uses per-connection pools.
func (*mysqlProvider) Close() error { return nil }

// mysqlConnection is a [Connection] backed by a database/sql MySQL pool. Inside
// a [mysqlConnection.Tx] it serves queries from the transaction instead.
type mysqlConnection struct {
	db     *sql.DB
	tx     *sql.Tx
	cfg    Config
	mu     sync.RWMutex
	closed bool
}

// Ping verifies the underlying connection is alive (a no-op inside a live Tx).
func (c *mysqlConnection) Ping(ctx context.Context) error {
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
		return apperr.Wrap(apperr.ErrInternal, "ping MySQL", err)
	}
	return nil
}

// Capabilities returns the connection's feature set.
func (c *mysqlConnection) Capabilities() Capabilities {
	return Capabilities{Transactions: true, ParameterizedQueries: true, SchemaEvolution: true}
}

// Schema lists the base tables in the active database and their columns.
func (c *mysqlConnection) Schema(ctx context.Context) (Schema, error) {
	if err := c.ensureOpen(); err != nil {
		return Schema{}, err
	}
	rows, err := c.query(ctx, "SELECT TABLE_NAME FROM information_schema.TABLES "+
		"WHERE TABLE_SCHEMA = DATABASE() AND TABLE_TYPE = 'BASE TABLE' ORDER BY TABLE_NAME")
	if err != nil {
		return Schema{}, apperr.Wrap(apperr.ErrInternal, "list MySQL tables", err)
	}

	names := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			return Schema{}, apperr.Wrap(apperr.ErrInternal, "scan MySQL table name", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return Schema{}, apperr.Wrap(apperr.ErrInternal, "iterate MySQL tables", err)
	}
	if err := rows.Close(); err != nil {
		return Schema{}, apperr.Wrap(apperr.ErrInternal, "close MySQL table list", err)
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

// tableColumns reads one table's column metadata from information_schema.
func (c *mysqlConnection) tableColumns(ctx context.Context, table string) ([]Column, error) {
	rows, err := c.query(ctx, "SELECT ORDINAL_POSITION, COLUMN_NAME, DATA_TYPE, IS_NULLABLE, COLUMN_KEY "+
		"FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? "+
		"ORDER BY ORDINAL_POSITION", table)
	if err != nil {
		return nil, apperr.Wrap(apperr.ErrInternal, "inspect MySQL table "+table, err)
	}
	defer rows.Close()
	columns := make([]Column, 0)
	for rows.Next() {
		var ordinal int
		var name, dataType, isNullable, columnKey string
		if err := rows.Scan(&ordinal, &name, &dataType, &isNullable, &columnKey); err != nil {
			return nil, apperr.Wrap(apperr.ErrInternal, "scan MySQL column", err)
		}
		columns = append(columns, Column{
			Name:       name,
			Type:       dataType,
			Nullable:   isNullable == "YES",
			PrimaryKey: columnKey == "PRI",
			Ordinal:    ordinal - 1,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Wrap(apperr.ErrInternal, "iterate MySQL columns", err)
	}
	return columns, nil
}

// ListRecords reads a filtered, sorted, paged slice of one table. MySQL requires
// a LIMIT clause whenever OFFSET is used, so an offset-only page uses the maximum
// unsigned BIGINT as the row cap.
func (c *mysqlConnection) ListRecords(ctx context.Context, q QuerySpec) (ResultSet, error) {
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
		op, ok := filterOpSQL(filter.Op)
		if !ok {
			return ResultSet{}, apperr.Wrap(apperr.ErrInvalidRequest, "unsupported filter operator", nil)
		}
		clauses = append(clauses, quoteMySQLIdentifier(filter.Column)+" "+op+" ?")
		args = append(args, filter.Value)
	}
	query := "SELECT * FROM " + quoteMySQLIdentifier(q.Table)
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	if len(q.Sort) > 0 {
		orders := make([]string, 0, len(q.Sort))
		for _, sort := range q.Sort {
			order := quoteMySQLIdentifier(sort.Column)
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
		if q.Offset > 0 {
			query += " OFFSET ?"
			args = append(args, q.Offset)
		}
	} else if q.Offset > 0 {
		query += " LIMIT 18446744073709551615 OFFSET ?"
		args = append(args, q.Offset)
	}

	rows, err := c.query(ctx, query, args...)
	if err != nil {
		return ResultSet{}, apperr.Wrap(apperr.ErrInternal, "query MySQL records", err)
	}
	defer rows.Close()
	records := make([]Record, 0)
	for rows.Next() {
		record, err := scanRecordWith(rows, columns, normalizeMySQLValue)
		if err != nil {
			return ResultSet{}, err
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return ResultSet{}, apperr.Wrap(apperr.ErrInternal, "iterate MySQL records", err)
	}
	return ResultSet{Columns: columns, Records: records}, nil
}

// InsertRecord stores a new row. MySQL has no INSERT ... RETURNING, so the row is
// re-read by its primary key: from the supplied fields when present, otherwise
// from the generated auto-increment value. A table without a determinable key
// returns the submitted fields as a best-effort echo.
func (c *mysqlConnection) InsertRecord(ctx context.Context, table string, fields []Field) (Record, error) {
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
	names, args, err := fieldValues(quoteMySQLIdentifier, columns, fields)
	if err != nil {
		return Record{}, err
	}
	query := "INSERT INTO " + quoteMySQLIdentifier(table)
	if len(names) == 0 {
		query += " () VALUES ()"
	} else {
		placeholders := make([]string, len(names))
		for i := range placeholders {
			placeholders[i] = "?"
		}
		query += " (" + strings.Join(names, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ")"
	}
	result, err := c.exec(ctx, query, args...)
	if err != nil {
		return Record{}, apperr.Wrap(apperr.ErrInternal, "insert MySQL record", err)
	}
	return c.insertedRecord(ctx, table, columns, fields, result)
}

// insertedRecord re-reads the row just inserted using a determinable key.
func (c *mysqlConnection) insertedRecord(ctx context.Context, table string, columns []Column, fields []Field, result sql.Result) (Record, error) {
	key := primaryKeyFields(columns, fields)
	if len(key) == 0 {
		if id, err := result.LastInsertId(); err == nil && id > 0 {
			if pk := singlePrimaryKey(columns); pk != "" {
				key = []Field{{Name: pk, Value: id}}
			}
		}
	}
	if len(key) == 0 {
		return recordFromFields(columns, fields), nil
	}
	where, args, err := keyPredicate(quoteMySQLIdentifier, columns, key)
	if err != nil {
		return Record{}, err
	}
	rows, err := c.query(ctx, "SELECT * FROM "+quoteMySQLIdentifier(table)+" WHERE "+where+" LIMIT 1", args...)
	if err != nil {
		return Record{}, apperr.Wrap(apperr.ErrInternal, "read inserted MySQL record", err)
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return Record{}, apperr.Wrap(apperr.ErrInternal, "read inserted MySQL record", err)
		}
		return Record{}, apperr.Wrap(apperr.ErrInternal, "MySQL insert returned no record", nil)
	}
	return scanRecordWith(rows, columns, normalizeMySQLValue)
}

// UpdateRecord mutates the rows matched by key and returns rows affected.
func (c *mysqlConnection) UpdateRecord(ctx context.Context, table string, key, changes []Field) (int, error) {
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
	changeNames, changeArgs, err := fieldValues(quoteMySQLIdentifier, columns, changes)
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
	where, whereArgs, err := keyPredicate(quoteMySQLIdentifier, columns, key)
	if err != nil {
		return 0, err
	}
	args = append(args, whereArgs...)
	result, err := c.exec(ctx, "UPDATE "+quoteMySQLIdentifier(table)+" SET "+strings.Join(set, ", ")+" WHERE "+where, args...)
	if err != nil {
		return 0, apperr.Wrap(apperr.ErrInternal, "update MySQL record", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, apperr.Wrap(apperr.ErrInternal, "read MySQL affected rows", err)
	}
	return int(affected), nil
}

// DeleteRecord removes the rows matched by key and returns rows affected.
func (c *mysqlConnection) DeleteRecord(ctx context.Context, table string, key []Field) (int, error) {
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
	where, args, err := keyPredicate(quoteMySQLIdentifier, columns, key)
	if err != nil {
		return 0, err
	}
	result, err := c.exec(ctx, "DELETE FROM "+quoteMySQLIdentifier(table)+" WHERE "+where, args...)
	if err != nil {
		return 0, apperr.Wrap(apperr.ErrInternal, "delete MySQL record", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, apperr.Wrap(apperr.ErrInternal, "read MySQL affected rows", err)
	}
	return int(affected), nil
}

// Tx runs fn on a transactional view, committing on success and rolling back on
// error or panic.
func (c *mysqlConnection) Tx(ctx context.Context, fn TxFunc) (err error) {
	if c.tx != nil {
		return apperr.Wrap(apperr.ErrInvalidRequest, "nested MySQL transactions are not supported", nil)
	}
	if err := c.ensureOpen(); err != nil {
		return err
	}
	tx, err := c.db.BeginTx(ctx, nil)
	if err != nil {
		return apperr.Wrap(apperr.ErrInternal, "begin MySQL transaction", err)
	}
	txConn := &mysqlConnection{tx: tx, cfg: c.cfg}
	defer func() {
		if recovered := recover(); recovered != nil {
			_ = tx.Rollback()
			err = apperr.Wrap(apperr.ErrInternal, fmt.Sprintf("MySQL transaction panic: %v", recovered), nil)
		}
	}()
	if err := fn(ctx, txConn); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return apperr.Wrap(apperr.ErrInternal, "commit MySQL transaction", err)
	}
	return nil
}

// Close releases the connection pool, or rolls back a pending transaction.
func (c *mysqlConnection) Close() error {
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

func (c *mysqlConnection) ensureOpen() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.closed {
		return apperr.Wrap(apperr.ErrInternal, "connection closed", nil)
	}
	return nil
}

func (c *mysqlConnection) query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if c.tx != nil {
		return c.tx.QueryContext(ctx, query, args...)
	}
	return c.db.QueryContext(ctx, query, args...)
}

func (c *mysqlConnection) exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if c.tx != nil {
		return c.tx.ExecContext(ctx, query, args...)
	}
	return c.db.ExecContext(ctx, query, args...)
}

// primaryKeyFields returns the supplied values for every primary-key column, or
// nil when any primary-key column is absent from fields (so it cannot address
// the row uniquely).
func primaryKeyFields(columns []Column, fields []Field) []Field {
	key := make([]Field, 0)
	for _, column := range columns {
		if !column.PrimaryKey {
			continue
		}
		found := false
		for _, field := range fields {
			if field.Name == column.Name {
				key = append(key, field)
				found = true
				break
			}
		}
		if !found {
			return nil
		}
	}
	return key
}

// singlePrimaryKey returns the sole primary-key column name, or "" when the
// table has zero or a composite primary key.
func singlePrimaryKey(columns []Column) string {
	name := ""
	for _, column := range columns {
		if !column.PrimaryKey {
			continue
		}
		if name != "" {
			return ""
		}
		name = column.Name
	}
	return name
}

// recordFromFields maps the supplied fields onto the table's columns, leaving
// unspecified columns nil. It is the best-effort echo for tables with no usable
// key after an insert.
func recordFromFields(columns []Column, fields []Field) Record {
	values := make(map[string]any, len(fields))
	for _, field := range fields {
		values[field.Name] = field.Value
	}
	record := Record{Fields: make([]Field, len(columns))}
	for i, column := range columns {
		record.Fields[i] = Field{Name: column.Name, Value: values[column.Name]}
	}
	return record
}

// normalizeMySQLValue converts a driver-scanned value into a portable, JSON-
// friendly Go value. MySQL returns text-protocol columns as []byte; integer and
// floating columns are parsed back to numbers, everything else (including
// DECIMAL, whose precision is preserved) becomes a string.
func normalizeMySQLValue(typeName string, value any) any {
	raw, ok := value.([]byte)
	if !ok {
		return value
	}
	text := string(raw)
	switch strings.ToLower(typeName) {
	case "tinyint", "smallint", "mediumint", "int", "integer", "bigint", "year":
		if n, err := strconv.ParseInt(text, 10, 64); err == nil {
			return n
		}
		if n, err := strconv.ParseUint(text, 10, 64); err == nil {
			return n
		}
	case "float", "double", "real":
		if f, err := strconv.ParseFloat(text, 64); err == nil {
			return f
		}
	}
	return text
}
