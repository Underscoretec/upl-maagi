<template>
  <div class="p-6">
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">{{ t('leases.dashboard.sectionTitle') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ t('leases.dashboard.subtitle', 'Monitor lease performance, expirations, and renewals') }}
      </p>
    </div>

    <!-- Lease Overview Widget -->
    <LeaseOverviewWidget
      class="mb-6"
      :stats="leaseStatsForWidget"
      :is-loading="statsLoading"
      @retry="fetchLeaseStats"
    />

    <!-- Expiring Leases and Recent Renewals -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <ExpiringLeasesWidget
        :days-ahead="30"
        :display-limit="5"
        @renew="handleLeaseRenew"
        @send-reminder="handleLeaseSendReminder"
      />
      <RecentRenewalsWidget
        :days-back="30"
        :display-limit="5"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { leaseApi } from '@/services/leaseApi'
import { reportingApi } from '@/services/reportingApi'
import { useTenantStore } from '@/stores/tenant'
import {
  LeaseOverviewWidget,
  ExpiringLeasesWidget,
  RecentRenewalsWidget
} from '@/features/dashboard/components/widgets'

const { t } = useI18n()
const router = useRouter()
const tenantStore = useTenantStore()

const statsLoading = ref(true)
const leaseStats = ref({
  totalLeases: 0,
  activeLeases: 0,
  draftLeases: 0,
  expiringLeases: 0,
  expiredLeases: 0,
  terminatedLeases: 0,
  totalMonthlyRent: 0,
  averageRent: 0,
  occupancyRate: 0,
  renewalRate: 0
})

const leaseStatsForWidget = computed(() => ({
  ...leaseStats.value,
  currency: tenantStore.tenantCurrency,
  leasesCreatedThisMonth: 0,
  leasesRenewedThisMonth: 0,
  leasesTerminatedThisMonth: 0
}))

const fetchLeaseStats = async () => {
  statsLoading.value = true
  try {
    // Fetch KPI dashboard for unit-based occupancy rate and lease stats endpoint for lease counts
    const [kpiData, data] = await Promise.all([
      reportingApi.getKPIDashboard().catch(() => null),
      leaseApi.getLeaseStatistics()
    ])

    // Use unit_stats.occupancy_rate from KPI (accurate: rented units / total units)
    // Never use active_leases / total_leases — that's not occupancy
    const unitOccupancyRate = kpiData?.unit_stats?.occupancy_rate ?? 0

    leaseStats.value = {
      totalLeases: data.total || 0,
      activeLeases: data.active || 0,
      draftLeases: data.draft || 0,
      expiringLeases: data.expiringSoon || 0,
      expiredLeases: data.expired || 0,
      terminatedLeases: data.terminated || 0,
      totalMonthlyRent: data.totalMonthlyRent || 0,
      averageRent: data.averageRentAmount || 0,
      occupancyRate: unitOccupancyRate,
      renewalRate: data.renewalRate || 0
    }
  } catch (error) {
    console.error('Failed to fetch lease stats:', error)
  } finally {
    statsLoading.value = false
  }
}

const handleLeaseRenew = (lease: any) => {
  router.push({ name: 'leases-detail', params: { id: lease.id }, query: { action: 'renew' } })
}

const handleLeaseSendReminder = (lease: any) => {
  console.log('Send reminder for lease:', lease.id)
}

onMounted(() => {
  fetchLeaseStats()
})
</script>
