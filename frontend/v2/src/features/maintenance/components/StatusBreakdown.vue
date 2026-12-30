<script setup lang="ts">
import { computed } from 'vue'
import { ArrowRight } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { formatNumber } from '@/lib/format'
import { requestListErrorKey } from '../requests/errors'
import { REQUEST_TABS, type RequestCounts } from '../requests/types'

/**
 * Requests by status, laid out as the design's Occupancy card: a ring with the
 * completed share in the middle, the rows and a total. The stages are in order, so they share the
 * brand's hue from light to dark; "Other" (assigned, on hold, rejected,
 * cancelled…) is neutral. The legend carries every number.
 */
const props = defineProps<{
  counts?: RequestCounts
  /** The server's completion rate, so this and the card above agree. */
  rate?: number
  loading?: boolean
  isError?: boolean
  error?: unknown
  busy?: boolean
}>()
const emit = defineEmits<{ retry: [] }>()

const { t, locale } = useI18n()
const number = (value: number) => formatNumber(value, locale.value)

const TONES = {
  submitted: 'text-[color-mix(in_oklab,var(--primary)_52%,var(--card))]',
  inReview: 'text-[color-mix(in_oklab,var(--primary)_68%,var(--card))]',
  approved: 'text-[color-mix(in_oklab,var(--primary)_84%,var(--card))]',
  completed: 'text-primary',
  other: 'text-muted-foreground/40',
}
type Part = keyof typeof TONES

const parts = computed(() => {
  const counts = props.counts
  if (!counts) return []
  const stages = REQUEST_TABS.filter((tab) => tab.id !== 'all').map((tab) => ({
    id: tab.id as Part,
    count: counts[tab.id],
    status: tab.status as string | undefined,
  }))
  const other = Math.max(0, counts.all - stages.reduce((sum, part) => sum + part.count, 0))
  return [...stages, { id: 'other' as Part, count: other, status: undefined }]
})
const total = computed(() => props.counts?.all ?? 0)

const completedShare = computed(() => {
  const share =
    props.rate ?? (total.value ? ((props.counts?.completed ?? 0) / total.value) * 100 : 0)
  return new Intl.NumberFormat(locale.value, {
    style: 'percent',
    maximumFractionDigits: 1,
  }).format(share / 100)
})

/** The ring is 100 long, so a share is its own length. */
const arcs = computed(() => {
  const sum = parts.value.reduce((n, part) => n + part.count, 0)
  if (!sum) return []
  const shown = parts.value.filter((part) => part.count)
  const gap = shown.length > 1 ? 1 : 0
  let start = 0
  return shown.map((part) => {
    const length = (part.count / sum) * 100
    const arc = {
      ...part,
      dash: `${Math.max(0.5, length - gap)} ${100 - Math.max(0.5, length - gap)}`,
      offset: -start,
    }
    start += length
    return arc
  })
})
const label = (id: Part) => t(`maintenance.statusBreakdown.${id}`)
</script>

<template>
  <section
    class="@container/status flex min-w-0 flex-col rounded-xl border bg-card"
    aria-labelledby="maintenance-status-title"
    data-testid="maintenance-status"
  >
    <header class="flex flex-wrap items-start justify-between gap-2 border-b p-4">
      <div class="grid gap-0.5">
        <h2 id="maintenance-status-title" class="text-sm font-semibold">
          {{ t('maintenance.statusBreakdown.title') }}
        </h2>
        <p v-if="counts" class="text-xs text-muted-foreground">
          {{
            t('maintenance.statusBreakdown.summary', {
              done: number(counts.completed),
              total: number(total),
            })
          }}
        </p>
      </div>
      <Button variant="link" size="sm" class="h-auto p-0" as-child>
        <RouterLink :to="{ name: 'agency.maintenanceRequests' }">
          {{ t('maintenance.viewDetails') }}<ArrowRight aria-hidden="true" />
        </RouterLink>
      </Button>
    </header>

    <div
      v-if="isError"
      role="status"
      class="flex flex-wrap items-center justify-between gap-3 px-4 pt-3 text-sm text-destructive"
      data-testid="maintenance-status-error"
    >
      {{ t(requestListErrorKey(error)) }}
      <Button variant="outline" size="sm" :disabled="busy" @click="emit('retry')">
        {{ t('common.retry') }}
      </Button>
    </div>

    <div v-if="loading" class="grid justify-items-center gap-4 p-4" role="status" aria-busy="true">
      <Skeleton class="size-32 rounded-full" />
      <Skeleton class="h-20 w-full" />
    </div>
    <div
      v-else-if="counts"
      class="grid items-center justify-items-center gap-4 p-4 @sm/status:grid-cols-[auto_minmax(0,1fr)]"
    >
      <div class="relative size-32">
        <svg viewBox="0 0 36 36" class="size-full -rotate-90" aria-hidden="true">
          <circle
            cx="18"
            cy="18"
            r="15.9155"
            fill="none"
            stroke="currentColor"
            stroke-width="4"
            class="text-muted"
          />
          <circle
            v-for="arc in arcs"
            :key="arc.id"
            cx="18"
            cy="18"
            r="15.9155"
            fill="none"
            stroke="currentColor"
            stroke-width="4"
            :class="TONES[arc.id]"
            :stroke-dasharray="arc.dash"
            :stroke-dashoffset="arc.offset"
          >
            <title>{{ label(arc.id) }}: {{ number(arc.count) }}</title>
          </circle>
        </svg>
        <p class="pointer-events-none absolute inset-0 grid place-content-center text-center">
          <span class="text-xl font-semibold tabular-nums" data-testid="maintenance-status-share">
            {{ completedShare }}
          </span>
          <span class="text-[10px] tracking-wide text-muted-foreground uppercase">
            {{ t('maintenance.statusBreakdown.completed') }}
          </span>
        </p>
      </div>
      <div class="w-full text-sm">
        <ul class="grid gap-0.5">
          <li v-for="part in parts" :key="part.id" :data-testid="`maintenance-status-${part.id}`">
            <component
              :is="part.status ? 'RouterLink' : 'div'"
              v-bind="
                part.status
                  ? { to: { name: 'agency.maintenanceRequests', query: { status: part.status } } }
                  : {}
              "
              class="flex items-center gap-2 rounded-md px-1 py-1 outline-none"
              :class="
                part.status && 'hover:bg-muted/50 focus-visible:ring-3 focus-visible:ring-ring/50'
              "
            >
              <span
                class="size-2 shrink-0 rounded-[2px] bg-current"
                :class="TONES[part.id]"
                aria-hidden="true"
              />
              <span class="min-w-0 flex-1 truncate">{{ label(part.id) }}</span>
              <span class="font-medium tabular-nums">{{ number(part.count) }}</span>
            </component>
          </li>
        </ul>
        <p class="mt-1 flex justify-between border-t px-1 pt-2 text-muted-foreground">
          {{ t('maintenance.statusBreakdown.total') }}
          <span
            class="font-semibold text-foreground tabular-nums"
            data-testid="maintenance-status-total"
          >
            {{ number(total) }}
          </span>
        </p>
      </div>
    </div>
  </section>
</template>
