<template>
  <RouterLink
    :to="{ name: to }"
    :data-testid="`cfg-navrow-${to}`"
    class="group flex items-center gap-4 bg-white rounded-lg shadow px-4 py-3 hover:shadow-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500 transition"
  >
    <span class="text-xl flex-shrink-0" aria-hidden="true">{{ icon }}</span>
    <span class="min-w-0 flex-1">
      <span class="block text-sm font-medium text-gray-900">{{ title }}</span>
      <span v-if="description" class="block text-xs text-gray-500 truncate">{{ description }}</span>
    </span>
    <span v-if="meta" class="text-xs text-gray-400 flex-shrink-0">{{ meta }}</span>
    <svg class="w-4 h-4 text-gray-400 flex-shrink-0 group-hover:text-gray-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
    </svg>
  </RouterLink>
</template>

<script setup lang="ts">
import { RouterLink } from 'vue-router'

// A compact navigation row (icon + title + description + chevron) used by the
// Configuration shell for sections that open a full management page rather than
// an inline editor. Replaces the old link-tile cards.
defineProps<{
  to: string
  icon: string
  title: string
  description?: string
  meta?: string
}>()
</script>
