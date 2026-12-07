package app

import (
	"context"
	"strings"

	"bento/core/apperr"
	"bento/core/protocol"
	"bento/internal/script"
)

// handleScriptRun executes a user JavaScript data/workflow script through the
// same services the GUI and CLI use (ADR-012/ADR-014) and returns its
// machine-readable result.
func (a *App) handleScriptRun(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		Source string `json:"source"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	if strings.TrimSpace(params.Source) == "" {
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "script source is required", nil)
	}
	return script.New(a.scriptCall).Run(ctx, params.Source)
}

// scriptCall bridges one script service call to the dispatcher, preserving the
// stable failure code so scripts observe the same behaviour as GUI/CLI callers.
func (a *App) scriptCall(ctx context.Context, method string, params any) (any, error) {
	response := a.d.Handle(ctx, protocol.NewRequest("script", method, params))
	if !response.OK {
		return nil, &script.HostError{Code: response.Code, Message: response.Error}
	}
	return response.Result, nil
}
