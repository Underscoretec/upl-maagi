<template>
  <section class="bg-white shadow rounded-lg">
    <div
      v-if="title || $slots.actions"
      class="px-4 py-5 sm:px-6 flex items-start justify-between gap-4 border-b border-gray-100"
    >
      <div>
        <h3 class="text-lg font-medium text-gray-900">{{ title }}</h3>
        <p v-if="description" class="mt-1 text-sm text-gray-500 max-w-3xl">{{ description }}</p>
      </div>
      <div v-if="$slots.actions" class="flex-shrink-0">
        <slot name="actions" />
      </div>
    </div>
    <div class="px-4 py-5 sm:p-6">
      <slot />
    </div>
  </section>
</template>

<script setup lang="ts">
// Uniform settings card — matches the editor components' chrome
// (bg-white shadow rounded-lg + px-4 py-5 sm:p-6, h3 text-lg font-medium header).
// Used to give AccountingSettings' bare sub-blocks the same look as the editor
// cards so the Finance & Payments section reads as one consistent stack.
defineProps<{ title?: string; description?: string }>()
</script>
