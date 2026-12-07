package app

import (
	"context"

	"bento/core/apperr"
	"bento/core/protocol"
	"bento/internal/layout"
)

// handleLayoutComponents lists the component schemas layouts may use, so the GUI
// and CLI share one registry (ADR-015).
func (a *App) handleLayoutComponents(_ context.Context, _ protocol.Request) (any, error) {
	return map[string]any{
		"version":    layout.CurrentVersion,
		"components": a.layouts.List(),
	}, nil
}

// handleLayoutValidate validates a supplied layout and reports its issues without
// failing the request, so clients can show every problem at once (ADR-015).
func (a *App) handleLayoutValidate(_ context.Context, req protocol.Request) (any, error) {
	var params struct {
		Layout layout.Layout `json:"layout"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	issues := layout.Validate(params.Layout, a.layouts)
	if issues == nil {
		issues = []layout.Issue{}
	}
	return map[string]any{"valid": len(issues) == 0, "issues": issues}, nil
}

// handleLayoutResolve validates a layout and returns its breakpoint-resolved
// render model for the requested width and record data (ADR-015).
func (a *App) handleLayoutResolve(_ context.Context, req protocol.Request) (any, error) {
	var params struct {
		Layout layout.Layout  `json:"layout"`
		Width  int            `json:"width"`
		Data   map[string]any `json:"data"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	model, issues := layout.Resolve(params.Layout, a.layouts, layout.ResolveOptions{
		Width: params.Width,
		Data:  params.Data,
	})
	if len(issues) > 0 {
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "invalid layout: "+layout.IssueSummary(issues), nil)
	}
	return model, nil
}
