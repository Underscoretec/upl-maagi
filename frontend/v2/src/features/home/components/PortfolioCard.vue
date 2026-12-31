<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { formatNumber } from '@/lib/format'
import { clampRate, portfolioParts, type PortfolioPart } from '../display'
import type { Portfolio } from '../types'
import DashboardCard from './DashboardCard.vue'
import DashboardRow from './DashboardRow.vue'

const props = defineProps<{ portfolio?: Portfolio; rate?: number; loading?: boolean }>()

const { t, locale } = useI18n()
const number = (value: number) => formatNumber(value, locale.value)

const TONES: Record<PortfolioPart['id'], string> = {
  rented: 'text-primary',
  vacant: 'text-muted-foreground/30',
  reserved: 'text-violet',
  maintenance: 'text-warning',
  other: 'text-muted-foreground/60',
}

const view = computed(() => (props.portfolio ? portfolioParts(props.portfolio) : undefined))

/** The ring is 100 long, so a share is its own length. */
const arcs = computed(() => {
  const total = view.value?.total
  if (!total) return []
  let start = 0
  return view.value!.parts.map((part) => {
    const length = (part.count / total) * 100
    const arc = { id: part.id, dash: `${length} ${100 - length}`, offset: -start }
    start += length
    return arc
  })
})

const share = computed(() =>
  view.value?.total
    ? new Intl.NumberFormat(locale.value, { style: 'percent', maximumFractionDigits: 1 }).format(
        clampRate(props.rate ?? 0) / 100,
      )
    : '—',
)
const to = { name: 'agency.properties' }
</script>

<template>
  <DashboardCard
    :title="t('dashboard.portfolio.title')"
    :to="to"
    :loading="loading"
    data-testid="portfolio-card"
  >
    <div v-if="view" class="flex flex-wrap items-center justify-center gap-4">
      <div class="relative size-28 shrink-0">
        <svg viewBox="0 0 36 36" class="size-full -rotate-90" aria-hidden="true">
          <circle
            cx="18"
            cy="18"
            r="15.9155"
            fill="none"
            stroke="currentColor"
            stroke-width="3.5"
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
            stroke-width="3.5"
            :class="TONES[arc.id]"
            :stroke-dasharray="arc.dash"
            :stroke-dashoffset="arc.offset"
          />
        </svg>
        <p class="absolute inset-0 grid place-content-center text-center">
          <span class="text-xl font-semibold tabular-nums">{{ share }}</span>
          <span class="text-[10px] tracking-wide text-muted-foreground uppercase">
            {{ t('dashboard.portfolio.occupancy') }}
          </span>
        </p>
      </div>
      <div class="min-w-40 flex-1">
        <ul>
          <li v-for="part in view.parts" :key="part.id">
            <DashboardRow :to="to" :data-testid="`portfolio-${part.id}`">
              <span
                class="size-2 shrink-0 rounded-full bg-current"
                :class="TONES[part.id]"
                aria-hidden="true"
              />
              <span class="min-w-0 flex-1 break-words">{{
                t(`dashboard.portfolio.${part.id}`)
              }}</span>
              <span class="font-medium tabular-nums">{{ number(part.count) }}</span>
            </DashboardRow>
          </li>
        </ul>
        <p class="mt-1 flex justify-between border-t px-1 pt-2 text-sm text-muted-foreground">
          {{ t('dashboard.portfolio.total') }}
          <span class="font-semibold text-foreground tabular-nums">{{ number(view.total) }}</span>
        </p>
      </div>
    </div>
  </DashboardCard>
</template>
