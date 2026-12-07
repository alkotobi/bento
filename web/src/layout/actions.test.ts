import { describe, expect, it, vi } from 'vitest'
import { ActionRunner, toDatabaseFields, type ActionService } from './actions'

function fakeService() {
  const inserted: unknown[] = []
  const updated: unknown[] = []
  const deleted: unknown[] = []
  const scripts: string[] = []
  const service: ActionService = {
    async insertDatabaseRecord(table, fields) {
      inserted.push({ table, fields })
    },
    async updateDatabaseRecord(table, key, changes) {
      updated.push({ table, key, changes })
      return 2
    },
    async deleteDatabaseRecord(table, key) {
      deleted.push({ table, key })
      return 1
    },
    async runScript(source) {
      scripts.push(source)
      return { value: 42 }
    },
  }
  return { service, inserted, updated, deleted, scripts }
}

describe('ActionRunner', () => {
  it('converts field values into ordered record fields, skipping unset values', () => {
    expect(toDatabaseFields({ name: 'Ada', note: undefined, age: 36 })).toEqual([
      { Name: 'name', Value: 'Ada' },
      { Name: 'age', Value: 36 },
    ])
  })

  it('navigates while carrying the current record id', async () => {
    const { service } = fakeService()
    const runner = new ActionRunner(service)
    const outcome = await runner.run(
      { type: 'navigate', layout: 'person-edit' },
      { recordId: '7', fields: {} },
    )
    expect(outcome.navigate).toEqual({ layoutId: 'person-edit', recordId: '7' })
  })

  it('creates records from collected field values', async () => {
    const { service, inserted } = fakeService()
    const runner = new ActionRunner(service)
    const outcome = await runner.run(
      { type: 'record.create', table: 'people' },
      { fields: { name: 'Ada' } },
    )
    expect(inserted).toEqual([{ table: 'people', fields: [{ Name: 'name', Value: 'Ada' }] }])
    expect(outcome.notice).toBe('Record created')
  })

  it('updates records using the configured or default key field', async () => {
    const { service, updated } = fakeService()
    const runner = new ActionRunner(service)
    const outcome = await runner.run(
      { type: 'record.update', table: 'people', keyField: 'email' },
      { recordId: 'ada@example.com', fields: { email: 'ada@example.com', name: 'Ada' } },
    )
    expect(updated).toEqual([
      {
        table: 'people',
        key: [{ Name: 'email', Value: 'ada@example.com' }],
        changes: [{ Name: 'name', Value: 'Ada' }],
      },
    ])
    expect(outcome.notice).toBe('Updated 2 records')
  })

  it('deletes by the default id key', async () => {
    const { service, deleted } = fakeService()
    const runner = new ActionRunner(service)
    await runner.run({ type: 'record.delete', table: 'people' }, { recordId: '9', fields: {} })
    expect(deleted).toEqual([{ table: 'people', key: [{ Name: 'id', Value: '9' }] }])
  })

  it('runs scripts and reports their value', async () => {
    const { service, scripts } = fakeService()
    const runner = new ActionRunner(service)
    const outcome = await runner.run({ type: 'script.run', script: 'return 42' }, { fields: {} })
    expect(scripts).toEqual(['return 42'])
    expect(outcome.notice).toContain('42')
  })

  it('opens external urls in a new tab', async () => {
    const { service } = fakeService()
    const open = vi.spyOn(window, 'open').mockImplementation(() => null)
    const runner = new ActionRunner(service)
    await runner.run({ type: 'openUrl', url: 'https://example.com' }, { fields: {} })
    expect(open).toHaveBeenCalledWith('https://example.com', '_blank', 'noopener')
    open.mockRestore()
  })

  it('rejects actions that lack required context', async () => {
    const { service } = fakeService()
    const runner = new ActionRunner(service)
    await expect(runner.run({ type: 'record.update', table: 'people' }, { fields: { name: 'Ada' } })).rejects.toThrow(
      'needs a record id',
    )
    await expect(runner.run({ type: 'record.create', table: 'people' }, { fields: {} })).rejects.toThrow(
      'at least one field value',
    )
    await expect(runner.run({ type: 'navigate' }, { fields: {} })).rejects.toThrow('no layout')
    await expect(runner.run({ type: 'openUrl' }, { fields: {} })).rejects.toThrow('no url')
  })
})
