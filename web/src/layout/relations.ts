import type { DatabaseResultSet } from '../service'
import type { RelationOption } from './runtime'

/**
 * Converts a related table's result set into selectable relationship options.
 * valueField supplies the stored key; labelField supplies the display text and
 * falls back to the key when absent. Rows without a key are skipped.
 */
export function toRelationOptions(
  set: DatabaseResultSet,
  valueField = 'id',
  labelField = '',
): RelationOption[] {
  const options: RelationOption[] = []
  for (const record of set.Records ?? []) {
    const values: Record<string, unknown> = {}
    for (const field of record.Fields) {
      values[field.Name] = field.Value
    }
    const value = values[valueField]
    if (value === undefined || value === null) continue
    const label = labelField && values[labelField] !== undefined ? String(values[labelField]) : String(value)
    options.push({ value, label })
  }
  return options
}
