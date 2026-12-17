import { describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { ProjectService, type Request, type Response } from '../service'
import LayoutRuntime from './LayoutRuntime.vue'

type Handler = (request: Request) => unknown

function fakeService(handler: Handler): { service: ProjectService; requests: Request[] } {
  const requests: Request[] = []
  const transport = {
    call: async (request: Request): Promise<Response> => {
      requests.push(request)
      return { version: 1, id: request.id, ok: true, result: handler(request) }
    },
  }
  return { service: new ProjectService(transport), requests }
}

function params(request: Request): Record<string, unknown> {
  return (request.params ?? {}) as Record<string, unknown>
}

describe('LayoutRuntime', () => {
  it('loads a saved layout with record data and follows navigation actions', async () => {
    const { service, requests } = fakeService((request) => {
      if (request.method === 'layout.get') {
        const id = String(params(request).id)
        return {
          id,
          name: id,
          layout:
            id === 'person'
              ? {
                  version: 2,
                  actions: { edit: { type: 'navigate', layout: 'person-edit' } },
                  components: [
                    {
                      id: 'edit',
                      type: 'button',
                      rect: { x: 0, y: 0, w: 80, h: 32 },
                      props: { label: 'Edit' },
                      actionId: 'edit',
                    },
                  ],
                }
              : { version: 2, components: [] },
        }
      }
      if (request.method === 'database.records.list') {
        expect(params(request)).toMatchObject({
          Filters: [{ Column: 'id', Op: 0, Value: '7' }],
          Limit: 1,
        })
        return { Columns: [], Records: [{ Fields: [{ Name: 'name', Value: 'Ada' }] }] }
      }
      if (request.method === 'layout.resolve') {
        const layout = params(request).layout as { actions?: unknown; components: Record<string, unknown>[] }
        return {
          version: 2,
          breakpoint: 'desktop',
          width: 1024,
          actions: layout.actions,
          nodes: layout.components.map((component) => ({
            ...component,
            visible: true,
            bound: false,
          })),
        }
      }
      throw new Error(`unexpected method ${request.method}`)
    })

    const wrapper = mount(LayoutRuntime, {
      props: { service, layoutId: 'person', table: 'people', recordId: '7' },
    })
    await flushPromises()

    expect(wrapper.find('[data-control="runtime-stage"]').exists()).toBe(true)
    expect(wrapper.find('button').text()).toBe('Edit')

    await wrapper.find('button').trigger('click')
    await flushPromises()

    const loaded = requests
      .filter((request) => request.method === 'layout.get')
      .map((request) => params(request).id)
    expect(loaded).toContain('person-edit')
    expect(wrapper.find('[data-control="runtime-notice"]').text()).toContain('person-edit')
  })

  it('validates fields, tracks dirty state, and supports save and cancel', async () => {
    const updates: Record<string, unknown>[] = []
    const { service } = fakeService((request) => {
      if (request.method === 'layout.get') {
        return {
          id: 'person-edit',
          name: 'Person edit',
          layout: {
            version: 3,
            actions: {
              save: { type: 'form.save', table: 'people' },
              cancel: { type: 'form.cancel' },
            },
            components: [
              {
                id: 'name',
                type: 'field',
                rect: { x: 0, y: 0, w: 200, h: 32 },
                props: { field: 'name', label: 'Name', required: true },
              },
              { id: 'save', type: 'button', rect: { x: 0, y: 40, w: 80, h: 32 }, props: { label: 'Save' }, actionId: 'save' },
              { id: 'cancel', type: 'button', rect: { x: 0, y: 80, w: 80, h: 32 }, props: { label: 'Cancel' }, actionId: 'cancel' },
            ],
          },
        }
      }
      if (request.method === 'database.records.list') {
        return { Columns: [], Records: [{ Fields: [{ Name: 'id', Value: 7 }, { Name: 'name', Value: 'Ada' }] }] }
      }
      if (request.method === 'database.records.update') {
        updates.push(params(request))
        return 1
      }
      if (request.method === 'layout.resolve') {
        const layout = params(request).layout as { actions?: unknown; components: Record<string, unknown>[] }
        return {
          version: 3,
          breakpoint: 'desktop',
          width: 1024,
          actions: layout.actions,
          nodes: layout.components.map((component) => ({ ...component, visible: true, bound: false })),
        }
      }
      throw new Error(`unexpected method ${request.method}`)
    })

    const wrapper = mount(LayoutRuntime, {
      props: { service, layoutId: 'person-edit', table: 'people', recordId: '7' },
    })
    await flushPromises()

    const save = wrapper.find('[data-action-id="save"]')
    expect(save.attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-control="runtime-dirty"]').exists()).toBe(false)

    const input = wrapper.find('[data-control="layout-field-input"]')
    await input.setValue('')
    await flushPromises()
    expect(wrapper.find('[data-control="runtime-dirty"]').exists()).toBe(true)
    expect(save.attributes('disabled')).toBeUndefined()

    await save.trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-control="runtime-error"]').text()).toContain('highlighted')
    expect(wrapper.find('[data-control="layout-field-error"]').text()).toContain('required')
    expect(updates).toHaveLength(0)

    await input.setValue('Grace')
    await save.trigger('click')
    await flushPromises()
    expect(updates).toHaveLength(1)
    expect(updates[0]).toMatchObject({
      table: 'people',
      key: [{ Name: 'id', Value: '7' }],
      changes: [{ Name: 'name', Value: 'Grace' }],
    })

    await wrapper.find('[data-control="layout-field-input"]').setValue('Changed')
    await wrapper.find('[data-action-id="cancel"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-control="runtime-dirty"]').exists()).toBe(false)
    expect(wrapper.find('[data-control="runtime-notice"]').text()).toContain('discarded')
  })
})
