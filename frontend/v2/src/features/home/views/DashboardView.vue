<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useQuery } from '@tanstack/vue-query'

import { useAuthStore } from '@/features/auth/store'
import { payoutKeys } from '@/features/payouts'
import { formatDateTime } from '@/lib/format'
import { useHomeLive } from '../composables/useHomeLive'
import { getEngagementMatrix, getOverview, homeKeys } from '../api'
import ActivityCard from '../components/ActivityCard.vue'
import AlertsCard from '../components/AlertsCard.vue'
import DashboardError from '../components/DashboardError.vue'
import DashboardKpis from '../components/DashboardKpis.vue'
import EngagementsCard from '../components/EngagementsCard.vue'
import LeasingCard from '../components/LeasingCard.vue'
import LiveBadge from '../components/LiveBadge.vue'
import PaymentsCard from '../components/PaymentsCard.vue'
import PortfolioCard from '../components/PortfolioCard.vue'
import QuickActionsCard from '../components/QuickActionsCard.vue'
import WatchListCard from '../components/WatchListCard.vue'
import { engagementRows } from '../display'

const { t, locale } = useI18n()
const auth = useAuthStore()

// The same streams the old dashboard listened to.
const live = useHomeLive(
  [homeKeys.all, payoutKeys.exceptionList('open')],
  [
    { path: '/realtime/sse/properties', signals: ['property_update'] },
    { path: '/realtime/sse/maintenance', signals: ['maintenance_update'] },
    { path: '/realtime/sse/financial', signals: ['financial_update'] },
  ],
)

const overview = useQuery({
  queryKey: homeKeys.overview(),
  queryFn: ({ signal }) => getOverview(signal),
  refetchOnWindowFocus: true,
})
const engagements = useQuery({
  queryKey: homeKeys.engagements(),
  queryFn: ({ signal }) => getEngagementMatrix(signal),
  refetchOnWindowFocus: true,
})

const data = computed(() => overview.data.value)
const loading = computed(() => overview.isPending.value)
/** Nothing ever loaded: the cards would only show zeros. */
const failed = computed(() => overview.isError.value && !data.value)

const rows = computed(() =>
  engagementRows(engagements.data.value, data.value?.mandates_by_type ?? {}),
)
const updated = computed(() => formatDateTime(data.value?.last_updated ?? '', locale.value))
</script>

<template>
  <div class="@container grid grid-cols-1 gap-4 py-2" data-testid="dashboard">
    <header class="flex flex-wrap items-end justify-between gap-2">
      <div class="grid gap-1">
        <p class="text-sm text-muted-foreground">{{ auth.user?.agencyName }}</p>
        <h1 class="text-2xl font-semibold tracking-tight" data-testid="workspace-welcome">
          {{ t('workspace.welcome', { name: auth.user?.fullName ?? '' }) }}
        </h1>
        <p class="text-sm text-muted-foreground">{{ t('dashboard.subtitle') }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-3">
        <LiveBadge v-if="live.connected.value" />
        <p v-if="updated" class="text-xs text-muted-foreground">
          {{ t('dashboard.updated', { time: updated }) }}
        </p>
      </div>
    </header>

    <DashboardError
      v-if="overview.isError.value"
      :error="overview.error.value"
      :stale="!!data"
      :busy="overview.isFetching.value"
      @retry="overview.refetch()"
    />

    <DashboardKpis v-if="!failed" :overview="data" :loading="loading" />

    <!-- One grid, so cards on the same line share one height. What needs attention
         comes first on narrow screens. -->
    <div class="grid grid-cols-1 gap-4 @3xl:grid-cols-2 @5xl:grid-cols-3">
      <PortfolioCard
        v-if="!failed"
        :portfolio="data?.portfolio"
        :rate="data?.kpis.occupancy_rate"
        :loading="loading"
      />
      <EngagementsCard
        v-if="!failed"
        :rows="rows"
        :loading="loading || engagements.isPending.value"
        :error="engagements.error.value"
        :stale="!!engagements.data.value"
        :busy="engagements.isFetching.value"
        @retry="engagements.refetch()"
      />
      <WatchListCard v-if="auth.can('financial:read')" class="order-first @5xl:order-none" />
      <AlertsCard
        v-else-if="!failed"
        class="order-first @5xl:order-none"
        :overview="data"
        :loading="loading"
      />
      <PaymentsCard
        v-if="!failed && auth.can('financial:view') && (loading || data?.financial_cycle)"
        :cycle="data?.financial_cycle"
        :loading="loading"
      />
      <LeasingCard v-if="!failed" :leasing="data?.leasing" :loading="loading" />
      <QuickActionsCard class="order-first @5xl:order-none" />
      <ActivityCard v-if="!failed" :items="data?.recent_activity ?? []" :loading="loading" />
    </div>
  </div>
</template>
