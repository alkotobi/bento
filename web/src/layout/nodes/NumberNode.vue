<script setup lang="ts">
import { computed } from 'vue'
import type { LayoutRenderNode } from '../../service'

const props = defineProps<{ node: LayoutRenderNode }>()

const text = computed(() => {
  const raw = Number(props.node.props.value ?? 0)
  const value = Number.isFinite(raw) ? raw : 0
  const decimals = Math.min(6, Math.max(0, Math.round(Number(props.node.props.decimals ?? 0)) || 0))
  const label = props.node.props.label ? `${String(props.node.props.label)}: ` : ''
  return `${label}${value.toFixed(decimals)}`
})
</script>

<template>
  <span class="layout-number">{{ text }}</span>
</template>
