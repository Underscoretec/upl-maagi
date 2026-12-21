<template>
  <div class="p-6">
    <!-- Page Header -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ t('leases.title') }}</h1>
          <p class="mt-1 text-sm text-gray-500">{{ t('leases.subtitle') }}</p>
        </div>
        <div class="flex items-center gap-3">
          <button
            type="button"
            class="inline-flex items-center gap-2 px-3 py-2 text-sm text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
            data-testid="lease-export-btn"
            @click="showExportDialog = true"
          >
            <ArrowDownTrayIcon class="h-4 w-4" aria-hidden="true" />
            {{ t('leases.exportCsv') }}
          </button>
          <router-link
            :to="{ name: 'leases-create' }"
            class="btn btn-primary inline-flex items-center gap-1.5 shrink-0"
            data-testid="workspace-new-lease"
          >
            <PlusIcon class="h-4 w-4" aria-hidden="true" />
            {{ t('leasing.workspace.newLease') }}
          </router-link>
        </div>
      </div>
    </div>

    <!-- Export dialog -->
    <LeaseExportDialog v-if="showExportDialog" @close="showExportDialog = false" />

    <!-- Statistics Summary -->
    <div v-if="!isLoadingStats" class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-gray-900">{{ statsSummary.totalLeases }}</p>
        <p class="text-sm text-gray-500">{{ t('leases.dashboard.totalLeases') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-green-600">{{ statsSummary.activeLeases }}</p>
        <p class="text-sm text-gray-500">{{ t('leases.dashboard.activeLeases') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-orange-600">{{ statsSummary.expiringLeases }}</p>
        <p class="text-sm text-gray-500">{{ t('leases.dashboard.expiringLeases') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-gray-600">{{ statsSummary.draftLeases }}</p>
        <p class="text-sm text-gray-500">{{ t('leases.dashboard.draftLeases') }}</p>
      </div>
      <!-- Folded-in Lease Dashboard KPIs (Slice 6 — dashboard retired). -->
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-red-600">{{ statsSummary.terminatedLeases }}</p>
        <p class="text-sm text-gray-500">{{ t('leases.dashboard.overview.terminatedLeases') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-gray-900 tabular-nums">{{ formatCurrency(statsSummary.totalMonthlyRent || 0) }}</p>
        <p class="text-sm text-gray-500">{{ t('leases.dashboard.overview.monthlyRent') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-blue-600 tabular-nums">{{ (statsSummary.occupancyRate || 0).toFixed(1) }}%</p>
        <p class="text-sm text-gray-500">{{ t('leases.dashboard.overview.occupancyRate') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-purple-600 tabular-nums">{{ (statsSummary.renewalRate || 0).toFixed(0) }}%</p>
        <p class="text-sm text-gray-500">{{ t('leases.dashboard.overview.renewalRate') }}</p>
      </div>
    </div>

    <!-- Leasing sub-nav — sits below the title + KPIs, above the list. -->
    <LeasingTabs :active-count="statsSummary.totalLeases" />

    <!-- Filters -->
    <div class="bg-white rounded-lg border p-4 mb-6">
      <LeaseFilters
        :view-mode="viewMode"
        :active-preset="activePreset"
        :filter-presets="filterPresets"
        :property-options="propertyOptions"
        :filters="filters"
        @view-change="handleViewChange"
        @preset-change="handlePresetChange"
        @filter-change="handleFilterChange"
        @search="handleSearch"
      />
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="text-center py-12 bg-white rounded-lg border">
      <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
      <p class="text-gray-600 mb-4">{{ t('leases.errors.fetchFailed') }}</p>
      <button @click="fetchLeases()" class="btn-outline">
        {{ t('common.retry') }}
      </button>
    </div>

    <!-- Lease List -->
    <div v-else>
      <!-- Bulk Actions Toolbar -->
      <div
        v-if="selectedLeaseIds.length > 0"
        class="mb-4 p-4 bg-primary-50 border border-primary-200 rounded-lg flex items-center justify-between"
      >
        <div class="flex items-center gap-3">
          <span class="text-sm font-medium text-primary-700">
            {{ selectedLeaseIds.length }} {{ t('leases.bulk.selected') }}
          </span>
          <button
            @click="clearSelection"
            class="text-sm text-primary-600 hover:text-primary-800 underline"
          >
            {{ t('common.clearSelection') }}
          </button>
        </div>
        <div class="flex items-center gap-2">
          <!-- Bulk Status Change Dropdown -->
          <div class="relative">
            <button
              @click="showBulkStatusMenu = !showBulkStatusMenu"
              class="btn-outline flex items-center gap-2 text-sm"
              :disabled="isBulkUpdating"
            >
              <span v-if="isBulkUpdating" class="animate-spin h-4 w-4 border-2 border-gray-300 border-t-primary-600 rounded-full"></span>
              <span v-else>{{ t('leases.bulk.changeStatus') }}</span>
              <ChevronDownIcon class="h-4 w-4" />
            </button>
            <div
              v-if="showBulkStatusMenu"
              class="absolute right-0 mt-2 w-48 rounded-md shadow-lg bg-white ring-1 ring-black ring-opacity-5 z-20"
            >
              <div class="py-1" role="menu">
                <button
                  @click="handleBulkStatusChange('active')"
                  class="w-full text-left px-4 py-2 text-sm text-green-600 hover:bg-green-50"
                  role="menuitem"
                >
                  {{ t('leases.bulk.setActive') }}
                </button>
                <button
                  @click="handleBulkStatusChange('pending')"
                  class="w-full text-left px-4 py-2 text-sm text-yellow-600 hover:bg-yellow-50"
                  role="menuitem"
                >
                  {{ t('leases.bulk.setPending') }}
                </button>
                <button
                  @click="handleBulkStatusChange('expired')"
                  class="w-full text-left px-4 py-2 text-sm text-orange-600 hover:bg-orange-50"
                  role="menuitem"
                >
                  {{ t('leases.bulk.setExpired') }}
                </button>
                <button
                  @click="handleBulkStatusChange('terminated')"
                  class="w-full text-left px-4 py-2 text-sm text-red-600 hover:bg-red-50"
                  role="menuitem"
                >
                  {{ t('leases.bulk.setTerminated') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Table View -->
      <div v-if="viewMode === 'table' && leases.length > 0" class="bg-white rounded-lg border overflow-hidden">
        <LeaseTable
          :leases="leases"
          :sort-by="sortBy"
          :sort-direction="sortDirection"
          :selectable="true"
          v-model:selectedIds="selectedLeaseIds"
          @row-click="handleLeaseClick"
          @view="handleLeaseClick"
          @renew="handleRenew"
          @action="handleAction"
          @sort="handleSort"
        />
      </div>

      <!-- Card View -->
      <div v-else-if="leases.length > 0" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        <LeaseCard
          v-for="lease in leases"
          :key="lease.id"
          :lease="lease"
          @click="handleLeaseClick"
          @view="handleLeaseClick"
          @renew="handleRenew"
        />
      </div>

      <!-- Empty State (single; the table/cards above only render when non-empty) -->
      <div v-else class="text-center py-12 bg-white rounded-lg border">
        <DocumentTextIcon class="h-16 w-16 text-gray-300 mx-auto mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">{{ t('leases.empty.title') }}</h3>
        <p class="text-gray-500 mb-6">{{ t('leases.empty.description') }}</p>
        <router-link
          :to="{ name: 'leases-create' }"
          class="btn-primary inline-flex items-center gap-2"
        >
          <PlusIcon class="h-5 w-5" />
          {{ t('leases.createLease') }}
        </router-link>
      </div>

      <!-- Pagination -->
      <div v-if="hasLeases && pagination.totalPages > 1" class="mt-6 px-6 py-4 border-t border-gray-200 flex items-center justify-between bg-gray-50 rounded-b-lg">
        <div class="flex items-center space-x-2">
          <span class="text-sm font-medium text-gray-700">
            Page {{ pagination.page }} of {{ pagination.totalPages }}
          </span>
        </div>

        <div class="flex items-center space-x-2">
          <button
            @click="goToPage(1)"
            :disabled="pagination.page === 1"
            class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            First
          </button>
          <button
            @click="goToPage(pagination.page - 1)"
            :disabled="pagination.page === 1"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            <ChevronLeftIcon class="h-4 w-4" />
          </button>

          <!-- Page Numbers -->
          <div class="flex items-center space-x-1">
            <button
              v-for="page in visiblePages"
              :key="page"
              @click="goToPage(page)"
              :class="[
                'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
                page === pagination.page
                  ? 'bg-primary-600 text-white shadow-sm'
                  : 'border border-gray-300 bg-white text-gray-700 shadow-sm hover:bg-gray-100'
              ]"
            >
              {{ page }}
            </button>
          </div>

          <button
            @click="goToPage(pagination.page + 1)"
            :disabled="pagination.page >= pagination.totalPages"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            <ChevronRightIcon class="h-4 w-4" />
          </button>
          <button
            @click="goToPage(pagination.totalPages)"
            :disabled="pagination.page >= pagination.totalPages"
            class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            Last
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { promptDialog } from '@/composables/useConfirmDialog'
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { useRoute, useRouter } from 'vue-router'
import {
  PlusIcon,
  ArrowDownTrayIcon,
  ExclamationTriangleIcon,
  DocumentTextIcon,
  ChevronDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'
import LeaseFilters from '../components/LeaseFilters.vue'
import LeaseTable from '../components/LeaseTable.vue'
import LeaseCard from '../components/LeaseCard.vue'
import LeasingTabs from '../components/LeasingTabs.vue'
import LeaseExportDialog from '../components/LeaseExportDialog.vue'
import { useLease } from '../composables/useLease'
import { useLeaseNavigation } from '../composables/useLeaseNavigation'
import { formatCurrency } from '@/utils/currency'
import { useLeaseStore } from '@/stores/leaseStore'
import { useToast } from '@/composables/useToast'
import { useDocumentGeneration } from '@/composables/useDocumentGeneration'
import { DocumentStillPreparingError } from '@/services/documentRender'
import type { Lease, LeaseListFilters, LeaseStatus } from '@/types/lease'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const leaseStore = useLeaseStore()

const {
  leases,
  statsSummary,
  isLoading,
  isLoadingStats,
  error,
  pagination,
  filters,
  hasLeases,
  filterPresets,
  fetchLeases,
  loadStatistics,
  setFilters,
  setPreset,
  setPage,
  nextPage,
  previousPage
} = useLease()

const { navigateToLease, navigateToProperty, navigateToUnit, navigateToRenter } = useLeaseNavigation()
const toast = useToast()
const { generateDocument } = useDocumentGeneration()

// Local state
const viewMode = ref<'table' | 'card'>('table')
const showExportDialog = ref(false)
const activePreset = ref('all')
const sortBy = ref<string>('')
const sortDirection = ref<'asc' | 'desc'>('asc')

// Bulk selection state
const selectedLeaseIds = ref<string[]>([])
const showBulkStatusMenu = ref(false)
const isBulkUpdating = ref(false)

// Property options for filter (would come from property store in real implementation)
const propertyOptions = ref<Array<{ id: string; name: string }>>([])

// Pagination helpers
const paginationStart = computed(() => {
  return (pagination.value.page - 1) * pagination.value.pageSize + 1
})

const paginationEnd = computed(() => {
  return Math.min(pagination.value.page * pagination.value.pageSize, pagination.value.totalItems)
})

const visiblePages = computed(() => {
  const pages: number[] = []
  const total = pagination.value.totalPages
  const current = pagination.value.page

  // Always show up to 5 page numbers centered around current page
  let start = Math.max(1, current - 2)
  const end = Math.min(total, start + 4)

  // Adjust start if we're near the end
  if (end - start < 4) {
    start = Math.max(1, end - 4)
  }

  for (let i = start; i <= end; i++) {
    pages.push(i)
  }

  return pages
})

function goToPage(page: number) {
  if (page >= 1 && page <= pagination.value.totalPages) {
    setPage(page)
  }
}

// Handle view mode change
function handleViewChange(mode: 'table' | 'card') {
  viewMode.value = mode
}

// Handle preset change
function handlePresetChange(preset: string) {
  activePreset.value = preset
  setPreset(preset)
}

// Handle filter change
function handleFilterChange(newFilters: Partial<LeaseListFilters>) {
  setFilters(newFilters)
}

// Handle search
function handleSearch(query: string) {
  setFilters({ search: query })
}

// Handle sort
function handleSort(field: string) {
  if (sortBy.value === field) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortBy.value = field
    sortDirection.value = 'asc'
  }
  setFilters({ sortBy: sortBy.value, sortOrder: sortDirection.value })
}

// Handle lease click
function handleLeaseClick(lease: Lease) {
  navigateToLease(lease.id, { source: 'lease-list' })
}

// Handle renew action
function handleRenew(lease: Lease) {
  // Navigate to lease detail with renew action
  router.push({
    name: 'leases-detail',
    params: { id: lease.id },
    query: { action: 'renew' }
  })
}

// Handle other actions from table menu
async function handleAction(action: string, lease: Lease) {
  switch (action) {
    case 'viewProperty':
      navigateToProperty(lease.propertyId, { fromLease: lease.id })
      break
    case 'viewUnit':
      if (lease.unitId) {
        navigateToUnit(lease.propertyId, lease.unitId, { fromLease: lease.id })
      }
      break
    case 'viewRenter':
      const renterId = lease.renterId || lease.tenantId
      if (renterId) {
        navigateToRenter(renterId, { fromLease: lease.id })
      }
      break
    case 'terminate':
      router.push({
        name: 'leases-detail',
        params: { id: lease.id },
        query: { action: 'terminate' }
      })
      break
    // Document generation actions
    case 'generateInvoice':
      await handleGenerateDocument(lease, 'invoice')
      break
    case 'generateReceipt':
      await handleGenerateDocument(lease, 'receipt')
      break
    // Quick status change actions
    case 'signLease':
      await handleSignLease(lease)
      break
    case 'setActive':
      await handleStatusChange(lease.id, 'active')
      break
    case 'setPending':
      await handleStatusChange(lease.id, 'pending')
      break
    case 'setExpired':
      await handleStatusChange(lease.id, 'expired')
      break
  }
}

// Sign a lease: prompt for the signed-contract URL (signature happens
// out-of-band — DocuSign, paper, etc.) then PATCH-on-action sign.
async function handleSignLease(lease: Lease) {
  const url = await promptDialog({ message: t('leases.actions.signLeasePrompt'), placeholder: 'https://', confirmLabel: t('common.confirmDialog.continue') })
  if (!url) return
  try {
    await leaseStore.signLease(lease.id, url)
    toast.success(t('leases.actions.signLeaseSuccess'))
    await fetchLeases()
    await loadStatistics()
  } catch (err: any) {
    console.error('Failed to sign lease:', err)
    toast.error(err?.message || t('leases.actions.signLeaseError'))
  }
}

// Handle document generation for a lease
async function handleGenerateDocument(lease: Lease, docType: 'invoice' | 'receipt') {
  const leaseLabel = lease.leaseNumber || lease.id.slice(-8).toUpperCase()
  const renterName = titledName(lease.renterName || lease.tenantName, lease.renterSalutation, t)
  const entityRef = docType === 'invoice'
    ? `rental_invoice:${lease.id}`
    : `lease:${lease.id}`
  const title = docType === 'invoice'
    ? `${t('leases.actions.generateInvoice')} - ${renterName || leaseLabel}`
    : `${t('leases.actions.generateReceipt')} - ${renterName || leaseLabel}`

  try {
    const result = await generateDocument({
      document_type: docType,
      title,
      language: 'fr',
      entity_ref: entityRef,
    })
    toast.success(
      t('leases.documents.generated'),
      t('leases.documents.downloadReady')
    )
    // Open download URL in new tab
    if (result.download_url) {
      window.open(result.download_url, '_blank')
    }
  } catch (err: any) {
    // Still preparing: the composable said so, and a toast follows when it's ready.
    if (err instanceof DocumentStillPreparingError) return
    console.error(`Failed to generate ${docType} for lease ${lease.id}:`, err)
    toast.error(t('leases.documents.generateFailed'))
  }
}

// Handle quick status change
async function handleStatusChange(leaseId: string, newStatus: string) {
  try {
    await leaseStore.updateLease(leaseId, { status: newStatus as any })
    // Refresh the list after status change
    await fetchLeases()
    await loadStatistics()
  } catch (err) {
    console.error('Failed to update lease status:', err)
  }
}

// ============================================================
// Bulk Operations
// ============================================================

// Clear selection
function clearSelection() {
  selectedLeaseIds.value = []
}

// Handle bulk status change
async function handleBulkStatusChange(newStatus: LeaseStatus) {
  if (selectedLeaseIds.value.length === 0) return

  showBulkStatusMenu.value = false
  isBulkUpdating.value = true

  try {
    const result = await leaseStore.bulkUpdateStatus(selectedLeaseIds.value, newStatus)

    // Show result notification
    if (result.failureCount === 0) {
      toast.success(t('leases.bulk.successMessage', { count: result.successCount }))
    } else if (result.successCount === 0) {
      toast.error(t('leases.bulk.failureMessage', { count: result.failureCount }))
    } else {
      toast.warning(t('leases.bulk.partialMessage', {
        success: result.successCount,
        failure: result.failureCount
      }))
    }

    // Refresh the list and statistics
    await fetchLeases()
    await loadStatistics()

    // Clear selection after successful update
    if (result.successCount > 0) {
      selectedLeaseIds.value = []
    }
  } catch (err: any) {
    console.error('Failed to bulk update leases:', err)
    toast.error(t('leases.bulk.error'))
  } finally {
    isBulkUpdating.value = false
  }
}

// Close bulk menu on outside click
document.addEventListener('click', (e) => {
  const target = e.target as HTMLElement
  if (!target.closest('.relative')) {
    showBulkStatusMenu.value = false
  }
})

// Initialize from route query params
onMounted(async () => {
  // Reset store to clear any stale filters from previous sessions
  leaseStore.reset()

  // Check for preset in query params
  if (route.query.preset) {
    activePreset.value = route.query.preset as string
    setPreset(route.query.preset as string)
  } else if (route.query.status) {
    const statusFilter = route.query.status as string
    setFilters({ status: statusFilter.split(',') as any })
  }

  // Load data
  await fetchLeases()
  await loadStatistics()
})

// Watch for route query changes
watch(() => route.query, (newQuery) => {
  if (newQuery.preset && newQuery.preset !== activePreset.value) {
    activePreset.value = newQuery.preset as string
    setPreset(newQuery.preset as string)
  }
}, { deep: true })
</script>
