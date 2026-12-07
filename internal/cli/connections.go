package cli

import (
	"context"
	"fmt"
	"strings"
)

// runProjectConnections dispatches project-scoped saved-connection commands.
// The CLI never receives or prints a DSN: configs reference a keyring dsnRef.
func (r *Runner) runProjectConnections(ctx context.Context, args []string, jsonOutput bool) int {
	if len(args) == 0 {
		return r.usage(jsonOutput, "project connections requires list|save|delete|connect")
	}
	switch args[0] {
	case "list":
		if len(args) != 1 {
			return r.usage(jsonOutput, "project connections list takes no arguments")
		}
		return r.callService(ctx, "project.connections.list", nil, jsonOutput)
	case "save":
		name, engine, mode, dsnRef, allowWrites, err := connectionSaveOptions(args[1:])
		if err != nil {
			return r.usage(jsonOutput, err.Error())
		}
		return r.callService(ctx, "project.connections.save", map[string]any{
			"name": name, "engine": engine, "mode": mode, "dsnRef": dsnRef, "allowWrites": allowWrites,
		}, jsonOutput)
	case "delete":
		if len(args) != 2 {
			return r.usage(jsonOutput, "project connections delete requires a name")
		}
		return r.callService(ctx, "project.connections.delete", map[string]any{"name": args[1]}, jsonOutput)
	case "connect":
		if len(args) != 2 {
			return r.usage(jsonOutput, "project connections connect requires a name")
		}
		return r.callService(ctx, "project.connections.connect", map[string]any{"name": args[1]}, jsonOutput)
	default:
		return r.usage(jsonOutput, "unknown project connections command")
	}
}

// connectionSaveOptions parses `save <name> [--engine e] [--mode m] [--dsn-ref r]
// [--allow-writes]`, returning the configured fields.
func connectionSaveOptions(args []string) (name, engine, mode, dsnRef string, allowWrites bool, err error) {
	mode = "managed"
	positional := make([]string, 0, 1)
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--engine":
			if i+1 >= len(args) {
				return "", "", "", "", false, fmt.Errorf("project connections save --engine requires a value")
			}
			engine = args[i+1]
			i++
		case "--mode":
			if i+1 >= len(args) {
				return "", "", "", "", false, fmt.Errorf("project connections save --mode requires a value")
			}
			mode = args[i+1]
			i++
		case "--dsn-ref":
			if i+1 >= len(args) {
				return "", "", "", "", false, fmt.Errorf("project connections save --dsn-ref requires a value")
			}
			dsnRef = args[i+1]
			i++
		case "--allow-writes":
			allowWrites = true
		default:
			positional = append(positional, args[i])
		}
	}
	if len(positional) != 1 {
		return "", "", "", "", false, fmt.Errorf("project connections save requires a connection name")
	}
	name = strings.TrimSpace(positional[0])
	if name == "" {
		return "", "", "", "", false, fmt.Errorf("project connections save requires a connection name")
	}
	return name, engine, mode, dsnRef, allowWrites, nil
}
