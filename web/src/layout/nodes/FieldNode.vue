<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { LayoutRenderNode } from '../../service'
import { useLayoutRuntime, type RelationOption } from '../runtime'

const props = defineProps<{ node: LayoutRenderNode }>()
const runtime = useLayoutRuntime()

const field = computed(() => String(props.node.props.field ?? ''))
const label = computed(() => String(props.node.props.label ?? ''))
const placeholder = computed(() => String(props.node.props.placeholder ?? ''))
const inputType = computed(() => {
  const value = String(props.node.props.inputType ?? 'text')
  return ['text', 'number', 'date', 'checkbox', 'select', 'textarea', 'relation'].includes(value)
    ? value
    : 'text'
})
const options = computed(() =>
  String(props.node.props.options ?? '')
    .split(',')
    .map((option) => option.trim())
    .filter(Boolean),
)

const relationTable = computed(() => String(props.node.props.relationTable ?? '').trim())
const relationValue = computed(() => String(props.node.props.relationValue ?? 'id').trim() || 'id')
const relationLabel = computed(() => String(props.node.props.relationLabel ?? '').trim())
const relationOptions = ref<RelationOption[]>([])
const relationError = ref('')

const value = computed(() => {
  if (runtime) {
    const current = runtime.getValue(field.value)
    if (current !== undefined) return current
  }
  return props.node.props.value
})

const textValue = computed(() => (value.value === null || value.value === undefined ? '' : String(value.value)))
const checked = computed(() => value.value === true || value.value === 'true' || value.value === 1 || value.value === '1')
const fieldError = computed(() => runtime?.getError?.(field.value) ?? '')
const relationChoices = computed(() => {
  const choices = relationOptions.value.map((option) => ({ value: String(option.value), label: option.label }))
  const current = textValue.value
  if (current !== '' && !choices.some((choice) => choice.value === current)) {
    choices.unshift({ value: current, label: current })
  }
  return choices
})

async function loadRelation() {
  relationError.value = ''
  const load = runtime?.loadRelation
  if (inputType.value !== 'relation' || !load || !relationTable.value) {
    relationOptions.value = []
    return
  }
  try {
    relationOptions.value = await load(relationTable.value, relationValue.value, relationLabel.value)
  } catch (cause) {
    relationOptions.value = []
    relationError.value = cause instanceof Error ? cause.message : 'Unable to load relation options'
  }
}

watch([inputType, relationTable, relationValue, relationLabel], loadRelation, { immediate: true })

function commit(next: unknown) {
  if (runtime && field.value) {
    runtime.setValue(field.value, next)
  }
}

function onText(event: Event) {
  commit((event.target as HTMLInputElement).value)
}

function onNumber(event: Event) {
  const raw = (event.target as HTMLInputElement).value
  commit(raw === '' ? null : Number(raw))
}

function onCheck(event: Event) {
  commit((event.target as HTMLInputElement).checked)
}

function onRelation(event: Event) {
  const raw = (event.target as HTMLSelectElement).value
  const chosen = relationOptions.value.find((option) => String(option.value) === raw)
  commit(chosen ? chosen.value : raw)
}
</script>

<template>
  <label class="layout-field" :data-field="field">
    <span v-if="label" class="layout-field-label">{{ label }}</span>
    <input
      v-if="inputType === 'checkbox'"
      type="checkbox"
      data-control="layout-field-input"
      :checked="checked"
      :disabled="!runtime"
      @change="onCheck"
    />
    <select
      v-else-if="inputType === 'relation'"
      data-control="layout-field-input"
      :value="textValue"
      :disabled="!runtime"
      @change="onRelation"
    >
      <option value=""></option>
      <option v-for="choice in relationChoices" :key="choice.value" :value="choice.value">
        {{ choice.label }}
      </option>
    </select>
    <select
      v-else-if="inputType === 'select'"
      data-control="layout-field-input"
      :value="textValue"
      :disabled="!runtime"
      @change="onText"
    >
      <option value=""></option>
      <option v-for="option in options" :key="option" :value="option">{{ option }}</option>
    </select>
    <textarea
      v-else-if="inputType === 'textarea'"
      data-control="layout-field-input"
      :value="textValue"
      :placeholder="placeholder"
      :disabled="!runtime"
      @input="onText"
    ></textarea>
    <input
      v-else
      :type="inputType === 'number' ? 'number' : inputType === 'date' ? 'date' : 'text'"
      data-control="layout-field-input"
      :value="textValue"
      :placeholder="placeholder"
      :disabled="!runtime"
      @input="inputType === 'number' ? onNumber($event) : onText($event)"
    />
    <span v-if="relationError" class="error" data-control="layout-field-relation-error">
      {{ relationError }}
    </span>
    <span v-else-if="fieldError" class="layout-field-error" data-control="layout-field-error">
      {{ fieldError }}
    </span>
  </label>
</template>
