<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ProjectService, type LayoutRenderModel } from '../service'
import LayoutRenderer from './LayoutRenderer.vue'
import { ActionRunner } from './actions'
import { toRelationOptions } from './relations'
import { provideLayoutRuntime } from './runtime'
import { validateFields, valuesEqual } from './validation'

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
const baseline = ref<Record<string, unknown>>({})
const fieldErrors = reactive<Record<string, string>>({})
const error = ref('')
const notice = ref('')
const busy = ref(false)
const layoutId = ref(props.layoutId)
const recordId = ref(props.recordId)
const runner = new ActionRunner(props.service)
const dirty = computed(() => !valuesEqual(values, baseline.value))

/** Action types that persist record data and therefore require a valid form. */
const writeActions = new Set(['record.create', 'record.update', 'form.save'])

function clearErrors() {
  for (const key of Object.keys(fieldErrors)) delete fieldErrors[key]
}

function clearValues() {
  for (const key of Object.keys(values)) delete values[key]
}

function setData(data: Record<string, unknown>) {
  clearValues()
  Object.assign(values, data)
  baseline.value = { ...data }
  clearErrors()
}

function revert() {
  clearValues()
  Object.assign(values, baseline.value)
  clearErrors()
}

function markSaved() {
  baseline.value = { ...values }
}

provideLayoutRuntime({
  getValue: (field) => values[field],
  setValue: (field, value) => {
    values[field] = value
    if (fieldErrors[field]) delete fieldErrors[field]
  },
  runAction: (actionId) => {
    void runAction(actionId)
  },
  loadRelation: async (table, valueField, labelField) => {
    const set = await props.service.listDatabaseRecords(table)
    return toRelationOptions(set, valueField, labelField)
  },
  getError: (field) => fieldErrors[field] ?? '',
  isDirty: () => dirty.value,
  actionDisabled: (actionId) => model.value?.actions?.[actionId]?.type === 'form.save' && !dirty.value,
})

function message(cause: unknown, fallback: string): string {
  return cause instanceof Error ? cause.message : fallback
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
    setData(data)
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
  if (writeActions.has(action.type)) {
    const issues = validateFields(model.value?.nodes ?? [], { ...values })
    clearErrors()
    Object.assign(fieldErrors, issues)
    if (Object.keys(issues).length > 0) {
      notice.value = ''
      error.value = 'Please fix the highlighted fields.'
      return
    }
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
    } else if (outcome.cancel) {
      revert()
    } else if (outcome.saved) {
      markSaved()
      if (recordId.value.trim() && props.table) await load()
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
    <p v-if="dirty" class="hint" data-control="runtime-dirty">Unsaved changes</p>
    <div v-if="model" class="layout-stage" data-control="runtime-stage">
      <LayoutRenderer :model="model" />
    </div>
    <p v-else-if="!error" class="hint">No screen loaded.</p>
  </div>
</template>
