<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Card } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { formatNumber } from '@/lib/format'
import { share } from '../display'
import { AGING_BUCKETS, type AgingBucket, type ArrearsSummary } from '../types'

/**
 * How late the renters are (old app: the aging bar): the share of renters
 * 1–7, 8–30, 31–60 and over 60 days late, as one bar and a legend.
 */
const props = defineProps<{ summary: ArrearsSummary | undefined; loading?: boolean }>()

const { t, locale } = useI18n()

const COLOUR: Record<AgingBucket, string> = {
  d1_7: 'bg-success',
  d8_30: 'bg-info',
  d31_60: 'bg-warning',
  d60_plus: 'bg-destructive',
}
const bands = computed(() => {
  const total = props.summary?.tenants_concerned ?? 0
  return AGING_BUCKETS.map((id) => {
    const count = props.summary?.aging[id] ?? 0
    return { id, count, pct: share(count, total) }
  })
})
</script>

<template>
  <Card class="gap-3 px-5 py-4" data-testid="arrears-aging">
    <h2 class="text-sm font-medium">{{ t('arrears.aging.title') }}</h2>
    <Skeleton v-if="loading" class="h-3 w-full rounded-full" />
    <div
      v-else
      class="flex h-3 w-full overflow-hidden rounded-full bg-muted"
      role="img"
      :aria-label="
        bands
          .map((b) => `${t(`arrears.aging.${b.id}`)}: ${formatNumber(b.pct, locale)}%`)
          .join(', ')
      "
    >
      <div v-for="b in bands" :key="b.id" :class="COLOUR[b.id]" :style="{ width: `${b.pct}%` }" />
    </div>
    <ul class="flex flex-wrap gap-x-6 gap-y-2 text-sm">
      <li
        v-for="b in bands"
        :key="b.id"
        class="flex items-center gap-2"
        :data-testid="`arrears-aging-${b.id}`"
      >
        <span class="size-2.5 rounded-full" :class="COLOUR[b.id]" aria-hidden="true" />
        <span class="text-muted-foreground">{{ t(`arrears.aging.${b.id}`) }}</span>
        <span class="font-medium tabular-nums">
          {{ t('arrears.aging.renters', b.count) }} · {{ formatNumber(b.pct, locale) }}%
        </span>
      </li>
    </ul>
  </Card>
</template>
