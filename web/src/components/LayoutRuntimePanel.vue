<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ProjectService, type SavedLayout } from '../service'
import LayoutRuntime from '../layout/LayoutRuntime.vue'

const props = defineProps<{ service: ProjectService }>()

const layouts = ref<SavedLayout[]>([])
const layoutId = ref('')
const table = ref('')
const recordId = ref('')
const keyField = ref('id')
const error = ref('')

function message(cause: unknown, fallback: string): string {
  return cause instanceof Error ? cause.message : fallback
}

async function refresh() {
  error.value = ''
  try {
    layouts.value = await props.service.listLayouts()
    if (!layoutId.value && layouts.value.length > 0) {
      layoutId.value = layouts.value[0].id
    }
  } catch (cause) {
    error.value = message(cause, 'Unable to list layouts')
  }
}

onMounted(refresh)
</script>

<template>
  <section class="layout-runtime-panel" data-control="layout-runtime-panel">
    <header>
      <h2>Run</h2>
      <p class="hint">
        Open a saved layout as a screen. Record-detail layouts load the record by key and
        forms submit through the shared services.
      </p>
    </header>

    <div class="runtime-toolbar">
      <label class="toolbar-field">
        Layout
        <select v-model="layoutId" data-control="runtime-layout">
          <option value="">Choose a layout…</option>
          <option v-for="saved in layouts" :key="saved.id" :value="saved.id">
            {{ saved.id }} — {{ saved.name || 'Untitled' }}
          </option>
        </select>
      </label>
      <button type="button" data-control="runtime-refresh" @click="refresh">Refresh layouts</button>
      <label class="toolbar-field">
        Table
        <input v-model="table" data-control="runtime-table" autocomplete="off" placeholder="people" />
      </label>
      <label class="toolbar-field">
        Record id
        <input v-model="recordId" data-control="runtime-record" autocomplete="off" />
      </label>
      <label class="toolbar-field">
        Key field
        <input v-model="keyField" data-control="runtime-key" autocomplete="off" />
      </label>
    </div>

    <p v-if="error" class="error" role="alert" data-control="runtime-list-error">{{ error }}</p>

    <LayoutRuntime
      v-if="layoutId"
      :service="service"
      :layout-id="layoutId"
      :record-id="recordId"
      :table="table"
      :key-field="keyField"
    />
  </section>
</template>
