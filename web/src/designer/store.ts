import { reactive } from 'vue'
import type {
  Layout,
  LayoutAction,
  LayoutBinding,
  LayoutComponent,
  LayoutComponentSchema,
  LayoutRect,
} from '../service'
import {
  DEFAULT_GRID,
  clampRect,
  createComponent,
  defaultSize,
  normalizeGrid,
  snapMove,
  snapResize,
} from './model'

/** Maximum number of undo snapshots the store retains. */
export const HISTORY_LIMIT = 100

/** How a rect edit should be snapped: position, size, or both. */
export type RectMode = 'move' | 'resize' | 'all'

/** Observed designer state: the working layout plus transient editing settings. */
export interface DesignerState {
  layout: Layout
  selectedId: string | null
  grid: number
  snap: boolean
  savedId: string
}

/** Returns an empty versioned layout with an optional name. */
export function emptyLayout(name = 'Untitled layout'): Layout {
  return { version: 2, name, components: [] }
}

function clone<T>(value: T): T {
  return JSON.parse(JSON.stringify(value)) as T
}

function serialize(layout: Layout): string {
  return JSON.stringify(layout)
}

/**
 * Holds the designer's working layout, selection, grid settings, and undo/redo
 * history (ADR-017). All mutations are plain methods so the store is testable
 * without mounting Vue; views observe the `reactive` state.
 */
export class DesignerStore {
  readonly state: DesignerState
  private past: Layout[] = []
  private future: Layout[] = []
  private gestureStart: Layout | null = null
  private savedSnapshot: string

  constructor(layout: Layout = emptyLayout(), grid = DEFAULT_GRID) {
    this.state = reactive<DesignerState>({
      layout: clone(layout),
      selectedId: null,
      grid: normalizeGrid(grid),
      snap: true,
      savedId: '',
    })
    this.savedSnapshot = serialize(this.state.layout)
  }

  /** The currently selected component, if any. */
  get selected(): LayoutComponent | undefined {
    const id = this.state.selectedId
    return id === null ? undefined : this.state.layout.components.find((component) => component.id === id)
  }

  /** Whether an undo step is available. */
  get canUndo(): boolean {
    return this.past.length > 0
  }

  /** Whether a redo step is available. */
  get canRedo(): boolean {
    return this.future.length > 0
  }

  /** Whether the working layout differs from the last saved snapshot. */
  get dirty(): boolean {
    return serialize(this.state.layout) !== this.savedSnapshot
  }

  /** Selects a component by id, or clears the selection with null. */
  select(id: string | null): void {
    this.state.selectedId = id !== null && this.find(id) ? id : null
  }

  /** Sets the grid step; values are clamped to a sensible whole range. */
  setGrid(grid: number): void {
    this.state.grid = normalizeGrid(grid)
  }

  /** Enables or disables grid snapping. */
  setSnap(enabled: boolean): void {
    this.state.snap = enabled
  }

  /** Renames the layout without recording an undo step (names are metadata). */
  setName(name: string): void {
    this.state.layout.name = name
  }

  /**
   * Adds a component at a position (top-left), using schema defaults and a
   * unique id, and selects it.
   */
  addComponent(type: string, schema: LayoutComponentSchema | undefined, at?: { x: number; y: number }): LayoutComponent {
    const size = defaultSize(type)
    const rect = this.applySnap(
      {
        x: at?.x ?? this.state.grid,
        y: at?.y ?? this.state.grid,
        w: size.w,
        h: size.h,
      },
      'all',
    )
    let added: LayoutComponent | undefined
    this.commit(() => {
      added = createComponent(type, schema, rect, this.ids())
      this.state.layout.components.push(added)
      this.state.selectedId = added.id
    })
    return added as LayoutComponent
  }

  /** Removes a component by id and clears the selection if it pointed at it. */
  removeComponent(id: string): void {
    this.commit(() => {
      this.state.layout.components = this.state.layout.components.filter((component) => component.id !== id)
      if (this.state.selectedId === id) this.state.selectedId = null
    })
  }

  /** Duplicates a component, offset by one grid step, and selects the copy. */
  duplicateComponent(id: string): void {
    const source = this.find(id)
    if (!source) return
    this.commit(() => {
      const offset = this.state.snap ? this.state.grid : 16
      const copy: LayoutComponent = clone(source)
      copy.id = copy.id + '-copy'
      while (this.find(copy.id)) copy.id = copy.id + '-copy'
      copy.rect = clampRect({ ...source.rect, x: source.rect.x + offset, y: source.rect.y + offset })
      this.state.layout.components.push(copy)
      this.state.selectedId = copy.id
    })
  }

  /** Commits a rect edit (used by numeric fields) as one undo step. */
  setRect(id: string, rect: LayoutRect, mode: RectMode = 'all'): void {
    this.commit(() => this.writeRect(id, rect, mode))
  }

  /** Streams a rect edit during a gesture without recording history. */
  dragRect(id: string, rect: LayoutRect, mode: RectMode = 'all'): void {
    this.writeRect(id, rect, mode)
  }

  /** Sets one authored property value as one undo step. */
  updateProp(id: string, key: string, value: unknown): void {
    const component = this.find(id)
    if (!component) return
    this.commit(() => {
      component.props = { ...(component.props ?? {}), [key]: value }
    })
  }

  /** Sets or clears a component's data binding as one undo step. */
  setBinding(id: string, binding: LayoutBinding | null): void {
    const component = this.find(id)
    if (!component) return
    this.commit(() => {
      if (binding === null) delete component.binding
      else component.binding = { ...binding }
    })
  }

  /** Sets or clears the action a component references, as one undo step. */
  setAction(id: string, actionId: string): void {
    const component = this.find(id)
    if (!component) return
    const reference = actionId.trim()
    this.commit(() => {
      if (reference) component.actionId = reference
      else delete component.actionId
    })
  }

  /** Replaces the layout action registry, removing it when empty, as one undo step. */
  setActions(actions: Record<string, LayoutAction> | null): void {
    this.commit(() => {
      if (!actions || Object.keys(actions).length === 0) delete this.state.layout.actions
      else this.state.layout.actions = { ...actions }
    })
  }

  /** Sets base visibility as one undo step. */
  setVisible(id: string, visible: boolean): void {
    const component = this.find(id)
    if (!component) return
    this.commit(() => {
      if (visible) delete component.visible
      else component.visible = false
    })
  }

  /** Starts a gesture; edits until endGesture record a single history entry. */
  beginGesture(): void {
    if (this.gestureStart === null) this.gestureStart = clone(this.state.layout)
  }

  /** Ends a gesture, recording one undo step when the layout changed. */
  endGesture(): void {
    if (this.gestureStart !== null) {
      this.record(this.gestureStart)
      this.gestureStart = null
    }
  }

  /** Restores the previous snapshot, if any. */
  undo(): void {
    const previous = this.past.pop()
    if (!previous) return
    this.future.push(clone(this.state.layout))
    this.restore(previous)
  }

  /** Reapplies the next snapshot, if any. */
  redo(): void {
    const next = this.future.pop()
    if (!next) return
    this.past.push(clone(this.state.layout))
    this.restore(next)
  }

  /** Replaces the working layout, clearing history and selection. */
  load(layout: Layout, savedId = ''): void {
    this.state.layout = clone(layout)
    this.state.selectedId = null
    this.state.savedId = savedId
    this.past = []
    this.future = []
    this.gestureStart = null
    this.markSaved(savedId)
  }

  /** Records that the current layout was persisted under id. */
  markSaved(id: string): void {
    this.state.savedId = id
    this.savedSnapshot = serialize(this.state.layout)
  }

  private applySnap(rect: LayoutRect, mode: RectMode): LayoutRect {
    let next = clampRect(rect)
    if (!this.state.snap) return next
    if (mode !== 'resize') next = snapMove(next, this.state.grid)
    if (mode !== 'move') next = snapResize(next, this.state.grid)
    return clampRect(next)
  }

  private writeRect(id: string, rect: LayoutRect, mode: RectMode): void {
    const component = this.find(id)
    if (!component) return
    component.rect = this.applySnap(rect, mode)
  }

  private find(id: string): LayoutComponent | undefined {
    return this.state.layout.components.find((component) => component.id === id)
  }

  private ids(): string[] {
    return this.state.layout.components.map((component) => component.id)
  }

  private commit(mutate: () => void): void {
    const before = clone(this.state.layout)
    mutate()
    this.record(before)
  }

  private record(before: Layout): void {
    if (serialize(before) === serialize(this.state.layout)) return
    this.past.push(before)
    if (this.past.length > HISTORY_LIMIT) this.past.shift()
    this.future = []
  }

  private restore(layout: Layout): void {
    this.state.layout = clone(layout)
    if (this.state.selectedId !== null && !this.find(this.state.selectedId)) {
      this.state.selectedId = null
    }
  }
}
