<script setup lang="ts">
import type { Component } from 'vue'

/**
 * A KPI: label, big number, and optionally its change (e.g. vs last month).
 * Values arrive formatted (lib/format.ts), so the card works for counts and money.
 * The `action` slot holds a link such as "view details".
 */
defineProps<{
  label: string
  value: string
  icon?: Component
  /** Formatted change and its direction, which picks the colour. */
  change?: { text: string; direction: 'up' | 'down' | 'flat' }
  /** Words after the change: "vs last month". */
  changeLabel?: string
}>()
</script>

<template>
  <!-- A compact card (the mockup): label and icon, the number and its change, then period and action. -->
  <div
    class="flex flex-col rounded-xl border bg-background px-3.5 py-4 dark:border-input dark:bg-input/30"
    data-testid="stat-card"
  >
    <div class="flex items-start justify-between gap-2">
      <p class="pt-1 text-[10px] font-medium tracking-wide text-muted-foreground uppercase">
        {{ label }}
      </p>
      <span
        v-if="icon"
        class="flex size-7 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground"
        aria-hidden="true"
      >
        <component :is="icon" class="size-3.5" />
      </span>
    </div>
    <p class="flex items-baseline gap-2">
      <span class="text-2xl leading-none tracking-tight tabular-nums">{{ value }}</span>
      <span
        v-if="change"
        class="text-xs font-medium tabular-nums"
        :class="{
          'text-success': change.direction === 'up',
          'text-destructive': change.direction === 'down',
          'text-muted-foreground': change.direction === 'flat',
        }"
        >{{ change.text }}</span
      >
    </p>
    <div class="mt-2.5 flex flex-wrap items-center justify-between gap-x-2 gap-y-1 text-xs">
      <p v-if="change && changeLabel" class="text-muted-foreground">{{ changeLabel }}</p>
      <slot name="action" />
    </div>
  </div>
</template>
