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
})
