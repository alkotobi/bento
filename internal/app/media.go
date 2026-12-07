package app

import (
	"context"
)

// AssetBytes loads a stored media blob by id for the HTTP asset endpoint. It
// returns the stored MIME type and bytes, or a typed error such as
// [apperr.ErrMediaNotFound] when the active project has no such asset.
func (a *App) AssetBytes(ctx context.Context, id string) (string, []byte, error) {
	asset, data, err := a.projects.GetAsset(ctx, id)
	if err != nil {
		return "", nil, err
	}
	return asset.MIME, data, nil
}
