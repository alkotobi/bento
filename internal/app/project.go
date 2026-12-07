package app

import (
	"context"
	"strings"

	"bento/core/apperr"
	"bento/core/protocol"
)

func (a *App) handleProjectCreate(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		Name  string `json:"name"`
		Force bool   `json:"force"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	info, err := a.projects.CreateForce(ctx, params.Name, params.Force)
	if err != nil {
		return nil, err
	}
	return info, nil
}

func (a *App) handleProjectList(ctx context.Context, _ protocol.Request) (any, error) {
	info, err := a.projects.Status(ctx)
	if err != nil {
		if apperr.Is(err, apperr.ErrNotFound) {
			return []any{}, nil
		}
		return nil, err
	}
	return []any{info}, nil
}

func (a *App) handleProjectStatus(ctx context.Context, _ protocol.Request) (any, error) {
	return a.projects.Status(ctx)
}

func (a *App) handleProjectOpen(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		Path  string `json:"path"`
		Force bool   `json:"force"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	return a.projects.OpenForce(ctx, params.Path, params.Force)
}

func (a *App) handleProjectSave(ctx context.Context, _ protocol.Request) (any, error) {
	return a.projects.Save(ctx)
}

func (a *App) handleProjectSaveAs(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		Path string `json:"path"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	return a.projects.SaveAs(ctx, params.Path)
}

func (a *App) handleProjectClose(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		Force bool `json:"force"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	if err := a.projects.CloseForce(ctx, params.Force); err != nil {
		return nil, err
	}
	return map[string]bool{"closed": true}, nil
}

func (a *App) handleAssetPut(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		Name string `json:"name"`
		Kind string `json:"kind"`
		MIME string `json:"mime"`
		Data []byte `json:"data"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	return a.projects.PutAsset(ctx, projectAssetInput(params.Name, params.Kind, params.MIME, params.Data))
}

func (a *App) handleAssetGet(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		ID string `json:"id"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	asset, data, err := a.projects.GetAsset(ctx, params.ID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"asset": asset, "data": data}, nil
}

func (a *App) handleAssetList(ctx context.Context, _ protocol.Request) (any, error) {
	assets, err := a.projects.ListAssets(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"assets": assets}, nil
}

func (a *App) handleAssetDelete(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		ID string `json:"id"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	id := strings.TrimSpace(params.ID)
	if id == "" {
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "asset id is required", nil)
	}
	if err := a.projects.DeleteAsset(ctx, id); err != nil {
		return nil, err
	}
	return map[string]bool{"deleted": true}, nil
}
