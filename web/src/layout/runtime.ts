import { inject, provide, type InjectionKey } from 'vue'

/** One selectable option for a relationship field. */
export interface RelationOption {
  value: unknown
  label: string
}

/** Runtime hooks a layout renderer uses for editable fields and button actions. */
export interface LayoutRuntimeContext {
  getValue(field: string): unknown
  setValue(field: string, value: unknown): void
  runAction(actionId: string): void
  /** Loads relationship options from the related table, when supported. */
  loadRelation?(table: string, valueField: string, labelField: string): Promise<RelationOption[]>
  /** Returns the current validation message for a record field, if any. */
  getError?(field: string): string
  /** Reports whether the form has unsaved edits. */
  isDirty?(): boolean
  /** Reports whether a button's action is currently unavailable. */
  actionDisabled?(actionId: string): boolean
}

/** Injection key for the optional layout runtime context. */
export const layoutRuntimeKey: InjectionKey<LayoutRuntimeContext> = Symbol('layout-runtime')

/** Provides the runtime context to descendant node components. */
export function provideLayoutRuntime(context: LayoutRuntimeContext): void {
  provide(layoutRuntimeKey, context)
}

/** Returns the injected runtime context, or null when rendering statically. */
export function useLayoutRuntime(): LayoutRuntimeContext | null {
  return inject(layoutRuntimeKey, null)
}
