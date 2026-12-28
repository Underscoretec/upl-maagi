<script setup lang="ts">
import type { Fact } from '../composables/useExpenseFacts'

/** The details of an expense, as one compact grid of label / value pairs. */
defineProps<{ title: string; facts: Fact[] }>()
</script>

<template>
  <section class="@container grid gap-3 rounded-xl border bg-card p-3">
    <h2 class="text-sm font-semibold">{{ title }}</h2>
    <dl class="grid grid-cols-2 gap-x-4 gap-y-3 text-table @xl:grid-cols-3 @3xl:grid-cols-4">
      <div v-for="fact in facts" :key="fact.id" class="grid min-w-0 content-start gap-0.5">
        <dt class="text-xs text-muted-foreground">{{ fact.label }}</dt>
        <dd class="font-medium wrap-break-word" :data-testid="`expense-fact-${fact.id}`">
          <RouterLink
            v-if="fact.to"
            :to="fact.to"
            class="rounded-sm text-primary-accent underline-offset-4 hover:underline focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
          >
            {{ fact.value }}
          </RouterLink>
          <template v-else>{{ fact.value }}</template>
        </dd>
      </div>
    </dl>
  </section>
</template>
