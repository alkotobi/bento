<script setup lang="ts">
defineProps<{
  eyebrow: string
  title: string
  description: string
}>()
</script>

<template>
  <header class="workspace-header" data-control="workspace-header">
    <div class="workspace-heading">
      <p class="workspace-eyebrow">{{ eyebrow }}</p>
      <h1 class="workspace-title">{{ title }}</h1>
      <p class="workspace-description">{{ description }}</p>
    </div>
    <div class="workspace-actions">
      <slot name="actions" />
    </div>
  </header>
</template>
