<script setup lang="ts">
import { ref, onMounted, watch, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  Plus,
  Eye,
  Edit,
  FileText,
  Filter,
  Search,
  Mail,
  CheckSquare,
  CheckCircle,
  Square,
  XCircle,
  ClipboardCheck,
} from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import { leaseApi, type Lease } from '@/services/leaseApi'
import { renterApi } from '@/services/renterApi'
import type { Renter } from '@/types/renter'
import Button from '@/components/ui/Button.vue'
import ActionsMenu from '@/components/ui/ActionsMenu.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type { ActionItem } from '@/components/ui/ActionsMenu.vue'
import DateTimeDisplay from '@/components/ui/DateTimeDisplay.vue'
import FilterSheet from '@/components/ui/FilterSheet.vue'
import FilterSelect from '@/components/ui/FilterSelect.vue'
import type { FilterSelectOption } from '@/components/ui/FilterSelect.vue'
import ActiveFilterChips from '@/components/ui/ActiveFilterChips.vue'
import type { ActiveChip } from '@/components/ui/ActiveFilterChips.vue'
import { customConfirm } from '@/utils/confirm'
import { useRolePermissions } from '@/composables/useRolePermissions'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import SearchInput from '@/components/ui/SearchInput.vue'

const router = useRouter()
const route = useRoute()
const { t } = useTranslation()
const { record403Permission } = useRolePermissions()

const showFilterSheet = ref(false)

const leases = ref<Lease[]>([])
const rentersMap = ref<Map<string, Renter>>(new Map())
const isLoading = ref(true)
const totalLeases = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const searchQuery = ref('')

// Filters – allow initial status from query (e.g. from Lease Dashboard)
const validStatuses = ['active', 'draft', 'expired', 'terminated', 'cancelled', 'pending', 'renewed']
const queryStatus = () => {
  const q = route.query.status
  return typeof q === 'string' && validStatuses.includes(q) ? q : 'all'
}
const selectedStatus = ref<string>(queryStatus())

// Bulk selection
const selectedLeases = ref<Set<string>>(new Set())
const isSelectingAll = ref(false)
const showBulkActions = computed(() => selectedLeases.value.size > 0)

onMounted(async () => {
  await fetchLeases()
})

const fetchLeases = async () => {
  isLoading.value = true
  try {
    const filters: Record<string, string | number> = {
      page: currentPage.value,
      page_size: pageSize.value,
    }

    if (selectedStatus.value !== 'all') {
      filters.status = selectedStatus.value
    }

    if (searchQuery.value.trim()) {
      filters.search = searchQuery.value.trim()
    }

    const response = await leaseApi.listLeases(filters)

    // Ensure response is valid
    if (!response || typeof response !== 'object') {
      console.warn('Invalid response from listLeases:', response)
      leases.value = []
      totalLeases.value = 0
      return
    }

    leases.value = Array.isArray(response.leases) ? response.leases : []
    totalLeases.value = typeof response.total === 'number' ? response.total : 0

    // Fetch renter information for leases that don't have tenant info
    // Only fetch if we have leases to avoid unnecessary API calls
    if (leases.value.length > 0) {
      await fetchRentersForLeases(leases.value)
    }
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('leases:read')
    else console.error('Failed to fetch leases:', error)
    leases.value = []
    totalLeases.value = 0
  } finally {
    isLoading.value = false
  }
}

const fetchRentersForLeases = async (leasesToFetch: Lease[]) => {
  try {
    // Fetch all renters once and create a map
    const rentersResponse = await renterApi.getRenters({ page: 1, page_size: 1000 })
    const renters = rentersResponse.data?.renters || []

    renters.forEach((renter: Renter) => {
      if (renter.user_id) {
        rentersMap.value.set(renter.user_id, renter)
      }
      if (renter.id) {
        rentersMap.value.set(renter.id, renter)
      }
    })
  } catch (error) {
    console.error('Failed to fetch renters:', error)
  }

  // For leases still missing renter info, fetch from lease parties
  const leasesWithoutRenter = leasesToFetch.filter((lease) => {
    if (lease.renter_name?.trim()) return false
    const renterId = lease.renter_id || lease.tenant_user_id
    if (renterId && rentersMap.value.has(renterId)) return false
    return true
  })

  if (leasesWithoutRenter.length === 0) return

  // Fetch parties in parallel for leases missing renter info
  const partyPromises = leasesWithoutRenter.map(async (lease) => {
    try {
      const { parties } = await leaseApi.getLeaseParties(lease.id)
      const primary = parties.find((p) => p.role === 'primary_renter' && p.is_active)
      if (primary) {
        const renter = primary.renter
        if (renter) {
          const mapped = {
            id: renter.id,
            first_name: renter.first_name || '',
            last_name: renter.last_name || '',
            email: renter.email || '',
            phone: renter.phone || '',
          } as Renter
          rentersMap.value.set(lease.id, mapped)
          if (renter.id) rentersMap.value.set(renter.id, mapped)
        } else if (primary.renter_name?.trim()) {
          // Party has renter_name but no embedded renter object
          const [firstName, ...rest] = primary.renter_name.trim().split(' ')
          rentersMap.value.set(lease.id, {
            id: primary.renter_id,
            first_name: firstName || '',
            last_name: rest.join(' ') || '',
          } as Renter)
        } else if (primary.renter_id && rentersMap.value.has(primary.renter_id)) {
          // Party renter_id matches a known renter
          rentersMap.value.set(lease.id, rentersMap.value.get(primary.renter_id)!)
        }
      }
    } catch {
      // Ignore individual party fetch failures
    }
  })
  await Promise.all(partyPromises)
}

const getRenterName = (lease: Lease): string => {
  // Prefer display fields from list API (populated by backend JOIN)
  if (lease.renter_name?.trim()) {
    return lease.renter_name.trim()
  }
  if (lease.tenant?.first_name && lease.tenant?.last_name) {
    return `${lease.tenant.first_name} ${lease.tenant.last_name}`
  }
  if (lease.tenant?.first_name) {
    return lease.tenant.first_name
  }
  if (lease.tenant?.email) {
    return lease.tenant.email
  }

  // Look up renter by renter_id or tenant_user_id
  const renterId = lease.renter_id || lease.tenant_user_id
  if (renterId) {
    const renter = rentersMap.value.get(renterId)
    if (renter) {
      if (renter.first_name && renter.last_name) {
        return `${renter.first_name} ${renter.last_name}`
      }
      if (renter.first_name) return renter.first_name
      if (renter.email) return renter.email
    }
  }

  // Fallback: check rentersMap keyed by lease.id (populated from lease parties)
  const partyRenter = rentersMap.value.get(lease.id)
  if (partyRenter) {
    if (partyRenter.first_name && partyRenter.last_name) {
      return `${partyRenter.first_name} ${partyRenter.last_name}`
    }
    if (partyRenter.first_name) return partyRenter.first_name
    if (partyRenter.email) return partyRenter.email
  }

  if (renterId) return t('leases.list.renterShort', { id: renterId.slice(-8), defaultValue: 'Renter {{id}}' })
  return t('leases.list.unknownRenter', 'Unknown renter')
}

const getRenterEmail = (lease: Lease): string | null => {
  if (lease.renter_email?.trim()) {
    return lease.renter_email.trim()
  }
  if (lease.tenant?.email) {
    return lease.tenant.email
  }
  const renterId = lease.renter_id || lease.tenant_user_id
  if (renterId) {
    const renter = rentersMap.value.get(renterId)
    if (renter?.email) return renter.email
  }
  // Fallback: check party-based renter keyed by lease id
  const partyRenter = rentersMap.value.get(lease.id)
  return partyRenter?.email || null
}

/** Primary property label: name, then code/unit, last resort truncated ID with "Property" prefix */
const getPropertyDisplayName = (lease: Lease): string => {
  if (lease.property_name?.trim()) {
    return lease.property_name.trim()
  }
  if (lease.property?.title?.trim()) {
    return lease.property.title.trim()
  }
  if (lease.property_code?.trim()) {
    return lease.property_code.trim()
  }
  if (lease.unit_number?.trim()) {
    return `${t('leases.table.unit', 'Unit')} ${lease.unit_number.trim()}`
  }
  if (lease.property_id) {
    return `${t('leases.table.property', 'Property')} …${lease.property_id.slice(-8)}`
  }
  return '—'
}

/** Secondary line: code + unit, or address, or ID hint */
const getPropertySubline = (lease: Lease): string => {
  const code = lease.property_code?.trim()
  const unit = lease.unit_number?.trim()
  if (code && unit) {
    return `${code} · ${t('leases.table.unit', 'Unit')} ${unit}`
  }
  if (code) {
    return code
  }
  if (unit) {
    return `${t('leases.table.unit', 'Unit')} ${unit}`
  }
  if (lease.property?.address?.street && lease.property?.address?.city) {
    return `${lease.property.address.street}, ${lease.property.address.city}`
  }
  if (lease.property_id) {
    return `ID: …${lease.property_id.slice(-8)}`
  }
  return ''
}

// Watch for filter changes
watch([selectedStatus], () => {
  currentPage.value = 1
  fetchLeases()
})

// Handle search
const handleSearch = () => {
  currentPage.value = 1
  fetchLeases()
}

// Handle clear search
const handleClearSearch = () => {
  searchQuery.value = ''
  currentPage.value = 1
  fetchLeases()
}

const totalPages = computed(() => Math.ceil(totalLeases.value / pageSize.value))

const breadcrumbItems = computed(() => [{ label: t('leases.title', 'Lease Management') }])

const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
    fetchLeases()
  }
}

// Pagination: show first/last + window around current, with ellipsis (max ~7 items)
const getPageNumbers = (): (number | string)[] => {
  const pages: (number | string)[] = []
  const total = totalPages.value
  if (total <= 7) {
    for (let i = 1; i <= total; i++) pages.push(i)
  } else {
    if (currentPage.value <= 4) {
      for (let i = 1; i <= 5; i++) pages.push(i)
      pages.push('...')
      pages.push(total)
    } else if (currentPage.value >= total - 3) {
      pages.push(1)
      pages.push('...')
      for (let i = total - 4; i <= total; i++) pages.push(i)
    } else {
      pages.push(1)
      pages.push('...')
      for (let i = currentPage.value - 1; i <= currentPage.value + 1; i++) pages.push(i)
      pages.push('...')
      pages.push(total)
    }
  }
  return pages
}

const handleCreateLease = () => {
  // Navigate to create lease page or open modal
  router.push('/lease-management/create')
}

const handleViewLease = (id: string) => {
  router.push(`/lease-management/${id}`)
}

const handleEditLease = (id: string) => {
  router.push(`/lease-management/${id}/edit`)
}

const handleActivateLease = async (lease: Lease) => {
  const confirmed = await customConfirm(
    t('leases.messages.activateConfirm', 'Are you sure you want to activate this lease?'),
    {
      title: t('leases.messages.activateTitle', 'Activate Lease'),
      type: 'default',
      confirmText: t('common.buttons.activate', 'Activate'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )
  if (confirmed) {
    try {
      await leaseApi.activateLease(lease.id)
      await fetchLeases()
    } catch (error) {
      console.error('Failed to activate lease:', error)
    }
  }
}

const getLeaseActions = (lease: Lease): ActionItem[] => {
  const actions: ActionItem[] = [
    {
      id: 'view',
      label: t('leases.actions.view', 'View Details'),
      icon: Eye,
      onClick: () => handleViewLease(lease.id),
    },
    {
      id: 'edit',
      label: t('leases.actions.edit', 'Edit'),
      icon: Edit,
      onClick: () => handleEditLease(lease.id),
    },
  ]

  if (lease.status === 'draft') {
    actions.push({
      id: 'sign',
      label: t('leases.actions.sign', 'Sign Lease'),
      icon: ClipboardCheck,
      onClick: () => handleViewLease(lease.id),
    })
    actions.push({
      id: 'cancel',
      label: t('leases.actions.cancel', 'Cancel lease'),
      icon: XCircle,
      onClick: () => handleCancelLease(lease),
      variant: 'destructive',
    })
  } else if (lease.status === 'pending') {
    actions.push({
      id: 'activate',
      label: t('leases.actions.activate', 'Activate'),
      icon: CheckCircle,
      onClick: () => handleActivateLease(lease),
    })
    actions.push({
      id: 'cancel',
      label: t('leases.actions.cancel', 'Cancel lease'),
      icon: XCircle,
      onClick: () => handleCancelLease(lease),
      variant: 'destructive',
    })
  }

  return actions
}

const clearFilters = () => {
  selectedStatus.value = 'all'
  searchQuery.value = ''
  showFilterSheet.value = false
  currentPage.value = 1
  fetchLeases()
}

const leaseStatusOptions: FilterSelectOption[] = [
  { value: 'all', label: t('leases.filters.all', 'All Status') },
  { value: 'draft', label: t('leases.status.draft', 'Draft') },
  { value: 'pending', label: t('leases.status.pending', 'Pending') },
  { value: 'active', label: t('leases.status.active', 'Active') },
  { value: 'expired', label: t('leases.status.expired', 'Expired') },
  { value: 'terminated', label: t('leases.status.terminated', 'Terminated') },
  { value: 'renewed', label: t('leases.status.renewed', 'Renewed') },
  { value: 'cancelled', label: t('leases.status.cancelled', 'Cancelled') },
]
const activeFilterChips = computed<ActiveChip[]>(() => {
  if (selectedStatus.value === 'all') return []
  const label = leaseStatusOptions.find((o) => o.value === selectedStatus.value)?.label ?? selectedStatus.value
  return [{ id: 'status', label: 'Status', summary: `Status: ${label}` }]
})
const removeFilterChip = (id: string) => {
  if (id === 'status') selectedStatus.value = 'all'
  currentPage.value = 1
  fetchLeases()
}

const getStatusBadgeClass = (status: string) => {
  const statusMap: Record<string, string> = {
    draft: 'bg-zinc-100 text-zinc-600 border-zinc-200',
    pending: 'bg-amber-100 text-[#92400E] border-[#FCD34D]',
    active: 'bg-[#D1FAE5] text-[#065F46] border-[#6EE7B7]',
    expired: 'bg-red-100 text-red-800 border-[#FCA5A5]',
    terminated: 'bg-red-100 text-red-800 border-[#FCA5A5]',
    renewed: 'bg-[#CFFAFE] text-[#155E75] border-[#67E8F9]',
    cancelled: 'bg-zinc-100 text-zinc-600 border-zinc-200',
  }
  return statusMap[status.toLowerCase()] || 'bg-zinc-100 text-zinc-600 border-zinc-200'
}

const formatCurrency = (amount: number, currency: string = 'XOF') => {
  return `${currency} ${amount.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')}`
}

const formatAmount = (amount: number) => {
  return amount.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

/** Get the dominant currency from the first lease that has one */
const tableCurrency = computed(() => {
  for (const l of leases.value) {
    if (l.monthly_rent?.currency) return l.monthly_rent.currency
  }
  return 'XOF'
})

// Bulk selection handlers (replace Set so Vue reactivity updates UI)
const toggleLeaseSelection = (leaseId: string) => {
  const next = new Set(selectedLeases.value)
  if (next.has(leaseId)) {
    next.delete(leaseId)
  } else {
    next.add(leaseId)
  }
  selectedLeases.value = next
}

const toggleSelectAll = () => {
  if (isSelectingAll.value) {
    selectedLeases.value = new Set()
    isSelectingAll.value = false
  } else {
    selectedLeases.value = new Set(leases.value.map((lease) => lease.id))
    isSelectingAll.value = true
  }
}

const clearSelection = () => {
  selectedLeases.value = new Set()
  isSelectingAll.value = false
}

// Watch for selection changes
watch(() => leases.value, () => {
  // Update "select all" state when leases change
  if (leases.value.length > 0) {
    isSelectingAll.value = selectedLeases.value.size === leases.value.length &&
      leases.value.every(lease => selectedLeases.value.has(lease.id))
  } else {
    isSelectingAll.value = false
  }
}, { deep: true })

// Watch for selection changes to update "select all" state
watch(() => selectedLeases.value.size, () => {
  if (leases.value.length > 0) {
    isSelectingAll.value = selectedLeases.value.size === leases.value.length &&
      leases.value.every(lease => selectedLeases.value.has(lease.id))
  }
})

// Cancel lease modal (list page)
const showCancelModal = ref(false)
const cancelLeaseRef = ref<Lease | null>(null)
const cancelReason = ref('')
const isCancelling = ref(false)

const handleCancelLease = (lease: Lease) => {
  cancelLeaseRef.value = lease
  cancelReason.value = ''
  showCancelModal.value = true
}

const submitCancelLease = async () => {
  const lease = cancelLeaseRef.value
  if (!lease?.id || !cancelReason.value.trim()) return
  isCancelling.value = true
  try {
    await leaseApi.cancelLease(lease.id, { reason: cancelReason.value.trim() })
    showCancelModal.value = false
    cancelLeaseRef.value = null
    cancelReason.value = ''
    await fetchLeases()
  } catch {
    // toast in api
  } finally {
    isCancelling.value = false
  }
}

// Bulk status update
const bulkStatusUpdate = ref<string>('')
const isBulkUpdating = ref(false)

const handleBulkStatusUpdate = async () => {
  if (!bulkStatusUpdate.value || selectedLeases.value.size === 0) {
    return
  }

  const count = selectedLeases.value.size
  const statusLabel = t(`leases.status.${bulkStatusUpdate.value}`, bulkStatusUpdate.value)
  const confirmed = await customConfirm(
    t('leases.messages.bulkUpdateConfirm', `Are you sure you want to update ${count} lease(s) to "${statusLabel}"?`, { count, status: statusLabel }),
    {
      title: t('leases.messages.bulkUpdateTitle', 'Bulk Update Status'),
      type: 'warning',
      confirmText: t('leases.bulk.update', 'Update Status'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )

  if (!confirmed) {
    return
  }

  isBulkUpdating.value = true
  try {
    const leaseIds = Array.from(selectedLeases.value)
    await leaseApi.bulkUpdateStatus(leaseIds, bulkStatusUpdate.value)
    clearSelection()
    bulkStatusUpdate.value = ''
    await fetchLeases()
  } catch (error) {
    console.error('Failed to bulk update leases:', error)
  } finally {
    isBulkUpdating.value = false
  }
}
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <LockOverlay permission="leases:read" />
    <PageHeader
      :title="t('leases.title', 'Lease Management')"
      :description="`${totalLeases} ${t('leases.total', 'Total Leases')}`"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <Button variant="outline" size="sm" class="hidden sm:inline-flex" @click="() => router.push('/lease-management/rent-payments')">
          {{ t('rentPayments.title', 'Rent Payments') }}
        </Button>
        <Button variant="default" @click="handleCreateLease">
          <Plus class="h-4 w-4" />
          <span class="hidden sm:inline">{{ t('leases.create.complete', 'Create Lease') }}</span>
          <span class="sm:hidden">{{ t('leases.newLease', 'New Lease') }}</span>
        </Button>
      </template>
    </PageHeader>

    <!-- Search and Filters -->
    <div class="bg-card border border-slate-200 dark:border-slate-700 rounded-xl p-4 mb-6 shadow-sm">
      <div class="flex items-center gap-3">
        <!-- Integrated Search Bar -->
        <SearchInput
          v-model="searchQuery"
          :placeholder="t('leases.searchPlaceholder', 'Search leases, properties, renters...')"
          class="flex-1"
          @search="handleSearch"
          @clear="handleClearSearch"
        />

        <!-- Filter Button -->
        <Button variant="outline" size="sm" @click="showFilterSheet = true" class="border-zinc-200">
          <Filter class="w-4 h-4" />
          Filters
        </Button>
      </div>
    </div>

    <!-- Filter Sheet - Premium: active summary, chips, footer Clear + Apply -->
    <FilterSheet
      :is-open="showFilterSheet"
      :result-count="totalLeases"
      :is-loading="isLoading"
      :show-clear-in-footer="true"
      @close="showFilterSheet = false"
      @apply="showFilterSheet = false"
      @clear="clearFilters"
    >
      <template #summary>
        <ActiveFilterChips :chips="activeFilterChips" @remove="removeFilterChip" />
      </template>
      <FilterSelect
        v-model="selectedStatus"
        :options="leaseStatusOptions"
        :label="t('leases.filters.filterByStatus', 'Filter by Status')"
        all-value="all"
        :placeholder="$t('common.allStatus')"
      />
    </FilterSheet>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-zinc-900"></div>
    </div>

    <!-- Empty State -->
    <div
      v-else-if="totalLeases === 0 && selectedStatus === 'all' && !searchQuery"
      class="flex items-center justify-center min-h-[400px]"
    >
      <div class="max-w-md text-center">
        <div class="mb-6">
          <div
            class="w-20 h-20 bg-zinc-100 rounded-full flex items-center justify-center mx-auto mb-4"
          >
            <FileText class="w-10 h-10 text-zinc-400" />
          </div>
        </div>
        <h2 class="text-2xl font-bold text-zinc-900 mb-3">
          {{ t('leases.emptyState.title', 'No leases yet') }}
        </h2>
        <p class="text-zinc-600 mb-6">
          {{ t('leases.emptyState.description', 'Start by creating your first lease agreement.') }}
        </p>
        <button
          @click="handleCreateLease"
          class="inline-flex items-center gap-2 bg-primary text-white font-medium px-6 py-3 rounded-lg hover:bg-primary/90 transition-colors"
        >
          <Plus class="h-5 w-5" />
          <span>{{ t('leases.emptyState.button', 'Create Lease') }}</span>
        </button>
      </div>
    </div>

    <!-- Bulk Actions Toolbar -->
    <div
      v-if="showBulkActions"
      class="bg-zinc-900 text-white rounded-2xl px-6 py-4 mb-6 flex flex-wrap items-center justify-between gap-3 shadow-sm"
    >
      <div class="flex flex-wrap items-center gap-4">
        <span class="text-sm font-medium text-white">
          {{ selectedLeases.size }} {{ t('leases.bulk.selected', 'selected') }}
        </span>
        <div class="flex items-center gap-2">
          <select
            v-model="bulkStatusUpdate"
            class="px-3 py-1.5 rounded-xl border border-zinc-700 bg-zinc-800 text-white text-sm focus:outline-none focus:ring-2 focus:ring-white/30"
          >
            <option value="">{{ t('leases.bulk.selectStatus', 'Select status...') }}</option>
            <option value="draft">{{ t('leases.status.draft', 'Draft') }}</option>
            <option value="pending">{{ t('leases.status.pending', 'Pending') }}</option>
            <option value="active">{{ t('leases.status.active', 'Active') }}</option>
            <option value="expired">{{ t('leases.status.expired', 'Expired') }}</option>
            <option value="terminated">{{ t('leases.status.terminated', 'Terminated') }}</option>
            <option value="cancelled">{{ t('leases.status.cancelled', 'Cancelled') }}</option>
          </select>
          <button
            @click="handleBulkStatusUpdate"
            :disabled="!bulkStatusUpdate || isBulkUpdating"
            class="px-4 py-1.5 bg-white text-zinc-900 rounded-xl text-sm font-medium hover:bg-zinc-100 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {{ isBulkUpdating ? t('common.updating', 'Updating...') : t('leases.bulk.update', 'Update Status') }}
          </button>
        </div>
      </div>
      <button
        @click="clearSelection"
        class="text-sm text-zinc-400 hover:text-white transition-colors"
      >
        {{ t('leases.bulk.clear', 'Clear selection') }}
      </button>
    </div>

    <!-- Leases Table -->
    <div
      v-if="!isLoading && leases.length > 0"
      class="bg-card rounded-xl border border-slate-200 dark:border-slate-700 shadow-sm overflow-hidden"
    >
      <div class="overflow-x-auto">
        <table class="w-full text-sm">
          <!-- Table Header -->
          <thead class="bg-slate-50 dark:bg-slate-800/50 border-b border-slate-200 dark:border-slate-700">
            <tr>
              <th class="px-6 py-3 w-12">
                <button
                  @click="toggleSelectAll"
                  class="p-1 hover:bg-zinc-200 rounded transition-colors"
                  :title="isSelectingAll ? t('leases.bulk.deselectAll', 'Deselect all') : t('leases.bulk.selectAll', 'Select all')"
                >
                  <CheckSquare v-if="isSelectingAll" class="w-4 h-4 text-primary" />
                  <Square v-else class="w-4 h-4 text-zinc-400" />
                </button>
              </th>
              <th
                class="px-6 py-3 text-left text-[11px] font-bold text-zinc-600 uppercase tracking-[0.05em]"
              >
                {{ t('leases.table.property', 'Property') }}
              </th>
              <th
                class="px-6 py-3 text-left text-[11px] font-bold text-zinc-600 uppercase tracking-[0.05em]"
              >
                {{ t('leases.table.renter', 'Renter') }}
              </th>
              <th
                class="px-6 py-3 text-left text-[11px] font-bold text-zinc-600 uppercase tracking-[0.05em]"
              >
                {{ t('leases.table.monthlyRent', 'Monthly Rent') }} <span class="text-zinc-400 font-normal normal-case">({{ tableCurrency }})</span>
              </th>
              <th
                class="hidden md:table-cell px-6 py-3 text-left text-[11px] font-bold text-zinc-600 uppercase tracking-[0.05em]"
              >
                {{ t('leases.table.startDate', 'Start Date') }}
              </th>
              <th
                class="hidden md:table-cell px-6 py-3 text-left text-[11px] font-bold text-zinc-600 uppercase tracking-[0.05em]"
              >
                {{ t('leases.table.endDate', 'End Date') }}
              </th>
              <th
                class="px-6 py-3 text-left text-[11px] font-bold text-zinc-600 uppercase tracking-[0.05em]"
              >
                {{ t('leases.table.status', 'Status') }}
              </th>
              <th
                class="px-6 py-3 text-right text-[11px] font-bold text-zinc-600 uppercase tracking-[0.05em]"
              >
                {{ t('leases.table.actions', 'Actions') }}
              </th>
            </tr>
          </thead>

          <!-- Table Body -->
          <tbody class="divide-y divide-slate-200 dark:divide-slate-700">
            <tr
              v-for="lease in leases"
              :key="lease.id"
              class="hover:bg-slate-50 dark:hover:bg-slate-800/30 transition-colors group cursor-pointer"
              :class="{ 'bg-zinc-50': selectedLeases.has(lease.id) }"
              style="height: 48px;"
              @click="handleViewLease(lease.id)"
            >
              <!-- Checkbox -->
              <td class="px-6 py-2.5 w-12" @click.stop>
                <button
                  @click="toggleLeaseSelection(lease.id)"
                  class="p-1 hover:bg-zinc-200 rounded transition-colors"
                >
                  <CheckSquare v-if="selectedLeases.has(lease.id)" class="w-4 h-4 text-primary" />
                  <Square v-else class="w-4 h-4 text-zinc-400" />
                </button>
              </td>
              <!-- Property -->
              <td class="px-6 py-2.5 min-w-0 max-w-[200px]">
                <div class="flex items-center gap-3 min-w-0">
                  <div
                    class="w-8 h-8 bg-zinc-50 rounded-lg flex items-center justify-center shrink-0"
                  >
                    <Icon icon="mdi:home-outline" :size="16" class="text-primary" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-zinc-900 truncate" :title="getPropertyDisplayName(lease)">
                      {{ getPropertyDisplayName(lease) }}
                    </p>
                    <p class="text-xs text-zinc-600 truncate" :title="getPropertySubline(lease)">
                      {{ getPropertySubline(lease) }}
                    </p>
                  </div>
                </div>
              </td>

              <!-- Renter -->
              <td class="px-6 py-2.5 min-w-0 max-w-[180px]" @click.stop>
                <div class="min-w-0">
                  <router-link
                    :to="`/renter-management/${lease.renter_id ?? lease.tenant_user_id ?? ''}`"
                    class="text-sm font-medium text-primary hover:text-primary hover:underline truncate block"
                    :title="getRenterName(lease)"
                  >
                    {{ getRenterName(lease) }}
                  </router-link>
                  <p v-if="getRenterEmail(lease)" class="text-xs text-zinc-600 truncate block" :title="getRenterEmail(lease) ?? undefined">
                    {{ getRenterEmail(lease) }}
                  </p>
                  <p v-else class="text-xs text-zinc-400">
                    —
                  </p>
                </div>
              </td>

              <!-- Monthly Rent -->
              <td class="px-6 py-2.5">
                <p class="text-sm font-semibold text-zinc-900 tabular-nums">
                  {{ formatAmount(lease.monthly_rent?.amount || 0) }}
                </p>
              </td>

              <!-- Start Date -->
              <td class="hidden md:table-cell px-6 py-2.5">
                <DateTimeDisplay :value="lease.start_date" :date-only=true  />
              </td>

              <!-- End Date -->
              <td class="hidden md:table-cell px-6 py-2.5">
                <DateTimeDisplay :value="lease.end_date" />
              </td>

              <!-- Status -->
              <td class="px-6 py-2.5">
                <span
                  :class="getStatusBadgeClass(lease.status)"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border"
                >
                  {{ t(`leases.status.${lease.status}`, lease.status) }}
                </span>
              </td>

              <!-- Actions -->
              <td class="px-6 py-2.5" @click.stop>
                <div class="flex items-center justify-end gap-2">
                  <!-- Quick Actions (visible on hover) -->
                  <div class="flex items-center gap-1 sm:opacity-0 sm:group-hover:opacity-100 transition-opacity">
                    <a
                      v-if="getRenterEmail(lease)"
                      :href="`mailto:${getRenterEmail(lease)}`"
                      class="p-1.5 text-zinc-600 hover:text-primary hover:bg-zinc-50 rounded transition-colors inline-block"
                      :title="$t('common.sendEmail')"
                    >
                      <Mail class="w-4 h-4" />
                    </a>
                    <button
                      @click="handleEditLease(lease.id)"
                      class="p-1.5 text-zinc-600 hover:text-primary hover:bg-zinc-50 rounded transition-colors"
                      :title="$t('leases.editLease')"
                    >
                      <Edit class="w-4 h-4" />
                    </button>
                  </div>
                  <ActionsMenu
                    :actions="getLeaseActions(lease)"
                    align="right"
                  />
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div
        v-if="totalPages > 1"
        class="px-6 py-4 border-t border-zinc-200 flex items-center justify-between"
      >
        <div class="text-sm text-zinc-600">
          {{ t('leases.pagination.showing', 'Showing') }}
          <span class="font-medium font-mono"
            >{{ (currentPage - 1) * pageSize + 1 }} -
            {{ Math.min(currentPage * pageSize, totalLeases) }}</span
          >
          {{ t('leases.pagination.of', 'of') }}
          <span class="font-medium font-mono">{{ totalLeases }}</span>
        </div>

        <div class="flex items-center gap-2">
          <button
            @click="goToPage(currentPage - 1)"
            :disabled="currentPage === 1"
            class="px-3 py-1.5 rounded border border-zinc-200 text-sm font-medium text-zinc-600 hover:bg-zinc-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {{ t('leases.pagination.previous', 'Previous') }}
          </button>
          <!-- Mobile page indicator -->
          <span class="sm:hidden text-sm text-zinc-600 font-mono">
            {{ currentPage }} / {{ totalPages }}
          </span>
          <!-- Desktop page numbers -->
          <div class="hidden sm:flex items-center gap-1">
            <template v-for="(page, idx) in getPageNumbers()" :key="typeof page === 'number' ? page : `ellipsis-${idx}`">
              <button
                v-if="typeof page === 'number'"
                @click="goToPage(page)"
                :class="[
                  'px-3 py-1.5 text-sm font-mono rounded transition-colors',
                  page === currentPage
                    ? 'bg-primary text-white'
                    : 'border border-zinc-200 text-zinc-600 hover:bg-zinc-50',
                ]"
              >
                {{ page }}
              </button>
              <span v-else class="px-2 py-1.5 text-sm text-zinc-400 font-mono" aria-hidden="true">…</span>
            </template>
          </div>
          <button
            @click="goToPage(currentPage + 1)"
            :disabled="currentPage === totalPages"
            class="px-3 py-1.5 rounded border border-zinc-200 text-sm font-medium text-zinc-600 hover:bg-zinc-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {{ t('leases.pagination.next', 'Next') }}
          </button>
        </div>
      </div>
    </div>

    <!-- No Results -->
    <div
      v-else-if="!isLoading && leases.length === 0 && (selectedStatus !== 'all' || searchQuery)"
      class="bg-white rounded-lg shadow-sm border border-zinc-200 p-12 text-center"
    >
      <FileText class="w-12 h-12 text-zinc-400 mx-auto mb-4" />
      <h3 class="text-lg font-medium text-zinc-900 mb-2">
        {{ t('leases.noResults', 'No leases found') }}
      </h3>
      <p class="text-sm text-zinc-600 mb-6">
        {{ t('leases.tryDifferentFilters', 'Try adjusting your filters or search terms.') }}
      </p>
      <button
        @click="clearFilters"
        class="px-4 py-2 text-sm font-medium text-zinc-700 bg-white border border-zinc-300 rounded-lg hover:bg-zinc-50 transition-colors"
      >
        {{ t('leases.filters.clearFilters', 'Clear Filters') }}
      </button>
    </div>

    <!-- Cancel lease modal -->
    <div
      v-if="showCancelModal && cancelLeaseRef"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 backdrop-blur-sm"
      @click.self="showCancelModal = false; cancelLeaseRef = null"
    >
      <div class="bg-white dark:bg-card border border-zinc-200 dark:border-border rounded-lg shadow-xl max-w-md w-full mx-4 p-6">
        <h3 class="text-lg font-semibold text-zinc-900 dark:text-foreground mb-4">
          {{ t('leases.lifecycle.cancelTitle', 'Cancel lease') }}
        </h3>
        <p class="text-sm text-zinc-600 dark:text-muted-foreground mb-3">
          {{ t('leases.lifecycle.cancelDescriptionList', 'Provide a reason for cancelling this lease. Only draft or pending leases can be cancelled.') }}
        </p>
        <div class="mb-4">
          <label class="block text-sm font-medium text-zinc-900 dark:text-foreground mb-1">{{ t('leases.lifecycle.cancelReason', 'Reason') }} (required)</label>
          <textarea
            v-model="cancelReason"
            rows="3"
            class="w-full px-3 py-2 border border-zinc-200 dark:border-border rounded-md text-sm bg-white dark:bg-background"
            :placeholder="t('leases.lifecycle.cancelReasonPlaceholder', 'e.g. Application withdrawn...')"
          />
        </div>
        <div class="flex justify-end gap-2">
          <button
            type="button"
            class="px-4 py-2 rounded-md border border-zinc-200 dark:border-border text-sm hover:bg-zinc-50 dark:hover:bg-accent transition-colors"
            @click="showCancelModal = false; cancelLeaseRef = null; cancelReason = ''"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            type="button"
            class="px-4 py-2 rounded-md bg-primary dark:bg-primary text-white text-sm font-medium hover:opacity-90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            :disabled="!cancelReason.trim() || isCancelling"
            @click="submitCancelLease"
          >
            {{ isCancelling ? t('common.loading', 'Saving...') : t('leases.lifecycle.cancel', 'Cancel lease') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

