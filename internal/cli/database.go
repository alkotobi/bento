package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"bento/internal/database"
)

func (r *Runner) runDatabase(ctx context.Context, positional []string, jsonOutput bool) int {
	if len(positional) < 2 {
		return r.usage(jsonOutput, "database requires connect|close|schema|records")
	}
	switch positional[1] {
	case "connect":
		if len(positional) < 3 {
			return r.usage(jsonOutput, "database connect requires a DSN")
		}
		mode, engine, allowWrites, rest := databaseConnectOptions(positional[2:])
		if len(rest) != 1 {
			return r.usage(jsonOutput, "database connect takes one DSN")
		}
		return r.databaseCall(ctx, "database.connect", map[string]any{
			"dsn": rest[0], "engine": engine, "mode": mode, "allowWrites": allowWrites,
		}, jsonOutput)
	case "close":
		if len(positional) != 2 {
			return r.usage(jsonOutput, "database close takes no arguments")
		}
		return r.databaseCall(ctx, "database.close", nil, jsonOutput)
	case "engines":
		if len(positional) != 2 {
			return r.usage(jsonOutput, "database engines takes no arguments")
		}
		return r.databaseCall(ctx, "database.engines", nil, jsonOutput)
	case "schema":
		if len(positional) != 2 {
			return r.usage(jsonOutput, "database schema takes no arguments")
		}
		return r.databaseCall(ctx, "database.schema", nil, jsonOutput)
	case "records":
		if len(positional) < 3 {
			return r.usage(jsonOutput, "database records requires list|insert|update|delete")
		}
		return r.runDatabaseRecords(ctx, positional[2:], jsonOutput)
	case "transaction":
		if len(positional) != 3 {
			return r.usage(jsonOutput, "database transaction requires a JSON array of operations")
		}
		var ops []database.TxOp
		if err := json.Unmarshal([]byte(positional[2]), &ops); err != nil {
			return r.usage(jsonOutput, "database transaction operations must be a JSON array: "+err.Error())
		}
		return r.databaseCall(ctx, "database.transaction", map[string]any{"ops": ops}, jsonOutput)
	default:
		return r.usage(jsonOutput, "unknown database command")
	}
}

func (r *Runner) runDatabaseRecords(ctx context.Context, positional []string, jsonOutput bool) int {
	switch positional[0] {
	case "list":
		table, limit, offset, err := databaseListOptions(positional[1:])
		if err != nil {
			return r.usage(jsonOutput, err.Error())
		}
		query := database.QuerySpec{Table: table, Limit: limit, Offset: offset}
		return r.databaseCall(ctx, "database.records.list", query, jsonOutput)
	case "insert":
		table, fields, err := databaseInsertOptions(positional[1:])
		if err != nil {
			return r.usage(jsonOutput, err.Error())
		}
		return r.databaseCall(ctx, "database.records.insert", map[string]any{
			"table": table, "fields": fields,
		}, jsonOutput)
	case "update":
		table, key, changes, err := databaseUpdateOptions(positional[1:])
		if err != nil {
			return r.usage(jsonOutput, err.Error())
		}
		return r.databaseCall(ctx, "database.records.update", map[string]any{
			"table": table, "key": key, "changes": changes,
		}, jsonOutput)
	case "delete":
		table, key, err := databaseDeleteOptions(positional[1:])
		if err != nil {
			return r.usage(jsonOutput, err.Error())
		}
		return r.databaseCall(ctx, "database.records.delete", map[string]any{
			"table": table, "key": key,
		}, jsonOutput)
	default:
		return r.usage(jsonOutput, "unknown database records command")
	}
}

func (r *Runner) databaseCall(ctx context.Context, method string, params any, jsonOutput bool) int {
	resp, err := r.call(ctx, method, params)
	if err != nil {
		return r.transportFailure(jsonOutput, err)
	}
	if jsonOutput {
		code := r.writeJSON(resp)
		if code == 0 && !resp.OK {
			return 1
		}
		return code
	}
	if !resp.OK {
		fmt.Fprintf(r.stderr, "error: %s (%s)\n", resp.Error, resp.Code)
		return 1
	}
	data, err := json.Marshal(resp.Result)
	if err != nil {
		fmt.Fprintf(r.stderr, "error: encode database result: %v\n", err)
		return 1
	}
	fmt.Fprintln(r.stdout, string(data))
	return 0
}

func databaseConnectOptions(args []string) (string, string, bool, []string) {
	mode := "managed"
	engine := ""
	allowWrites := false
	positional := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--mode":
			if i+1 < len(args) {
				mode = args[i+1]
				i++
			}
		case "--engine":
			if i+1 < len(args) {
				engine = args[i+1]
				i++
			}
		case "--allow-writes":
			allowWrites = true
		default:
			positional = append(positional, args[i])
		}
	}
	return mode, engine, allowWrites, positional
}

func databaseListOptions(args []string) (string, int, int, error) {
	if len(args) < 1 {
		return "", 0, 0, fmt.Errorf("database records list requires a table")
	}
	table := args[0]
	limit, offset := 0, 0
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--limit":
			if i+1 >= len(args) {
				return "", 0, 0, fmt.Errorf("database records list --limit requires a value")
			}
			value, err := strconv.Atoi(args[i+1])
			if err != nil || value < 0 {
				return "", 0, 0, fmt.Errorf("database records list --limit requires a non-negative integer")
			}
			limit = value
			i++
		case "--offset":
			if i+1 >= len(args) {
				return "", 0, 0, fmt.Errorf("database records list --offset requires a value")
			}
			value, err := strconv.Atoi(args[i+1])
			if err != nil || value < 0 {
				return "", 0, 0, fmt.Errorf("database records list --offset requires a non-negative integer")
			}
			offset = value
			i++
		default:
			return "", 0, 0, fmt.Errorf("unknown database records list option: %s", args[i])
		}
	}
	return table, limit, offset, nil
}

func databaseInsertOptions(args []string) (string, []database.Field, error) {
	if len(args) < 1 {
		return "", nil, fmt.Errorf("database records insert requires a table")
	}
	fields, err := parseFieldAssignments(args[1:])
	if err != nil {
		return "", nil, fmt.Errorf("database records insert: %w", err)
	}
	return args[0], fields, nil
}

func databaseUpdateOptions(args []string) (string, []database.Field, []database.Field, error) {
	if len(args) < 1 {
		return "", nil, nil, fmt.Errorf("database records update requires a table")
	}
	keyArgs, changeArgs := splitUpdateAssignments(args[1:])
	key, err := parseFieldAssignments(keyArgs)
	if err != nil {
		return "", nil, nil, fmt.Errorf("database records update key: %w", err)
	}
	if len(key) == 0 {
		return "", nil, nil, fmt.Errorf("database records update requires at least one key column=value")
	}
	changes, err := parseFieldAssignments(changeArgs)
	if err != nil {
		return "", nil, nil, fmt.Errorf("database records update changes: %w", err)
	}
	if len(changes) == 0 {
		return "", nil, nil, fmt.Errorf("database records update requires at least one --set column=value")
	}
	return args[0], key, changes, nil
}

func databaseDeleteOptions(args []string) (string, []database.Field, error) {
	if len(args) < 1 {
		return "", nil, fmt.Errorf("database records delete requires a table")
	}
	key, err := parseFieldAssignments(args[1:])
	if err != nil {
		return "", nil, fmt.Errorf("database records delete key: %w", err)
	}
	if len(key) == 0 {
		return "", nil, fmt.Errorf("database records delete requires at least one key column=value")
	}
	return args[0], key, nil
}

func splitUpdateAssignments(args []string) ([]string, []string) {
	keyArgs := make([]string, 0, len(args))
	changeArgs := make([]string, 0, len(args))
	changes := false
	for _, arg := range args {
		if arg == "--set" {
			changes = true
			continue
		}
		if changes {
			changeArgs = append(changeArgs, arg)
			continue
		}
		keyArgs = append(keyArgs, arg)
	}
	return keyArgs, changeArgs
}

func parseFieldAssignments(args []string) ([]database.Field, error) {
	fields := make([]database.Field, 0, len(args))
	seen := make(map[string]bool, len(args))
	for _, arg := range args {
		name, raw, ok := strings.Cut(arg, "=")
		if !ok || name == "" {
			return nil, fmt.Errorf("expected column=value, got %q", arg)
		}
		if seen[name] {
			return nil, fmt.Errorf("duplicate column %q", name)
		}
		seen[name] = true
		fields = append(fields, database.Field{Name: name, Value: parseCLIValue(raw)})
	}
	return fields, nil
}

func parseCLIValue(raw string) any {
	switch strings.ToLower(raw) {
	case "null":
		return nil
	case "true":
		return true
	case "false":
		return false
	}
	if value, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return value
	}
	if strings.ContainsAny(raw, ".eE") {
		if value, err := strconv.ParseFloat(raw, 64); err == nil {
			return value
		}
	}
	if len(raw) >= 2 && ((raw[0] == '"' && raw[len(raw)-1] == '"') || (raw[0] == '`' && raw[len(raw)-1] == '`')) {
		if value, err := strconv.Unquote(raw); err == nil {
			return value
		}
	}
	return raw
}
