import type { DatabaseField, LayoutAction } from '../service'

/** The service operations an action can invoke; ProjectService satisfies it. */
export interface ActionService {
  insertDatabaseRecord(table: string, fields: DatabaseField[]): Promise<unknown>
  updateDatabaseRecord(table: string, key: DatabaseField[], changes: DatabaseField[]): Promise<number>
  deleteDatabaseRecord(table: string, key: DatabaseField[]): Promise<number>
  runScript(source: string): Promise<{ value: unknown }>
}

/** Runtime inputs an action needs: the current record and collected field values. */
export interface ActionContext {
  recordId?: string
  table?: string
  keyField?: string
  fields: Record<string, unknown>
}

/** The result of running an action: a status line and/or a navigation request. */
export interface ActionOutcome {
  notice: string
  navigate?: { layoutId: string; recordId?: string }
}

/** Converts collected field values into ordered record fields, skipping unset ones. */
export function toDatabaseFields(fields: Record<string, unknown>): DatabaseField[] {
  return Object.entries(fields)
    .filter(([, value]) => value !== undefined)
    .map(([Name, Value]) => ({ Name, Value }))
}

/**
 * Runs a layout action against the shared services (ADR-019). It is pure
 * orchestration: it validates required context and delegates every effect to the
 * typed service contracts, so it is testable without Vue or a live backend.
 */
export class ActionRunner {
  private readonly service: ActionService

  constructor(service: ActionService) {
    this.service = service
  }

  async run(action: LayoutAction, context: ActionContext): Promise<ActionOutcome> {
    switch (action.type) {
      case 'navigate':
        if (!action.layout) throw new Error('navigate action has no layout')
        return {
          notice: `Opened ${action.layout}`,
          navigate: { layoutId: action.layout, recordId: context.recordId },
        }
      case 'record.create': {
        if (!action.table) throw new Error('record.create action has no table')
        const fields = toDatabaseFields(context.fields)
        if (fields.length === 0) throw new Error('record.create needs at least one field value')
        await this.service.insertDatabaseRecord(action.table, fields)
        return { notice: 'Record created' }
      }
      case 'record.update': {
        if (!action.table) throw new Error('record.update action has no table')
        const key = this.key(action, context)
        const changes = toDatabaseFields(context.fields).filter((field) => field.Name !== key[0].Name)
        if (changes.length === 0) throw new Error('record.update needs at least one field value')
        const affected = await this.service.updateDatabaseRecord(action.table, key, changes)
        return { notice: `Updated ${affected} record${affected === 1 ? '' : 's'}` }
      }
      case 'record.delete': {
        if (!action.table) throw new Error('record.delete action has no table')
        const affected = await this.service.deleteDatabaseRecord(action.table, this.key(action, context))
        return { notice: `Deleted ${affected} record${affected === 1 ? '' : 's'}` }
      }
      case 'script.run': {
        if (!action.script) throw new Error('script.run action has no source')
        const result = await this.service.runScript(action.script)
        return { notice: `Script returned ${JSON.stringify(result.value)}` }
      }
      case 'openUrl':
        if (!action.url) throw new Error('openUrl action has no url')
        window.open(action.url, '_blank', 'noopener')
        return { notice: `Opened ${action.url}` }
      default:
        throw new Error(`Unsupported action type: ${String((action as LayoutAction).type)}`)
    }
  }

  private key(action: LayoutAction, context: ActionContext): DatabaseField[] {
    const recordId = context.recordId
    if (recordId === undefined || recordId === '') {
      throw new Error(`${action.type} needs a record id`)
    }
    return [{ Name: action.keyField || context.keyField || 'id', Value: recordId }]
  }
}
