<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import {
  HttpTransport,
  ProjectService,
  type DatabaseResultSet,
  type DatabaseTable,
  type Project,
  type Transport,
} from './service'

const props = defineProps<{ transport?: Transport }>()
const transport = props.transport ?? new HttpTransport()
const service = new ProjectService(transport)
const projects = ref<Project[]>([])
const name = ref('')
const error = ref('')
const databaseDsn = ref(':memory:')
const databaseTables = ref<DatabaseTable[]>([])
const databaseResult = ref<DatabaseResultSet | null>(null)
const selectedTable = ref('')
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

async function connectDatabase() {
  error.value = ''
  try {
    await service.connectDatabase(databaseDsn.value)
    await refreshDatabaseSchema()
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Unable to connect to database'
  }
}

async function refreshDatabaseSchema() {
  const schema = await service.databaseSchema()
  databaseTables.value = schema.Tables ?? []
  databaseResult.value = null
  selectedTable.value = ''
}

async function browseTable(table: DatabaseTable) {
  error.value = ''
  try {
    selectedTable.value = table.Name
    databaseResult.value = await service.listDatabaseRecords(table.Name)
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Unable to list database records'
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

      <section class="database-browser" data-control="database-browser">
        <h2>Database</h2>
        <form data-control="database-connect" @submit.prevent="connectDatabase">
          <label for="database-dsn">SQLite DSN</label>
          <div class="create-row">
            <input
              id="database-dsn"
              data-control="database-dsn"
              v-model="databaseDsn"
              name="database-dsn"
              autocomplete="off"
            />
            <button type="submit">Connect</button>
          </div>
        </form>

        <div v-if="databaseTables.length > 0" class="table-browser">
          <div class="table-list" data-control="database-table-list">
            <button
              v-for="table in databaseTables"
              :key="table.Name"
              :data-control="`database-table-${table.Name}`"
              type="button"
              @click="browseTable(table)"
            >
              {{ table.Name }}
            </button>
          </div>

          <div v-if="selectedTable && databaseResult" class="record-browser">
            <h3>{{ selectedTable }}</h3>
            <table>
              <thead>
                <tr>
                  <th v-for="column in databaseResult.Columns" :key="column.Name">
                    {{ column.Name }}
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(record, rowIndex) in databaseResult.Records" :key="rowIndex">
                  <td v-for="field in record.Fields" :key="field.Name">
                    {{ field.Value === null ? 'NULL' : String(field.Value) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
        <p v-else-if="databaseTables.length === 0" class="empty">
          Connect to a SQLite database to browse its tables.
        </p>
      </section>
    </section>
  </main>
</template>
