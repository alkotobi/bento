<script setup lang="ts">
import { computed } from 'vue'
import type { LayoutRenderModel } from '../service'
import { rendererFor } from './registry'

const props = defineProps<{ model: LayoutRenderModel }>()

const canvasStyle = computed(() => ({ width: `${props.model.width}px` }))
const visibleNodes = computed(() => props.model.nodes.filter((node) => node.visible))

function nodeStyle(rect: { x: number; y: number; w: number; h: number }) {
  return {
    left: `${rect.x}px`,
    top: `${rect.y}px`,
    width: `${rect.w}px`,
    height: `${rect.h}px`,
  }
}
</script>

<template>
  <div class="layout-canvas" data-control="layout-canvas" :style="canvasStyle">
    <div
      v-for="node in visibleNodes"
      :key="node.id"
      class="layout-node"
      :data-layout-node="node.id"
      :data-layout-type="node.type"
      :data-layout-bound="String(node.bound)"
      :style="nodeStyle(node.rect)"
    >
      <component :is="rendererFor(node.type)" :node="node" />
    </div>
    <p v-if="visibleNodes.length === 0" class="layout-empty">This layout has no visible components.</p>
  </div>
</template>
