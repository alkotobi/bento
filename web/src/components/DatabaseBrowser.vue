<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  ProjectService,
  type ConnectionConfig,
  type DatabaseCapabilities,
  type DatabaseColumn,
  type DatabaseEngine,
  type DatabaseField,
  type DatabaseRecord,
  type DatabaseResultSet,
  type DatabaseTable,
  type DatabaseTxOp,
} from '../service'

const props = defineProps<{ service: ProjectService }>()

const error = ref('')
const dsn = ref(':memory:')
const engine = ref('sqlite')
const engines = ref<DatabaseEngine[]>([])
const connections = ref<ConnectionConfig[]>([])
const newConnectionName = ref('')
const newConnectionRef = ref('')
const newConnectionMode = ref('managed')
const capabilities = ref<DatabaseCapabilities | null>(null)
const tables = ref<DatabaseTable[]>([])
const result = ref<DatabaseResultSet | null>(null)
const selectedTable = ref('')
const newValues = ref<Record<string, string>>({})
const editingRow = ref<number | null>(null)
const editValues = ref<Record<string, string>>({})
const batchMode = ref(false)
const pending = ref<DatabaseTxOp[]>([])

const columns = computed(() => result.value?.Columns ?? [])
const primaryKeyNames = computed(() => new Set(columns.value.filter((column) => column.PrimaryKey).map((column) => column.Name)))
const canEdit = computed(() => primaryKeyNames.value.size > 0)
const pendingCount = computed(() => pending.value.length)
const supportsTransactions = computed(() => capabilities.value?.transactions ?? false)

function message(cause: unknown, fallback: string): string {
  return cause instanceof Error ? cause.message : fallback
}

function resetRecordState() {
  newValues.value = {}
  editingRow.value = null
  editValues.value = {}
  pending.value = []
}

onMounted(() => {
  loadEngines()
  loadConnections()
})

// loadEngines discovers the registered engines for the connect field. Discovery
// is optional: a failure leaves the field as a free-text engine name.
async function loadEngines() {
  try {
    const list = await props.service.listDatabaseEngines()
    engines.value = list
    if (list.length > 0 && !list.some((item) => item.name === engine.value)) {
      engine.value = list[0].name
    }
  } catch {
    engines.value = []
  }
}

// loadConnections lists saved non-secret connection configs. Failures are
// non-fatal: the inline DSN connect form remains available.
async function loadConnections() {
  try {
    const saved = await props.service.listConnections()
    connections.value = saved ?? []
  } catch {
    connections.value = []
  }
}

async function connectSaved(connection: ConnectionConfig) {
  error.value = ''
  try {
    const info = await props.service.connectConnection(connection.name)
    capabilities.value = info.capabilities
    if (!info.capabilities.transactions) {
      batchMode.value = false
      pending.value = []
    }
    await refreshSchema()
  } catch (cause) {
    error.value = message(cause, 'Unable to connect using the saved connection')
  }
}

async function saveConnection() {
  error.value = ''
  try {
    if (!newConnectionName.value.trim()) {
      throw new Error('Enter a connection name')
    }
    await props.service.saveConnection({
      name: newConnectionName.value.trim(),
      engine: engine.value,
      mode: newConnectionMode.value,
      dsnRef: newConnectionRef.value.trim(),
    })
    newConnectionName.value = ''
    newConnectionRef.value = ''
    await loadConnections()
  } catch (cause) {
    error.value = message(cause, 'Unable to save connection')
  }
}

async function deleteConnection(name: string) {
  error.value = ''
  try {
    await props.service.deleteConnection(name)
    await loadConnections()
  } catch (cause) {
    error.value = message(cause, 'Unable to delete connection')
  }
}

async function connect() {
  error.value = ''
  try {
    const info = await props.service.connectDatabase(dsn.value, 'managed', engine.value)
    capabilities.value = info.capabilities
    if (!info.capabilities.transactions) {
      batchMode.value = false
      pending.value = []
    }
    await refreshSchema()
  } catch (cause) {
    error.value = message(cause, 'Unable to connect to database')
  }
}

async function refreshSchema() {
  const schema = await props.service.databaseSchema()
  tables.value = schema.Tables ?? []
  result.value = null
  selectedTable.value = ''
  resetRecordState()
}

async function browse(table: DatabaseTable) {
  error.value = ''
  try {
    selectedTable.value = table.Name
    resetRecordState()
    await loadRecords()
  } catch (cause) {
    error.value = message(cause, 'Unable to list database records')
  }
}

async function loadRecords() {
  result.value = await props.service.listDatabaseRecords(selectedTable.value)
}

function fieldValue(record: DatabaseRecord, name: string): unknown {
  return record.Fields.find((field) => field.Name === name)?.Value ?? null
}

function stringValue(value: unknown): string {
  return value === null || value === undefined ? '' : String(value)
}

function typedValue(column: DatabaseColumn, raw: string): unknown {
  const value = raw.trim()
  const type = column.Type.toUpperCase()
  if (value === '') {
    return column.Nullable ? null : ''
  }
  if (type.includes('INT')) {
    const number = Number(value)
    if (Number.isInteger(number)) {
      return number
    }
  }
  if (/(REAL|FLOA|DOUB|NUM|DEC)/.test(type)) {
    const number = Number(value)
    if (Number.isFinite(number)) {
      return number
    }
  }
  if (type.includes('BOOL')) {
    return value === '1' || value.toLowerCase() === 'true'
  }
  return raw
}

function insertFields(): DatabaseField[] {
  return columns.value.flatMap((column) => {
    const raw = newValues.value[column.Name] ?? ''
    if (raw === '' && (column.PrimaryKey || column.Nullable)) {
      return []
    }
    return [{ Name: column.Name, Value: typedValue(column, raw) }]
  })
}

function changeFields(): DatabaseField[] {
  return columns.value.flatMap((column) => {
    if (primaryKeyNames.value.has(column.Name)) {
      return []
    }
    return [{ Name: column.Name, Value: typedValue(column, editValues.value[column.Name] ?? '') }]
  })
}

function recordKey(record: DatabaseRecord): DatabaseField[] {
  return record.Fields.filter((field) => primaryKeyNames.value.has(field.Name))
}

function startEdit(index: number, record: DatabaseRecord) {
  editingRow.value = index
  const values: Record<string, string> = {}
  for (const column of columns.value) {
    values[column.Name] = stringValue(fieldValue(record, column.Name))
  }
  editValues.value = values
}

function cancelEdit() {
  editingRow.value = null
  editValues.value = {}
}

async function addRecord() {
  error.value = ''
  try {
    const fields = insertFields()
    if (fields.length === 0) {
      throw new Error('Enter a value for at least one column')
    }
    if (batchMode.value) {
      pending.value = [...pending.value, { kind: 'insert', table: selectedTable.value, fields }]
      newValues.value = {}
      return
    }
    await props.service.insertDatabaseRecord(selectedTable.value, fields)
    newValues.value = {}
    await loadRecords()
  } catch (cause) {
    error.value = message(cause, 'Unable to insert database record')
  }
}

async function saveEdit(record: DatabaseRecord) {
  error.value = ''
  try {
    const changes = changeFields()
    if (batchMode.value) {
      pending.value = [...pending.value, {
        kind: 'update',
        table: selectedTable.value,
        key: recordKey(record),
        changes,
      }]
      cancelEdit()
      return
    }
    await props.service.updateDatabaseRecord(selectedTable.value, recordKey(record), changes)
    cancelEdit()
    await loadRecords()
  } catch (cause) {
    error.value = message(cause, 'Unable to update database record')
  }
}

async function deleteRecord(record: DatabaseRecord) {
  error.value = ''
  try {
    if (batchMode.value) {
      pending.value = [...pending.value, {
        kind: 'delete',
        table: selectedTable.value,
        key: recordKey(record),
      }]
      cancelEdit()
      return
    }
    await props.service.deleteDatabaseRecord(selectedTable.value, recordKey(record))
    cancelEdit()
    await loadRecords()
  } catch (cause) {
    error.value = message(cause, 'Unable to delete database record')
  }
}

async function commitBatch() {
  error.value = ''
  if (pending.value.length === 0) {
    return
  }
  try {
    await props.service.runTransaction(pending.value)
    pending.value = []
    cancelEdit()
    await loadRecords()
  } catch (cause) {
    error.value = message(cause, 'Unable to commit transaction')
  }
}

function discardBatch() {
  pending.value = []
}
</script>

<template>
  <section class="database-browser" data-control="database-browser">
    <h2>Database</h2>

    <div v-if="connections.length > 0" class="saved-connections" data-control="saved-connections">
      <h3>Saved connections</h3>
      <ul>
        <li v-for="connection in connections" :key="connection.name">
          <span>{{ connection.name }}</span>
          <span class="hint">{{ connection.engine }} · {{ connection.mode ?? 'managed' }}</span>
          <button
            type="button"
            :data-control="`connection-connect-${connection.name}`"
            @click="connectSaved(connection)"
          >
            Connect
          </button>
          <button
            type="button"
            :data-control="`connection-delete-${connection.name}`"
            @click="deleteConnection(connection.name)"
          >
            Delete
          </button>
        </li>
      </ul>
    </div>

    <form data-control="connection-save" @submit.prevent="saveConnection">
      <h3>Save a connection</h3>
      <div class="create-row">
        <input
          data-control="connection-name"
          v-model="newConnectionName"
          placeholder="Connection name"
          autocomplete="off"
        />
        <input
          data-control="connection-dsn-ref"
          v-model="newConnectionRef"
          placeholder="Keyring DSN reference"
          autocomplete="off"
        />
        <select data-control="connection-mode" v-model="newConnectionMode">
          <option value="managed">managed</option>
          <option value="external">external</option>
        </select>
        <button type="submit">Save connection</button>
      </div>
    </form>

    <form data-control="database-connect" @submit.prevent="connect">
      <label for="database-engine">Engine</label>
      <div class="create-row">
        <input
          id="database-engine"
          data-control="database-engine"
          v-model="engine"
          name="database-engine"
          autocomplete="off"
          list="database-engine-options"
        />
        <datalist id="database-engine-options">
          <option v-for="item in engines" :key="item.name" :value="item.name" />
        </datalist>
      </div>
      <label for="database-dsn">DSN</label>
      <div class="create-row">
        <input
          id="database-dsn"
          data-control="database-dsn"
          v-model="dsn"
          name="database-dsn"
          autocomplete="off"
        />
        <button type="submit">Connect</button>
      </div>
    </form>

    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <p v-if="capabilities" class="hint" data-control="database-capabilities">
      Transactions: {{ supportsTransactions ? 'supported' : 'unsupported' }}
    </p>

    <div v-if="tables.length > 0" class="table-browser">
      <div class="table-list" data-control="database-table-list">
        <button
          v-for="table in tables"
          :key="table.Name"
          :data-control="`database-table-${table.Name}`"
          type="button"
          @click="browse(table)"
        >
          {{ table.Name }}
        </button>
      </div>

      <div v-if="selectedTable && result" class="record-browser">
        <h3>{{ selectedTable }}</h3>
        <div class="batch-bar">
          <label>
            <input
              type="checkbox"
              data-control="database-batch-toggle"
              v-model="batchMode"
              :disabled="!supportsTransactions"
            />
            Batch edits
          </label>
          <span v-if="pendingCount > 0" data-control="database-pending-count">{{ pendingCount }} pending</span>
          <button
            type="button"
            data-control="database-batch-commit"
            :disabled="pendingCount === 0 || !supportsTransactions"
            @click="commitBatch"
          >
            Commit
          </button>
          <button
            type="button"
            data-control="database-batch-discard"
            :disabled="pendingCount === 0"
            @click="discardBatch"
          >
            Discard
          </button>
        </div>
        <table>
          <thead>
            <tr>
              <th v-for="column in result.Columns" :key="column.Name">
                {{ column.Name }}
              </th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="(record, rowIndex) in result.Records" :key="rowIndex">
              <template v-if="editingRow === rowIndex">
                <td v-for="field in record.Fields" :key="field.Name">
                  <input
                    :data-control="`database-edit-${field.Name}`"
                    v-model="editValues[field.Name]"
                  />
                </td>
                <td class="record-actions">
                  <button
                    :data-control="`database-record-save-${rowIndex}`"
                    type="button"
                    @click="saveEdit(record)"
                  >
                    Save
                  </button>
                  <button
                    :data-control="`database-record-cancel-${rowIndex}`"
                    type="button"
                    @click="cancelEdit"
                  >
                    Cancel
                  </button>
                </td>
              </template>
              <template v-else>
                <td v-for="field in record.Fields" :key="field.Name">
                  {{ field.Value === null ? 'NULL' : String(field.Value) }}
                </td>
                <td class="record-actions">
                  <button
                    :data-control="`database-record-edit-${rowIndex}`"
                    type="button"
                    :disabled="!canEdit"
                    @click="startEdit(rowIndex, record)"
                  >
                    Edit
                  </button>
                  <button
                    :data-control="`database-record-delete-${rowIndex}`"
                    type="button"
                    :disabled="!canEdit"
                    @click="deleteRecord(record)"
                  >
                    Delete
                  </button>
                </td>
              </template>
            </tr>
          </tbody>
        </table>

        <form data-control="database-record-add" @submit.prevent="addRecord">
          <h4>Add record</h4>
          <div class="record-fields">
            <label v-for="column in result.Columns" :key="column.Name">
              {{ column.Name }}
              <input
                :data-control="`database-new-${column.Name}`"
                v-model="newValues[column.Name]"
              />
            </label>
          </div>
          <button type="submit">Add record</button>
        </form>
      </div>
    </div>
    <p v-else-if="tables.length === 0" class="empty">
      Connect to a SQLite database to browse its tables.
    </p>
  </section>
</template>
