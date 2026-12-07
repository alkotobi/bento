<script setup lang="ts">
import { computed } from 'vue'
import type { LayoutRenderNode } from '../../service'

const props = defineProps<{ node: LayoutRenderNode }>()

const text = computed(() => String(props.node.props.text ?? ''))
const level = computed(() => {
  const raw = Number(props.node.props.level ?? 2)
  if (!Number.isFinite(raw)) return 2
  return Math.min(6, Math.max(1, Math.round(raw)))
})
</script>

<template>
  <component :is="`h${level}`" class="layout-heading">{{ text }}</component>
</template>
