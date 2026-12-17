import { mount, flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import App from './App.vue'
import type { Transport } from './service'

describe('project shell', () => {
  it('shows one workspace at a time and switches through the side toolbar', async () => {
    const transport: Transport = {
      async call(req) {
        if (req.method === 'project.list') {
          return { version: 1, id: req.id, ok: true, result: [] }
        }
        if (req.method === 'ui.inspect') {
          return { version: 1, id: req.id, ok: true, result: { screen: 'project', controls: [], state: { name: '', projects: [] } } }
        }
        if (req.method === 'layout.components') {
          return { version: 1, id: req.id, ok: true, result: { version: 1, components: [] } }
        }
        if (req.method === 'layout.list') {
          return { version: 1, id: req.id, ok: true, result: [] }
        }
        return { version: 1, id: req.id, ok: true, result: {} }
      },
    }

    const wrapper = mount(App, { props: { transport } })
    await flushPromises()

    expect(wrapper.findAll('[data-control^="nav-"]')).toHaveLength(6)
    expect(wrapper.find('[data-control="project-screen"]').exists()).toBe(true)
    expect(wrapper.find('[data-control="layout-designer"]').exists()).toBe(false)

    await wrapper.find('[data-control="nav-designer"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-control="layout-designer"]').exists()).toBe(true)
    expect(wrapper.find('[data-control="project-screen"]').exists()).toBe(false)

    await wrapper.find('[data-control="nav-projects"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-control="project-screen"]').exists()).toBe(true)
    expect(wrapper.find('[data-control="layout-designer"]').exists()).toBe(false)
  })

  it('lists and creates projects through the typed transport', async () => {
    const calls: string[] = []
    const transport: Transport = {
      async call(req) {
        calls.push(req.method)
        if (req.method === 'ui.inspect') {
          return { version: 1, id: req.id, ok: true, result: { screen: 'project', controls: [], state: { name: '', projects: [] } } }
        }
        if (req.method === 'ui.control') {
          return { version: 1, id: req.id, ok: true, result: { ok: true } }
        }
        if (req.method === 'project.list') {
          return { version: 1, id: req.id, ok: true, result: [] }
        }
        return {
          version: 1,
          id: req.id,
          ok: true,
          result: { ID: 'p1', Name: 'Alpha', CreatedAt: '2026-12-07T00:00:00Z' },
        }
      },
    }

    const wrapper = mount(App, { props: { transport } })
    await flushPromises()
    expect(calls).toContain('project.list')
    expect(wrapper.find('[data-control="project-screen"]').exists()).toBe(true)

    await wrapper.find('[data-control="project-name"]').setValue('Alpha')
    await wrapper.find('[data-control="project-create"]').trigger('submit')
    await flushPromises()

    expect(calls).toContain('project.create')
    expect(wrapper.text()).toContain('Alpha')
  })

  it('connects and browses a SQLite database through the typed transport', async () => {
    const calls: string[] = []
    const transport: Transport = {
      async call(req) {
        calls.push(req.method)
        if (req.method === 'project.list') {
          return { version: 1, id: req.id, ok: true, result: [] }
        }
        if (req.method === 'ui.inspect') {
          return { version: 1, id: req.id, ok: true, result: { screen: 'project', controls: [], state: { name: '', projects: [] } } }
        }
        if (req.method === 'database.connect') {
          return {
            version: 1,
            id: req.id,
            ok: true,
            result: {
              engine: 'sqlite',
              dsn: ':memory:',
              mode: 'managed',
              capabilities: { transactions: true, parameterizedQueries: true, schemaEvolution: true },
            },
          }
        }
        if (req.method === 'database.schema') {
          return {
            version: 1,
            id: req.id,
            ok: true,
            result: { Tables: [{ Name: 'people', Columns: [{ Name: 'id', Type: 'INTEGER', Nullable: false, PrimaryKey: true, Ordinal: 0 }] }] },
          }
        }
        if (req.method === 'database.records.list') {
          return {
            version: 1,
            id: req.id,
            ok: true,
            result: { Columns: [{ Name: 'id', Type: 'INTEGER', Nullable: false, PrimaryKey: true, Ordinal: 0 }], Records: [{ Fields: [{ Name: 'id', Value: 1 }] }] },
          }
        }
        return { version: 1, id: req.id, ok: false, error: 'unexpected method' }
      },
    }

    const wrapper = mount(App, { props: { transport } })
    await flushPromises()
    await wrapper.find('[data-control="nav-database"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-control="database-dsn"]').setValue(':memory:')
    await wrapper.find('[data-control="database-connect"]').trigger('submit')
    await flushPromises()

    expect(calls).toContain('database.connect')
    expect(calls).toContain('database.schema')
    expect(wrapper.text()).toContain('people')

    await wrapper.find('[data-control="database-table-people"]').trigger('click')
    await flushPromises()
    expect(calls).toContain('database.records.list')
  })

  it('creates, edits, and deletes database records through the typed transport', async () => {
    const calls: string[] = []
    const columns = [
      { Name: 'id', Type: 'INTEGER', Nullable: false, PrimaryKey: true, Ordinal: 0 },
      { Name: 'name', Type: 'TEXT', Nullable: false, PrimaryKey: false, Ordinal: 1 },
    ]
    let records: { Fields: { Name: string, Value: unknown }[] }[] = [{ Fields: [{ Name: 'id', Value: 1 }, { Name: 'name', Value: 'Ada' }] }]
    const transport: Transport = {
      async call(req) {
        calls.push(req.method)
        if (req.method === 'project.list') {
          return { version: 1, id: req.id, ok: true, result: [] }
        }
        if (req.method === 'ui.inspect') {
          return { version: 1, id: req.id, ok: true, result: { screen: 'project', controls: [], state: { name: '', projects: [] } } }
        }
        if (req.method === 'database.connect') {
          return {
            version: 1,
            id: req.id,
            ok: true,
            result: { engine: 'sqlite', capabilities: { transactions: true, parameterizedQueries: true, schemaEvolution: true } },
          }
        }
        if (req.method === 'database.schema') {
          return { version: 1, id: req.id, ok: true, result: { Tables: [{ Name: 'people', Columns: columns }] } }
        }
        if (req.method === 'database.records.list') {
          return { version: 1, id: req.id, ok: true, result: { Columns: columns, Records: records } }
        }
        if (req.method === 'database.records.insert') {
          const params = req.params as { fields: { Name: string, Value: unknown }[] }
          records = [...records, { Fields: [{ Name: 'id', Value: 2 }, ...params.fields] }]
          return { version: 1, id: req.id, ok: true, result: records[records.length - 1] }
        }
        if (req.method === 'database.records.update') {
          const params = req.params as { changes: { Name: string, Value: unknown }[] }
          records = records.map((record, index) => index === 0
            ? { Fields: record.Fields.map((field) => params.changes.find((change) => change.Name === field.Name) ?? field) }
            : record)
          return { version: 1, id: req.id, ok: true, result: 1 }
        }
        if (req.method === 'database.records.delete') {
          const params = req.params as { key: { Name: string, Value: unknown }[] }
          records = records.filter((record) => !params.key.every((key) => record.Fields.some((field) => field.Name === key.Name && field.Value === key.Value)))
          return { version: 1, id: req.id, ok: true, result: 1 }
        }
        return { version: 1, id: req.id, ok: false, error: 'unexpected method' }
      },
    }

    const wrapper = mount(App, { props: { transport } })
    await flushPromises()
    await wrapper.find('[data-control="nav-database"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-control="database-connect"]').trigger('submit')
    await flushPromises()
    await wrapper.find('[data-control="database-table-people"]').trigger('click')
    await flushPromises()

    await wrapper.find('[data-control="database-new-name"]').setValue('Grace')
    await wrapper.find('[data-control="database-record-add"]').trigger('submit')
    await flushPromises()
    expect(calls).toContain('database.records.insert')
    expect(wrapper.text()).toContain('Grace')

    await wrapper.find('[data-control="database-record-edit-0"]').trigger('click')
    await wrapper.find('[data-control="database-edit-name"]').setValue('Ada Lovelace')
    await wrapper.find('[data-control="database-record-save-0"]').trigger('click')
    await flushPromises()
    expect(calls).toContain('database.records.update')
    expect(wrapper.text()).toContain('Ada Lovelace')

    await wrapper.find('[data-control="database-record-delete-1"]').trigger('click')
    await flushPromises()
    expect(calls).toContain('database.records.delete')
    expect(wrapper.text()).not.toContain('Grace')
  })

  it('commits queued record edits atomically as one transaction', async () => {
    const calls: string[] = []
    let connectEngine = ''
    const columns = [
      { Name: 'id', Type: 'INTEGER', Nullable: false, PrimaryKey: true, Ordinal: 0 },
      { Name: 'name', Type: 'TEXT', Nullable: false, PrimaryKey: false, Ordinal: 1 },
    ]
    type Field = { Name: string, Value: unknown }
    type Record = { Fields: Field[] }
    let records: Record[] = []
    let nextId = 1
    const transport: Transport = {
      async call(req) {
        calls.push(req.method)
        if (req.method === 'project.list') {
          return { version: 1, id: req.id, ok: true, result: [] }
        }
        if (req.method === 'ui.inspect') {
          return { version: 1, id: req.id, ok: true, result: { screen: 'project', controls: [], state: { name: '', projects: [] } } }
        }
        if (req.method === 'database.engines') {
          return {
            version: 1,
            id: req.id,
            ok: true,
            result: { engines: [{ name: 'sqlite', capabilities: { transactions: true, parameterizedQueries: true, schemaEvolution: true } }] },
          }
        }
        if (req.method === 'database.connect') {
          const params = req.params as { engine: string }
          connectEngine = params.engine
          return {
            version: 1,
            id: req.id,
            ok: true,
            result: { engine: params.engine, capabilities: { transactions: true, parameterizedQueries: true, schemaEvolution: true } },
          }
        }
        if (req.method === 'database.schema') {
          return { version: 1, id: req.id, ok: true, result: { Tables: [{ Name: 'people', Columns: columns }] } }
        }
        if (req.method === 'database.records.list') {
          return { version: 1, id: req.id, ok: true, result: { Columns: columns, Records: records } }
        }
        if (req.method === 'database.transaction') {
          const params = req.params as { ops: { kind: string, fields?: Field[], key?: Field[], changes?: Field[] }[] }
          const results = params.ops.map((op) => {
            const key = op.key ?? []
            const matches = (record: Record) => key.every((k) => record.Fields.some((field) => field.Name === k.Name && field.Value === k.Value))
            if (op.kind === 'insert') {
              const record: Record = { Fields: [{ Name: 'id', Value: nextId++ }, ...(op.fields ?? [])] }
              records = [...records, record]
              return { kind: 'insert', record }
            }
            if (op.kind === 'update') {
              let affected = 0
              records = records.map((record) => {
                if (!matches(record)) return record
                affected += 1
                return { Fields: record.Fields.map((field) => op.changes?.find((change) => change.Name === field.Name) ?? field) }
              })
              return { kind: 'update', affected }
            }
            let affected = 0
            records = records.filter((record) => {
              if (!matches(record)) return true
              affected += 1
              return false
            })
            return { kind: 'delete', affected }
          })
          return { version: 1, id: req.id, ok: true, result: { results } }
        }
        return { version: 1, id: req.id, ok: false, error: 'unexpected method' }
      },
    }

    const wrapper = mount(App, { props: { transport } })
    await flushPromises()
    await wrapper.find('[data-control="nav-database"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-control="database-engine"]').setValue('fake')
    await wrapper.find('[data-control="database-connect"]').trigger('submit')
    await flushPromises()
    expect(connectEngine).toBe('fake')
    await wrapper.find('[data-control="database-table-people"]').trigger('click')
    await flushPromises()

    await wrapper.find('[data-control="database-batch-toggle"]').setValue(true)
    await wrapper.find('[data-control="database-new-name"]').setValue('Grace')
    await wrapper.find('[data-control="database-record-add"]').trigger('submit')
    await flushPromises()
    await wrapper.find('[data-control="database-new-name"]').setValue('Alan')
    await wrapper.find('[data-control="database-record-add"]').trigger('submit')
    await flushPromises()
    expect(calls).not.toContain('database.records.insert')
    expect(wrapper.text()).toContain('2 pending')

    await wrapper.find('[data-control="database-batch-commit"]').trigger('click')
    await flushPromises()
    expect(calls).toContain('database.transaction')
    expect(wrapper.text()).toContain('Grace')
    expect(wrapper.text()).toContain('Alan')
  })

  it('discovers engines and disables batch edits when transactions are unsupported', async () => {
    const columns = [
      { Name: 'id', Type: 'INTEGER', Nullable: false, PrimaryKey: true, Ordinal: 0 },
      { Name: 'name', Type: 'TEXT', Nullable: false, PrimaryKey: false, Ordinal: 1 },
    ]
    const noTransactions = { transactions: false, parameterizedQueries: true, schemaEvolution: false }
    const transport: Transport = {
      async call(req) {
        if (req.method === 'project.list') {
          return { version: 1, id: req.id, ok: true, result: [] }
        }
        if (req.method === 'ui.inspect') {
          return { version: 1, id: req.id, ok: true, result: { screen: 'project', controls: [], state: { name: '', projects: [] } } }
        }
        if (req.method === 'database.engines') {
          return {
            version: 1,
            id: req.id,
            ok: true,
            result: { engines: [{ name: 'fake', capabilities: noTransactions }, { name: 'sqlite', capabilities: { transactions: true, parameterizedQueries: true, schemaEvolution: true } }] },
          }
        }
        if (req.method === 'database.connect') {
          return { version: 1, id: req.id, ok: true, result: { engine: 'fake', capabilities: noTransactions } }
        }
        if (req.method === 'database.schema') {
          return { version: 1, id: req.id, ok: true, result: { Tables: [{ Name: 'people', Columns: columns }] } }
        }
        if (req.method === 'database.records.list') {
          return { version: 1, id: req.id, ok: true, result: { Columns: columns, Records: [{ Fields: [{ Name: 'id', Value: 1 }, { Name: 'name', Value: 'Ada' }] }] } }
        }
        return { version: 1, id: req.id, ok: false, error: 'unexpected method' }
      },
    }

    const wrapper = mount(App, { props: { transport } })
    await flushPromises()
    await wrapper.find('[data-control="nav-database"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('#database-engine-options option')).toHaveLength(2)

    await wrapper.find('[data-control="database-engine"]').setValue('fake')
    await wrapper.find('[data-control="database-connect"]').trigger('submit')
    await flushPromises()
    await wrapper.find('[data-control="database-table-people"]').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('Transactions: unsupported')
    expect((wrapper.find('[data-control="database-batch-toggle"]').element as HTMLInputElement).disabled).toBe(true)
    expect((wrapper.find('[data-control="database-batch-commit"]').element as HTMLButtonElement).disabled).toBe(true)
  })

  it('runs a script through the shared script.run service', async () => {
    const calls: string[] = []
    let receivedSource = ''
    const transport: Transport = {
      async call(req) {
        calls.push(req.method)
        if (req.method === 'project.list') {
          return { version: 1, id: req.id, ok: true, result: [] }
        }
        if (req.method === 'ui.inspect') {
          return { version: 1, id: req.id, ok: true, result: { screen: 'project', controls: [], state: { name: '', projects: [] } } }
        }
        if (req.method === 'script.run') {
          receivedSource = (req.params as { source: string }).source
          return { version: 1, id: req.id, ok: true, result: { value: { pong: true }, logs: ['hello'] } }
        }
        return { version: 1, id: req.id, ok: false, error: 'unexpected method' }
      },
    }

    const wrapper = mount(App, { props: { transport } })
    await flushPromises()
    await wrapper.find('[data-control="nav-script"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-control="script-source"]').setValue('bento.ping()')
    await wrapper.find('[data-control="script-run-form"]').trigger('submit')
    await flushPromises()

    expect(calls).toContain('script.run')
    expect(receivedSource).toBe('bento.ping()')
    expect(wrapper.find('[data-control="script-value"]').text()).toContain('pong')
    expect(wrapper.find('[data-control="script-logs"]').text()).toContain('hello')
  })

  it('reports script failures with the service message', async () => {
    const transport: Transport = {
      async call(req) {
        if (req.method === 'project.list') {
          return { version: 1, id: req.id, ok: true, result: [] }
        }
        if (req.method === 'ui.inspect') {
          return { version: 1, id: req.id, ok: true, result: { screen: 'project', controls: [], state: { name: '', projects: [] } } }
        }
        if (req.method === 'script.run') {
          return { version: 1, id: req.id, ok: false, error: 'no database connection', code: 'invalid_request' }
        }
        return { version: 1, id: req.id, ok: false, error: 'unexpected method' }
      },
    }

    const wrapper = mount(App, { props: { transport } })
    await flushPromises()
    await wrapper.find('[data-control="nav-script"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-control="script-run-form"]').trigger('submit')
    await flushPromises()

    expect(wrapper.find('[data-control="script-error"]').text()).toContain('no database connection')
  })

  it('does not overwrite the project name while the input is focused', async () => {
    vi.useFakeTimers()
    let name = 'Old'
    const transport: Transport = {
      async call(req) {
        if (req.method === 'project.list') {
          return { version: 1, id: req.id, ok: true, result: [] }
        }
        if (req.method === 'ui.control') {
          const params = req.params as { value: string }
          name = params.value
          return { version: 1, id: req.id, ok: true, result: { ok: true } }
        }
        if (req.method === 'ui.inspect') {
          return { version: 1, id: req.id, ok: true, result: { screen: 'project', controls: [], state: { name, projects: [] } } }
        }
        return { version: 1, id: req.id, ok: true, result: {} }
      },
    }
    const wrapper = mount(App, { props: { transport } })
    await flushPromises()
    const input = wrapper.find('[data-control="project-name"]')
    await input.setValue('Typing')
    await input.trigger('focus')
    await vi.advanceTimersByTimeAsync(750)
    await flushPromises()
    expect((input.element as HTMLInputElement).value).toBe('Typing')
    vi.useRealTimers()
  })

  it('opens, saves, saves-as, and closes a project with dirty-change prompts', async () => {
    const calls: { method: string, params: unknown }[] = []
    let listed: Record<string, unknown>[] = []
    const ok = (req: { id: string }, result: unknown) => ({ version: 1, id: req.id, ok: true, result })
    const saveTouched = { version: 1, id: '', ok: false, error: 'active project has unsaved changes', code: 'unsaved_changes' }
    const transport: Transport = {
      async call(req) {
        calls.push({ method: req.method, params: req.params })
        const params = (req.params ?? {}) as { path?: string, force?: boolean }
        if (req.method === 'project.list') {
          return ok(req, listed)
        }
        if (req.method === 'ui.inspect') {
          return ok(req, { screen: 'project', controls: [], state: { name: '', projects: [] } })
        }
        if (req.method === 'project.open') {
          if (!params.force) {
            return { ...saveTouched, id: req.id }
          }
          listed = [{ ID: 'p1', Name: 'Demo', CreatedAt: '2026-12-08T00:00:00Z', Path: params.path, FormatVersion: 1, Dirty: false, Layouts: 0, Assets: 0 }]
          return ok(req, listed[0])
        }
        if (req.method === 'project.save') {
          return ok(req, listed[0] ?? { ID: 'p1', Name: 'Demo' })
        }
        if (req.method === 'project.saveAs') {
          listed = [{ ...(listed[0] ?? { ID: 'p1', Name: 'Demo' }), Path: params.path }]
          return ok(req, listed[0])
        }
        if (req.method === 'project.close') {
          if (!params.force) {
            return { ...saveTouched, id: req.id }
          }
          listed = []
          return ok(req, { closed: true })
        }
        return ok(req, {})
      },
    }

    const confirm = vi.fn(() => true)
    vi.stubGlobal('confirm', confirm)
    const wrapper = mount(App, { props: { transport } })
    await flushPromises()

    await wrapper.find('[data-control="project-open-path"]').setValue('/tmp/demo.bento')
    await wrapper.find('[data-control="project-open-form"]').trigger('submit')
    await flushPromises()
    const opens = calls.filter((call) => call.method === 'project.open')
    expect(opens).toHaveLength(2)
    expect((opens[1].params as { force: boolean }).force).toBe(true)
    expect(wrapper.text()).toContain('Demo')
    expect(wrapper.find('[data-control="project-notice"]').text()).toContain('Opened')

    await wrapper.find('[data-control="project-save"]').trigger('click')
    await flushPromises()
    expect(calls.some((call) => call.method === 'project.save')).toBe(true)

    await wrapper.find('[data-control="project-save-as-path"]').setValue('/tmp/copy.bento')
    await wrapper.find('[data-control="project-save-as-form"]').trigger('submit')
    await flushPromises()
    expect(calls.some((call) => call.method === 'project.saveAs')).toBe(true)

    await wrapper.find('[data-control="project-close"]').trigger('click')
    await flushPromises()
    const closes = calls.filter((call) => call.method === 'project.close')
    expect(closes).toHaveLength(2)
    expect((closes[1].params as { force: boolean }).force).toBe(true)

    vi.unstubAllGlobals()
  })

  it('connects to a saved connection by dsnRef without sending the DSN', async () => {
    const calls: string[] = []
    let savedConnection: Record<string, unknown> | null = null
    let connectedName = ''
    const capabilities = { transactions: true, parameterizedQueries: true, schemaEvolution: true }
    const ok = (req: { id: string }, result: unknown) => ({ version: 1, id: req.id, ok: true, result })
    const transport: Transport = {
      async call(req) {
        calls.push(req.method)
        if (req.method === 'project.list') {
          return ok(req, [])
        }
        if (req.method === 'ui.inspect') {
          return ok(req, { screen: 'project', controls: [], state: { name: '', projects: [] } })
        }
        if (req.method === 'database.engines') {
          return ok(req, { engines: [{ name: 'sqlite', capabilities }] })
        }
        if (req.method === 'project.connections.list') {
          return ok(req, { connections: savedConnection ? [savedConnection] : [] })
        }
        if (req.method === 'project.connections.save') {
          const params = req.params as { name: string, engine: string, mode: string, dsnRef: string }
          savedConnection = { name: params.name, engine: params.engine, mode: params.mode, dsnRef: params.dsnRef }
          return ok(req, savedConnection)
        }
        if (req.method === 'project.connections.connect') {
          connectedName = (req.params as { name: string }).name
          return ok(req, { engine: 'sqlite', connection: connectedName, mode: 'managed', capabilities })
        }
        if (req.method === 'database.schema') {
          return ok(req, { Tables: [{ Name: 'people', Columns: [{ Name: 'id', Type: 'INTEGER', Nullable: false, PrimaryKey: true, Ordinal: 0 }] }] })
        }
        return ok(req, {})
      },
    }

    const wrapper = mount(App, { props: { transport } })
    await flushPromises()

    await wrapper.find('[data-control="nav-database"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-control="connection-name"]').setValue('local')
    await wrapper.find('[data-control="connection-dsn-ref"]').setValue('local-ref')
    await wrapper.find('[data-control="connection-save"]').trigger('submit')
    await flushPromises()
    expect(calls).toContain('project.connections.save')
    expect(JSON.stringify(savedConnection)).not.toContain('dsn"')

    await wrapper.find('[data-control="connection-connect-local"]').trigger('click')
    await flushPromises()
    expect(connectedName).toBe('local')
    expect(calls).toContain('project.connections.connect')
    expect(calls).toContain('database.schema')
    expect(wrapper.text()).toContain('people')
  })
})
