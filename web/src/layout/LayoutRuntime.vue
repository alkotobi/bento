<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { ProjectService, type LayoutRenderModel } from '../service'
import LayoutRenderer from './LayoutRenderer.vue'
import { ActionRunner } from './actions'
import { provideLayoutRuntime } from './runtime'

const props = withDefaults(
  defineProps<{
    service: ProjectService
    layoutId: string
    recordId?: string
    table?: string
    keyField?: string
    width?: number
  }>(),
  { recordId: '', table: '', keyField: 'id', width: 1024 },
)

const model = ref<LayoutRenderModel | null>(null)
const values = reactive<Record<string, unknown>>({})
const error = ref('')
const notice = ref('')
const busy = ref(false)
const layoutId = ref(props.layoutId)
const recordId = ref(props.recordId)
const runner = new ActionRunner(props.service)

provideLayoutRuntime({
  getValue: (field) => values[field],
  setValue: (field, value) => {
    values[field] = value
  },
  runAction: (actionId) => {
    void runAction(actionId)
  },
})

function message(cause: unknown, fallback: string): string {
  return cause instanceof Error ? cause.message : fallback
}

function resetValues(data: Record<string, unknown>) {
  for (const key of Object.keys(values)) delete values[key]
  Object.assign(values, data)
}

async function load() {
  const id = layoutId.value.trim()
  if (!id) {
    model.value = null
    return
  }
  busy.value = true
  error.value = ''
  try {
    const saved = await props.service.getLayout(id)
    let data: Record<string, unknown> = {}
    if (recordId.value.trim() && props.table) {
      const found = await props.service.findDatabaseRecord(
        props.table,
        props.keyField || 'id',
        recordId.value,
      )
      data = found ?? {}
    }
    const resolved = await props.service.resolveLayout(saved.layout, Math.max(1, props.width), data)
    resetValues(data)
    model.value = resolved
  } catch (cause) {
    model.value = null
    error.value = message(cause, 'Unable to open the screen')
  } finally {
    busy.value = false
  }
}

async function runAction(actionId: string) {
  const action = model.value?.actions?.[actionId]
  if (!action) {
    error.value = `Unknown action: ${actionId}`
    return
  }
  busy.value = true
  error.value = ''
  try {
    const outcome = await runner.run(action, {
      recordId: recordId.value,
      table: props.table,
      keyField: props.keyField,
      fields: { ...values },
    })
    notice.value = outcome.notice
    if (outcome.navigate) {
      layoutId.value = outcome.navigate.layoutId
      if (outcome.navigate.recordId !== undefined) {
        recordId.value = outcome.navigate.recordId
      }
    } else {
      await load()
    }
  } catch (cause) {
    error.value = message(cause, 'Unable to run the action')
  } finally {
    busy.value = false
  }
}

watch(
  () => props.layoutId,
  (value) => {
    layoutId.value = value
  },
)
watch(
  () => props.recordId,
  (value) => {
    recordId.value = value
  },
)
watch(
  [layoutId, recordId, () => props.table, () => props.keyField, () => props.width],
  load,
  { immediate: true },
)
</script>

<template>
  <div class="layout-runtime" data-control="layout-runtime">
    <p v-if="busy" class="hint" data-control="runtime-busy">Working…</p>
    <p v-if="error" class="error" role="alert" data-control="runtime-error">{{ error }}</p>
    <p v-if="notice" class="hint" data-control="runtime-notice">{{ notice }}</p>
    <div v-if="model" class="layout-stage" data-control="runtime-stage">
      <LayoutRenderer :model="model" />
    </div>
    <p v-else-if="!error" class="hint">No screen loaded.</p>
  </div>
</template>
