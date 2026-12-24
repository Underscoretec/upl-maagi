<script setup lang="ts">
/** One numbered step of an import dialog: template, file, review. */
defineProps<{ step: number; title: string; headingId: string }>()
</script>

<template>
  <section class="grid gap-2.5" :aria-labelledby="headingId">
    <h3 :id="headingId" class="flex items-center gap-2 text-sm font-medium">
      <span
        class="flex size-6 items-center justify-center rounded-full bg-primary/10 text-xs font-semibold text-primary"
        aria-hidden="true"
        >{{ step }}</span
      >
      {{ title }}
    </h3>
    <div class="grid min-w-0 gap-3 pl-8"><slot /></div>
  </section>
</template>
