<script setup lang="ts">
/** A titled card of the renter page; `actions` sits on the right of the title. */
defineProps<{ title: string }>()
</script>

<template>
  <section class="grid content-start gap-3 rounded-xl border bg-background p-4 dark:bg-input/10">
    <header class="flex flex-wrap items-center justify-between gap-2">
      <h2 class="text-sm font-medium">{{ title }}</h2>
      <slot name="actions" />
    </header>
    <slot />
  </section>
</template>
