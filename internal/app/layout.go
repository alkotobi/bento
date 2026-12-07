package app

import (
	"context"
	"strings"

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

// handleLayoutSave validates and stores a layout, overwriting an existing one
// when the request supplies its id (ADR-016).
func (a *App) handleLayoutSave(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		ID     string        `json:"id"`
		Layout layout.Layout `json:"layout"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	return a.layoutStore.Save(ctx, params.ID, params.Layout)
}

// handleLayoutGet returns one saved layout or an invalid-request/not-found error.
func (a *App) handleLayoutGet(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		ID string `json:"id"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	if strings.TrimSpace(params.ID) == "" {
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "layout id is required", nil)
	}
	return a.layoutStore.Get(ctx, params.ID)
}

// handleLayoutList returns every saved layout in insertion order.
func (a *App) handleLayoutList(ctx context.Context, _ protocol.Request) (any, error) {
	return a.layoutStore.List(ctx)
}

// handleLayoutDelete removes a saved layout by id.
func (a *App) handleLayoutDelete(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		ID string `json:"id"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	if strings.TrimSpace(params.ID) == "" {
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "layout id is required", nil)
	}
	if err := a.layoutStore.Delete(ctx, params.ID); err != nil {
		return nil, err
	}
	return map[string]bool{"deleted": true}, nil
}
