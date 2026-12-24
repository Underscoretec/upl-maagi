<script setup lang="ts">
import type { RouteLocationRaw } from 'vue-router'

export interface SummaryItem {
  id: string
  label: string
  value: string
  hint?: string
  /** Makes the value a link to where the fact lives. */
  to?: RouteLocationRaw
  /** The hint needs attention: something owed, something ending soon. */
  warn?: boolean
}

/** A record page's key facts, read in one glance under its title. */
defineProps<{ items: SummaryItem[] }>()
</script>

<template>
  <!-- The 1px gap over the border colour draws the dividers, however the cells wrap. -->
  <dl
    class="grid grid-cols-2 gap-px overflow-hidden rounded-xl border bg-border lg:auto-cols-fr lg:grid-flow-col lg:grid-cols-none"
  >
    <div
      v-for="item in items"
      :key="item.id"
      class="grid min-w-0 content-start gap-0.5 bg-background p-4"
      :data-testid="`summary-${item.id}`"
    >
      <dt class="text-xs text-muted-foreground">{{ item.label }}</dt>
      <dd class="truncate text-base font-semibold tabular-nums" :title="item.value">
        <RouterLink
          v-if="item.to"
          :to="item.to"
          class="rounded-sm text-primary hover:underline focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          {{ item.value }}
        </RouterLink>
        <template v-else>{{ item.value }}</template>
      </dd>
      <dd
        v-if="item.hint"
        class="truncate text-xs tabular-nums"
        :class="item.warn ? 'font-medium text-destructive' : 'text-muted-foreground'"
      >
        {{ item.hint }}
      </dd>
    </div>
  </dl>
</template>
