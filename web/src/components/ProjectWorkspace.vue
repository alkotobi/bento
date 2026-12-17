<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import {
  type Project,
  type ProjectService,
  ServiceError,
} from '../service'

const props = defineProps<{ service: ProjectService }>()
const emit = defineEmits<{ status: [project: Project | null] }>()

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

// setStatus keeps the local active project and the shell's sidebar badge in
// sync through a single emit point.
function setStatus(project: Project | null) {
  status.value = project
  emit('status', project)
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
    projects.value = await props.service.list()
    setStatus(projects.value[0] ?? null)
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
    const project = await runWithDiscard((force) => props.service.create(name.value, force))
    if (!project) {
      return
    }
    projects.value = [...projects.value, project]
    setStatus(project)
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
    const project = await runWithDiscard((force) => props.service.open(openPath.value, force))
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
    const project = await props.service.save()
    setStatus(project)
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
    const project = await props.service.saveAs(saveAsPath.value)
    setStatus(project)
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
      await props.service.close(force)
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
    await props.service.setName(name.value)
  } catch (cause) {
    error.value = message(cause, 'Unable to update project name')
  }
}

async function inspect() {
  try {
    const snapshot = await props.service.inspect()
    const nextProjects = snapshot.state.projects
    if (JSON.stringify(projects.value) !== JSON.stringify(nextProjects)) {
      projects.value = nextProjects
      setStatus(nextProjects[0] ?? null)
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
  <section class="project-workspace" data-control="project-screen">
    <section class="card project-overview" data-control="project-file">
      <div class="card-head">
        <div class="project-status" data-control="project-status">
          <p class="eyebrow">Active project</p>
          <template v-if="status">
            <h2 class="project-status-name">{{ status.Name }}</h2>
            <p class="project-status-path">{{ status.Path || 'Unsaved · in memory' }}</p>
          </template>
          <template v-else>
            <h2 class="project-status-name">No active project</h2>
            <p class="project-status-path">Create a project or open an existing one below.</p>
          </template>
        </div>
        <div class="file-actions">
          <button type="button" class="btn btn--ghost" data-control="project-status-refresh" @click="refresh">
            Refresh
          </button>
          <button type="button" class="btn" data-control="project-save" @click="save">Save</button>
          <button type="button" class="btn btn--ghost" data-control="project-close" @click="close">Close</button>
        </div>
      </div>

      <div v-if="status" class="chip-row">
        <span v-if="status.ReadOnly" class="chip">Read-only</span>
        <span v-if="status.Dirty" class="chip chip--warn">Unsaved changes</span>
        <span class="chip">Format v{{ status.FormatVersion ?? 1 }}</span>
        <span class="chip">{{ status.Layouts ?? 0 }} layouts</span>
        <span class="chip">{{ status.Assets ?? 0 }} assets</span>
        <span class="chip">{{ status.Connections ?? 0 }} connections</span>
      </div>

      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <p v-if="notice" class="notice" role="status" data-control="project-notice">{{ notice }}</p>
    </section>

    <div class="project-forms">
      <section class="card">
        <h3>New project</h3>
        <p class="hint">Give your project a name and start with an empty workspace.</p>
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
            <button type="submit" class="btn">Create</button>
          </div>
        </form>
      </section>

      <section class="card">
        <h3>Open project</h3>
        <p class="hint">Load a project file from disk into the active slot.</p>
        <form data-control="project-open-form" @submit.prevent="open">
          <label for="project-open-path">Project path</label>
          <div class="create-row">
            <input
              id="project-open-path"
              data-control="project-open-path"
              v-model="openPath"
              name="project-open-path"
              autocomplete="off"
              placeholder="/path/to/project.bento"
            />
            <button type="submit" class="btn">Open</button>
          </div>
        </form>
      </section>

      <section class="card">
        <h3>Save as</h3>
        <p class="hint">Write the active project to a new location.</p>
        <form data-control="project-save-as-form" @submit.prevent="saveAs">
          <label for="project-save-as-path">Destination path</label>
          <div class="create-row">
            <input
              id="project-save-as-path"
              data-control="project-save-as-path"
              v-model="saveAsPath"
              name="project-save-as-path"
              autocomplete="off"
              placeholder="/path/to/project.bento"
            />
            <button type="submit" class="btn">Save as</button>
          </div>
        </form>
      </section>
    </div>

    <section class="card">
      <div class="card-head">
        <h3>Projects</h3>
        <span class="chip">{{ projects.length }} total</span>
      </div>
      <div data-control="project-list" class="project-list">
        <article v-for="project in projects" :key="project.ID" class="project">
          <span class="project-avatar" aria-hidden="true">{{ (project.Name || 'P').slice(0, 1).toUpperCase() }}</span>
          <span class="project-info">
            <strong>{{ project.Name }}</strong>
            <span>{{ project.Path || project.ID }}</span>
          </span>
        </article>
        <p v-if="projects.length === 0" class="empty">No projects yet. Create your first one above.</p>
      </div>
    </section>
  </section>
</template>
