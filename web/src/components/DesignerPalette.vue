<script setup lang="ts">
import type { LayoutComponentSchema } from '../service'

const props = defineProps<{ schemas: LayoutComponentSchema[] }>()
const emit = defineEmits<{ add: [type: string] }>()

function onDragStart(type: string, event: DragEvent) {
  if (!event.dataTransfer) return
  event.dataTransfer.setData('text/plain', type)
  event.dataTransfer.effectAllowed = 'copy'
}

function add(type: string) {
  emit('add', type)
}
</script>

<template>
  <aside class="designer-palette" data-control="designer-palette">
    <h3>Components</h3>
    <p class="hint">Drag onto the canvas, or click to place.</p>
    <ul>
      <li v-for="schema in props.schemas" :key="schema.type">
        <button
          type="button"
          draggable="true"
          :data-control="`designer-palette-${schema.type}`"
          :title="schema.description"
          @dragstart="onDragStart(schema.type, $event)"
          @click="add(schema.type)"
        >
          {{ schema.label }}
        </button>
      </li>
    </ul>
    <p v-if="props.schemas.length === 0" class="hint">Component registry unavailable.</p>
  </aside>
</template>
