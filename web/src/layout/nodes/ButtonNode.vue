<script setup lang="ts">
import { computed } from 'vue'
import type { LayoutRenderNode } from '../../service'
import { useLayoutRuntime } from '../runtime'

const props = defineProps<{ node: LayoutRenderNode }>()
const runtime = useLayoutRuntime()

const label = computed(() => String(props.node.props.label ?? 'Button'))
const variant = computed(() => {
  const value = String(props.node.props.variant ?? 'default')
  return value === 'primary' || value === 'danger' ? value : 'default'
})
const disabled = computed(() =>
  props.node.actionId ? runtime?.actionDisabled?.(props.node.actionId) ?? false : false,
)

function activate() {
  if (props.node.actionId && runtime && !disabled.value) {
    runtime.runAction(props.node.actionId)
  }
}
</script>

<template>
  <button
    type="button"
    class="layout-button"
    :class="`layout-button--${variant}`"
    :data-action-id="node.actionId || undefined"
    :disabled="disabled"
    @click="activate"
  >
    {{ label }}
  </button>
</template>
