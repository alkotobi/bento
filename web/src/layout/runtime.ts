import { inject, provide, type InjectionKey } from 'vue'

/** Runtime hooks a layout renderer uses for editable fields and button actions. */
export interface LayoutRuntimeContext {
  getValue(field: string): unknown
  setValue(field: string, value: unknown): void
  runAction(actionId: string): void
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
