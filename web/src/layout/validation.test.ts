import { describe, expect, it } from 'vitest'
import type { LayoutRenderNode } from '../service'
import { rulesFromProps, validateFields, validateValue, valuesEqual } from './validation'

function fieldNode(field: string, props: Record<string, unknown> = {}, visible = true): LayoutRenderNode {
  return {
    id: field,
    type: 'field',
    rect: { x: 0, y: 0, w: 200, h: 32 },
    visible,
    bound: false,
    props: { field, ...props },
  }
}

describe('validation rules', () => {
  it('requires a value unless empty fields are allowed', () => {
    const rules = rulesFromProps({ required: true })
    expect(validateValue(rules, '')).toBe('This field is required')
    expect(validateValue(rules, 'Ada')).toBeNull()
    expect(validateValue(rulesFromProps({}), '')).toBeNull()
  })

  it('enforces length and pattern rules on text', () => {
    const rules = rulesFromProps({ minLength: 3, maxLength: 5, pattern: '^[a-z]+$' })
    expect(validateValue(rules, 'ab')).toContain('at least 3')
    expect(validateValue(rules, 'abcdef')).toContain('at most 5')
    expect(validateValue(rules, 'Abc')).toContain('format')
    expect(validateValue(rules, 'abc')).toBeNull()
  })

  it('enforces numeric bounds', () => {
    const rules = rulesFromProps({ inputType: 'number', min: 2, max: 4 })
    expect(validateValue(rules, 1)).toContain('at least 2')
    expect(validateValue(rules, 5)).toContain('at most 4')
    expect(validateValue(rules, 3)).toBeNull()
    expect(validateValue(rules, 'nope')).toBe('Enter a valid number')
  })

  it('treats a required checkbox as must-be-checked', () => {
    const rules = rulesFromProps({ inputType: 'checkbox', required: true })
    expect(validateValue(rules, false)).toBe('This field is required')
    expect(validateValue(rules, true)).toBeNull()
  })

  it('validates visible field nodes and skips hidden ones', () => {
    const nodes = [
      fieldNode('email', { required: true }),
      fieldNode('hidden', { required: true }, false),
      { ...fieldNode('name'), type: 'text', props: { text: 'x' } },
    ]
    expect(validateFields(nodes, {})).toEqual({ email: 'This field is required' })
    expect(validateFields(nodes, { email: 'a@b.c' })).toEqual({})
  })

  it('compares value maps for dirty tracking', () => {
    expect(valuesEqual({ a: 1, b: 'x' }, { a: 1, b: 'x' })).toBe(true)
    expect(valuesEqual({ a: 1 }, { a: 2 })).toBe(false)
    expect(valuesEqual({ a: 1 }, { a: 1, b: undefined })).toBe(true)
    expect(valuesEqual({ list: [1, 2] }, { list: [1, 2] })).toBe(true)
  })
})
