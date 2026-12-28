<script setup lang="ts">
/** A titled part of a step, separated from the one above by a line. */
defineProps<{ title: string; description?: string }>()
</script>

<template>
  <section class="grid gap-4 border-t pt-5 first:border-t-0 first:pt-0">
    <header class="grid gap-1">
      <h3 class="text-table font-medium">{{ title }}</h3>
      <p v-if="description" class="text-table text-muted-foreground">{{ description }}</p>
    </header>
    <slot />
  </section>
</template>
