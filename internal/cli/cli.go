// Package cli implements the first AI-agent and human-facing command runner
// over the shared application transport.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"bento/core/protocol"
	"bento/internal/transport"
)

// Runner executes project commands through a transport and writes their
// human-readable or JSON response to the supplied streams.
type Runner struct {
	transport transport.Transport
	stdout    io.Writer
	stderr    io.Writer
	seq       int
}

// New builds a CLI runner over transport.
func New(tr transport.Transport, stdout, stderr io.Writer) *Runner {
	return &Runner{transport: tr, stdout: stdout, stderr: stderr}
}

// Run executes args and returns a process-style exit code.
func (r *Runner) Run(ctx context.Context, args []string) int {
	jsonOutput, serverURL, positional := stripOptions(args)
	if serverURL != "" {
		r.transport = transport.NewHTTPTransport(serverURL + "/rpc")
	}
	if len(positional) == 0 {
		return r.usage(jsonOutput, "missing command")
	}
	if positional[0] == "ui" {
		return r.runUI(ctx, positional, jsonOutput)
	}
	if positional[0] == "database" {
		return r.runDatabase(ctx, positional, jsonOutput)
	}
	if positional[0] == "script" {
		return r.runScript(ctx, positional, jsonOutput)
	}
	if positional[0] == "layout" {
		return r.runLayout(ctx, positional, jsonOutput)
	}
	if positional[0] == "asset" {
		return r.runAsset(ctx, positional, jsonOutput)
	}
	if positional[0] != "project" || len(positional) < 2 {
		return r.usage(jsonOutput, "unknown command")
	}
	positional, force := stripForce(positional)

	switch positional[1] {
	case "list":
		if len(positional) != 2 {
			return r.usage(jsonOutput, "project list takes no arguments")
		}
		return r.projectList(ctx, jsonOutput)
	case "create":
		if len(positional) < 3 {
			return r.usage(jsonOutput, "project create requires a name")
		}
		return r.projectCreate(ctx, strings.TrimSpace(strings.Join(positional[2:], " ")), force, jsonOutput)
	case "status":
		if len(positional) != 2 {
			return r.usage(jsonOutput, "project status takes no arguments")
		}
		return r.callService(ctx, "project.status", nil, jsonOutput)
	case "open":
		if len(positional) != 3 {
			return r.usage(jsonOutput, "project open requires a path")
		}
		return r.callService(ctx, "project.open", map[string]any{"path": positional[2], "force": force}, jsonOutput)
	case "save":
		if len(positional) != 2 {
			return r.usage(jsonOutput, "project save takes no arguments")
		}
		return r.callService(ctx, "project.save", nil, jsonOutput)
	case "save-as":
		if len(positional) != 3 {
			return r.usage(jsonOutput, "project save-as requires a path")
		}
		return r.callService(ctx, "project.saveAs", map[string]any{"path": positional[2]}, jsonOutput)
	case "close":
		if len(positional) != 2 {
			return r.usage(jsonOutput, "project close takes no arguments")
		}
		return r.callService(ctx, "project.close", map[string]any{"force": force}, jsonOutput)
	case "connections":
		return r.runProjectConnections(ctx, positional[2:], jsonOutput)
	default:
		return r.usage(jsonOutput, "unknown project command")
	}
}

// stripForce removes every --force token from args and reports whether one was
// present, so lifecycle commands can opt into discarding unsaved changes.
func stripForce(args []string) ([]string, bool) {
	force := false
	out := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == "--force" {
			force = true
			continue
		}
		out = append(out, arg)
	}
	return out, force
}

func stripOptions(args []string) (bool, string, []string) {
	jsonOutput := false
	serverURL := ""
	positional := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == "--json" {
			jsonOutput = true
			continue
		}
		if strings.HasPrefix(arg, "--server=") {
			serverURL = strings.TrimPrefix(arg, "--server=")
			continue
		}
		positional = append(positional, arg)
	}
	if serverURL == "" {
		for i, arg := range positional {
			if arg == "--server" && i+1 < len(positional) {
				serverURL = positional[i+1]
				positional = append(positional[:i], positional[i+2:]...)
				break
			}
		}
	}
	return jsonOutput, serverURL, positional
}

func (r *Runner) runUI(ctx context.Context, positional []string, jsonOutput bool) int {
	if len(positional) < 2 {
		return r.usage(jsonOutput, "ui inspect|control requires a subcommand")
	}
	switch positional[1] {
	case "inspect":
		if len(positional) != 2 {
			return r.usage(jsonOutput, "ui inspect takes no arguments")
		}
		resp, err := r.call(ctx, "ui.inspect", nil)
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
			fmt.Fprintf(r.stderr, "error: encode UI snapshot: %v\n", err)
			return 1
		}
		fmt.Fprintln(r.stdout, string(data))
		return 0
	case "control":
		if len(positional) < 3 {
			return r.usage(jsonOutput, "ui control requires a semantic control id")
		}
		id := positional[2]
		params := map[string]any{"id": id}
		if len(positional) > 3 {
			params["value"] = strings.TrimSpace(strings.Join(positional[3:], " "))
		}
		resp, err := r.call(ctx, "ui.control", params)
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
		fmt.Fprintf(r.stdout, "controlled %s\n", id)
		return 0
	default:
		return r.usage(jsonOutput, "unknown ui command")
	}
}

func (r *Runner) projectCreate(ctx context.Context, name string, force, jsonOutput bool) int {
	resp, err := r.call(ctx, "project.create", map[string]any{"name": name, "force": force})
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
	nameOut, _ := projectNameFromResult(resp.Result)
	if nameOut == "" {
		nameOut = name
	}
	fmt.Fprintf(r.stdout, "created %s\n", nameOut)
	return 0
}

func (r *Runner) projectList(ctx context.Context, jsonOutput bool) int {
	resp, err := r.call(ctx, "project.list", nil)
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
	names, err := projectNamesFromResult(resp.Result)
	if err != nil {
		fmt.Fprintf(r.stderr, "error: invalid project.list result: %v\n", err)
		return 1
	}
	for _, p := range names {
		fmt.Fprintln(r.stdout, p)
	}
	return 0
}

func (r *Runner) call(ctx context.Context, method string, params any) (protocol.Response, error) {
	r.seq++
	return r.transport.Call(ctx, protocol.NewRequest("cli-"+strconv.Itoa(r.seq), method, params))
}

func (r *Runner) transportFailure(jsonOutput bool, err error) int {
	resp := protocol.NewFail("", "internal", "transport error: "+err.Error())
	if jsonOutput {
		_ = r.writeJSON(resp)
	} else {
		fmt.Fprintf(r.stderr, "error: %s\n", resp.Error)
	}
	return 1
}

func (r *Runner) usage(jsonOutput bool, message string) int {
	if jsonOutput {
		resp := protocol.NewFail("", "invalid_request", message)
		_ = r.writeJSON(resp)
	} else {
		fmt.Fprintf(r.stderr, "error: %s\nusage: bento project list|create [name] [--force]|status|open <path> [--force]|save|save-as <path>|close [--force]|connections list|save <name>|delete <name>|connect <name>; bento asset list|put <file>|get <id>|delete <id>; bento database connect <dsn> [--engine name] [--mode managed|external] [--allow-writes] | close | engines | schema | records list|insert|update|delete | transaction <json>; bento script run <source>|--file <path>; bento layout components | layout validate <json|file> | layout render <json|file> [--width N] [--data <json>] | layout save <json|file> [--id ID] | layout get|delete <id> | layout list; bento ui inspect|control [id] [value] [--server URL] [--json]\n", message)
	}
	return 1
}

func (r *Runner) writeJSON(resp protocol.Response) int {
	encoder := json.NewEncoder(r.stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(resp); err != nil {
		fmt.Fprintf(r.stderr, "error: encode JSON response: %v\n", err)
		return 1
	}
	return 0
}

func projectNameFromResult(result any) (string, bool) {
	data, err := json.Marshal(result)
	if err != nil {
		return "", false
	}
	var p struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return "", false
	}
	return p.Name, p.Name != ""
}

func projectNamesFromResult(result any) ([]string, error) {
	data, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	var items []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Name)
	}
	return out, nil
}
