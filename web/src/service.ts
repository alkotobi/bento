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

  async create(name: string): Promise<Project> {
    const response = await this.call('project.create', { name })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to create project')
    }
    return response.result as Project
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

  async connectDatabase(dsn: string, mode = 'managed'): Promise<unknown> {
    const response = await this.call('database.connect', { dsn, mode })
    if (!response.ok) {
      throw new Error(response.error ?? 'Unable to connect to database')
    }
    return response.result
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
