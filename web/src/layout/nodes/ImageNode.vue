<script setup lang="ts">
import { computed } from 'vue'
import type { LayoutRenderNode } from '../../service'
import { resolveAssetURL } from '../media'

const props = defineProps<{ node: LayoutRenderNode }>()

const src = computed(() => resolveAssetURL(String(props.node.props.src ?? '')))
const alt = computed(() => String(props.node.props.alt ?? ''))
const fit = computed(() => {
  const value = String(props.node.props.fit ?? 'cover')
  return value === 'contain' || value === 'fill' ? value : 'cover'
})
</script>

<template>
  <img
    v-if="src"
    class="layout-image"
    :src="src"
    :alt="alt"
    :style="{ objectFit: fit }"
  />
  <span v-else class="layout-placeholder">No image</span>
</template>
