// Package app wires the application services onto a transport dispatcher behind a
// single, host-independent entry point. It depends on no NativeView or other host
// (ADR-005): the same App is reachable through the in-memory transport now and a
// native IPC or HTTP transport later (ADR-006).
package app

import (
	"context"
	"encoding/json"
	"strings"
	"sync"

	"bento/core/apperr"
	"bento/core/protocol"
	"bento/internal/database"
	"bento/internal/layout"
	"bento/internal/logx"
	"bento/internal/project"
	"bento/internal/transport"
)

// defaultEngine is the engine selected when a connect request omits one.
const defaultEngine = "sqlite"

// App is the transport-independent application backend.
type App struct {
	// log receives structured diagnostics.
	log logx.Logger
	// projects owns the active project lifecycle and durable bundle state.
	projects *project.Manager
	// providers maps engine names to database providers (engine injection).
	providers *database.Registry
	// layouts is the component registry layout services validate and render against.
	layouts *layout.Registry
	// layoutStore persists validated layouts for the active project.
	layoutStore layout.Store
	// secrets resolves dsnRef values for database connections.
	secrets project.SecretStore
	// d routes request methods to handlers.
	d      *transport.Dispatcher
	uiMu   sync.Mutex
	uiName string
	dbMu   sync.Mutex
	db     database.Connection
}

// UIControl describes one stable semantic control exposed to CLI automation.
type UIControl struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Label   string `json:"label"`
	Enabled bool   `json:"enabled"`
}

// UISnapshot is the visible project-screen state and actionable controls.
type UISnapshot struct {
	Screen   string         `json:"screen"`
	Controls []UIControl    `json:"controls"`
	State    map[string]any `json:"state"`
}

// New builds an App with a fresh in-memory project store, the built-in provider
// registry, and the Phase 1 service handlers.
func New(clock project.Clock, log logx.Logger) *App {
	return NewWithProviders(clock, log, DefaultProviders())
}

// DefaultProviders returns a registry with the built-in database engines
// registered. Callers may register additional engines on the result before
// passing it to [NewWithProviders].
func DefaultProviders() *database.Registry {
	r := database.NewRegistry()
	_ = r.Register(database.NewSQLiteProvider())
	_ = r.Register(database.NewMySQLProvider())
	return r
}

// NewWithProviders builds an App over an explicit provider registry so callers
// can inject engines (a second real engine, or the fake provider in tests). A
// nil registry falls back to [DefaultProviders].
func NewWithProviders(clock project.Clock, log logx.Logger, providers *database.Registry) *App {
	if providers == nil {
		providers = DefaultProviders()
	}
	mgr := project.NewManager(clock)
	a := &App{
		log:       log,
		projects:  mgr,
		providers: providers,
		layouts:   layout.NewDefaultRegistry(),
		secrets:   project.DefaultSecretStore(),
		d:         transport.NewWithLogger(log),
	}
	a.layoutStore = mgr.LayoutStore(a.layouts)
	a.register()
	return a
}

// Dispatcher returns the underlying method registry, e.g. for adding tests-only
// handlers or inspecting registrations.
func (a *App) Dispatcher() *transport.Dispatcher { return a.d }

// Transport returns an in-memory [transport.Transport] over the App, the channel
// a host or test client uses to reach the services.
func (a *App) Transport() *transport.InMemoryTransport {
	return transport.NewInMemory(a.d)
}

// register wires the Phase 1 application methods onto the dispatcher.
func (a *App) register() {
	_ = a.d.Register("system.ping", a.handlePing)
	_ = a.d.Register("project.create", a.handleProjectCreate)
	_ = a.d.Register("project.list", a.handleProjectList)
	_ = a.d.Register("project.status", a.handleProjectStatus)
	_ = a.d.Register("project.open", a.handleProjectOpen)
	_ = a.d.Register("project.save", a.handleProjectSave)
	_ = a.d.Register("project.saveAs", a.handleProjectSaveAs)
	_ = a.d.Register("project.close", a.handleProjectClose)
	_ = a.d.Register("project.connections.list", a.handleProjectConnectionsList)
	_ = a.d.Register("project.connections.save", a.handleProjectConnectionsSave)
	_ = a.d.Register("project.connections.delete", a.handleProjectConnectionsDelete)
	_ = a.d.Register("project.connections.connect", a.handleProjectConnectionsConnect)
	_ = a.d.Register("asset.put", a.handleAssetPut)
	_ = a.d.Register("asset.get", a.handleAssetGet)
	_ = a.d.Register("asset.list", a.handleAssetList)
	_ = a.d.Register("asset.delete", a.handleAssetDelete)
	_ = a.d.Register("ui.inspect", a.handleUIInspect)
	_ = a.d.Register("ui.control", a.handleUIControl)
	_ = a.d.Register("database.connect", a.handleDatabaseConnect)
	_ = a.d.Register("database.close", a.handleDatabaseClose)
	_ = a.d.Register("database.engines", a.handleDatabaseEngines)
	_ = a.d.Register("database.schema", a.handleDatabaseSchema)
	_ = a.d.Register("database.records.list", a.handleDatabaseRecordsList)
	_ = a.d.Register("database.records.insert", a.handleDatabaseRecordInsert)
	_ = a.d.Register("database.records.update", a.handleDatabaseRecordUpdate)
	_ = a.d.Register("database.records.delete", a.handleDatabaseRecordDelete)
	_ = a.d.Register("database.transaction", a.handleDatabaseTransaction)
	_ = a.d.Register("script.run", a.handleScriptRun)
	_ = a.d.Register("layout.components", a.handleLayoutComponents)
	_ = a.d.Register("layout.validate", a.handleLayoutValidate)
	_ = a.d.Register("layout.resolve", a.handleLayoutResolve)
	_ = a.d.Register("layout.save", a.handleLayoutSave)
	_ = a.d.Register("layout.get", a.handleLayoutGet)
	_ = a.d.Register("layout.list", a.handleLayoutList)
	_ = a.d.Register("layout.delete", a.handleLayoutDelete)
}

func (a *App) handleDatabaseConnect(ctx context.Context, req protocol.Request) (any, error) {
	var params struct {
		Engine      string `json:"engine"`
		DSN         string `json:"dsn"`
		DSNRef      string `json:"dsnRef"`
		Mode        string `json:"mode"`
		AllowWrites bool   `json:"allowWrites"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	mode := database.Managed
	switch params.Mode {
	case "", "managed":
		mode = database.Managed
	case "external":
		mode = database.External
	default:
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "unknown database mode: "+params.Mode, nil)
	}
	engine := strings.TrimSpace(params.Engine)
	if engine == "" {
		engine = defaultEngine
	}
	dsn := params.DSN
	if strings.TrimSpace(params.DSNRef) != "" {
		resolved, err := a.secrets.Resolve(ctx, params.DSNRef)
		if err != nil {
			return nil, err
		}
		dsn = resolved
	}
	provider, err := a.providers.Get(engine)
	if err != nil {
		return nil, err
	}
	connection, err := provider.Open(ctx, database.Config{
		DSN: dsn, Mode: mode, AllowWrites: params.AllowWrites,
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
		"dsn":          dsn,
		"mode":         databaseModeName(mode),
		"capabilities": connection.Capabilities(),
	}, nil
}

// databaseModeName renders an operating mode with the same spelling a client
// sends, so the connect result echoes the resolved mode.
func databaseModeName(mode database.OperatingMode) string {
	if mode == database.External {
		return "external"
	}
	return "managed"
}

// handleDatabaseEngines lists the registered engines and their capabilities.
func (a *App) handleDatabaseEngines(_ context.Context, _ protocol.Request) (any, error) {
	return map[string]any{"engines": a.providers.Engines()}, nil
}

func (a *App) handleDatabaseClose(_ context.Context, _ protocol.Request) (any, error) {
	a.dbMu.Lock()
	connection := a.db
	a.db = nil
	a.dbMu.Unlock()
	if connection == nil {
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "no database connection", nil)
	}
	if err := connection.Close(); err != nil {
		return nil, apperr.Wrap(apperr.ErrInternal, "close database connection", err)
	}
	return map[string]bool{"closed": true}, nil
}

func (a *App) getDatabase() (database.Connection, error) {
	a.dbMu.Lock()
	defer a.dbMu.Unlock()
	if a.db == nil {
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "no database connection", nil)
	}
	return a.db, nil
}

func (a *App) handleDatabaseSchema(ctx context.Context, _ protocol.Request) (any, error) {
	connection, err := a.getDatabase()
	if err != nil {
		return nil, err
	}
	return connection.Schema(ctx)
}

func (a *App) handleDatabaseRecordsList(ctx context.Context, req protocol.Request) (any, error) {
	connection, err := a.getDatabase()
	if err != nil {
		return nil, err
	}
	var query database.QuerySpec
	if err := decode(req.Params, &query); err != nil {
		return nil, err
	}
	return connection.ListRecords(ctx, query)
}

func (a *App) handleDatabaseRecordInsert(ctx context.Context, req protocol.Request) (any, error) {
	connection, err := a.getDatabase()
	if err != nil {
		return nil, err
	}
	var params struct {
		Table  string           `json:"table"`
		Fields []database.Field `json:"fields"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	return connection.InsertRecord(ctx, params.Table, params.Fields)
}

func (a *App) handleDatabaseRecordUpdate(ctx context.Context, req protocol.Request) (any, error) {
	connection, err := a.getDatabase()
	if err != nil {
		return nil, err
	}
	var params struct {
		Table   string           `json:"table"`
		Key     []database.Field `json:"key"`
		Changes []database.Field `json:"changes"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	return connection.UpdateRecord(ctx, params.Table, params.Key, params.Changes)
}

func (a *App) handleDatabaseRecordDelete(ctx context.Context, req protocol.Request) (any, error) {
	connection, err := a.getDatabase()
	if err != nil {
		return nil, err
	}
	var params struct {
		Table string           `json:"table"`
		Key   []database.Field `json:"key"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	return connection.DeleteRecord(ctx, params.Table, params.Key)
}

// handleDatabaseTransaction runs a batch of record operations atomically.
func (a *App) handleDatabaseTransaction(ctx context.Context, req protocol.Request) (any, error) {
	connection, err := a.getDatabase()
	if err != nil {
		return nil, err
	}
	var params struct {
		Ops []database.TxOp `json:"ops"`
	}
	if err := decode(req.Params, &params); err != nil {
		return nil, err
	}
	results, err := database.RunTransaction(ctx, connection, params.Ops)
	if err != nil {
		return nil, err
	}
	return map[string]any{"results": results}, nil
}

// handleUIInspect returns the project screen, controls, and current state.
func (a *App) handleUIInspect(ctx context.Context, _ protocol.Request) (any, error) {
	info, err := a.projects.Status(ctx)
	projects := []project.Info{}
	if err == nil {
		projects = []project.Info{info}
	} else if !apperr.Is(err, apperr.ErrNotFound) {
		return nil, err
	}
	a.uiMu.Lock()
	name := a.uiName
	a.uiMu.Unlock()
	return UISnapshot{
		Screen: "project",
		Controls: []UIControl{
			{ID: "project-name", Type: "text", Label: "Project name", Enabled: true},
			{ID: "project-create", Type: "submit", Label: "Create project", Enabled: true},
			{ID: "project-list", Type: "list", Label: "Projects", Enabled: true},
		},
		State: map[string]any{"name": name, "projects": projects},
	}, nil
}

// handleUIControl operates a stable project-screen control using typed values.
func (a *App) handleUIControl(ctx context.Context, req protocol.Request) (any, error) {
	var control struct {
		ID    string `json:"id"`
		Value any    `json:"value"`
	}
	if err := decode(req.Params, &control); err != nil {
		return nil, err
	}
	switch control.ID {
	case "project-name":
		name, ok := control.Value.(string)
		if !ok {
			return nil, apperr.Wrap(apperr.ErrInvalidRequest, "project-name value must be a string", nil)
		}
		a.uiMu.Lock()
		a.uiName = name
		a.uiMu.Unlock()
		return map[string]any{"id": control.ID, "value": name}, nil
	case "project-create":
		a.uiMu.Lock()
		name := a.uiName
		a.uiMu.Unlock()
		created, err := a.projects.Create(ctx, name)
		if err != nil {
			return nil, err
		}
		a.uiMu.Lock()
		a.uiName = ""
		a.uiMu.Unlock()
		return created, nil
	default:
		return nil, apperr.Wrap(apperr.ErrInvalidRequest, "unknown UI control: "+control.ID, nil)
	}
}

// handlePing answers a liveness check.
func (a *App) handlePing(_ context.Context, _ protocol.Request) (any, error) {
	return map[string]bool{"pong": true}, nil
}

// handleProjectCreate decodes a {name} param and stores a new project.

// decode JSON-decodes request params of any supported shape (a Go value from the
// in-memory transport or a map from a wire transport) into out. A nil param
// decodes to a zero value.
func decode(params any, out any) error {
	b, err := json.Marshal(params)
	if err != nil {
		return apperr.Wrap(apperr.ErrInvalidRequest, "encode params", err)
	}
	if err := json.Unmarshal(b, out); err != nil {
		return apperr.Wrap(apperr.ErrInvalidRequest, "decode params", err)
	}
	return nil
}
