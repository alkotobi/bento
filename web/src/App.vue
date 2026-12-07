<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import DatabaseBrowser from './components/DatabaseBrowser.vue'
import LayoutDesigner from './components/LayoutDesigner.vue'
import LayoutPreview from './components/LayoutPreview.vue'
import LayoutRuntimePanel from './components/LayoutRuntimePanel.vue'
import ScriptPanel from './components/ScriptPanel.vue'
import {
  HttpTransport,
  ProjectService,
  ServiceError,
  type Project,
  type Transport,
} from './service'

const props = defineProps<{ transport?: Transport }>()
const transport = props.transport ?? new HttpTransport()
const service = new ProjectService(transport)
const projects = ref<Project[]>([])
const status = ref<Project | null>(null)
const name = ref('')
const openPath = ref('')
const saveAsPath = ref('')
const notice = ref('')
const error = ref('')
let pollTimer: number | undefined

function message(cause: unknown, fallback: string): string {
  return cause instanceof Error ? cause.message : fallback
}

function isUnsaved(cause: unknown): boolean {
  return cause instanceof ServiceError && cause.code === 'unsaved_changes'
}

// runWithDiscard performs a lifecycle action that may replace a dirty project.
// On unsaved_changes it prompts once and retries with force; a declined prompt
// returns null so the caller leaves the active project untouched.
async function runWithDiscard<T>(action: (force: boolean) => Promise<T>): Promise<T | null> {
  try {
    return await action(false)
  } catch (cause) {
    if (!isUnsaved(cause)) {
      throw cause
    }
    if (!window.confirm('The current project has unsaved changes. Discard them?')) {
      return null
    }
    return await action(true)
  }
}

async function refresh() {
  error.value = ''
  try {
    projects.value = await service.list()
    status.value = projects.value[0] ?? null
    const path = status.value?.Path ?? ''
    if (path && !openPath.value) {
      openPath.value = path
    }
    if (path && !saveAsPath.value) {
      saveAsPath.value = path
    }
  } catch (cause) {
    error.value = message(cause, 'Unable to list projects')
  }
}

async function create() {
  error.value = ''
  notice.value = ''
  try {
    const project = await runWithDiscard((force) => service.create(name.value, force))
    if (!project) {
      return
    }
    projects.value = [...projects.value, project]
    status.value = project
    name.value = ''
  } catch (cause) {
    error.value = message(cause, 'Unable to create project')
  }
}

async function open() {
  error.value = ''
  notice.value = ''
  if (!openPath.value.trim()) {
    error.value = 'Enter a project path to open'
    return
  }
  try {
    const project = await runWithDiscard((force) => service.open(openPath.value, force))
    if (!project) {
      return
    }
    await refresh()
    notice.value = `Opened ${project.Name}`
  } catch (cause) {
    error.value = message(cause, 'Unable to open project')
  }
}

async function save() {
  error.value = ''
  notice.value = ''
  try {
    const project = await service.save()
    status.value = project
    await refresh()
    notice.value = 'Saved'
  } catch (cause) {
    error.value = message(cause, 'Unable to save project')
  }
}

async function saveAs() {
  error.value = ''
  notice.value = ''
  if (!saveAsPath.value.trim()) {
    error.value = 'Enter a path to save the project'
    return
  }
  try {
    const project = await service.saveAs(saveAsPath.value)
    status.value = project
    await refresh()
    notice.value = `Saved ${project.Name}`
  } catch (cause) {
    error.value = message(cause, 'Unable to save project')
  }
}

async function close() {
  error.value = ''
  notice.value = ''
  try {
    const closed = await runWithDiscard(async (force) => {
      await service.close(force)
      return true
    })
    if (!closed) {
      return
    }
    await refresh()
    notice.value = 'Closed project'
  } catch (cause) {
    error.value = message(cause, 'Unable to close project')
  }
}

async function syncName() {
  try {
    await service.setName(name.value)
  } catch (cause) {
    error.value = message(cause, 'Unable to update project name')
  }
}

async function inspect() {
  try {
    const snapshot = await service.inspect()
    const nextProjects = snapshot.state.projects
    if (JSON.stringify(projects.value) !== JSON.stringify(nextProjects)) {
      projects.value = nextProjects
      status.value = nextProjects[0] ?? null
    }
    const active = document.activeElement
    if (!(active instanceof HTMLInputElement) || active.id !== 'project-name') {
      name.value = snapshot.state.name
    }
  } catch {
    // The project refresh remains available when automation inspection is unavailable.
  }
}

onMounted(() => {
  refresh()
  pollTimer = window.setInterval(inspect, 750)
})
onUnmounted(() => {
  if (pollTimer !== undefined) {
    window.clearInterval(pollTimer)
  }
})
</script>

<template>
  <main data-control="project-screen" class="shell">
    <section class="panel">
      <header>
        <p class="eyebrow">Bento</p>
        <h1>Projects</h1>
      </header>

      <form data-control="project-create" @submit.prevent="create">
        <label for="project-name">Project name</label>
        <div class="create-row">
          <input
            id="project-name"
            data-control="project-name"
            v-model="name"
            @input="syncName"
            name="name"
            autocomplete="off"
            placeholder="Untitled project"
          />
          <button type="submit">Create project</button>
        </div>
      </form>

      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <p v-if="notice" class="notice" role="status" data-control="project-notice">{{ notice }}</p>

      <section class="project-file" data-control="project-file">
        <h2>Project file</h2>
        <p class="status" data-control="project-status">
          <template v-if="status">
            <strong>{{ status.Name }}</strong>
            <span>{{ status.Path || 'unsaved (in memory)' }}</span>
            <span v-if="status.ReadOnly" class="badge">read-only</span>
            <span v-if="status.Dirty" class="badge">unsaved changes</span>
            <span>v{{ status.FormatVersion ?? 1 }}</span>
            <span>{{ status.Layouts ?? 0 }} layouts</span>
            <span>{{ status.Assets ?? 0 }} assets</span>
            <span>{{ status.Connections ?? 0 }} connections</span>
          </template>
          <template v-else>No active project.</template>
        </p>

        <div class="file-actions">
          <button type="button" data-control="project-status-refresh" @click="refresh">Refresh status</button>
          <button type="button" data-control="project-save" @click="save">Save</button>
          <button type="button" data-control="project-close" @click="close">Close</button>
        </div>

        <form data-control="project-open-form" @submit.prevent="open">
          <label for="project-open-path">Open project</label>
          <div class="create-row">
            <input
              id="project-open-path"
              data-control="project-open-path"
              v-model="openPath"
              name="project-open-path"
              autocomplete="off"
              placeholder="/path/to/project.bento"
            />
            <button type="submit">Open</button>
          </div>
        </form>

        <form data-control="project-save-as-form" @submit.prevent="saveAs">
          <label for="project-save-as-path">Save as</label>
          <div class="create-row">
            <input
              id="project-save-as-path"
              data-control="project-save-as-path"
              v-model="saveAsPath"
              name="project-save-as-path"
              autocomplete="off"
              placeholder="/path/to/project.bento"
            />
            <button type="submit">Save as</button>
          </div>
        </form>
      </section>

      <div data-control="project-list" class="project-list">
        <article v-for="project in projects" :key="project.ID" class="project">
          <strong>{{ project.Name }}</strong>
          <span>{{ project.ID }}</span>
        </article>
        <p v-if="projects.length === 0" class="empty">No projects yet.</p>
      </div>

      <DatabaseBrowser :service="service" />

      <ScriptPanel :service="service" />

      <LayoutDesigner :service="service" />

      <LayoutPreview :service="service" />

      <LayoutRuntimePanel :service="service" />
    </section>
  </main>
</template>
