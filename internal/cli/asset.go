package cli

import (
	"context"
	"os"
	"path/filepath"
)

func (r *Runner) runAsset(ctx context.Context, positional []string, jsonOutput bool) int {
	if len(positional) < 2 {
		return r.usage(jsonOutput, "asset requires list|put|get|delete")
	}
	switch positional[1] {
	case "list":
		if len(positional) != 2 {
			return r.usage(jsonOutput, "asset list takes no arguments")
		}
		return r.callService(ctx, "asset.list", nil, jsonOutput)
	case "put":
		if len(positional) != 3 {
			return r.usage(jsonOutput, "asset put requires a file path")
		}
		data, err := os.ReadFile(positional[2])
		if err != nil {
			return r.fileReadFailure(jsonOutput, "read asset file", err)
		}
		return r.callService(ctx, "asset.put", map[string]any{
			"name": filepath.Base(positional[2]),
			"data": data,
		}, jsonOutput)
	case "get":
		if len(positional) != 3 {
			return r.usage(jsonOutput, "asset get requires an id")
		}
		return r.callService(ctx, "asset.get", map[string]any{"id": positional[2]}, jsonOutput)
	case "delete":
		if len(positional) != 3 {
			return r.usage(jsonOutput, "asset delete requires an id")
		}
		return r.callService(ctx, "asset.delete", map[string]any{"id": positional[2]}, jsonOutput)
	default:
		return r.usage(jsonOutput, "unknown asset command")
	}
}
