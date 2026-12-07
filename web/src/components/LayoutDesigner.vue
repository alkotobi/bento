<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import type {
  LayoutComponentSchema,
  LayoutRenderModel,
  ProjectService,
  SavedLayout,
} from '../service'
import { DesignerStore, emptyLayout } from '../designer/store'
import DesignerCanvas from './DesignerCanvas.vue'
import DesignerPalette from './DesignerPalette.vue'
import PropertyEditor from './PropertyEditor.vue'
import LayoutRenderer from '../layout/LayoutRenderer.vue'

const props = defineProps<{ service: ProjectService }>()

const store = new DesignerStore(emptyLayout())
const schemas = ref<LayoutComponentSchema[]>([])
const savedLayouts = ref<SavedLayout[]>([])
const savedId = ref('')
const canvasWidth = ref(720)
const preview = ref(false)
const previewWidth = ref(1024)
const previewDataText = ref('{}')
const previewModel = ref<LayoutRenderModel | null>(null)
const busy = ref(false)
const error = ref('')
const status = ref('')

const layoutName = computed({
  get: () => store.state.layout.name ?? '',
  set: (value: string) => store.setName(value),
})
const grid = computed({
  get: () => store.state.grid,
  set: (value: number) => store.setGrid(Number(value)),
})
const snap = computed({
  get: () => store.state.snap,
  set: (value: boolean) => store.setSnap(value),
})

function message(cause: unknown, fallback: string): string {
  return cause instanceof Error ? cause.message : fallback
}

function issueText(issues: { path: string; message: string }[]): string {
  return issues.map((issue) => `${issue.path}: ${issue.message}`).join('; ')
}

async function loadSchemas() {
  try {
    const result = await props.service.listLayoutComponents()
    schemas.value = Array.isArray(result.components) ? result.components : []
  } catch {
    schemas.value = []
  }
}

async function refreshSaved() {
  try {
    const result = await props.service.listLayouts()
    savedLayouts.value = Array.isArray(result) ? result : []
  } catch {
    savedLayouts.value = []
  }
}

function addComponent(type: string) {
  const schema = schemas.value.find((item) => item.type === type)
  store.addComponent(type, schema)
}

async function save() {
  busy.value = true
  error.value = ''
  status.value = ''
  try {
    const saved = await props.service.saveLayout(store.state.layout, store.state.savedId)
    store.markSaved(saved.id)
    savedId.value = saved.id
    status.value = `Saved as ${saved.id}.`
    await refreshSaved()
  } catch (cause) {
    error.value = message(cause, 'Unable to save layout')
  } finally {
    busy.value = false
  }
}

async function loadSelected(event: Event) {
  const id = (event.target as HTMLSelectElement).value
  if (!id) return
  busy.value = true
  error.value = ''
  status.value = ''
  try {
    const saved = await props.service.getLayout(id)
    store.load(saved.layout, saved.id)
    savedId.value = saved.id
    previewModel.value = null
    status.value = `Opened ${saved.id}.`
  } catch (cause) {
    error.value = message(cause, 'Unable to load layout')
  } finally {
    busy.value = false
  }
}

async function deleteSelectedSaved() {
  if (!savedId.value) return
  busy.value = true
  error.value = ''
  try {
    await props.service.deleteLayout(savedId.value)
    savedId.value = ''
    await refreshSaved()
    status.value = 'Saved layout deleted.'
  } catch (cause) {
    error.value = message(cause, 'Unable to delete layout')
  } finally {
    busy.value = false
  }
}

function newLayout() {
  store.load(emptyLayout())
  savedId.value = ''
  previewModel.value = null
  status.value = 'Started a new layout.'
  error.value = ''
}

function parsePreviewData(): Record<string, unknown> | null {
  if (!previewDataText.value.trim()) return {}
  try {
    const parsed = JSON.parse(previewDataText.value) as unknown
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      throw new Error('record data must be a JSON object')
    }
    return parsed as Record<string, unknown>
  } catch (cause) {
    error.value = `Preview data: ${message(cause, 'invalid JSON')}`
    return null
  }
}

async function refreshPreview() {
  const data = parsePreviewData()
  if (data === null) return
  busy.value = true
  error.value = ''
  try {
    const validation = await props.service.validateLayout(store.state.layout)
    if (!validation.valid) {
      previewModel.value = null
      error.value = issueText(validation.issues)
      return
    }
    previewModel.value = await props.service.resolveLayout(
      store.state.layout,
      Math.max(1, Math.round(previewWidth.value || 0)),
      data,
    )
  } catch (cause) {
    previewModel.value = null
    error.value = message(cause, 'Unable to render preview')
  } finally {
    busy.value = false
  }
}

async function togglePreview() {
  preview.value = !preview.value
  if (preview.value) await refreshPreview()
}

function onKeydown(event: KeyboardEvent) {
  const target = event.target as HTMLElement | null
  const tag = target?.tagName ?? ''
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return

  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'z') {
    event.preventDefault()
    if (event.shiftKey) store.redo()
    else store.undo()
    return
  }
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'y') {
    event.preventDefault()
    store.redo()
    return
  }
  const selectedId = store.state.selectedId
  if ((event.key === 'Backspace' || event.key === 'Delete') && selectedId) {
    event.preventDefault()
    store.removeComponent(selectedId)
  }
}

onMounted(() => {
  loadSchemas()
  refreshSaved()
  window.addEventListener('keydown', onKeydown)
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <section class="layout-designer" data-control="layout-designer">
    <header class="designer-header">
      <div>
        <h2>Designer</h2>
        <p class="hint">
          Drag components onto the canvas, snap them to the grid, and edit their properties.
          Saving validates through the shared layout engine.
        </p>
      </div>
    </header>

    <div class="designer-toolbar">
      <label class="toolbar-field">
        Name
        <input v-model="layoutName" data-control="designer-name" autocomplete="off" />
      </label>
      <div class="designer-buttons">
        <button type="button" data-control="designer-new" @click="newLayout">New</button>
        <button type="button" data-control="designer-save" :disabled="busy" @click="save">Save</button>
        <button
          type="button"
          data-control="designer-undo"
          :disabled="!store.canUndo"
          @click="store.undo()"
        >
          Undo
        </button>
        <button
          type="button"
          data-control="designer-redo"
          :disabled="!store.canRedo"
          @click="store.redo()"
        >
          Redo
        </button>
        <button type="button" data-control="designer-preview-toggle" @click="togglePreview">
          {{ preview ? 'Back to design' : 'Preview' }}
        </button>
      </div>
      <label class="toolbar-field">
        Saved
        <select data-control="designer-saved" :value="savedId" @change="loadSelected">
          <option value="">Choose a saved layout…</option>
          <option v-for="saved in savedLayouts" :key="saved.id" :value="saved.id">
            {{ saved.id }} — {{ saved.name || 'Untitled' }}
          </option>
        </select>
      </label>
      <button
        type="button"
        data-control="designer-delete-saved"
        class="danger"
        :disabled="!savedId || busy"
        @click="deleteSelectedSaved"
      >
        Delete saved
      </button>
      <label class="toolbar-field">
        Grid
        <input v-model.number="grid" data-control="designer-grid" type="number" min="1" max="200" />
      </label>
      <label class="toolbar-check">
        <input v-model="snap" data-control="designer-snap" type="checkbox" />
        Snap
      </label>
      <span class="designer-dirty" data-control="designer-dirty">
        {{ store.dirty ? 'Unsaved changes' : 'Saved' }}
      </span>
    </div>

    <p v-if="error" class="error" role="alert" data-control="designer-error">{{ error }}</p>
    <p v-if="status" class="hint" data-control="designer-status">{{ status }}</p>

    <div v-if="!preview" class="designer-body">
      <DesignerPalette :schemas="schemas" @add="addComponent" />
      <div class="designer-main">
        <div class="designer-canvas-bar">
          <label class="toolbar-field">
            Canvas width
            <input v-model.number="canvasWidth" data-control="designer-canvas-width" type="number" min="320" />
          </label>
        </div>
        <DesignerCanvas :store="store" :schemas="schemas" :width="canvasWidth" />
      </div>
      <PropertyEditor :store="store" :schemas="schemas" />
    </div>

    <div v-else class="designer-preview">
      <div class="designer-preview-bar">
        <label class="toolbar-field">
          Preview width
          <input v-model.number="previewWidth" data-control="designer-preview-width" type="number" min="1" />
        </label>
        <button type="button" data-control="designer-preview-refresh" :disabled="busy" @click="refreshPreview">
          Refresh preview
        </button>
      </div>
      <label class="preview-data">
        Record data (JSON)
        <textarea
          v-model="previewDataText"
          data-control="designer-preview-data"
          rows="4"
          spellcheck="false"
        ></textarea>
      </label>
      <div v-if="previewModel" class="layout-stage" data-control="designer-preview-stage">
        <LayoutRenderer :model="previewModel" />
      </div>
    </div>
  </section>
</template>
