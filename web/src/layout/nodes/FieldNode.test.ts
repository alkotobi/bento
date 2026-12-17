import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import type { LayoutRenderNode } from '../../service'
import { layoutRuntimeKey, type LayoutRuntimeContext } from '../runtime'
import FieldNode from './FieldNode.vue'

function node(props: Record<string, unknown>): LayoutRenderNode {
  return { id: 'f1', type: 'field', rect: { x: 0, y: 0, w: 200, h: 32 }, visible: true, bound: false, props }
}

function setup(
  initial: Record<string, unknown>,
  props: Record<string, unknown>,
  extra: Partial<LayoutRuntimeContext> = {},
) {
  const values = reactive<Record<string, unknown>>({ ...initial })
  const setValue = vi.fn((field: string, value: unknown) => {
    values[field] = value
  })
  const context: LayoutRuntimeContext = {
    getValue: (field) => values[field],
    setValue,
    runAction: vi.fn(),
    ...extra,
  }
  const wrapper = mount(FieldNode, {
    props: { node: node(props) },
    global: { provide: { [layoutRuntimeKey as symbol]: context } },
  })
  return { wrapper, values, setValue }
}

describe('FieldNode', () => {
  it('shows a bound value and writes text edits back to the runtime', async () => {
    const { wrapper, setValue } = setup({ name: 'Ada' }, { field: 'name', label: 'Name' })
    const input = wrapper.find('[data-control="layout-field-input"]')
    expect((input.element as HTMLInputElement).value).toBe('Ada')
    await input.setValue('Grace')
    expect(setValue).toHaveBeenCalledWith('name', 'Grace')
  })

  it('parses number and checkbox values', async () => {
    const { wrapper, setValue } = setup({ age: 36 }, { field: 'age', inputType: 'number' })
    await wrapper.find('[data-control="layout-field-input"]').setValue('41')
    expect(setValue).toHaveBeenCalledWith('age', 41)

    const check = setup({ active: true }, { field: 'active', inputType: 'checkbox' })
    const checkbox = check.wrapper.find('[data-control="layout-field-input"]')
    expect((checkbox.element as HTMLInputElement).checked).toBe(true)
    await checkbox.setValue(false)
    expect(check.setValue).toHaveBeenCalledWith('active', false)
  })

  it('renders a select from comma separated options', () => {
    const { wrapper } = setup({ status: 'new' }, { field: 'status', inputType: 'select', options: 'new, open ,done' })
    const options = wrapper.findAll('option').map((option) => option.text())
    expect(options).toEqual(['', 'new', 'open', 'done'])
  })

  it('loads relationship options and stores the related key', async () => {
    const loadRelation = vi.fn(async () => [
      { value: 1, label: 'Ada' },
      { value: 2, label: 'Grace' },
    ])
    const { wrapper, setValue } = setup(
      { owner: 1 },
      {
        field: 'owner',
        inputType: 'relation',
        relationTable: 'people',
        relationValue: 'id',
        relationLabel: 'name',
      },
      { loadRelation },
    )
    await flushPromises()

    expect(loadRelation).toHaveBeenCalledWith('people', 'id', 'name')
    const options = wrapper.findAll('option').map((option) => option.text())
    expect(options).toEqual(['', 'Ada', 'Grace'])

    await wrapper.find('[data-control="layout-field-input"]').setValue('2')
    expect(setValue).toHaveBeenCalledWith('owner', 2)
  })

  it('shows the runtime validation error for the field', () => {
    const { wrapper } = setup(
      { email: '' },
      { field: 'email' },
      { getError: (field) => (field === 'email' ? 'This field is required' : '') },
    )
    expect(wrapper.find('[data-control="layout-field-error"]').text()).toContain('required')
  })

  it('is read-only without a runtime', () => {
    const wrapper = mount(FieldNode, { props: { node: node({ field: 'name', label: 'Name' }) } })
    expect(wrapper.find('[data-control="layout-field-input"]').attributes('disabled')).toBeDefined()
  })
})
