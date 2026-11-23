<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { FileText, Calendar } from 'lucide-vue-next'
import type { Lease } from '@/services/leaseApi'
import { leaseApi } from '@/services/leaseApi'
import { propertyApi } from '@/services/propertyApi'
import { renterApi } from '@/services/renterApi'

const { t } = useTranslation()
const router = useRouter()

const leases = ref<Lease[]>([])
const isLoading = ref(true)
const daysAhead = ref(90)

// Resolved property titles and renter names (API returns only IDs)
const propertyTitles = ref<Record<string, string>>({})
const renterNames = ref<Record<string, string>>({})

const fetchExpiringLeases = async () => {
  isLoading.value = true
  propertyTitles.value = {}
  renterNames.value = {}
  try {
    const list = await leaseApi.getExpiringLeases(daysAhead.value)
    leases.value = list

    const propertyIds = [...new Set(list.map((l) => l.property_id).filter(Boolean))]
    const renterIds = [...new Set(list.map((l) => l.renter_id).filter(Boolean))]

    const [propertyResults, renterResults] = await Promise.all([
      Promise.allSettled(propertyIds.map((id) => propertyApi.getPropertyById(id))),
      Promise.allSettled(renterIds.map((id) => renterApi.getRenterById(id))),
    ])

    const titles: Record<string, string> = {}
    propertyResults.forEach((result, i) => {
      if (result.status === 'fulfilled' && result.value?.title && propertyIds[i]) {
        titles[propertyIds[i]] = result.value.title
      }
    })
    propertyTitles.value = titles

    const names: Record<string, string> = {}
    renterResults.forEach((result, i) => {
      if (result.status === 'fulfilled' && result.value && renterIds[i]) {
        const renter = result.value
        const name = [renter.first_name, renter.last_name].filter(Boolean).join(' ').trim()
        names[renterIds[i]] = name || renter.email || ''
      }
    })
    renterNames.value = names
  } catch (error) {
    console.error('Failed to fetch expiring leases:', error)
    leases.value = []
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchExpiringLeases()
})

const formatDate = (dateStr: string) => {
  if (!dateStr) return '—'
  const d = new Date(dateStr)
  return d.toLocaleDateString(undefined, { day: '2-digit', month: '2-digit', year: 'numeric' })
}

const getPropertyTitle = (lease: Lease) => {
  return (
    propertyTitles.value[lease.property_id] ||
    lease.property?.title ||
    lease.lease_number ||
    t('features.dashboard.expiringLeases.unknownProperty', 'Property')
  )
}

const getRenterName = (lease: Lease) => {
  const name = renterNames.value[lease.renter_id]
  if (name) return name
  const tenant = lease.tenant
  if (tenant?.first_name || tenant?.last_name) {
    return [tenant.first_name, tenant.last_name].filter(Boolean).join(' ')
  }
  if (tenant?.email) return tenant.email
  return lease.lease_number
    ? `${t('features.dashboard.expiringLeases.lease', 'Lease')} ${lease.lease_number}`
    : t('features.dashboard.expiringLeases.unknownRenter', 'Unknown')
}

const goToLease = (id: string) => {
  router.push({ name: 'lease-detail', params: { id } })
}

const goToLeaseManagement = () => {
  router.push({ name: 'lease-management' })
}
</script>

<template>
  <div class="bg-white rounded-3xl border border-zinc-100 shadow-sm p-4 sm:p-6">
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-lg font-semibold text-zinc-900">
        {{ t('features.dashboard.expiringLeases.title', 'Expiring leases') }}
      </h2>
      <button
        type="button"
        class="text-sm font-medium text-primary hover:underline"
        @click="goToLeaseManagement"
      >
        {{ t('common.buttons.viewAll', 'View All') }}
      </button>
    </div>
    <p class="text-xs text-zinc-500 mb-4">
      {{ t('features.dashboard.expiringLeases.subtitle', 'Leases ending in the next 90 days') }}
    </p>

    <div v-if="isLoading" class="space-y-3">
      <div v-for="i in 4" :key="i" class="animate-pulse">
        <div class="flex gap-4 items-center">
          <div class="w-10 h-10 bg-zinc-100 rounded-lg shrink-0" />
          <div class="flex-1 space-y-2">
            <div class="h-4 bg-zinc-100 rounded w-3/4" />
            <div class="h-3 bg-zinc-100 rounded w-1/2" />
          </div>
        </div>
      </div>
    </div>

    <div
      v-else-if="leases.length === 0"
      class="text-center py-12"
    >
      <div class="w-16 h-16 bg-primary-100 rounded-full flex items-center justify-center mx-auto mb-4">
        <FileText class="w-8 h-8 text-primary" />
      </div>
      <h3 class="text-base font-semibold text-zinc-900 mb-2">
        {{ t('features.dashboard.expiringLeases.noLeases', 'No expiring leases') }}
      </h3>
      <p class="text-sm text-zinc-500 mb-4">
        {{ t('features.dashboard.expiringLeases.noLeasesMessage', 'No leases are ending in the next 90 days.') }}
      </p>
      <button
        type="button"
        class="text-sm font-medium text-primary hover:underline"
        @click="goToLeaseManagement"
      >
        {{ t('features.dashboard.expiringLeases.viewLeases', 'View all leases') }}
      </button>
    </div>

    <div v-else class="space-y-3 max-h-[600px] overflow-y-auto pr-2">
      <button
        v-for="lease in leases"
        :key="lease.id"
        type="button"
        class="w-full flex gap-4 border border-zinc-100 rounded-xl p-3 hover:border-zinc-200 transition-all duration-200 text-left group"
        @click="goToLease(lease.id)"
      >
        <div class="w-10 h-10 rounded-lg bg-primary-100 flex items-center justify-center shrink-0 group-hover:bg-primary-200 transition-colors">
          <FileText class="w-5 h-5 text-primary-700" />
        </div>
        <div class="flex-1 min-w-0">
          <p class="font-medium text-zinc-900 truncate">
            {{ getPropertyTitle(lease) }}
          </p>
          <p class="text-sm text-zinc-500 truncate">
            {{ getRenterName(lease) }}
          </p>
          <div class="flex items-center gap-1.5 mt-1 text-xs text-zinc-500">
            <Calendar class="w-3.5 h-3.5 shrink-0" />
            <span>{{ t('features.dashboard.expiringLeases.ends', 'Ends') }} {{ formatDate(lease.end_date) }}</span>
          </div>
        </div>
        <span class="text-sm font-medium text-primary shrink-0 self-center">
          {{ t('common.buttons.view', 'View') }}
        </span>
      </button>
    </div>
  </div>
</template>

<style scoped></style>
