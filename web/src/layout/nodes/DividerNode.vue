<script setup lang="ts">
import type { LayoutRenderNode } from '../../service'

defineProps<{ node: LayoutRenderNode }>()
</script>

<template>
  <div class="layout-divider" role="separator"></div>
</template>
