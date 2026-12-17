<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import type { LayoutComponent, LayoutComponentSchema, LayoutRect } from '../service'
import { designNode } from '../designer/model'
import type { RectMode } from '../designer/store'
import type { DesignerStore } from '../designer/store'
import { rendererFor } from '../layout/registry'

const props = defineProps<{
  store: DesignerStore
  schemas: LayoutComponentSchema[]
  width: number
}>()

const canvasEl = ref<HTMLElement | null>(null)
const schemaByType = computed(() => new Map(props.schemas.map((schema) => [schema.type, schema])))
const components = computed(() => props.store.state.layout.components)
const canvasStyle = computed(() => ({
  width: `${Math.max(320, props.width)}px`,
  '--designer-grid': `${props.store.state.grid}px`,
}))

interface Gesture {
  mode: RectMode
  id: string
  startX: number
  startY: number
  origin: LayoutRect
}

let gesture: Gesture | null = null

function schemaFor(type: string): LayoutComponentSchema | undefined {
  return schemaByType.value.get(type)
}

function nodeStyle(rect: LayoutRect) {
  return {
    left: `${rect.x}px`,
    top: `${rect.y}px`,
    width: `${rect.w}px`,
    height: `${rect.h}px`,
  }
}

function isSelected(component: LayoutComponent): boolean {
  return props.store.state.selectedId === component.id
}

function typeLabel(component: LayoutComponent): string {
  return schemaFor(component.type)?.label ?? component.type
}

// isBlank reports whether a text-like component has no authored content yet, so
// the canvas can show a clear placeholder instead of an invisible box.
function isBlank(component: LayoutComponent): boolean {
  const values = component.props ?? {}
  if (component.type === 'heading' || component.type === 'text') {
    return !String(values.text ?? '').trim()
  }
  if (component.type === 'date') {
    return !String(values.value ?? '').trim() && !String(values.label ?? '').trim()
  }
  return false
}

function clientPoint(event: { clientX: number; clientY: number }) {
  const rect = canvasEl.value?.getBoundingClientRect()
  return { x: event.clientX - (rect?.left ?? 0), y: event.clientY - (rect?.top ?? 0) }
}

function startGesture(mode: RectMode, component: LayoutComponent, event: PointerEvent) {
  if (event.button > 0) return
  props.store.select(component.id)
  props.store.beginGesture()
  gesture = {
    mode,
    id: component.id,
    startX: event.clientX,
    startY: event.clientY,
    origin: { ...component.rect },
  }
  window.addEventListener('pointermove', onPointerMove)
  window.addEventListener('pointerup', onPointerUp)
  event.preventDefault()
}

function onNodePointerDown(component: LayoutComponent, event: PointerEvent) {
  startGesture('move', component, event)
}

function onResizePointerDown(component: LayoutComponent, event: PointerEvent) {
  startGesture('resize', component, event)
}

function onPointerMove(event: PointerEvent) {
  if (!gesture) return
  const dx = event.clientX - gesture.startX
  const dy = event.clientY - gesture.startY
  const origin = gesture.origin
  const rect: LayoutRect =
    gesture.mode === 'resize'
      ? { ...origin, w: origin.w + dx, h: origin.h + dy }
      : { ...origin, x: origin.x + dx, y: origin.y + dy }
  props.store.dragRect(gesture.id, rect, gesture.mode)
}

function onPointerUp() {
  if (!gesture) return
  props.store.endGesture()
  gesture = null
  window.removeEventListener('pointermove', onPointerMove)
  window.removeEventListener('pointerup', onPointerUp)
}

function onDrop(event: DragEvent) {
  const type = event.dataTransfer?.getData('text/plain') ?? ''
  if (!type) return
  const schema = schemaFor(type)
  if (!schema) return
  props.store.addComponent(type, schema, clientPoint(event))
}

onBeforeUnmount(() => {
  window.removeEventListener('pointermove', onPointerMove)
  window.removeEventListener('pointerup', onPointerUp)
})
</script>

<template>
  <div class="designer-canvas-wrap">
    <div
      ref="canvasEl"
      class="designer-canvas"
      :class="{ 'designer-canvas--grid': props.store.state.snap }"
      :style="canvasStyle"
      :data-designer-grid="props.store.state.grid"
      :data-designer-snap="String(props.store.state.snap)"
      data-control="designer-canvas"
      @dragover.prevent
      @drop.prevent="onDrop"
      @pointerdown="props.store.select(null)"
    >
      <div
        v-for="component in components"
        :key="component.id"
        class="designer-node"
        :class="{
          'designer-node--selected': isSelected(component),
          'designer-node--hidden': component.visible === false,
        }"
        :data-design-node="component.id"
        :data-design-type="component.type"
        :style="nodeStyle(component.rect)"
        @pointerdown.stop="onNodePointerDown(component, $event)"
      >
        <span class="designer-node-tag" :class="{ 'designer-node-tag--selected': isSelected(component) }">
          {{ typeLabel(component) }}
        </span>
        <span v-if="isBlank(component)" class="designer-node-placeholder">
          {{ typeLabel(component) }}
        </span>
        <component :is="rendererFor(component.type)" :node="designNode(component, schemaFor(component.type))" />
        <span v-if="component.visible === false" class="designer-hidden-badge">hidden</span>
        <span v-if="component.binding" class="designer-bound-badge">bound</span>
        <div
          v-if="isSelected(component)"
          class="designer-resize"
          data-control="designer-resize"
          @pointerdown.stop="onResizePointerDown(component, $event)"
        ></div>
      </div>
      <p v-if="components.length === 0" class="designer-empty">
        Drag a component from the palette, or click one to place it.
      </p>
    </div>
  </div>
</template>
