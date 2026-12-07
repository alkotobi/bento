package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
)

// runScript executes a user JavaScript data/workflow script through the shared
// script.run service, printing its machine-readable result.
func (r *Runner) runScript(ctx context.Context, positional []string, jsonOutput bool) int {
	if len(positional) < 2 || positional[1] != "run" {
		return r.usage(jsonOutput, "script requires run <source>|--file <path>")
	}
	source, ok := r.scriptSource(positional[2:], jsonOutput)
	if !ok {
		return 1
	}
	return r.callService(ctx, "script.run", map[string]any{"source": source}, jsonOutput)
}

// scriptSource resolves the script text from either inline arguments or a file.
// Inline args are joined with spaces so a quoted one-liner works from a shell.
func (r *Runner) scriptSource(args []string, jsonOutput bool) (string, bool) {
	if len(args) == 0 {
		return "", r.scriptUsageError(jsonOutput, "script run requires source or --file <path>")
	}
	if args[0] == "--file" {
		if len(args) != 2 {
			return "", r.scriptUsageError(jsonOutput, "script run --file requires exactly one path")
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintf(r.stderr, "error: read script file: %v\n", err)
			return "", false
		}
		return string(data), true
	}
	return strings.Join(args, " "), true
}

// scriptUsageError reports a script usage problem in the runner's output style.
func (r *Runner) scriptUsageError(jsonOutput bool, message string) bool {
	r.usage(jsonOutput, message)
	return false
}

func (r *Runner) fileReadFailure(jsonOutput bool, action string, err error) int {
	if jsonOutput {
		return r.transportFailure(jsonOutput, fmt.Errorf("%s: %w", action, err))
	}
	fmt.Fprintf(r.stderr, "error: %s: %v\n", action, err)
	return 1
}
