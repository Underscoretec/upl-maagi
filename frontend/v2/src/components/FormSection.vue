<script setup lang="ts">
/** A titled block of a long form: "Contact", "Address (optional)"… */
defineProps<{ title: string; description?: string }>()
</script>

<template>
  <section class="grid gap-4 rounded-xl border bg-background p-4 sm:p-6 dark:bg-input/10">
    <header class="grid gap-1">
      <h2 class="text-base font-medium">{{ title }}</h2>
      <p v-if="description" class="text-sm text-muted-foreground">{{ description }}</p>
    </header>
    <slot />
  </section>
</template>
