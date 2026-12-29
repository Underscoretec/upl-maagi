<script setup lang="ts">
/** DsEmptyState: icon slot, title, description, actions slot. Use inside a card or a table body. */
defineProps<{ title: string; description?: string }>()
</script>

<template>
  <div class="flex flex-col items-center px-6 py-12 text-center">
    <span
      v-if="$slots.icon"
      class="mb-4 inline-flex h-12 w-12 items-center justify-center rounded-full bg-secondary-100 text-secondary-500"
      aria-hidden="true"
    >
      <slot name="icon" />
    </span>
    <h3 class="text-card-title text-ink">{{ title }}</h3>
    <p v-if="description" class="mt-1 max-w-sm text-body text-secondary-500">{{ description }}</p>
    <div v-if="$slots.actions" class="mt-5 flex flex-wrap items-center justify-center gap-2"><slot name="actions" /></div>
  </div>
</template>
