package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"bento/internal/layout"
)

// runLayout dispatches the layout commands that validate and resolve versioned
// layout JSON through the shared services (ADR-011, ADR-015).
func (r *Runner) runLayout(ctx context.Context, positional []string, jsonOutput bool) int {
	if len(positional) < 2 {
		return r.usage(jsonOutput, "layout requires components|validate|render|save|get|list|delete")
	}
	switch positional[1] {
	case "components":
		if len(positional) != 2 {
			return r.usage(jsonOutput, "layout components takes no arguments")
		}
		return r.callService(ctx, "layout.components", nil, jsonOutput)
	case "validate":
		if len(positional) != 3 {
			return r.usage(jsonOutput, "layout validate requires one JSON document or file")
		}
		return r.validateLayout(ctx, positional[2], jsonOutput)
	case "render":
		doc, width, data, ok := r.renderLayoutOptions(positional[2:], jsonOutput)
		if !ok {
			return 1
		}
		return r.callService(ctx, "layout.resolve", map[string]any{
			"layout": doc, "width": width, "data": data,
		}, jsonOutput)
	case "save":
		return r.saveLayout(ctx, positional[2:], jsonOutput)
	case "get":
		if len(positional) != 3 {
			return r.usage(jsonOutput, "layout get requires one saved layout id")
		}
		return r.callService(ctx, "layout.get", map[string]any{"id": positional[2]}, jsonOutput)
	case "list":
		if len(positional) != 2 {
			return r.usage(jsonOutput, "layout list takes no arguments")
		}
		return r.callService(ctx, "layout.list", nil, jsonOutput)
	case "delete":
		if len(positional) != 3 {
			return r.usage(jsonOutput, "layout delete requires one saved layout id")
		}
		return r.callService(ctx, "layout.delete", map[string]any{"id": positional[2]}, jsonOutput)
	default:
		return r.usage(jsonOutput, "unknown layout command")
	}
}

// validateLayout reads a layout document and asks the service to validate it.
func (r *Runner) validateLayout(ctx context.Context, source string, jsonOutput bool) int {
	doc, ok := r.readLayout(source)
	if !ok {
		return 1
	}
	return r.callService(ctx, "layout.validate", map[string]any{"layout": doc}, jsonOutput)
}

// saveLayout parses the save source plus its optional --id and stores the layout.
func (r *Runner) saveLayout(ctx context.Context, args []string, jsonOutput bool) int {
	id := ""
	source := ""
	for i := 0; i < len(args); i++ {
		if args[i] == "--id" {
			if i+1 >= len(args) {
				r.usage(jsonOutput, "layout save --id requires a value")
				return 1
			}
			id = args[i+1]
			i++
			continue
		}
		if source != "" {
			r.usage(jsonOutput, "layout save takes one JSON document or file")
			return 1
		}
		source = args[i]
	}
	if source == "" {
		r.usage(jsonOutput, "layout save requires a JSON document or file")
		return 1
	}
	doc, ok := r.readLayout(source)
	if !ok {
		return 1
	}
	params := map[string]any{"layout": doc}
	if id != "" {
		params["id"] = id
	}
	return r.callService(ctx, "layout.save", params, jsonOutput)
}

// renderLayoutOptions parses the render source plus its --width/--data options.
func (r *Runner) renderLayoutOptions(args []string, jsonOutput bool) (layout.Layout, int, map[string]any, bool) {
	source := ""
	width := 0
	var data map[string]any
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--width":
			if i+1 >= len(args) {
				r.usage(jsonOutput, "layout render --width requires a value")
				return layout.Layout{}, 0, nil, false
			}
			parsed, err := strconv.Atoi(args[i+1])
			if err != nil || parsed < 0 {
				r.usage(jsonOutput, "layout render --width requires a non-negative integer")
				return layout.Layout{}, 0, nil, false
			}
			width = parsed
			i++
		case "--data":
			if i+1 >= len(args) {
				r.usage(jsonOutput, "layout render --data requires a JSON object")
				return layout.Layout{}, 0, nil, false
			}
			if err := json.Unmarshal([]byte(args[i+1]), &data); err != nil {
				r.usage(jsonOutput, "layout render --data must be a JSON object: "+err.Error())
				return layout.Layout{}, 0, nil, false
			}
			i++
		default:
			if source != "" {
				r.usage(jsonOutput, "layout render takes one JSON document or file")
				return layout.Layout{}, 0, nil, false
			}
			source = args[i]
		}
	}
	if source == "" {
		r.usage(jsonOutput, "layout render requires a JSON document or file")
		return layout.Layout{}, 0, nil, false
	}
	doc, ok := r.readLayout(source)
	if !ok {
		return layout.Layout{}, 0, nil, false
	}
	return doc, width, data, true
}

// readLayout decodes a layout from inline JSON (when source starts with "{") or
// from a file path.
func (r *Runner) readLayout(source string) (layout.Layout, bool) {
	data := []byte(source)
	if !strings.HasPrefix(strings.TrimSpace(source), "{") {
		file, err := os.ReadFile(source)
		if err != nil {
			fmt.Fprintf(r.stderr, "error: read layout file: %v\n", err)
			return layout.Layout{}, false
		}
		data = file
	}
	var doc layout.Layout
	if err := json.Unmarshal(data, &doc); err != nil {
		fmt.Fprintf(r.stderr, "error: decode layout JSON: %v\n", err)
		return layout.Layout{}, false
	}
	return doc, true
}
