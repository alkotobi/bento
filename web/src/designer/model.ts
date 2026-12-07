import type {
  LayoutComponent,
  LayoutComponentSchema,
  LayoutRect,
  LayoutRenderNode,
} from '../service'

/** Smallest allowed component width or height, in layout pixels. */
export const MIN_SIZE = 1

/** Default grid step, in layout pixels, used when snapping is enabled. */
export const DEFAULT_GRID = 8

const DEFAULT_SIZES: Record<string, { w: number; h: number }> = {
  heading: { w: 320, h: 44 },
  text: { w: 320, h: 28 },
  number: { w: 160, h: 28 },
  date: { w: 180, h: 28 },
  checkbox: { w: 160, h: 28 },
  field: { w: 220, h: 32 },
  image: { w: 120, h: 120 },
  button: { w: 140, h: 36 },
  divider: { w: 320, h: 1 },
}

/** Returns the default size for a component type, falling back to a text box. */
export function defaultSize(type: string): { w: number; h: number } {
  return DEFAULT_SIZES[type] ?? { w: 160, h: 28 }
}

/** Clamps a grid step to a whole number between 1 and 200 pixels. */
export function normalizeGrid(grid: number): number {
  if (!Number.isFinite(grid)) return DEFAULT_GRID
  return Math.min(200, Math.max(1, Math.round(grid)))
}

/** Rounds a value to the nearest multiple of grid (grid is treated as >= 1). */
export function snapValue(value: number, grid: number): number {
  if (!Number.isFinite(value)) return 0
  const step = Math.max(1, Math.round(grid))
  return Math.round(value / step) * step
}

/** Returns a copy of rect with finite, rounded, non-negative position and size. */
export function clampRect(rect: LayoutRect): LayoutRect {
  const x = Number.isFinite(rect.x) ? Math.round(rect.x) : 0
  const y = Number.isFinite(rect.y) ? Math.round(rect.y) : 0
  const w = Number.isFinite(rect.w) ? Math.round(rect.w) : MIN_SIZE
  const h = Number.isFinite(rect.h) ? Math.round(rect.h) : MIN_SIZE
  return {
    x: Math.max(0, x),
    y: Math.max(0, y),
    w: Math.max(MIN_SIZE, w),
    h: Math.max(MIN_SIZE, h),
  }
}

/** Snaps a rect's position to the grid, leaving its size unchanged. */
export function snapMove(rect: LayoutRect, grid: number): LayoutRect {
  const base = clampRect(rect)
  return clampRect({ ...base, x: snapValue(base.x, grid), y: snapValue(base.y, grid) })
}

/** Snaps a rect's size to the grid, leaving its position unchanged. */
export function snapResize(rect: LayoutRect, grid: number): LayoutRect {
  const base = clampRect(rect)
  return clampRect({
    ...base,
    w: Math.max(MIN_SIZE, snapValue(base.w, grid)),
    h: Math.max(MIN_SIZE, snapValue(base.h, grid)),
  })
}

/** Returns a component schema's default property values, keyed by property. */
export function defaultProps(schema?: LayoutComponentSchema): Record<string, unknown> {
  const props: Record<string, unknown> = {}
  if (!schema) return props
  for (const property of schema.properties) {
    if (property.default !== undefined) {
      props[property.key] = property.default
    }
  }
  return props
}

/** Returns a layout-unique id for a component type (for example "heading-2"). */
export function uniqueComponentId(type: string, ids: Iterable<string>): string {
  const taken = new Set(ids)
  const base = type || 'component'
  if (!taken.has(base)) return base
  let suffix = 2
  while (taken.has(`${base}-${suffix}`)) suffix += 1
  return `${base}-${suffix}`
}

/**
 * Builds a new component with schema defaults and a unique id. The caller is
 * responsible for snapping and clamping the rect.
 */
export function createComponent(
  type: string,
  schema: LayoutComponentSchema | undefined,
  rect: LayoutRect,
  ids: Iterable<string>,
): LayoutComponent {
  return {
    id: uniqueComponentId(type, ids),
    type,
    rect: clampRect(rect),
    props: defaultProps(schema),
  }
}

/**
 * Builds a render node for the editing surface from a component's authored
 * props. Bindings and responsive overrides are intentionally not resolved here;
 * preview mode uses `layout.resolve` for that (ADR-017).
 */
export function designNode(
  component: LayoutComponent,
  schema?: LayoutComponentSchema,
): LayoutRenderNode {
  return {
    id: component.id,
    type: component.type,
    props: { ...defaultProps(schema), ...(component.props ?? {}) },
    rect: component.rect,
    visible: component.visible !== false,
    bound: component.binding !== undefined,
  }
}
