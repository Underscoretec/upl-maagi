<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { formatNumber } from '@/lib/format'
import { axisMax, ENGAGEMENT_BUCKETS, type EngagementBucket, type EngagementRow } from '../display'
import DashboardCard from './DashboardCard.vue'
import DashboardError from './DashboardError.vue'

/** `error`: the status split did not load; `stale`: the split on screen is from before. */
const props = defineProps<{
  rows: EngagementRow[]
  loading?: boolean
  error?: unknown
  stale?: boolean
  busy?: boolean
}>()
const emit = defineEmits<{ retry: [] }>()

const { t, te, locale } = useI18n()
const number = (value: number) => formatNumber(value, locale.value)

const TONES: Record<EngagementBucket, string> = {
  active: 'bg-primary',
  setup: 'bg-primary/45',
  closed: 'bg-muted-foreground/35',
}

const max = computed(() => axisMax(Math.max(0, ...props.rows.map((row) => row.total))))
const ticks = computed(() => [0, 1, 2, 3, 4, 5].map((i) => (max.value / 5) * i))
const typeLabel = (type: string) => {
  const key = `dashboard.engagements.types.${type}`
  return te(key) ? t(key) : type
}
/** The whole row in words, for readers who cannot see the bar. */
const summary = (row: EngagementRow) =>
  ENGAGEMENT_BUCKETS.filter((b) => row.buckets[b])
    .map((b) => `${t(`dashboard.engagements.${b}`)}: ${number(row.buckets[b])}`)
    .join(', ')
</script>

<template>
  <DashboardCard
    :title="t('dashboard.engagements.title')"
    :to="{ name: 'agency.engagements' }"
    :loading="loading"
    data-testid="engagements-card"
  >
    <DashboardError
      v-if="error"
      class="mb-2"
      :error="error"
      :stale="stale"
      :busy="busy"
      @retry="emit('retry')"
    />
    <p v-if="!rows.length" class="text-sm text-muted-foreground">
      {{ t('dashboard.engagements.empty') }}
    </p>
    <div v-else class="grid grid-cols-[auto_minmax(0,1fr)] items-center gap-x-3 gap-y-2">
      <span />
      <div
        class="flex justify-between text-xs text-muted-foreground tabular-nums"
        aria-hidden="true"
      >
        <span v-for="tick in ticks" :key="tick">{{ number(tick) }}</span>
      </div>
      <template v-for="row in rows" :key="row.type">
        <span class="max-w-24 truncate text-sm" :title="typeLabel(row.type)">
          {{ typeLabel(row.type) }}
        </span>
        <div
          class="flex h-5 overflow-hidden rounded-sm bg-muted"
          role="img"
          :aria-label="`${typeLabel(row.type)}: ${summary(row)}`"
          :data-testid="`engagement-${row.type}`"
        >
          <div
            v-for="bucket in ENGAGEMENT_BUCKETS.filter((b) => row.buckets[b])"
            :key="bucket"
            class="flex h-full items-center justify-center overflow-hidden text-[10px] font-semibold"
            :class="[TONES[bucket], bucket === 'active' ? 'text-primary-foreground' : '']"
            :style="{ width: `${(row.buckets[bucket] / max) * 100}%` }"
            :title="`${t(`dashboard.engagements.${bucket}`)}: ${number(row.buckets[bucket])}`"
          >
            <!-- A sliver would cut its figure: the tooltip and the row's label still say it. -->
            <template v-if="row.buckets[bucket] / max >= 0.08">
              {{ number(row.buckets[bucket]) }}
            </template>
          </div>
        </div>
      </template>
      <ul class="col-span-2 flex flex-wrap justify-center gap-x-4 gap-y-1 pt-1">
        <li
          v-for="bucket in ENGAGEMENT_BUCKETS"
          :key="bucket"
          class="flex items-center gap-1.5 text-xs text-muted-foreground"
        >
          <span class="size-2 rounded-[2px]" :class="TONES[bucket]" aria-hidden="true" />
          {{ t(`dashboard.engagements.${bucket}`) }}
        </li>
      </ul>
    </div>
  </DashboardCard>
</template>
