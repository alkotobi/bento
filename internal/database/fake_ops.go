package database

import (
	"reflect"
	"strings"
)

// matchAll reports whether a row satisfies every AND-combined filter.
func matchAll(row map[string]any, filters []ColumnFilter) bool {
	for _, f := range filters {
		if !filterMatches(row[f.Column], f) {
			return false
		}
	}
	return true
}

// rowMatches reports whether a row satisfies every key field by equality.
func rowMatches(row map[string]any, key []Field) bool {
	for _, k := range key {
		if !valuesEqual(row[k.Name], k.Value) {
			return false
		}
	}
	return true
}

// filterMatches applies a single filter operator to a stored value.
func filterMatches(stored any, f ColumnFilter) bool {
	switch f.Op {
	case EQ:
		return valuesEqual(stored, f.Value)
	case NE:
		return !valuesEqual(stored, f.Value)
	case LIKE:
		return likeMatches(toText(stored), toText(f.Value))
	default:
		return compare(stored, fOp(f.Op), f.Value)
	}
}

// compareFn selects an ordered comparison.
type compareFn int

const (
	cmpLT compareFn = iota
	cmpLTE
	cmpGT
	cmpGTE
)

func fOp(op FilterOp) compareFn {
	switch op {
	case LT:
		return cmpLT
	case LTE:
		return cmpLTE
	case GT:
		return cmpGT
	default:
		return cmpGTE
	}
}

// compare reports whether stored (op) want holds; incomparable kinds are false
// (treated as not-equal only under LTE/GTE, matching the ordered operators).
func compare(stored any, op compareFn, want any) bool {
	switch c := ordered(stored, want); {
	case c == 0:
		return op == cmpLTE || op == cmpGTE
	case c < 0:
		return op == cmpLT
	default:
		return op == cmpGT || op == cmpGTE
	}
}

// ordered returns -1/0/1 comparing operands numerically when possible, else by
// text; incomparable pairs return 0.
func ordered(a, b any) int {
	if af, aok := asFloat(a); aok {
		if bf, bok := asFloat(b); bok {
			return floatCmp(af, bf)
		}
	}
	at, aok := asText(a)
	bt, bok := asText(b)
	if aok && bok {
		return strCmp(at, bt)
	}
	return 0
}

func floatCmp(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func strCmp(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// valuesEqual compares two stored/want values, coercing numbers to float64.
func valuesEqual(a, b any) bool {
	if a == nil || b == nil {
		return a == b
	}
	if af, ok := asFloat(a); ok {
		if bf, ok := asFloat(b); ok {
			return af == bf
		}
	}
	return reflect.DeepEqual(a, b)
}

// asFloat coerces an operand to float64 for numeric comparison.
func asFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int8:
		return float64(n), true
	case int16:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case float32:
		return float64(n), true
	case float64:
		return n, true
	default:
		return 0, false
	}
}

// asText coerces an operand to a string for text comparison and LIKE.
func asText(v any) (string, bool) {
	switch s := v.(type) {
	case string:
		return s, true
	case []byte:
		return string(s), true
	default:
		return "", false
	}
}

// toText is asText's non-bool form, defaulting to the empty string.
func toText(v any) string {
	if s, ok := asText(v); ok {
		return s
	}
	return ""
}

// likeMatches is the fake's LIKE: a case-insensitive substring test of the
// pattern against the value (a documented simplification of SQL LIKE).
func likeMatches(value, pattern string) bool {
	if pattern == "" {
		return true
	}
	return strings.Contains(strings.ToLower(value), strings.ToLower(pattern))
}

// applySort orders rows by the given keys, ascending unless Desc, stably.
func applySort(rows []map[string]any, sorts []Sort) {
	for i := len(sorts) - 1; i >= 0; i-- {
		s := sorts[i]
		less := func(i, j int) bool {
			c := ordered(rows[i][s.Column], rows[j][s.Column])
			if s.Desc {
				return c > 0
			}
			return c < 0
		}
		insertSort(rows, less)
	}
}

// applyPaging applies then offset then limit to a slice in place.
func applyPaging(rows *[]map[string]any, offset, limit int) {
	if offset >= len(*rows) {
		*rows = (*rows)[:0]
		return
	}
	if offset > 0 {
		*rows = (*rows)[offset:]
	}
	if limit > 0 && limit < len(*rows) {
		*rows = (*rows)[:limit]
	}
}

// insertSort is a stable insertion sort, adequate for the fake's small data.
func insertSort[T any](rows []T, less func(i, j int) bool) {
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && less(j, j-1); j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
}
