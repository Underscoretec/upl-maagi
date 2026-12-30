<script setup lang="ts">
import { computed, type Component } from 'vue'
import { CalendarClock, CircleCheck, CircleX, ClipboardPen, UserRoundCog } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import StatCard from '@/components/StatCard.vue'
import { Button } from '@/components/ui/button'
import type { AdvanceAging } from '@/features/owners'
import { formatMoney } from '@/lib/format'

/**
 * What is still to recover: the total, and how old it is. Only what the API
 * gives: no change since last month and no link, it has neither. A figure that
 * is missing or failed reads "—", never 0.
 */
const props = defineProps<{ aging: AdvanceAging | null; loading: boolean; failed: boolean }>()
const emit = defineEmits<{ retry: [] }>()

const { t, locale } = useI18n()

const BUCKETS = [
  { id: 'bucket_0_30', icon: CircleCheck },
  { id: 'bucket_31_60', icon: CircleX },
  { id: 'bucket_61_90', icon: UserRoundCog },
  { id: 'bucket_90_plus', icon: CalendarClock },
] as const satisfies { id: keyof AdvanceAging; icon: Component }[]

const money = (m?: { amount: number; currency: string } | null) =>
  m && !props.failed ? formatMoney({ amount: m.amount, currency: m.currency }, locale.value) : '—'
const total = computed(() => money(props.aging?.total ?? props.aging?.total_outstanding))
</script>

<template>
  <div class="grid gap-2">
    <!-- Under xl the total has its own row, so the four ages stay together (2 by 2, then in line). -->
    <div
      class="grid grid-cols-2 gap-3 wrap-anywhere lg:grid-cols-4 xl:grid-cols-5"
      role="group"
      :aria-label="t('advances.kpi.label')"
      data-testid="advances-kpis"
    >
      <StatCard
        class="max-xl:col-span-full"
        :label="t('advances.kpi.total')"
        :value="total"
        :icon="ClipboardPen"
        :loading="loading"
        tone="text-warning"
        value-testid="advances-kpi-total"
      />
      <StatCard
        v-for="bucket in BUCKETS"
        :key="bucket.id"
        :label="t(`advances.kpi.${bucket.id}`)"
        :value="money(aging?.[bucket.id])"
        :icon="bucket.icon"
        :loading="loading"
        :value-testid="`advances-kpi-${bucket.id}`"
      />
    </div>
    <p
      v-if="failed"
      class="flex flex-wrap items-center gap-2 text-sm text-destructive"
      role="alert"
      data-testid="advances-kpi-error"
    >
      {{ t('advances.kpi.error') }}
      <Button variant="outline" size="sm" @click="emit('retry')">{{ t('common.retry') }}</Button>
    </p>
  </div>
</template>
