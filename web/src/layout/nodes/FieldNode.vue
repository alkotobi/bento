<script setup lang="ts">
import { computed } from 'vue'
import type { LayoutRenderNode } from '../../service'
import { useLayoutRuntime } from '../runtime'

const props = defineProps<{ node: LayoutRenderNode }>()
const runtime = useLayoutRuntime()

const field = computed(() => String(props.node.props.field ?? ''))
const label = computed(() => String(props.node.props.label ?? ''))
const placeholder = computed(() => String(props.node.props.placeholder ?? ''))
const inputType = computed(() => {
  const value = String(props.node.props.inputType ?? 'text')
  return ['text', 'number', 'date', 'checkbox', 'select', 'textarea'].includes(value) ? value : 'text'
})
const options = computed(() =>
  String(props.node.props.options ?? '')
    .split(',')
    .map((option) => option.trim())
    .filter(Boolean),
)

const value = computed(() => {
  if (runtime) {
    const current = runtime.getValue(field.value)
    if (current !== undefined) return current
  }
  return props.node.props.value
})

const textValue = computed(() => (value.value === null || value.value === undefined ? '' : String(value.value)))
const checked = computed(() => value.value === true || value.value === 'true' || value.value === 1 || value.value === '1')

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
  </label>
</template>
