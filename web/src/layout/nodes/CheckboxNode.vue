<script setup lang="ts">
import { computed } from 'vue'
import type { LayoutRenderNode } from '../../service'

const props = defineProps<{ node: LayoutRenderNode }>()

const checked = computed(() => {
  const value = props.node.props.checked ?? props.node.props.value
  return value === true || value === 'true' || value === 1 || value === '1'
})
const label = computed(() => String(props.node.props.label ?? ''))
</script>

<template>
  <label class="layout-checkbox">
    <input type="checkbox" disabled :checked="checked" />
    <span v-if="label">{{ label }}</span>
  </label>
</template>
