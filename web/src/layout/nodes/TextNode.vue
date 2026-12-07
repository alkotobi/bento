<script setup lang="ts">
import { computed } from 'vue'
import type { LayoutRenderNode } from '../../service'

const props = defineProps<{ node: LayoutRenderNode }>()

const align = computed(() => {
  const value = String(props.node.props.align ?? 'left')
  return value === 'center' || value === 'right' ? value : 'left'
})
const text = computed(() => String(props.node.props.text ?? ''))
</script>

<template>
  <p class="layout-text" :style="{ textAlign: align }">{{ text }}</p>
</template>
