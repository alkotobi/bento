package app

import (
	"context"
	"strings"

	"bento/core/apperr"
	"bento/core/protocol"
	"bento/internal/database"
	"bento/internal/project"
)

// handleProjectConnectionsList returns the active project's non-secret
// connection configs.
func (a *App) handleProjectConnectionsList(ctx context.Context, _ protocol.Request) (any, error) {
	conns, err := a.projects.ListConnections(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"connections": conns}, nil
}

// handleProjectConnectionsSave stores or replaces a non-secret connection
// config; the DSN is never part of the request or the bundle.
func (a *App) handleProjectConnectionsSave(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		Name        string `json:"name"`
		Engine      string `json:"engine"`
		Mode        string `json:"mode"`
		AllowWrites bool   `json:"allowWrites"`
		DSNRef      string `json:"dsnRef"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	saved, err := a.projects.SaveConnection(ctx, project.ConnectionConfig{
		Name:        params.Name,
		Engine:      params.Engine,
		Mode:        params.Mode,
		AllowWrites: params.AllowWrites,
		DSNRef:      params.DSNRef,
	})
	if err != nil {
		return nil, err
	}
	return saved, nil
}

// handleProjectConnectionsDelete removes a stored connection config by name.
func (a *App) handleProjectConnectionsDelete(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		Name string `json:"name"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	if err := a.projects.DeleteConnection(ctx, params.Name); err != nil {
		return nil, err
	}
	return map[string]bool{"deleted": true}, nil
}

// handleProjectConnectionsConnect opens a stored connection by name, resolving
// its dsnRef through the OS keyring. The connect result identifies the config
// used but never echoes the resolved DSN.
func (a *App) handleProjectConnectionsConnect(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		Name string `json:"name"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	cfg, err := a.projects.GetConnection(ctx, params.Name)
	if err != nil {
		return nil, err
	}
	return a.connectConfig(ctx, cfg)
}

// connectConfig resolves cfg's dsnRef and opens a provider connection, replacing
// any active connection. The resolved DSN is never returned to the client.
func (a *App) connectConfig(ctx context.Context, cfg project.ConnectionConfig) (any, error) {
	ref := strings.TrimSpace(cfg.DSNRef)
	if ref == "" {
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "connection has no dsnRef: "+cfg.Name, nil)
	}
	dsn, err := a.secrets.Resolve(ctx, ref)
	if err != nil {
		return nil, err
	}
	mode := database.Managed
	if strings.EqualFold(cfg.Mode, "external") {
		mode = database.External
	}
	provider, err := a.providers.Get(cfg.Engine)
	if err != nil {
		return nil, err
	}
	connection, err := provider.Open(ctx, database.Config{
		DSN: dsn, Mode: mode, AllowWrites: cfg.AllowWrites,
	})
	if err != nil {
		return nil, err
	}
	a.dbMu.Lock()
	old := a.db
	a.db = connection
	a.dbMu.Unlock()
	if old != nil {
		_ = old.Close()
	}
	return map[string]any{
		"engine":       provider.Name(),
		"connection":   cfg.Name,
		"mode":         databaseModeName(mode),
		"capabilities": connection.Capabilities(),
	}, nil
}
