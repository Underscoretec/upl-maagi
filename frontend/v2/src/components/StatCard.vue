<script setup lang="ts">
import type { Component } from 'vue'
import { ArrowUpRight } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import type { RouteLocationRaw } from 'vue-router'
import { Card } from '@/components/ui/card'

/**
 * The one KPI card of the app. Label and value are required; everything else is
 * optional and shows only when passed: icon, change ("+12%" "vs last month"),
 * a line of detail (`hint`) and a "view details" link, which makes the
 * whole card clickable. Values arrive formatted
 * (lib/format.ts), so the card works for counts and money.
 *
 * Every card has the same height, whatever it is given: the footer is one line
 * of fixed height, and long text in it is cut (full text on hover).
 */
defineProps<{
  label: string
  value: string
  icon?: Component
  /** Formatted change and its direction, which picks the colour. */
  change?: { text: string; direction: 'up' | 'down' | 'flat' }
  /** Words after the change: "vs last month". */
  changeLabel?: string
  /** A line of detail under the number: "2 disbursements". */
  hint?: string
  hintTestid?: string
  /** The link's words: "View details". Without `to`, shown as coming soon. */
  linkText?: string
  to?: RouteLocationRaw
  /** The link's accessible name, when the words alone do not say of what. */
  linkLabel?: string
}>()

const { t } = useI18n()
</script>

<template>
  <!-- A compact card (the mockup): label and icon, the number and its change, then period and action. -->
  <Card
    class="relative flex flex-col gap-0 px-3.5 pt-4 pb-2"
    :class="to && linkText && 'transition-colors hover:bg-muted/40'"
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
    <div class="mt-0.5 flex h-4 items-center justify-between gap-x-2 text-xs">
      <p
        v-if="change && changeLabel"
        class="min-w-0 truncate text-muted-foreground"
        :title="changeLabel"
      >
        {{ changeLabel }}
      </p>
      <p
        v-if="hint"
        class="min-w-0 truncate text-muted-foreground"
        :title="hint"
        :data-testid="hintTestid"
      >
        {{ hint }}
      </p>
      <RouterLink
        v-if="linkText && to"
        :to="to"
        class="ml-auto inline-flex shrink-0 items-center gap-0.5 rounded-sm text-muted-foreground after:absolute after:inset-0 after:rounded-xl hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
        :aria-label="linkLabel"
      >
        {{ linkText }}
        <ArrowUpRight class="size-3" aria-hidden="true" />
      </RouterLink>
      <span
        v-else-if="linkText"
        class="ml-auto inline-flex shrink-0 items-center gap-0.5 text-muted-foreground/70"
        :title="t('common.comingSoon')"
      >
        {{ linkText }}
        <ArrowUpRight class="size-3" aria-hidden="true" />
      </span>
    </div>
  </Card>
</template>
