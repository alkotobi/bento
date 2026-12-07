<script setup lang="ts">
import { ref } from 'vue'
import { ProjectService, type Layout, type LayoutIssue, type LayoutRenderModel } from '../service'
import LayoutRenderer from '../layout/LayoutRenderer.vue'
import { sampleData, sampleLayout } from '../layout/sample'

const props = defineProps<{ service: ProjectService }>()

const source = ref(JSON.stringify(sampleLayout, null, 2))
const dataText = ref(JSON.stringify(sampleData, null, 2))
const width = ref(1024)
const model = ref<LayoutRenderModel | null>(null)
const issues = ref<LayoutIssue[]>([])
const valid = ref<boolean | null>(null)
const error = ref('')
const busy = ref(false)

function message(cause: unknown, fallback: string): string {
  return cause instanceof Error ? cause.message : fallback
}

function parseLayout(): Layout | null {
  try {
    return JSON.parse(source.value) as Layout
  } catch (cause) {
    error.value = `Layout JSON: ${message(cause, 'invalid JSON')}`
    return null
  }
}

function parseData(): Record<string, unknown> | null {
  if (!dataText.value.trim()) return {}
  try {
    const parsed = JSON.parse(dataText.value) as unknown
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      throw new Error('record data must be a JSON object')
    }
    return parsed as Record<string, unknown>
  } catch (cause) {
    error.value = `Record data: ${message(cause, 'invalid JSON')}`
    return null
  }
}

function reset() {
  error.value = ''
  issues.value = []
  valid.value = null
}

async function validate() {
  reset()
  const layout = parseLayout()
  if (!layout) return
  busy.value = true
  try {
    const result = await props.service.validateLayout(layout)
    issues.value = result.issues
    valid.value = result.valid
  } catch (cause) {
    error.value = message(cause, 'Unable to validate layout')
  } finally {
    busy.value = false
  }
}

async function render() {
  reset()
  const layout = parseLayout()
  if (!layout) return
  const data = parseData()
  if (data === null) return
  const pixels = Math.max(1, Math.round(width.value || 0))
  busy.value = true
  try {
    const result = await props.service.validateLayout(layout)
    issues.value = result.issues
    valid.value = result.valid
    if (!result.valid) {
      model.value = null
      return
    }
    model.value = await props.service.resolveLayout(layout, pixels, data)
  } catch (cause) {
    model.value = null
    error.value = message(cause, 'Unable to render layout')
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section class="layout-preview" data-control="layout-preview">
    <h2>Layout</h2>
    <p class="hint">
      Layouts are versioned JSON resolved by the shared engine, then rendered by a custom
      Vue renderer. Edit the JSON, bind record data, and preview it at a target width.
    </p>

    <form data-control="layout-form" @submit.prevent="render">
      <label for="layout-json">Layout JSON</label>
      <textarea
        id="layout-json"
        data-control="layout-json"
        v-model="source"
        rows="12"
        spellcheck="false"
      ></textarea>

      <label for="layout-data">Record data (JSON)</label>
      <textarea
        id="layout-data"
        data-control="layout-data"
        v-model="dataText"
        rows="4"
        spellcheck="false"
      ></textarea>

      <label for="layout-width">Preview width (px)</label>
      <input
        id="layout-width"
        data-control="layout-width"
        type="number"
        min="1"
        v-model.number="width"
      />

      <div class="layout-actions">
        <button type="submit" data-control="layout-render" :disabled="busy">
          {{ busy ? 'Working…' : 'Render layout' }}
        </button>
        <button type="button" data-control="layout-validate" :disabled="busy" @click="validate">
          Validate
        </button>
      </div>
    </form>

    <p v-if="error" class="error" role="alert" data-control="layout-error">{{ error }}</p>
    <p v-if="valid === true && issues.length === 0" class="hint" data-control="layout-valid">
      Layout is valid.
    </p>

    <ul v-if="issues.length" class="layout-issues" data-control="layout-issues">
      <li v-for="issue in issues" :key="`${issue.path}-${issue.code}`">
        <code>{{ issue.path }}</code> {{ issue.message }}
      </li>
    </ul>

    <div v-if="model" class="layout-stage" data-control="layout-stage">
      <LayoutRenderer :model="model" />
    </div>
  </section>
</template>
