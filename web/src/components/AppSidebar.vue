<script setup lang="ts">
import { computed } from 'vue'
import type { Job, JobId } from '../app/navigation'
import type { Project } from '../service'

const props = defineProps<{
  jobs: Job[]
  active: JobId
  project: Project | null
}>()

const emit = defineEmits<{ select: [id: JobId] }>()

const statusLabel = computed(() => {
  if (!props.project) return 'No project'
  return props.project.Name || 'Untitled project'
})

const statusMeta = computed(() => {
  if (!props.project) return 'Create or open a project'
  return props.project.Path || 'Unsaved · in memory'
})

const statusTone = computed(() => {
  if (!props.project) return 'idle'
  if (props.project.Dirty) return 'dirty'
  return 'ready'
})
</script>

<template>
  <aside class="app-sidebar" data-control="app-sidebar">
    <div class="sidebar-brand">
      <span class="brand-mark" aria-hidden="true">B</span>
      <span class="brand-text">
        <strong>Bento</strong>
        <small>Visual database</small>
      </span>
    </div>

    <nav class="sidebar-nav" aria-label="Workspaces">
      <button
        v-for="job in props.jobs"
        :key="job.id"
        type="button"
        class="nav-item"
        :class="{ 'nav-item--active': props.active === job.id }"
        :data-control="`nav-${job.id}`"
        :aria-current="props.active === job.id ? 'page' : undefined"
        @click="emit('select', job.id)"
      >
        <span class="nav-icon" aria-hidden="true">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
            <path v-for="(segment, index) in job.icon" :key="index" :d="segment" />
          </svg>
        </span>
        <span class="nav-text">
          <span class="nav-label">{{ job.label }}</span>
          <span class="nav-caption">{{ job.caption }}</span>
        </span>
      </button>
    </nav>

    <div class="sidebar-status" :class="`sidebar-status--${statusTone}`">
      <span class="status-dot" aria-hidden="true"></span>
      <span class="status-text">
        <strong>{{ statusLabel }}</strong>
        <small>{{ statusMeta }}</small>
      </span>
    </div>
  </aside>
</template>
