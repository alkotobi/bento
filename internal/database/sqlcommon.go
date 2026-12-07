package database

import (
	"database/sql"
	"strings"

	"bento/core/apperr"
)

// quoteIdentifier quotes a SQL identifier with ANSI double quotes, escaping any
// embedded quote characters. It is the standard (SQLite/PostgreSQL) form.
func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// quoteMySQLIdentifier quotes a MySQL identifier with backticks, escaping any
// embedded backtick characters. MySQL does not accept ANSI double-quoted
// identifiers unless ANSI_QUOTES is enabled, so it needs its own form.
func quoteMySQLIdentifier(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// hasColumn reports whether columns contains a column named name.
func hasColumn(columns []Column, name string) bool {
	for _, column := range columns {
		if column.Name == name {
			return true
		}
	}
	return false
}

// filterOpSQL maps a portable [FilterOp] to its SQL comparison operator. The
// operator spelling is identical across the supported SQL engines.
func filterOpSQL(op FilterOp) (string, bool) {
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

// fieldValues validates fields against columns and returns their quoted column
// names plus the bound argument values, using quote to render identifiers.
func fieldValues(quote func(string) string, columns []Column, fields []Field) ([]string, []any, error) {
	names := make([]string, 0, len(fields))
	args := make([]any, 0, len(fields))
	for _, field := range fields {
		if !hasColumn(columns, field.Name) {
			return nil, nil, apperr.Wrap(apperr.ErrInvalidRequest, "unknown column: "+field.Name, nil)
		}
		names = append(names, quote(field.Name))
		args = append(args, field.Value)
	}
	return names, args, nil
}

// keyPredicate builds an equality predicate over key, using quote to render
// identifiers. An empty key matches every row (keyless delete/update), mirroring
// the shared provider contract.
func keyPredicate(quote func(string) string, columns []Column, key []Field) (string, []any, error) {
	names, args, err := fieldValues(quote, columns, key)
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

// scanRecordWith reads one row into a [Record] aligned to columns, passing each
// scanned value through normalize (which may be nil for a pass-through scan).
func scanRecordWith(rows *sql.Rows, columns []Column, normalize func(string, any) any) (Record, error) {
	values := make([]any, len(columns))
	dest := make([]any, len(columns))
	for i := range values {
		dest[i] = &values[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return Record{}, apperr.Wrap(apperr.ErrInternal, "scan inserted record", err)
	}
	fields := make([]Field, len(columns))
	for i, column := range columns {
		value := values[i]
		if normalize != nil {
			value = normalize(column.Type, value)
		}
		fields[i] = Field{Name: column.Name, Value: value}
	}
	return Record{Fields: fields}, nil
}
