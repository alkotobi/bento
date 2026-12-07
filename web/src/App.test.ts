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
          return { version: 1, id: req.id, ok: true, result: { engine: 'sqlite', dsn: ':memory:', mode: 'managed' } }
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
