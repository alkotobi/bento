<script setup lang="ts">
import type { LayoutRenderNode } from '../../service'

defineProps<{ node: LayoutRenderNode }>()
</script>

<template>
  <span class="layout-unknown">Unsupported component: {{ node.type }}</span>
</template>
