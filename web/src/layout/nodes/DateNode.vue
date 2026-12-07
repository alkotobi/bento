<script setup lang="ts">
import { computed } from 'vue'
import type { LayoutRenderNode } from '../../service'

const props = defineProps<{ node: LayoutRenderNode }>()

const text = computed(() => {
  const value = String(props.node.props.value ?? '')
  const label = props.node.props.label ? `${String(props.node.props.label)}: ` : ''
  if (!value) return label
  const format = String(props.node.props.format ?? 'date')
  const rendered = format === 'datetime' ? value.replace('T', ' ').slice(0, 16) : value.slice(0, 10)
  return `${label}${rendered}`
})
</script>

<template>
  <time class="layout-date" :datetime="String(node.props.value ?? '')">{{ text }}</time>
</template>
