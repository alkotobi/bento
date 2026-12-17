import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import type { LayoutComponentSchema } from '../service'
import { DesignerStore, emptyLayout } from '../designer/store'
import DesignerCanvas from './DesignerCanvas.vue'

const schemas: LayoutComponentSchema[] = [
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
]

function setup() {
  const store = new DesignerStore(emptyLayout(), 8)
  const wrapper = mount(DesignerCanvas, { props: { store, schemas, width: 720 } })
  return { store, wrapper }
}

function drop(wrapper: ReturnType<typeof mount>, type: string, x: number, y: number) {
  const event = new Event('drop', { bubbles: true, cancelable: true })
  Object.defineProperty(event, 'dataTransfer', { value: { getData: () => type } })
  Object.defineProperty(event, 'clientX', { value: x })
  Object.defineProperty(event, 'clientY', { value: y })
  wrapper.find('[data-control="designer-canvas"]').element.dispatchEvent(event)
}

describe('DesignerCanvas', () => {
  it('adds a snapped component when a palette item is dropped', async () => {
    const { store, wrapper } = setup()
    drop(wrapper, 'heading', 40, 24)
    await nextTick()

    expect(store.state.layout.components).toHaveLength(1)
    expect(store.state.layout.components[0].rect).toEqual({ x: 40, y: 24, w: 320, h: 48 })
    expect(wrapper.find('[data-design-node="heading"]').exists()).toBe(true)
  })

  it('labels every node and marks blank components with a placeholder', async () => {
    const { store, wrapper } = setup()
    const blank = store.addComponent('text', schemas[1], { x: 16, y: 16 })
    const filled = store.addComponent('heading', schemas[0], { x: 16, y: 96 })
    await nextTick()

    const blankNode = wrapper.find(`[data-design-node="${blank.id}"]`)
    expect(blankNode.find('.designer-node-tag').text()).toBe('Text')
    expect(blankNode.find('.designer-node-placeholder').text()).toBe('Text')

    const filledNode = wrapper.find(`[data-design-node="${filled.id}"]`)
    expect(filledNode.find('.designer-node-tag').text()).toBe('Heading')
    expect(filledNode.find('.designer-node-placeholder').exists()).toBe(false)
  })

  it('selects a component on pointer down', async () => {
    const { store, wrapper } = setup()
    const component = store.addComponent('text', schemas[1], { x: 16, y: 16 })
    await nextTick()

    wrapper
      .find(`[data-design-node="${component.id}"]`)
      .element.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true, clientX: 16, clientY: 16, button: 0 }))
    await nextTick()

    expect(store.state.selectedId).toBe(component.id)
  })

  it('moves a component with pointer drags and commits one history entry', async () => {
    const { store, wrapper } = setup()
    const component = store.addComponent('text', schemas[1], { x: 40, y: 24 })
    await nextTick()

    wrapper
      .find(`[data-design-node="${component.id}"]`)
      .element.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true, clientX: 40, clientY: 24, button: 0 }))
    window.dispatchEvent(new MouseEvent('pointermove', { clientX: 80, clientY: 56 }))
    await nextTick()
    window.dispatchEvent(new MouseEvent('pointerup'))
    await nextTick()

    expect(store.state.layout.components[0].rect.x).toBe(80)
    expect(store.state.layout.components[0].rect.y).toBe(56)

    store.undo()
    expect(store.state.layout.components[0].rect.x).toBe(40)
  })

  it('resizes from the selected handle', async () => {
    const { store, wrapper } = setup()
    const component = store.addComponent('text', schemas[1], { x: 16, y: 16 })
    store.select(component.id)
    await nextTick()

    wrapper
      .find('[data-control="designer-resize"]')
      .element.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true, clientX: 100, clientY: 100, button: 0 }))
    window.dispatchEvent(new MouseEvent('pointermove', { clientX: 148, clientY: 124 }))
    await nextTick()
    window.dispatchEvent(new MouseEvent('pointerup'))
    await nextTick()

    expect(store.state.layout.components[0].rect).toMatchObject({ w: 368, h: 56 })
  })
})
