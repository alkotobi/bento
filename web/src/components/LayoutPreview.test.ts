import { describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import LayoutPreview from './LayoutPreview.vue'
import { ProjectService, type Request, type Response } from '../service'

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

describe('LayoutPreview', () => {
  it('validates then resolves a layout and renders its model', async () => {
    const { service, requests } = fakeService((request) => {
      if (request.method === 'layout.validate') return { valid: true, issues: [] }
      if (request.method === 'layout.resolve') {
        return {
          version: 1,
          breakpoint: 'desktop',
          width: 1024,
          nodes: [
            {
              id: 'name',
              type: 'text',
              props: { text: 'Ada Lovelace' },
              rect: { x: 0, y: 0, w: 200, h: 24 },
              visible: true,
              bound: true,
              value: 'Ada Lovelace',
            },
          ],
        }
      }
      throw new Error(`unexpected method ${request.method}`)
    })

    const wrapper = mount(LayoutPreview, { props: { service } })
    await wrapper.find('[data-control="layout-form"]').trigger('submit')
    await flushPromises()

    expect(wrapper.find('[data-control="layout-canvas"]').exists()).toBe(true)
    expect(wrapper.find('[data-control="layout-canvas"]').text()).toContain('Ada Lovelace')
    const methods = requests.map((request) => request.method)
    expect(methods).toContain('layout.validate')
    expect(methods).toContain('layout.resolve')
  })

  it('shows validation issues instead of rendering an invalid layout', async () => {
    const { service } = fakeService((request) => {
      if (request.method === 'layout.validate') {
        return {
          valid: false,
          issues: [
            {
              path: 'components[0].type',
              code: 'unknown_component',
              message: 'unknown component type "widget"',
            },
          ],
        }
      }
      throw new Error(`unexpected method ${request.method}`)
    })

    const wrapper = mount(LayoutPreview, { props: { service } })
    await wrapper.find('[data-control="layout-validate"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-control="layout-issues"]').text()).toContain('unknown component')
    expect(wrapper.find('[data-control="layout-canvas"]').exists()).toBe(false)
  })

  it('reports invalid JSON without calling the service', async () => {
    const { service, requests } = fakeService(() => ({ valid: true, issues: [] }))

    const wrapper = mount(LayoutPreview, { props: { service } })
    await wrapper.find('[data-control="layout-json"]').setValue('{ not json')
    await wrapper.find('[data-control="layout-form"]').trigger('submit')
    await flushPromises()

    expect(wrapper.find('[data-control="layout-error"]').text()).toContain('Layout JSON')
    expect(requests).toHaveLength(0)
  })
})
