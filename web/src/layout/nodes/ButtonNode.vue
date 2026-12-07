<script setup lang="ts">
import { computed } from 'vue'
import type { LayoutRenderNode } from '../../service'

const props = defineProps<{ node: LayoutRenderNode }>()

const label = computed(() => String(props.node.props.label ?? 'Button'))
const variant = computed(() => {
  const value = String(props.node.props.variant ?? 'default')
  return value === 'primary' || value === 'danger' ? value : 'default'
})
</script>

<template>
  <button type="button" class="layout-button" :class="`layout-button--${variant}`">
    {{ label }}
  </button>
</template>
