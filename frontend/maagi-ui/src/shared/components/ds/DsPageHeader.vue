<script setup lang="ts">
/** DsPageHeader: the page h1 (24 px / 700), optional subtitle, eyebrow (breadcrumbs) and actions slots. */
defineProps<{ title: string; subtitle?: string }>()
</script>

<template>
  <header class="flex flex-wrap items-start justify-between gap-4">
    <div class="min-w-0">
      <div v-if="$slots.eyebrow" class="mb-1 text-caption text-secondary-500"><slot name="eyebrow" /></div>
      <h1 class="text-page-title text-ink">{{ title }}</h1>
      <p v-if="subtitle" class="mt-1 text-body text-secondary-500">{{ subtitle }}</p>
    </div>
    <div v-if="$slots.actions" class="flex flex-wrap items-center gap-2"><slot name="actions" /></div>
  </header>
</template>
