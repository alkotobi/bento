<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import DatabaseBrowser from './components/DatabaseBrowser.vue'
import LayoutDesigner from './components/LayoutDesigner.vue'
import LayoutPreview from './components/LayoutPreview.vue'
import ScriptPanel from './components/ScriptPanel.vue'
import {
  HttpTransport,
  ProjectService,
  type Project,
  type Transport,
} from './service'

const props = defineProps<{ transport?: Transport }>()
const transport = props.transport ?? new HttpTransport()
const service = new ProjectService(transport)
const projects = ref<Project[]>([])
const name = ref('')
const error = ref('')
let pollTimer: number | undefined

async function refresh() {
  error.value = ''
  try {
    projects.value = await service.list()
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Unable to list projects'
  }
}

async function create() {
  error.value = ''
  try {
    const project = await service.create(name.value)
    projects.value = [...projects.value, project]
    name.value = ''
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Unable to create project'
  }
}

async function syncName() {
  try {
    await service.setName(name.value)
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Unable to update project name'
  }
}

async function inspect() {
  try {
    const snapshot = await service.inspect()
    const nextProjects = snapshot.state.projects
    if (JSON.stringify(projects.value) !== JSON.stringify(nextProjects)) {
      projects.value = nextProjects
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
    </section>
  </main>
</template>
