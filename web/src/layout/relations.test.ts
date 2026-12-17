import { describe, expect, it } from 'vitest'
import type { DatabaseResultSet } from '../service'
import { toRelationOptions } from './relations'

describe('toRelationOptions', () => {
  it('maps records to key/label options and skips rows without a key', () => {
    const set: DatabaseResultSet = {
      Columns: [],
      Records: [
        { Fields: [{ Name: 'id', Value: 1 }, { Name: 'name', Value: 'Ada' }] },
        { Fields: [{ Name: 'id', Value: 2 }, { Name: 'name', Value: 'Grace' }] },
        { Fields: [{ Name: 'name', Value: 'No key' }] },
      ],
    }
    expect(toRelationOptions(set, 'id', 'name')).toEqual([
      { value: 1, label: 'Ada' },
      { value: 2, label: 'Grace' },
    ])
  })

  it('falls back to the key when no label field is configured', () => {
    const set: DatabaseResultSet = {
      Columns: [],
      Records: [{ Fields: [{ Name: 'code', Value: 'x' }] }],
    }
    expect(toRelationOptions(set, 'code', '')).toEqual([{ value: 'x', label: 'x' }])
  })
})
