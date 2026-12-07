<script setup lang="ts">
import { ref } from 'vue'
import { ProjectService, type ScriptResult } from '../service'

const props = defineProps<{ service: ProjectService }>()

const source = ref('bento.ping()')
const result = ref<ScriptResult | null>(null)
const error = ref('')
const running = ref(false)

function message(cause: unknown, fallback: string): string {
  return cause instanceof Error ? cause.message : fallback
}

function resultText(value: unknown): string {
  return value === undefined ? '' : JSON.stringify(value, null, 2)
}

async function run() {
  error.value = ''
  result.value = null
  running.value = true
  try {
    result.value = await props.service.runScript(source.value)
  } catch (cause) {
    error.value = message(cause, 'Unable to run script')
  } finally {
    running.value = false
  }
}
</script>

<template>
  <section class="script-panel" data-control="script-panel">
    <h2>Script</h2>
    <p class="hint">
      JavaScript runs through the same application services as the GUI and CLI.
      Use <code>bento.*</code> to call them; there is no filesystem or network access.
    </p>
    <form data-control="script-run-form" @submit.prevent="run">
      <label for="script-source">Source</label>
      <textarea
        id="script-source"
        data-control="script-source"
        v-model="source"
        rows="7"
        spellcheck="false"
      ></textarea>
      <button type="submit" data-control="script-run" :disabled="running">
        {{ running ? 'Running…' : 'Run script' }}
      </button>
    </form>

    <p v-if="error" class="error" role="alert" data-control="script-error">{{ error }}</p>

    <div v-if="result" class="script-result" data-control="script-result">
      <h3>Value</h3>
      <pre data-control="script-value">{{ resultText(result.value) }}</pre>
      <h3>Logs</h3>
      <pre data-control="script-logs">{{ result.logs.join('\n') }}</pre>
    </div>
  </section>
</template>
