import { describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import LayoutDesigner from './LayoutDesigner.vue'
import { ProjectService, type Layout, type Request, type Response } from '../service'

const schemas = {
  version: 1,
  components: [
    {
      type: 'heading',
      label: 'Heading',
      primaryProperty: 'text',
      bindable: true,
      properties: [{ key: 'text', label: 'Text', type: 'string', default: 'Heading' }],
    },
    {
      type: 'text',
      label: 'Text',
      properties: [{ key: 'text', label: 'Text', type: 'string', default: '' }],
    },
  ],
}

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

describe('LayoutDesigner', () => {
  it('adds a component from the palette and undoes it', async () => {
    const { service } = fakeService((request) => {
      if (request.method === 'layout.components') return schemas
      if (request.method === 'layout.list') return []
      throw new Error(`unexpected method ${request.method}`)
    })

    const wrapper = mount(LayoutDesigner, { props: { service } })
    await flushPromises()

    await wrapper.find('[data-control="designer-palette-heading"]').trigger('click')
    await nextTick()
    expect(wrapper.find('[data-design-node="heading"]').exists()).toBe(true)

    await wrapper.find('[data-control="designer-undo"]').trigger('click')
    await nextTick()
    expect(wrapper.find('[data-design-node="heading"]').exists()).toBe(false)
  })

  it('saves the working layout through the shared persistence service', async () => {
    const saved: Layout[] = []
    const { service, requests } = fakeService((request) => {
      if (request.method === 'layout.components') return schemas
      if (request.method === 'layout.list') return []
      if (request.method === 'layout.save') {
        const params = request.params as { id: string; layout: Layout }
        saved.push(params.layout)
        return { id: 'l1', name: params.layout.name, layout: params.layout }
      }
      throw new Error(`unexpected method ${request.method}`)
    })

    const wrapper = mount(LayoutDesigner, { props: { service } })
    await flushPromises()
    await wrapper.find('[data-control="designer-palette-text"]').trigger('click')
    await nextTick()

    await wrapper.find('[data-control="designer-save"]').trigger('click')
    await flushPromises()

    expect(requests.some((request) => request.method === 'layout.save')).toBe(true)
    expect(saved[0].components).toHaveLength(1)
    expect(wrapper.find('[data-control="designer-status"]').text()).toContain('Saved as l1')
  })

  it('renders a preview through layout.resolve', async () => {
    const { service, requests } = fakeService((request) => {
      if (request.method === 'layout.components') return schemas
      if (request.method === 'layout.list') return []
      if (request.method === 'layout.validate') return { valid: true, issues: [] }
      if (request.method === 'layout.resolve') {
        return {
          version: 1,
          breakpoint: 'desktop',
          width: 1024,
          nodes: [
            {
              id: 'heading',
              type: 'heading',
              props: { text: 'Preview title' },
              rect: { x: 0, y: 0, w: 320, h: 44 },
              visible: true,
              bound: false,
            },
          ],
        }
      }
      throw new Error(`unexpected method ${request.method}`)
    })

    const wrapper = mount(LayoutDesigner, { props: { service } })
    await flushPromises()
    await wrapper.find('[data-control="designer-preview-toggle"]').trigger('click')
    await flushPromises()

    expect(requests.some((request) => request.method === 'layout.validate')).toBe(true)
    expect(requests.some((request) => request.method === 'layout.resolve')).toBe(true)
    expect(wrapper.find('[data-control="designer-preview-stage"]').text()).toContain('Preview title')
    expect(wrapper.find('[data-control="designer-canvas"]').exists()).toBe(false)
  })
})
