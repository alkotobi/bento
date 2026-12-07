package database

import (
	"context"
	"sync"

	"bento/core/apperr"
)

// fakeProvider is an in-memory [Provider] used to validate the abstraction
// deterministically, with no file system, network, or clock. It is NOT the
// production engine; it exists so the Phase 3 surface can be unit-tested today
// and so a second engine (SQLite and MySQL via ADR-013) can be checked for
// parity.
type fakeProvider struct{ caps Capabilities }

// NewFakeProvider returns an in-memory provider used for tests and previews.
func NewFakeProvider() Provider {
	return &fakeProvider{caps: capFull}
}

var capFull = Capabilities{Transactions: true, ParameterizedQueries: true, SchemaEvolution: true}

// Name is the registry key for the fake engine.
func (f *fakeProvider) Name() string { return "fake" }

// Capabilities returns the fake's full feature set.
func (f *fakeProvider) Capabilities() Capabilities { return f.caps }

// Open returns a fresh, empty in-memory connection honouring cfg.
func (f *fakeProvider) Open(_ context.Context, cfg Config) (Connection, error) {
	return &fakeConn{
		cfg:    cfg,
		caps:   f.caps,
		tables: map[string]*storedTable{},
		rows:   map[string][]map[string]any{},
	}, nil
}

// Close is a no-op; the fake holds no shared resources.
func (f *fakeProvider) Close() error { return nil }

// SchemaTable seeds a table's columns in the connection. It is a test/preview
// helper, intentionally not part of [Provider]; only the fake uses it.
func (c *fakeConn) SchemaTable(t Table) {
	c.tableMu.Lock()
	defer c.tableMu.Unlock()
	c.tables[t.Name] = &storedTable{name: t.Name, cols: t.Columns}
	c.rows[t.Name] = nil
}

// fakeConn is an in-memory [Connection].
type fakeConn struct {
	cfg  Config
	caps Capabilities

	tableMu sync.Mutex              // guards tables and rows
	tables  map[string]*storedTable // name -> column metadata
	rows    map[string][]map[string]any
	closed  bool
}

// storedTable holds a fake table's column metadata.
type storedTable struct {
	name string
	cols []Column
}

// colIndex returns the position of a named column or -1.
func (s *storedTable) colIndex(name string) int {
	for i, col := range s.cols {
		if col.Name == name {
			return i
		}
	}
	return -1
}

// Ping reports closed connections as an internal error.
func (c *fakeConn) Ping(_ context.Context) error {
	c.tableMu.Lock()
	defer c.tableMu.Unlock()
	return c.closedErr()
}

// Capabilities returns the connection's feature set.
func (c *fakeConn) Capabilities() Capabilities { return c.caps }

// Schema returns a copy of the registered tables and columns.
func (c *fakeConn) Schema(_ context.Context) (Schema, error) {
	c.tableMu.Lock()
	defer c.tableMu.Unlock()
	if err := c.closedErr(); err != nil {
		return Schema{}, err
	}
	s := Schema{}
	for _, t := range c.tables {
		cols := make([]Column, len(t.cols))
		copy(cols, t.cols)
		s.Tables = append(s.Tables, Table{Name: t.name, Columns: cols})
	}
	return s, nil
}

// ListRecords reads the table honouring filters, sort, offset and limit.
func (c *fakeConn) ListRecords(_ context.Context, q QuerySpec) (ResultSet, error) {
	c.tableMu.Lock()
	defer c.tableMu.Unlock()
	if err := c.closedErr(); err != nil {
		return ResultSet{}, err
	}
	st, ok := c.tables[q.Table]
	if !ok {
		return ResultSet{}, apperr.Wrap(apperr.ErrNotFound, "no such table: "+q.Table, nil)
	}
	rows := make([]map[string]any, 0, len(c.rows[q.Table]))
	for _, r := range c.rows[q.Table] {
		if matchAll(r, q.Filters) {
			rows = append(rows, cloneRow(r))
		}
	}
	applySort(rows, q.Sort)
	applyPaging(&rows, q.Offset, q.Limit)
	return ResultSet{Columns: st.cols, Records: toRecords(st, rows)}, nil
}

// InsertRecord stores a row, applying the external read-only gate.
func (c *fakeConn) InsertRecord(_ context.Context, table string, fields []Field) (Record, error) {
	if err := enforceWriteGate(c.cfg); err != nil {
		return Record{}, err
	}
	c.tableMu.Lock()
	defer c.tableMu.Unlock()
	if err := c.closedErr(); err != nil {
		return Record{}, err
	}
	st, ok := c.tables[table]
	if !ok {
		return Record{}, apperr.Wrap(apperr.ErrNotFound, "no such table: "+table, nil)
	}
	row := make(map[string]any, len(st.cols))
	for _, col := range st.cols {
		row[col.Name] = nil
	}
	for _, f := range fields {
		if st.colIndex(f.Name) < 0 {
			return Record{}, apperr.Wrap(apperr.ErrInvalidRequest, "unknown column: "+f.Name, nil)
		}
		row[f.Name] = f.Value
	}
	c.rows[table] = append(c.rows[table], row)
	return recordFromRow(st, row), nil
}

// UpdateRecord mutates every row matching key with changes and returns rows
// affected, applying the external read-only gate.
func (c *fakeConn) UpdateRecord(_ context.Context, table string, key, changes []Field) (int, error) {
	if err := enforceWriteGate(c.cfg); err != nil {
		return 0, err
	}
	c.tableMu.Lock()
	defer c.tableMu.Unlock()
	if err := c.closedErr(); err != nil {
		return 0, err
	}
	st, ok := c.tables[table]
	if !ok {
		return 0, apperr.Wrap(apperr.ErrNotFound, "no such table: "+table, nil)
	}
	affected := 0
	for _, row := range c.rows[table] {
		if !rowMatches(row, key) {
			continue
		}
		for _, ch := range changes {
			if st.colIndex(ch.Name) < 0 {
				return affected, apperr.Wrap(apperr.ErrInvalidRequest, "unknown column: "+ch.Name, nil)
			}
			row[ch.Name] = ch.Value
		}
		affected++
	}
	return affected, nil
}

// DeleteRecord removes rows matching key and returns rows affected, applying the
// external read-only gate.
func (c *fakeConn) DeleteRecord(_ context.Context, table string, key []Field) (int, error) {
	if err := enforceWriteGate(c.cfg); err != nil {
		return 0, err
	}
	c.tableMu.Lock()
	defer c.tableMu.Unlock()
	if err := c.closedErr(); err != nil {
		return 0, err
	}
	if _, ok := c.tables[table]; !ok {
		return 0, apperr.Wrap(apperr.ErrNotFound, "no such table: "+table, nil)
	}
	keep, affected := make([]map[string]any, 0, len(c.rows[table])), 0
	for _, row := range c.rows[table] {
		if rowMatches(row, key) {
			affected++
			continue
		}
		keep = append(keep, row)
	}
	c.rows[table] = keep
	return affected, nil
}

// Tx runs fn on a transactional view. The connection mutex is released for the
// duration of fn so nested connection calls do not deadlock; on error or panic
// the pre-fn snapshot is restored, giving real rollback semantics to the fake.
func (c *fakeConn) Tx(ctx context.Context, fn TxFunc) (err error) {
	c.tableMu.Lock()
	if cErr := c.closedErr(); cErr != nil {
		c.tableMu.Unlock()
		return cErr
	}
	saved := c.cloneRows()
	c.tableMu.Unlock()

	rollback := func() {
		c.tableMu.Lock()
		c.rows = saved
		c.tableMu.Unlock()
	}
	defer func() {
		if r := recover(); r != nil {
			rollback()
			err = apperr.Wrap(apperr.ErrInternal, "transaction rolled back: "+toString(r), nil)
		}
	}()
	if txErr := fn(ctx, c); txErr != nil {
		rollback()
		return txErr
	}
	return nil
}

// Close marks the connection unusable.
func (c *fakeConn) Close() error {
	c.tableMu.Lock()
	defer c.tableMu.Unlock()
	c.closed = true
	return nil
}

func (c *fakeConn) closedErr() error {
	if c.closed {
		return apperr.Wrap(apperr.ErrInternal, "connection closed", nil)
	}
	return nil
}

func cloneRow(r map[string]any) map[string]any {
	out := make(map[string]any, len(r))
	for k, v := range r {
		out[k] = v
	}
	return out
}

func (c *fakeConn) cloneRows() map[string][]map[string]any {
	out := make(map[string][]map[string]any, len(c.rows))
	for table, rows := range c.rows {
		cp := make([]map[string]any, len(rows))
		for i, r := range rows {
			cp[i] = cloneRow(r)
		}
		out[table] = cp
	}
	return out
}

// toRecords turns rows into a record list aligned to the table's columns.
func toRecords(st *storedTable, rows []map[string]any) []Record {
	records := make([]Record, 0, len(rows))
	for _, row := range rows {
		fields := make([]Field, 0, len(st.cols))
		for _, col := range st.cols {
			fields = append(fields, Field{Name: col.Name, Value: row[col.Name]})
		}
		records = append(records, Record{Fields: fields})
	}
	return records
}

// recordFromRow builds a stored Record from a row aligned to columns.
func recordFromRow(st *storedTable, row map[string]any) Record {
	recs := toRecords(st, []map[string]any{row})
	return recs[0]
}

// toString renders a recovered panic value for an error message.
func toString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return "panic"
}
