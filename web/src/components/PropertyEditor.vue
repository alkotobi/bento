<script setup lang="ts">
import { computed, ref } from 'vue'
import type { LayoutAction, LayoutComponentSchema, LayoutPropertySchema } from '../service'
import type { DesignerStore } from '../designer/store'

const props = defineProps<{ store: DesignerStore; schemas: LayoutComponentSchema[] }>()

const actionError = ref('')
const selected = computed(() => props.store.selected)
const schema = computed(() =>
  selected.value ? props.schemas.find((item) => item.type === selected.value?.type) : undefined,
)
const actionIds = computed(() => Object.keys(props.store.state.layout.actions ?? {}))
const actionsText = computed(() => JSON.stringify(props.store.state.layout.actions ?? {}, null, 2))
const rectFields: { key: 'x' | 'y' | 'w' | 'h'; label: string }[] = [
  { key: 'x', label: 'X' },
  { key: 'y', label: 'Y' },
  { key: 'w', label: 'W' },
  { key: 'h', label: 'H' },
]
const bindingSource = computed(() => selected.value?.binding?.source ?? '')

function inputType(property: LayoutPropertySchema): string {
  if (property.type === 'number' || property.type === 'integer') return 'number'
  if (property.type === 'color') return 'color'
  return 'text'
}

function propValue(property: LayoutPropertySchema): unknown {
  const props = selected.value?.props
  return props && property.key in props ? props[property.key] : property.default
}

function numberValue(property: LayoutPropertySchema): number | string {
  const value = propValue(property)
  return typeof value === 'number' ? value : ''
}

function setRect(event: Event, key: 'x' | 'y' | 'w' | 'h') {
  const component = props.store.selected
  if (!component) return
  const raw = Number((event.target as HTMLInputElement).value)
  if (!Number.isFinite(raw)) return
  const value = key === 'x' || key === 'y' ? Math.max(0, raw) : Math.max(1, raw)
  props.store.setRect(component.id, { ...component.rect, [key]: value }, 'all')
}

function setProp(event: Event, property: LayoutPropertySchema) {
  const component = props.store.selected
  if (!component) return
  const target = event.target as HTMLInputElement | HTMLSelectElement
  let value: unknown
  if (property.type === 'boolean') {
    value = (target as HTMLInputElement).checked
  } else if (property.type === 'number' || property.type === 'integer') {
    const parsed = Number(target.value)
    if (!Number.isFinite(parsed)) return
    let number = property.type === 'integer' ? Math.round(parsed) : parsed
    if (property.min !== undefined) number = Math.max(property.min, number)
    if (property.max !== undefined) number = Math.min(property.max, number)
    value = number
  } else {
    value = target.value
  }
  props.store.updateProp(component.id, property.key, value)
}

function setVisible(event: Event) {
  const component = props.store.selected
  if (!component) return
  props.store.setVisible(component.id, (event.target as HTMLInputElement).checked)
}

function setBindingSource(event: Event) {
  const component = props.store.selected
  if (!component) return
  const source = (event.target as HTMLSelectElement).value
  if (!source) {
    props.store.setBinding(component.id, null)
    return
  }
  if (source === 'field') {
    props.store.setBinding(component.id, { source: 'field', field: '' })
    return
  }
  props.store.setBinding(component.id, { source: 'static', value: '' })
}

function setBindingField(event: Event) {
  const component = props.store.selected
  if (!component) return
  props.store.setBinding(component.id, { source: 'field', field: (event.target as HTMLInputElement).value })
}

function setBindingValue(event: Event) {
  const component = props.store.selected
  if (!component) return
  props.store.setBinding(component.id, { source: 'static', value: (event.target as HTMLInputElement).value })
}

function setActionRef(event: Event) {
  const component = props.store.selected
  if (!component) return
  props.store.setAction(component.id, (event.target as HTMLSelectElement).value)
}

function applyActions(event: Event) {
  actionError.value = ''
  const raw = (event.target as HTMLTextAreaElement).value
  let parsed: unknown
  try {
    parsed = JSON.parse(raw || '{}')
  } catch {
    actionError.value = 'Actions must be valid JSON.'
    return
  }
  if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
    actionError.value = 'Actions must be a JSON object keyed by id.'
    return
  }
  props.store.setActions(parsed as Record<string, LayoutAction>)
}

function deleteSelected() {
  const component = props.store.selected
  if (component) props.store.removeComponent(component.id)
}

function duplicateSelected() {
  const component = props.store.selected
  if (component) props.store.duplicateComponent(component.id)
}
</script>

<template>
  <aside class="property-editor" data-control="designer-property-editor">
    <template v-if="selected">
      <h3>{{ schema?.label ?? selected.type }}</h3>
      <p class="hint">Component <code>{{ selected.id }}</code></p>

      <fieldset>
        <legend>Position &amp; size</legend>
        <div class="property-grid">
          <label v-for="field in rectFields" :key="field.key">
            {{ field.label }}
            <input
              type="number"
              :data-control="`designer-rect-${field.key}`"
              :value="selected.rect[field.key]"
              @change="setRect($event, field.key)"
            />
          </label>
        </div>
      </fieldset>

      <fieldset>
        <legend>Appearance</legend>
        <label v-for="property in schema?.properties ?? []" :key="property.key" class="property-row">
          {{ property.label }}
          <select
            v-if="property.type === 'enum'"
            :data-control="`designer-prop-${property.key}`"
            :value="String(propValue(property) ?? '')"
            @change="setProp($event, property)"
          >
            <option v-for="member in property.enum ?? []" :key="member" :value="member">{{ member }}</option>
          </select>
          <input
            v-else-if="property.type === 'boolean'"
            type="checkbox"
            :data-control="`designer-prop-${property.key}`"
            :checked="propValue(property) === true"
            @change="setProp($event, property)"
          />
          <input
            v-else
            :type="inputType(property)"
            :data-control="`designer-prop-${property.key}`"
            :value="property.type === 'number' || property.type === 'integer' ? numberValue(property) : String(propValue(property) ?? '')"
            :min="property.min"
            :max="property.max"
            @change="setProp($event, property)"
          />
        </label>

        <label class="property-row">
          Visible
          <input
            type="checkbox"
            data-control="designer-visible"
            :checked="selected.visible !== false"
            @change="setVisible"
          />
        </label>
      </fieldset>

      <fieldset v-if="schema?.bindable">
        <legend>Data binding</legend>
        <label class="property-row">
          Source
          <select data-control="designer-binding-source" :value="bindingSource" @change="setBindingSource">
            <option value="">None</option>
            <option value="static">Static value</option>
            <option value="field">Record field</option>
          </select>
        </label>
        <label v-if="bindingSource === 'field'" class="property-row">
          Field
          <input
            type="text"
            data-control="designer-binding-field"
            :value="selected.binding?.field ?? ''"
            @change="setBindingField"
          />
        </label>
        <label v-if="bindingSource === 'static'" class="property-row">
          Value
          <input
            type="text"
            data-control="designer-binding-value"
            :value="String(selected.binding?.value ?? '')"
            @change="setBindingValue"
          />
        </label>
      </fieldset>

      <fieldset>
        <legend>Behaviour</legend>
        <label v-if="selected.type === 'button'" class="property-row">
          Action
          <select data-control="designer-action-id" :value="selected.actionId ?? ''" @change="setActionRef">
            <option value="">None</option>
            <option v-for="id in actionIds" :key="id" :value="id">{{ id }}</option>
          </select>
        </label>
        <label class="property-row">
          Actions (JSON)
          <textarea
            rows="4"
            spellcheck="false"
            data-control="designer-actions"
            :value="actionsText"
            @change="applyActions"
          ></textarea>
        </label>
        <p v-if="actionError" class="error" data-control="designer-action-error">{{ actionError }}</p>
      </fieldset>

      <div class="property-actions">
        <button type="button" data-control="designer-duplicate" @click="duplicateSelected">Duplicate</button>
        <button type="button" class="danger" data-control="designer-delete" @click="deleteSelected">Delete</button>
      </div>
    </template>
    <p v-else class="hint" data-control="designer-no-selection">
      Select a component to edit its properties.
    </p>
  </aside>
</template>
