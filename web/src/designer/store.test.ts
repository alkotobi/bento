import { describe, expect, it } from 'vitest'
import type { LayoutComponentSchema } from '../service'
import { DesignerStore, emptyLayout } from './store'

const headingSchema: LayoutComponentSchema = {
  type: 'heading',
  label: 'Heading',
  primaryProperty: 'text',
  bindable: true,
  properties: [
    { key: 'text', label: 'Text', type: 'string', default: 'Heading' },
    { key: 'level', label: 'Level', type: 'integer', default: 2 },
  ],
}

function store(): DesignerStore {
  return new DesignerStore(emptyLayout(), 8)
}

describe('DesignerStore', () => {
  it('adds a snapped component with schema defaults and selects it', () => {
    const designer = store()
    const added = designer.addComponent('heading', headingSchema, { x: 5, y: 5 })

    expect(added.rect).toEqual({ x: 8, y: 8, w: 320, h: 48 })
    expect(added.props).toEqual({ text: 'Heading', level: 2 })
    expect(designer.state.selectedId).toBe(added.id)
    expect(designer.state.layout.components).toHaveLength(1)
    expect(designer.canUndo).toBe(true)
  })

  it('allocates unique ids for repeated additions', () => {
    const designer = store()
    designer.addComponent('text', undefined, { x: 0, y: 0 })
    const second = designer.addComponent('text', undefined, { x: 0, y: 40 })
    expect(second.id).toBe('text-2')
  })

  it('leaves rects unsnapped when snapping is disabled', () => {
    const designer = store()
    designer.setSnap(false)
    const added = designer.addComponent('text', undefined, { x: 5, y: 7 })
    expect(added.rect.x).toBe(5)
    expect(added.rect.y).toBe(7)
  })

  it('records one history entry per gesture and undoes the whole drag', () => {
    const designer = store()
    const added = designer.addComponent('heading', headingSchema, { x: 0, y: 0 })
    const origin = { ...added.rect }

    designer.beginGesture()
    designer.dragRect(added.id, { ...origin, x: 30, y: 10 }, 'move')
    designer.dragRect(added.id, { ...origin, x: 70, y: 40 }, 'move')
    designer.endGesture()

    expect(designer.state.layout.components[0].rect).toEqual({ ...origin, x: 72, y: 40 })

    designer.undo()
    expect(designer.state.layout.components[0].rect).toEqual(origin)
    expect(designer.canUndo).toBe(true)

    designer.redo()
    expect(designer.state.layout.components[0].rect).toEqual({ ...origin, x: 72, y: 40 })
  })

  it('commits rect edits and redo/undo discrete changes', () => {
    const designer = store()
    const added = designer.addComponent('text', undefined, { x: 0, y: 0 })
    designer.setRect(added.id, { x: 16, y: 24, w: 200, h: 32 }, 'all')
    expect(designer.state.layout.components[0].rect).toEqual({ x: 16, y: 24, w: 200, h: 32 })

    designer.undo()
    expect(designer.state.layout.components[0].rect.x).toBe(0)
    designer.redo()
    expect(designer.state.layout.components[0].rect.x).toBe(16)
  })

  it('edits properties, bindings, and visibility as undoable changes', () => {
    const designer = store()
    const added = designer.addComponent('heading', headingSchema, { x: 0, y: 0 })

    designer.updateProp(added.id, 'text', 'Hello')
    expect(designer.state.layout.components[0].props?.text).toBe('Hello')

    designer.setBinding(added.id, { source: 'field', field: 'name' })
    expect(designer.state.layout.components[0].binding).toEqual({ source: 'field', field: 'name' })

    designer.setVisible(added.id, false)
    expect(designer.state.layout.components[0].visible).toBe(false)

    designer.setVisible(added.id, true)
    expect(designer.state.layout.components[0].visible).toBeUndefined()

    designer.undo()
    expect(designer.state.layout.components[0].visible).toBe(false)

    designer.setBinding(added.id, null)
    expect(designer.state.layout.components[0].binding).toBeUndefined()
  })

  it('edits the action registry and component action reference undoably', () => {
    const designer = store()
    const added = designer.addComponent('button', undefined, { x: 0, y: 0 })

    designer.setActions({ edit: { type: 'navigate', layout: 'person-edit' } })
    expect(designer.state.layout.actions).toEqual({ edit: { type: 'navigate', layout: 'person-edit' } })

    designer.setAction(added.id, 'edit')
    expect(designer.state.layout.components[0].actionId).toBe('edit')

    designer.undo()
    expect(designer.state.layout.components[0].actionId).toBeUndefined()

    designer.setAction(added.id, '   ')
    expect(designer.state.layout.components[0].actionId).toBeUndefined()

    designer.setActions({})
    expect(designer.state.layout.actions).toBeUndefined()
  })

  it('removes and duplicates components', () => {
    const designer = store()
    const added = designer.addComponent('button', undefined, { x: 8, y: 8 })
    designer.duplicateComponent(added.id)
    expect(designer.state.layout.components).toHaveLength(2)
    expect(designer.state.layout.components[1].id).not.toBe(added.id)
    expect(designer.state.selectedId).toBe(designer.state.layout.components[1].id)

    designer.removeComponent(added.id)
    expect(designer.state.layout.components).toHaveLength(1)
    expect(designer.state.layout.components[0].id).not.toBe(added.id)
  })

  it('tracks dirty state against the last saved snapshot', () => {
    const designer = store()
    designer.addComponent('text', undefined, { x: 0, y: 0 })
    designer.markSaved('l1')
    expect(designer.dirty).toBe(false)

    designer.addComponent('text', undefined, { x: 0, y: 40 })
    expect(designer.dirty).toBe(true)

    designer.undo()
    expect(designer.dirty).toBe(false)
  })

  it('loads a layout and resets history and selection', () => {
    const designer = store()
    designer.addComponent('text', undefined, { x: 0, y: 0 })
    designer.select(designer.state.layout.components[0].id)

    designer.load(emptyLayout('Imported'), 'l7')

    expect(designer.state.layout.name).toBe('Imported')
    expect(designer.state.savedId).toBe('l7')
    expect(designer.state.selectedId).toBeNull()
    expect(designer.canUndo).toBe(false)
    expect(designer.canRedo).toBe(false)
    expect(designer.dirty).toBe(false)
  })
})
