import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import type { LayoutComponentSchema } from '../service'
import { DesignerStore, emptyLayout } from '../designer/store'
import PropertyEditor from './PropertyEditor.vue'

const schemas: LayoutComponentSchema[] = [
  {
    type: 'heading',
    label: 'Heading',
    primaryProperty: 'text',
    bindable: true,
    properties: [
      { key: 'text', label: 'Text', type: 'string', default: 'Heading' },
      { key: 'level', label: 'Level', type: 'integer', default: 2, min: 1, max: 6 },
      { key: 'align', label: 'Align', type: 'enum', default: 'left', enum: ['left', 'center', 'right'] },
    ],
  },
  {
    type: 'button',
    label: 'Button',
    primaryProperty: 'label',
    bindable: true,
    properties: [{ key: 'label', label: 'Label', type: 'string', default: 'Button' }],
  },
]

function setup() {
  const store = new DesignerStore(emptyLayout(), 8)
  const component = store.addComponent('heading', schemas[0], { x: 0, y: 0 })
  store.select(component.id)
  const wrapper = mount(PropertyEditor, { props: { store, schemas } })
  return { store, component, wrapper }
}

describe('PropertyEditor', () => {
  it('edits text, clamped numeric, and enum properties', async () => {
    const { store, wrapper } = setup()

    const text = wrapper.find('[data-control="designer-prop-text"]')
    await text.setValue('Hello')
    await text.trigger('change')
    expect(store.state.layout.components[0].props?.text).toBe('Hello')

    const level = wrapper.find('[data-control="designer-prop-level"]')
    await level.setValue('12')
    await level.trigger('change')
    expect(store.state.layout.components[0].props?.level).toBe(6)

    const align = wrapper.find('[data-control="designer-prop-align"]')
    await align.setValue('center')
    expect(store.state.layout.components[0].props?.align).toBe('center')
  })

  it('edits the rect and visibility', async () => {
    const { store, wrapper } = setup()

    const x = wrapper.find('[data-control="designer-rect-x"]')
    await x.setValue('40')
    await x.trigger('change')
    expect(store.state.layout.components[0].rect.x).toBe(40)

    const visible = wrapper.find('[data-control="designer-visible"]')
    await visible.setValue(false)
    expect(store.state.layout.components[0].visible).toBe(false)
  })

  it('configures field and static bindings', async () => {
    const { store, wrapper } = setup()

    await wrapper.find('[data-control="designer-binding-source"]').setValue('field')
    await nextTick()
    expect(store.state.layout.components[0].binding).toEqual({ source: 'field', field: '' })

    const field = wrapper.find('[data-control="designer-binding-field"]')
    await field.setValue('name')
    await field.trigger('change')
    expect(store.state.layout.components[0].binding).toEqual({ source: 'field', field: 'name' })

    await wrapper.find('[data-control="designer-binding-source"]').setValue('static')
    await nextTick()
    const value = wrapper.find('[data-control="designer-binding-value"]')
    await value.setValue('Fallback')
    await value.trigger('change')
    expect(store.state.layout.components[0].binding).toEqual({ source: 'static', value: 'Fallback' })
  })

  it('edits the action registry and a button action reference', async () => {
    const store = new DesignerStore(emptyLayout(), 8)
    const button = store.addComponent('button', schemas[1], { x: 0, y: 0 })
    store.select(button.id)
    const wrapper = mount(PropertyEditor, { props: { store, schemas } })

    const actions = wrapper.find('[data-control="designer-actions"]')
    await actions.setValue(JSON.stringify({ edit: { type: 'navigate', layout: 'person-edit' } }))
    await actions.trigger('change')
    expect(store.state.layout.actions).toEqual({ edit: { type: 'navigate', layout: 'person-edit' } })

    await nextTick()
    const reference = wrapper.find('[data-control="designer-action-id"]')
    await reference.setValue('edit')
    expect(store.state.layout.components[0].actionId).toBe('edit')

    await actions.setValue('{ not json')
    expect(wrapper.find('[data-control="designer-action-error"]').exists()).toBe(true)
    expect(store.state.layout.actions).toEqual({ edit: { type: 'navigate', layout: 'person-edit' } })
  })

  it('deletes the selected component', async () => {
    const { store, wrapper } = setup()
    await wrapper.find('[data-control="designer-delete"]').trigger('click')
    expect(store.state.layout.components).toHaveLength(0)
    expect(wrapper.find('[data-control="designer-no-selection"]').exists()).toBe(true)
  })
})
