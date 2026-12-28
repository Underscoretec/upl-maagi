<script setup lang="ts">
import type { ExpenseEvent } from '../composables/useExpenseFacts'

/** What happened to the expense, oldest first. */
defineProps<{ title: string; events: ExpenseEvent[] }>()
</script>

<template>
  <section class="grid gap-3 rounded-xl border bg-card p-3" data-testid="expense-timeline">
    <h2 class="text-sm font-semibold">{{ title }}</h2>
    <ol class="grid">
      <li
        v-for="(event, index) in events"
        :key="event.id"
        class="relative grid gap-0.5 pb-3 pl-5 text-table last:pb-0"
      >
        <span
          class="absolute top-1.5 left-0 size-2.5 rounded-full"
          :class="index === events.length - 1 ? 'bg-primary ring-4 ring-primary/15' : 'bg-border'"
          aria-hidden="true"
        />
        <span
          v-if="index < events.length - 1"
          class="absolute top-4 bottom-0 left-1 w-0.5 bg-border"
          aria-hidden="true"
        />
        <span class="font-medium">{{ event.label }}</span>
        <span class="text-muted-foreground">{{ event.date }}</span>
      </li>
    </ol>
  </section>
</template>
