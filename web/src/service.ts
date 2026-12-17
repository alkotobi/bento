export interface Request {
  version: number
  id: string
  method: string
  params?: unknown
}

export interface Response {
  version: number
  id: string
  ok: boolean
  result?: unknown
  error?: string
  code?: string
}

export interface Transport {
  call(req: Request): Promise<Response>
}

// ServiceError carries the stable application error code alongside the message
// so callers can react to typed failures such as unsaved_changes.
export class ServiceError extends Error {
  readonly code?: string

  constructor(message: string, code?: string) {
    super(message)
    this.name = 'ServiceError'
    this.code = code
  }
}

function ensureOK(response: Response, fallback: string): void {
  if (!response.ok) {
    throw new ServiceError(response.error ?? fallback, response.code)
  }
}

export class HttpTransport implements Transport {
  private readonly rpcUrl: string

  constructor(rpcUrl = '/rpc') {
    this.rpcUrl = rpcUrl
  }

  async call(req: Request): Promise<Response> {
    const response = await fetch(this.rpcUrl, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(req),
    })
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`)
    }
    return await response.json() as Response
  }
}

export interface Project {
  ID: string
  Name: string
  CreatedAt: string
  Path?: string
  FormatVersion?: number
  ReadOnly?: boolean
  Dirty?: boolean
  Layouts?: number
  Assets?: number
  Connections?: number
}

export interface ConnectionConfig {
  name: string
  engine: string
  mode?: string
  allowWrites?: boolean
  dsnRef?: string
}

export interface UIControl {
  id: string
  type: string
  label: string
  enabled: boolean
}

export interface UISnapshot {
  screen: string
  controls: UIControl[]
  state: {
    name: string
    projects: Project[]
  }
}

export interface DatabaseColumn {
  Name: string
  Type: string
  Nullable: boolean
  PrimaryKey: boolean
  Ordinal: number
}

export interface DatabaseTable {
  Name: string
  Columns: DatabaseColumn[]
}

export interface DatabaseSchema {
  Tables: DatabaseTable[]
}

export interface DatabaseField {
  Name: string
  Value: unknown
}

export interface DatabaseRecord {
  Fields: DatabaseField[]
}

export interface DatabaseResultSet {
  Columns: DatabaseColumn[]
  Records: DatabaseRecord[]
}

export interface DatabaseTxOp {
  kind: 'insert' | 'update' | 'delete'
  table: string
  fields?: DatabaseField[]
  key?: DatabaseField[]
  changes?: DatabaseField[]
}

export interface DatabaseTxOpResult {
  kind: string
  record?: DatabaseRecord
  affected: number
}

export interface DatabaseTxResult {
  results: DatabaseTxOpResult[]
}

export interface DatabaseCapabilities {
  transactions: boolean
  parameterizedQueries: boolean
  schemaEvolution: boolean
}

export interface DatabaseEngine {
  name: string
  capabilities: DatabaseCapabilities
}

export interface DatabaseConnectInfo {
  engine: string
  dsn?: string
  mode: string
  connection?: string
  capabilities: DatabaseCapabilities
}

export interface ScriptResult {
  value: unknown
  logs: string[]
}

export interface LayoutRect {
  x: number
  y: number
  w: number
  h: number
}

export interface LayoutBinding {
  source: 'static' | 'field'
  field?: string
  value?: unknown
}

export type LayoutActionType =
  | 'navigate'
  | 'record.create'
  | 'record.update'
  | 'record.delete'
  | 'form.save'
  | 'form.cancel'
  | 'script.run'
  | 'openUrl'

export interface LayoutAction {
  type: LayoutActionType
  layout?: string
  table?: string
  keyField?: string
  script?: string
  url?: string
}

export interface LayoutResponsiveOverride {
  rect?: LayoutRect
  visible?: boolean
}

export interface LayoutComponent {
  id: string
  type: string
  props?: Record<string, unknown>
  rect: LayoutRect
  visible?: boolean
  binding?: LayoutBinding
  actionId?: string
  responsive?: Record<string, LayoutResponsiveOverride>
}

export interface LayoutBreakpoint {
  name: string
  minWidth: number
  maxWidth: number
}

export interface Layout {
  version: number
  name?: string
  breakpoints?: LayoutBreakpoint[]
  actions?: Record<string, LayoutAction>
  components: LayoutComponent[]
}

export interface LayoutPropertySchema {
  key: string
  label: string
  type: 'string' | 'number' | 'integer' | 'boolean' | 'enum' | 'color'
  required?: boolean
  default?: unknown
  enum?: string[]
  min?: number
  max?: number
}

export interface LayoutComponentSchema {
  type: string
  label: string
  description?: string
  properties: LayoutPropertySchema[]
  primaryProperty?: string
  bindable?: boolean
}

export interface LayoutComponents {
  version: number
  components: LayoutComponentSchema[]
}

export interface LayoutIssue {
  path: string
  code: string
  message: string
}

export interface LayoutValidation {
  valid: boolean
  issues: LayoutIssue[]
}

export interface LayoutRenderNode {
  id: string
  type: string
  props: Record<string, unknown>
  rect: LayoutRect
  visible: boolean
  bound: boolean
  actionId?: string
  value?: unknown
}

export interface LayoutRenderModel {
  version: number
  name?: string
  breakpoint: string
  width: number
  actions?: Record<string, LayoutAction>
  nodes: LayoutRenderNode[]
}

export interface SavedLayout {
  id: string
  name?: string
  layout: Layout
}

export class ProjectService {
  private sequence = 0
  private readonly transport: Transport

  constructor(transport: Transport) {
    this.transport = transport
  }

  async list(): Promise<Project[]> {
    const response = await this.call('project.list')
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to list projects')
    }
    return response.result as Project[]
  }

  async create(name: string, force = false): Promise<Project> {
    const response = await this.call('project.create', { name, force })
    ensureOK(response, 'Unable to create project')
    return response.result as Project
  }

  async status(): Promise<Project> {
    const response = await this.call('project.status')
    ensureOK(response, 'Unable to read project status')
    return response.result as Project
  }

  async open(path: string, force = false): Promise<Project> {
    const response = await this.call('project.open', { path, force })
    ensureOK(response, 'Unable to open project')
    return response.result as Project
  }

  async save(): Promise<Project> {
    const response = await this.call('project.save')
    ensureOK(response, 'Unable to save project')
    return response.result as Project
  }

  async saveAs(path: string): Promise<Project> {
    const response = await this.call('project.saveAs', { path })
    ensureOK(response, 'Unable to save project as')
    return response.result as Project
  }

  async close(force = false): Promise<void> {
    const response = await this.call('project.close', { force })
    ensureOK(response, 'Unable to close project')
  }

  async inspect(): Promise<UISnapshot> {
    const response = await this.call('ui.inspect')
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to inspect the project screen')
    }
    return response.result as UISnapshot
  }

  async setName(name: string): Promise<void> {
    const response = await this.call('ui.control', { id: 'project-name', value: name })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to update project name')
    }
  }

  async listConnections(): Promise<ConnectionConfig[]> {
    const response = await this.call('project.connections.list')
    ensureOK(response, 'Unable to list saved connections')
    return (response.result as { connections: ConnectionConfig[] }).connections
  }

  async saveConnection(config: ConnectionConfig): Promise<ConnectionConfig> {
    const response = await this.call('project.connections.save', config)
    ensureOK(response, 'Unable to save connection')
    return response.result as ConnectionConfig
  }

  async deleteConnection(name: string): Promise<void> {
    const response = await this.call('project.connections.delete', { name })
    ensureOK(response, 'Unable to delete connection')
  }

  async connectConnection(name: string): Promise<DatabaseConnectInfo> {
    const response = await this.call('project.connections.connect', { name })
    ensureOK(response, 'Unable to connect using the saved connection')
    return response.result as DatabaseConnectInfo
  }

  async connectDatabase(dsn: string, mode = 'managed', engine = 'sqlite'): Promise<DatabaseConnectInfo> {
    const response = await this.call('database.connect', { dsn, mode, engine })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to connect to database')
    }
    return response.result as DatabaseConnectInfo
  }

  async listDatabaseEngines(): Promise<DatabaseEngine[]> {
    const response = await this.call('database.engines')
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to list database engines')
    }
    return (response.result as { engines: DatabaseEngine[] }).engines
  }

  async databaseSchema(): Promise<DatabaseSchema> {
    const response = await this.call('database.schema')
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to inspect database schema')
    }
    return response.result as DatabaseSchema
  }

  async listDatabaseRecords(table: string): Promise<DatabaseResultSet> {
    const response = await this.call('database.records.list', { Table: table })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to list database records')
    }
    return response.result as DatabaseResultSet
  }

  // findDatabaseRecord reads at most one row matching column = value and flattens
  // its fields into a plain record map for layout bindings.
  async findDatabaseRecord(
    table: string,
    column: string,
    value: unknown,
  ): Promise<Record<string, unknown> | null> {
    const response = await this.call('database.records.list', {
      Table: table,
      Filters: [{ Column: column, Op: 0, Value: value }],
      Limit: 1,
    })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to read database record')
    }
    const set = response.result as DatabaseResultSet
    const record = set.Records?.[0]
    if (!record) return null
    const data: Record<string, unknown> = {}
    for (const field of record.Fields) {
      data[field.Name] = field.Value
    }
    return data
  }

  async insertDatabaseRecord(table: string, fields: DatabaseField[]): Promise<DatabaseRecord> {
    const response = await this.call('database.records.insert', { table, fields })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to insert database record')
    }
    return response.result as DatabaseRecord
  }

  async updateDatabaseRecord(table: string, key: DatabaseField[], changes: DatabaseField[]): Promise<number> {
    const response = await this.call('database.records.update', { table, key, changes })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to update database record')
    }
    return response.result as number
  }

  async deleteDatabaseRecord(table: string, key: DatabaseField[]): Promise<number> {
    const response = await this.call('database.records.delete', { table, key })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to delete database record')
    }
    return response.result as number
  }

  async runTransaction(ops: DatabaseTxOp[]): Promise<DatabaseTxResult> {
    const response = await this.call('database.transaction', { ops })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to commit database transaction')
    }
    return response.result as DatabaseTxResult
  }

  async runScript(source: string): Promise<ScriptResult> {
    const response = await this.call('script.run', { source })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to run script')
    }
    return response.result as ScriptResult
  }

  async listLayoutComponents(): Promise<LayoutComponents> {
    const response = await this.call('layout.components')
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to list layout components')
    }
    return response.result as LayoutComponents
  }

  async validateLayout(layout: Layout): Promise<LayoutValidation> {
    const response = await this.call('layout.validate', { layout })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to validate layout')
    }
    return response.result as LayoutValidation
  }

  async resolveLayout(
    layout: Layout,
    width: number,
    data: Record<string, unknown> = {},
  ): Promise<LayoutRenderModel> {
    const response = await this.call('layout.resolve', { layout, width, data })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to render layout')
    }
    return response.result as LayoutRenderModel
  }

  async saveLayout(layout: Layout, id = ''): Promise<SavedLayout> {
    const response = await this.call('layout.save', { id, layout })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to save layout')
    }
    return response.result as SavedLayout
  }

  async getLayout(id: string): Promise<SavedLayout> {
    const response = await this.call('layout.get', { id })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to load layout')
    }
    return response.result as SavedLayout
  }

  async listLayouts(): Promise<SavedLayout[]> {
    const response = await this.call('layout.list')
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to list layouts')
    }
    return response.result as SavedLayout[]
  }

  async deleteLayout(id: string): Promise<void> {
    const response = await this.call('layout.delete', { id })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to delete layout')
    }
  }

  private async call(method: string, params?: unknown): Promise<Response> {
    this.sequence += 1
    return await this.transport.call({
      version: 1,
      id: `vue-${this.sequence}`,
      method,
      params,
    })
  }
}
