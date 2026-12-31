<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RouteLocationRaw } from 'vue-router'

import { Badge } from '@/components/ui/badge'
import { formatNumber } from '@/lib/format'
import type { Overview } from '../types'
import DashboardCard from './DashboardCard.vue'
import DashboardRow from './DashboardRow.vue'

/** "To watch" without finance access: the old dashboard's counts, most pressing first. */
const props = defineProps<{ overview?: Overview; loading?: boolean }>()

const { t, locale } = useI18n()

/** Everything but completed, rejected and cancelled. */
const OPEN_STATUSES =
  'submitted,reviewing,assessing,approved,assigned,scheduled,in_progress,on_hold,follow_up'

const alerts = computed(() => {
  const watch = props.overview?.to_watch
  const items: { id: string; count: number; to: RouteLocationRaw }[] = [
    {
      id: 'urgentMaintenance',
      count: watch?.urgent_maintenance ?? 0,
      to: {
        name: 'agency.maintenanceRequests',
        query: { priority: 'emergency', status: OPEN_STATUSES },
      },
    },
    {
      id: 'newMaintenance',
      count: watch?.new_maintenance ?? 0,
      to: { name: 'agency.maintenanceRequests', query: { status: 'submitted' } },
    },
    {
      id: 'ownerDecisions',
      count: watch?.owner_decisions_pending ?? 0,
      to: { name: 'agency.owners' },
    },
    {
      id: 'leasesExpiring',
      count: props.overview?.leasing.leases_expiring_60d ?? 0,
      to: { name: 'agency.leases', query: { expiring: '1' } },
    },
    {
      id: 'statements',
      count: watch?.statements_not_distributed ?? 0,
      to: { name: 'agency.statements' },
    },
  ]
  return items.filter((item) => item.count > 0)
})
</script>

<template>
  <DashboardCard :title="t('dashboard.watch.title')" :loading="loading" data-testid="alerts-card">
    <p v-if="overview && !alerts.length" class="text-sm text-muted-foreground">
      {{ t('dashboard.watch.empty') }}
    </p>
    <ul v-else class="grid gap-2">
      <li v-for="alert in alerts" :key="alert.id">
        <DashboardRow
          :to="alert.to"
          class="rounded-lg! border px-3! py-2!"
          :data-testid="`alert-${alert.id}`"
        >
          <span class="size-2 shrink-0 rounded-full bg-primary" aria-hidden="true" />
          <span class="min-w-0 flex-1">{{ t(`dashboard.watch.${alert.id}`) }}</span>
          <Badge variant="muted">{{ formatNumber(alert.count, locale) }}</Badge>
        </DashboardRow>
      </li>
    </ul>
  </DashboardCard>
</template>
