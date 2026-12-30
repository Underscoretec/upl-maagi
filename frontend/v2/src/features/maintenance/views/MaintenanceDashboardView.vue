<script setup lang="ts">
import { RefreshCw } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import CategoryBreakdown from '../components/CategoryBreakdown.vue'
import MaintenanceLoadError from '../components/MaintenanceLoadError.vue'
import MaintenanceQuickActions from '../components/MaintenanceQuickActions.vue'
import MaintenanceStats from '../components/MaintenanceStats.vue'
import RecentRequests from '../components/RecentRequests.vue'
import StatusBreakdown from '../components/StatusBreakdown.vue'
import { useMaintenanceDashboard } from '../composables/useMaintenanceDashboard'

const { t } = useI18n()

const { live, kpis, dashboard, recent, category, showCategory, more, refreshing, refresh } =
  useMaintenanceDashboard()
</script>

<template>
  <div class="@container grid grid-cols-1 gap-4 py-2" data-testid="maintenance-view">
    <header class="flex flex-wrap items-start justify-between gap-3">
      <div class="grid gap-1">
        <h1 class="text-2xl font-semibold tracking-tight text-balance">
          {{ t('maintenance.title') }}
        </h1>
        <p class="text-sm text-muted-foreground">{{ t('maintenance.subtitle') }}</p>
      </div>
      <Button
        variant="outline"
        size="sm"
        shape="pill"
        :disabled="refreshing"
        data-testid="maintenance-refresh"
        @click="refresh()"
      >
        <RefreshCw :class="{ 'motion-safe:animate-spin': refreshing }" aria-hidden="true" />
        {{ t('maintenance.refresh') }}
      </Button>
    </header>

    <MaintenanceLoadError
      v-if="kpis.isError"
      :error="kpis.error"
      :stale="!!kpis.data"
      :busy="kpis.isFetching"
      @retry="kpis.refetch()"
    />
    <!-- After a failed first load there is nothing to show; after a failed refresh, the last figures stay. -->
    <MaintenanceStats
      v-if="!kpis.isError || kpis.data"
      :kpis="kpis.data"
      :loading="kpis.isPending"
    />

    <MaintenanceQuickActions
      :emergency="kpis.data?.emergency"
      :overdue="kpis.data?.overdue"
      :pending-approval="kpis.data?.pending"
    />

    <div class="grid grid-cols-1 gap-4 @4xl:grid-cols-5">
      <CategoryBreakdown
        class="@4xl:col-span-3"
        :categories="dashboard.data?.categories"
        :loading="dashboard.isPending"
        :is-error="dashboard.isError"
        :error="dashboard.error"
        :busy="dashboard.isFetching"
        @retry="dashboard.refetch()"
      />
      <StatusBreakdown
        class="@4xl:col-span-2 @4xl:col-start-4"
        :figures="dashboard.data?.statuses ?? undefined"
        :rate="kpis.data?.completionRate"
        :rating="dashboard.data?.rating"
        :loading="dashboard.isPending"
        :is-error="dashboard.isError || dashboard.data?.statuses === null"
        :error="dashboard.error"
        :busy="dashboard.isFetching"
        @retry="dashboard.refetch()"
      />
    </div>

    <RecentRequests
      :page="recent.data"
      :live="live"
      :categories="dashboard.data?.categories?.map((item) => item.category) ?? []"
      :category="category"
      :loading="recent.isPending"
      :stale="recent.isPlaceholder"
      :error="recent.error"
      :is-error="recent.isError"
      :busy="recent.isFetching"
      @show="showCategory"
      @more="more"
      @retry="recent.refetch()"
    />
  </div>
</template>
