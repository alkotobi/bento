import type { LayoutRenderNode } from '../service'

/**
 * Declarative validation rules a field node declares through its props. Rules
 * are authored data, so the runtime enforces them the same way for every form;
 * an absent numeric bound means "unbounded".
 */
export interface FieldRules {
  inputType: string
  required: boolean
  minLength?: number
  maxLength?: number
  min?: number
  max?: number
  pattern?: string
}

/** Reads a finite numeric prop, treating zero length limits as "unset". */
function lengthProp(value: unknown): number | undefined {
  const number = typeof value === 'number' ? value : Number(value)
  return Number.isFinite(number) && number > 0 ? Math.round(number) : undefined
}

/** Reads a finite numeric bound, allowing zero as a real minimum or maximum. */
function boundProp(value: unknown): number | undefined {
  const number = typeof value === 'number' ? value : Number(value)
  return Number.isFinite(number) ? number : undefined
}

/** Builds the rule set a field node's props describe. */
export function rulesFromProps(props: Record<string, unknown>): FieldRules {
  const inputType = String(props.inputType ?? 'text')
  const pattern = typeof props.pattern === 'string' ? props.pattern.trim() : ''
  return {
    inputType,
    required: props.required === true,
    minLength: lengthProp(props.minLength),
    maxLength: lengthProp(props.maxLength),
    min: boundProp(props.min),
    max: boundProp(props.max),
    pattern: pattern === '' ? undefined : pattern,
  }
}

/** Reports whether a value counts as an empty field. */
function isEmpty(value: unknown): boolean {
  if (value === null || value === undefined) return true
  return typeof value === 'string' && value.trim() === ''
}

/** Returns the first validation error for value, or null when it passes. */
export function validateValue(rules: FieldRules, value: unknown): string | null {
  if (rules.inputType === 'checkbox') {
    const checked = value === true || value === 'true' || value === 1 || value === '1'
    return rules.required && !checked ? 'This field is required' : null
  }
  if (isEmpty(value)) {
    return rules.required ? 'This field is required' : null
  }
  const text = typeof value === 'string' ? value : String(value)
  if (rules.inputType === 'number') {
    const number = typeof value === 'number' ? value : Number(value)
    if (!Number.isFinite(number)) return 'Enter a valid number'
    if (rules.min !== undefined && number < rules.min) return `Must be at least ${rules.min}`
    if (rules.max !== undefined && number > rules.max) return `Must be at most ${rules.max}`
    return null
  }
  if (rules.minLength !== undefined && text.length < rules.minLength) {
    return `Must be at least ${rules.minLength} characters`
  }
  if (rules.maxLength !== undefined && text.length > rules.maxLength) {
    return `Must be at most ${rules.maxLength} characters`
  }
  if (rules.pattern) {
    try {
      if (!new RegExp(rules.pattern).test(text)) return 'Value does not match the required format'
    } catch {
      // Authoring validation rejects an invalid pattern; ignore it at runtime.
    }
  }
  return null
}

/**
 * Validates the visible field nodes against the collected values and returns
 * messages keyed by record field. An empty object means the form is valid.
 */
export function validateFields(
  nodes: LayoutRenderNode[],
  values: Record<string, unknown>,
): Record<string, string> {
  const errors: Record<string, string> = {}
  for (const node of nodes) {
    if (node.type !== 'field' || !node.visible) continue
    const field = String(node.props.field ?? '').trim()
    if (!field) continue
    const error = validateValue(rulesFromProps(node.props), values[field])
    if (error) errors[field] = error
  }
  return errors
}

/** Compares two primitive field values for equality, treating absent as null. */
function valueEqual(left: unknown, right: unknown): boolean {
  if (left === right) return true
  if (left === null || left === undefined || right === null || right === undefined) {
    return (left ?? null) === (right ?? null)
  }
  if (typeof left === 'object' || typeof right === 'object') {
    return JSON.stringify(left) === JSON.stringify(right)
  }
  return false
}

/** Reports whether two collected value maps are equal, used for dirty tracking. */
export function valuesEqual(
  left: Record<string, unknown>,
  right: Record<string, unknown>,
): boolean {
  const keys = new Set([...Object.keys(left), ...Object.keys(right)])
  for (const key of keys) {
    if (!valueEqual(left[key], right[key])) return false
  }
  return true
}
