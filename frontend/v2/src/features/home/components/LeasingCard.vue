<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RouteLocationRaw } from 'vue-router'

import { formatNumber } from '@/lib/format'
import type { Leasing } from '../types'
import DashboardCard from './DashboardCard.vue'
import DashboardRow from './DashboardRow.vue'

const props = defineProps<{ leasing?: Leasing; loading?: boolean }>()

const { t, locale } = useI18n()
const number = (value: number | undefined) => formatNumber(value ?? 0, locale.value)

const prospects = { name: 'agency.prospects' }
const activeLeases = { name: 'agency.leases', query: { status: 'active' } }

const stages = computed<{ id: string; count?: number; tone: string; to?: RouteLocationRaw }[]>(
  () => [
    {
      id: 'prospects',
      count: props.leasing?.active_prospects,
      tone: 'text-muted-foreground',
      to: prospects,
    },
    { id: 'viewings', count: props.leasing?.viewings_this_week, tone: 'text-warning' },
    {
      id: 'applications',
      count: props.leasing?.applications_under_review,
      tone: 'text-violet',
      to: prospects,
    },
    {
      id: 'moveIns',
      count: props.leasing?.planned_move_ins,
      tone: 'text-violet',
      to: activeLeases,
    },
  ],
)
</script>

<template>
  <DashboardCard
    :title="t('dashboard.leasing.title')"
    :to="prospects"
    :loading="loading"
    data-testid="leasing-card"
  >
    <ul class="grid grid-cols-2 gap-2">
      <li v-for="stage in stages" :key="stage.id">
        <DashboardRow :to="stage.to" :data-testid="`leasing-${stage.id}`">
          <span class="grid min-w-0 gap-0.5">
            <span class="text-lg leading-none tabular-nums">{{ number(stage.count) }}</span>
            <span class="text-xs break-words" :class="stage.tone">
              {{ t(`dashboard.leasing.${stage.id}`) }}
            </span>
          </span>
        </DashboardRow>
      </li>
    </ul>
    <ul class="mt-3 border-t pt-2">
      <li>
        <DashboardRow
          :to="{ name: 'agency.leases', query: { expiring: '1' } }"
          data-testid="leasing-expiring"
        >
          <span class="size-2 shrink-0 rounded-full bg-muted-foreground/30" aria-hidden="true" />
          <span class="min-w-0 flex-1 break-words">{{ t('dashboard.leasing.expiring') }}</span>
          <span class="font-medium tabular-nums">{{ number(leasing?.leases_expiring_60d) }}</span>
        </DashboardRow>
      </li>
      <li>
        <DashboardRow>
          <span class="size-2 shrink-0 rounded-full bg-primary" aria-hidden="true" />
          <span class="min-w-0 flex-1 break-words">{{
            t('dashboard.leasing.plannedMoveIns')
          }}</span>
          <span class="font-medium tabular-nums">{{ number(leasing?.planned_move_ins) }}</span>
        </DashboardRow>
      </li>
    </ul>
  </DashboardCard>
</template>
