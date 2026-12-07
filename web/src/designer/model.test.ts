import { describe, expect, it } from 'vitest'
import type { LayoutComponentSchema } from '../service'
import {
  clampRect,
  createComponent,
  defaultProps,
  designNode,
  normalizeGrid,
  snapMove,
  snapResize,
  snapValue,
  uniqueComponentId,
} from './model'

const headingSchema: LayoutComponentSchema = {
  type: 'heading',
  label: 'Heading',
  primaryProperty: 'text',
  bindable: true,
  properties: [
    { key: 'text', label: 'Text', type: 'string', required: true, default: 'Heading' },
    { key: 'level', label: 'Level', type: 'integer', default: 2, min: 1, max: 6 },
  ],
}

describe('designer model', () => {
  it('rounds values and normalizes grid steps', () => {
    expect(snapValue(11, 8)).toBe(8)
    expect(snapValue(13, 8)).toBe(16)
    expect(snapValue(5.4, 1)).toBe(5)
    expect(normalizeGrid(0)).toBe(1)
    expect(normalizeGrid(999)).toBe(200)
    expect(normalizeGrid(Number.NaN)).toBe(8)
  })

  it('clamps rects to non-negative positions and a positive size', () => {
    expect(clampRect({ x: -4, y: -9, w: 0, h: -3 })).toEqual({ x: 0, y: 0, w: 1, h: 1 })
    expect(clampRect({ x: 10.4, y: 6.6, w: 20.2, h: 5.8 })).toEqual({ x: 10, y: 7, w: 20, h: 6 })
  })

  it('snaps position without changing size and size without changing position', () => {
    expect(snapMove({ x: 13, y: 5, w: 21, h: 9 }, 8)).toEqual({ x: 16, y: 8, w: 21, h: 9 })
    expect(snapResize({ x: 13, y: 5, w: 21, h: 9 }, 8)).toEqual({ x: 13, y: 5, w: 24, h: 8 })
  })

  it('collects schema defaults', () => {
    expect(defaultProps(headingSchema)).toEqual({ text: 'Heading', level: 2 })
    expect(defaultProps(undefined)).toEqual({})
  })

  it('allocates unique component ids', () => {
    expect(uniqueComponentId('text', [])).toBe('text')
    expect(uniqueComponentId('text', ['text'])).toBe('text-2')
    expect(uniqueComponentId('text', ['text', 'text-2'])).toBe('text-3')
  })

  it('creates a component with defaults and a design render node', () => {
    const component = createComponent('heading', headingSchema, { x: 24, y: 20, w: 320, h: 44 }, [])
    expect(component.id).toBe('heading')
    expect(component.props).toEqual({ text: 'Heading', level: 2 })

    const node = designNode({ ...component, props: { ...component.props, text: 'Hello' } }, headingSchema)
    expect(node.props.text).toBe('Hello')
    expect(node.visible).toBe(true)
    expect(node.bound).toBe(false)
  })
})
