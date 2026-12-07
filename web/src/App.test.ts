import { mount, flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import App from './App.vue'
import type { Transport } from './service'

describe('project shell', () => {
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
})
