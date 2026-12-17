<script setup lang="ts">
import { computed, ref } from 'vue'
import AppSidebar from './components/AppSidebar.vue'
import WorkspaceHeader from './components/WorkspaceHeader.vue'
import ProjectWorkspace from './components/ProjectWorkspace.vue'
import DatabaseBrowser from './components/DatabaseBrowser.vue'
import ScriptPanel from './components/ScriptPanel.vue'
import LayoutDesigner from './components/LayoutDesigner.vue'
import LayoutPreview from './components/LayoutPreview.vue'
import LayoutRuntimePanel from './components/LayoutRuntimePanel.vue'
import { jobs, type JobId } from './app/navigation'
import { HttpTransport, ProjectService, type Project, type Transport } from './service'

const props = defineProps<{ transport?: Transport }>()
const service = new ProjectService(props.transport ?? new HttpTransport())

const activeJob = ref<JobId>('projects')
const activeProject = ref<Project | null>(null)
const activeMeta = computed(() => jobs.find((job) => job.id === activeJob.value) ?? jobs[0])

function selectJob(id: JobId) {
  activeJob.value = id
}
</script>

<template>
  <div class="app-shell" data-control="app-shell">
    <AppSidebar
      :jobs="jobs"
      :active="activeJob"
      :project="activeProject"
      @select="selectJob"
    />

    <div class="app-main">
      <WorkspaceHeader
        :eyebrow="activeMeta.eyebrow"
        :title="activeMeta.label"
        :description="activeMeta.description"
      />

      <div class="app-content">
        <ProjectWorkspace
          v-if="activeJob === 'projects'"
          :service="service"
          @status="activeProject = $event"
        />
        <DatabaseBrowser v-else-if="activeJob === 'database'" :service="service" />
        <ScriptPanel v-else-if="activeJob === 'script'" :service="service" />
        <LayoutDesigner v-else-if="activeJob === 'designer'" :service="service" />
        <LayoutPreview v-else-if="activeJob === 'preview'" :service="service" />
        <LayoutRuntimePanel v-else-if="activeJob === 'runtime'" :service="service" />
      </div>
    </div>
  </div>
</template>
