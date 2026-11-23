<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { maintenanceApi } from '@/services/maintenanceApi'
import { propertyApi } from '@/services/propertyApi'
import { renterApi } from '@/services/renterApi'
import { useAuthStore } from '@/stores/auth'
import type { MaintenanceRequest } from '@/services/maintenanceApi'
import type { Property } from '@/types'
import type { Renter } from '@/types/renter'
import { Wrench, Plus, Filter, ExternalLink, User, X, ChevronLeft, ChevronRight } from 'lucide-vue-next'
import DateTimeDisplay from '@/components/ui/DateTimeDisplay.vue'
import Icon from '@/components/ui/Icon.vue'
import FilterSheet from '@/components/ui/FilterSheet.vue'
import FilterSelect from '@/components/ui/FilterSelect.vue'
import type { FilterSelectOption } from '@/components/ui/FilterSelect.vue'
import ActiveFilterChips from '@/components/ui/ActiveFilterChips.vue'
import type { ActiveChip } from '@/components/ui/ActiveFilterChips.vue'
import type { ChipOption } from '@/components/ui/FilterChipGroup.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import SearchInput from '@/components/ui/SearchInput.vue'
import { useRolePermissions } from '@/composables/useRolePermissions'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import PermissionAwareField from '@/components/ui/PermissionAwareField.vue'
import SearchableSelect from '@/components/ui/SearchableSelect.vue'

const { t } = useTranslation()
const router = useRouter()
const authStore = useAuthStore()
const { can, record403Permission, isDenied } = useRolePermissions()

// State
const requests = ref<MaintenanceRequest[]>([])
const properties = ref<Property[]>([])
const renters = ref<Renter[]>([])
const renter = ref<Renter | null>(null)
const totalRequests = ref(0)
const isLoading = ref(true)
const currentPage = ref(1)
const pageSize = ref(10)
const searchQuery = ref('')
const selectedStatus = ref('all')
const selectedPriority = ref('all')
const selectedPropertyId = ref<string | 'all'>('all')
const selectedRenterId = ref<string | 'all'>('all')
const selectedCategory = ref('all')
const emergencyOnly = ref(false)
const overdueOnly = ref(false)
const unassignedOnly = ref(false)
const sortBy = ref<'requested_date' | 'priority' | 'status'>('requested_date')
const sortOrder = ref<'asc' | 'desc'>('desc')
const groupBy = ref<'none' | 'property' | 'renter'>('none')
const showFilterSheet = ref(false)

// Check if user is renter
const isRenter = computed(() => {
  const user = authStore.user
  if (!user) return false
  const roles = user.roles || []
  return roles.some((role: any) => role.name?.includes('Renter'))
})

// Load renter data if user is a renter
const loadRenterProfile = async () => {
  if (!isRenter.value || !authStore.user?.id) return

  try {
    // Get renter profile by finding the renter with matching user ID
    const rentersResponse = await renterApi.getRenters({ page_size: 100 })
    const renterData = rentersResponse.data.renters.find(
      (r: Renter) => (r as any).user_id === authStore.user?.id || r.email === authStore.user?.email,
    )

    if (renterData) {
      renter.value = renterData
    }
  } catch (error) {
    console.error('Failed to load renter profile:', error)
  }
}

// Check if user is agency
const isAgency = computed(() => {
  const user = authStore.user
  if (!user) return false
  const roles = user.roles || []
  return roles.some(
    (role: any) =>
      role.name?.includes('Agency') ||
      role.name?.includes('Manager') ||
      role.name?.includes('Administrator'),
  )
})

// Create Request: show button until backend returns 403 (then hide)
const canCreateMaintenanceRequest = computed(() => !isDenied('maintenance:write'))

// Computed
const breadcrumbItems = computed(() => [
  { label: 'Maintenance', path: '/maintenance' },
  { label: 'Requests' },
])

// Status counts
const statusCounts = computed(() => {
  const counts: Record<string, number> = {
    all: requests.value.length,
    pending: 0,
    approved: 0,
    rejected: 0,
    assigned: 0,
    in_progress: 0,
    completed: 0,
    cancelled: 0,
  }

  requests.value.forEach((request) => {
    const status = request.status
    if (counts[status] !== undefined) {
      counts[status] = (counts[status] || 0) + 1
    }
  })

  return counts
})

const maintenanceStatusOptions = computed<ChipOption[]>(() => [
  { value: 'all', label: t('maintenance.status.all', 'All') },
  { value: 'pending', label: t('maintenance.status.pending', 'Pending') },
  { value: 'approved', label: t('maintenance.status.approved', 'Approved') },
  { value: 'rejected', label: t('maintenance.status.rejected', 'Rejected') },
  { value: 'assigned', label: t('maintenance.status.assigned', 'Assigned') },
  { value: 'in_progress', label: t('maintenance.status.in_progress', 'In Progress') },
  { value: 'completed', label: t('maintenance.status.completed', 'Completed') },
  { value: 'cancelled', label: t('maintenance.status.cancelled', 'Cancelled') },
])

const maintenancePriorityOptions = computed<ChipOption[]>(() => [
  { value: 'all', label: t('maintenance.priority.all', 'All') },
  { value: 'low', label: t('maintenance.priority.low', 'Low') },
  { value: 'medium', label: t('maintenance.priority.medium', 'Medium') },
  { value: 'high', label: t('maintenance.priority.high', 'High') },
  { value: 'emergency', label: t('maintenance.priority.emergency', 'Emergency') },
])

const maintenanceCategoryOptions = computed<ChipOption[]>(() => [
  { value: 'all', label: t('maintenance.category.all', 'All') },
  { value: 'plumbing', label: t('maintenance.category.plumbing', 'Plumbing') },
  { value: 'electrical', label: t('maintenance.category.electrical', 'Electrical') },
  { value: 'hvac', label: t('maintenance.category.hvac', 'HVAC') },
  { value: 'appliance', label: t('maintenance.category.appliance', 'Appliance') },
  { value: 'general', label: t('maintenance.category.general', 'General') },
])

const filteredRequests = computed(() => {
  let filtered = requests.value

  // If renter, only show their own requests
  if (isRenter.value && authStore.user) {
    filtered = filtered.filter(
      (request) => request.reported_by === authStore.user?.id || request.requestor_id === authStore.user?.id,
    )
  }

  // Search filter
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(
      (request) =>
        request.title.toLowerCase().includes(query) ||
        request.description.toLowerCase().includes(query),
    )
  }

  // Status filter
  if (selectedStatus.value !== 'all') {
    filtered = filtered.filter((request) => request.status === selectedStatus.value)
  }

  // Priority filter
  if (selectedPriority.value !== 'all') {
    filtered = filtered.filter((request) => request.priority === selectedPriority.value)
  }

  if (selectedCategory.value !== 'all') {
    filtered = filtered.filter((request) => (request.category || 'general') === selectedCategory.value)
  }

  // Property filter
  if (selectedPropertyId.value !== 'all') {
    filtered = filtered.filter((request) => request.property_id === selectedPropertyId.value)
  }

  // Renter filter (for agency users)
  if (isAgency.value && selectedRenterId.value !== 'all') {
    filtered = filtered.filter((request) => {
      const renter = renters.value.find((r) => r.user_id === request.reported_by)
      return renter?.id === selectedRenterId.value
    })
  }

  if (emergencyOnly.value) {
    filtered = filtered.filter((request) => request.priority === 'emergency')
  }
  if (overdueOnly.value) {
    filtered = filtered.filter((request) => Boolean(request.is_overdue))
  }
  if (unassignedOnly.value) {
    filtered = filtered.filter((request) => !request.contractor_id && !request.assigned_to)
  }

  return filtered.sort((a, b) => {
    if (sortBy.value === 'priority') {
      const order = ['low', 'medium', 'high', 'emergency']
      const diff = order.indexOf(a.priority) - order.indexOf(b.priority)
      return sortOrder.value === 'asc' ? diff : -diff
    }
    if (sortBy.value === 'status') {
      const av = a.status || ''
      const bv = b.status || ''
      return sortOrder.value === 'asc' ? av.localeCompare(bv) : bv.localeCompare(av)
    }
    const ad = new Date(a.requested_date || a.created_at || 0).getTime()
    const bd = new Date(b.requested_date || b.created_at || 0).getTime()
    return sortOrder.value === 'asc' ? ad - bd : bd - ad
  })
})

const paginatedRequests = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return filteredRequests.value.slice(start, end)
})

const groupedPaginatedRequests = computed(() => {
  if (groupBy.value === 'none') return []
  const groups = new Map<string, MaintenanceRequest[]>()
  paginatedRequests.value.forEach((request) => {
    const key =
      groupBy.value === 'property'
        ? properties.value.find((p) => p.id === request.property_id)?.title || 'Unknown Property'
        : renters.value.find((r) => r.user_id === request.reported_by)
            ? `${renters.value.find((r) => r.user_id === request.reported_by)?.first_name || ''} ${renters.value.find((r) => r.user_id === request.reported_by)?.last_name || ''}`.trim()
            : 'Unassigned Renter'
    if (!groups.has(key)) groups.set(key, [])
    groups.get(key)!.push(request)
  })
  return Array.from(groups.entries()).map(([label, rows]) => ({ label, rows }))
})

const totalPages = computed(() => Math.ceil(filteredRequests.value.length / pageSize.value))

// Pagination helper
const getPageNumbers = () => {
  const pages: (number | string)[] = []
  const total = totalPages.value

  if (total <= 7) {
    for (let i = 1; i <= total; i++) {
      pages.push(i)
    }
  } else {
    if (currentPage.value <= 4) {
      for (let i = 1; i <= 5; i++) {
        pages.push(i)
      }
      pages.push('...')
      pages.push(total)
    } else if (currentPage.value >= total - 3) {
      pages.push(1)
      pages.push('...')
      for (let i = total - 4; i <= total; i++) {
        pages.push(i)
      }
    } else {
      pages.push(1)
      pages.push('...')
      for (let i = currentPage.value - 1; i <= currentPage.value + 1; i++) {
        pages.push(i)
      }
      pages.push('...')
      pages.push(total)
    }
  }

  return pages
}

// Methods
const loadRequests = async () => {
  isLoading.value = true
  try {
    // For renters, filter by their user ID
    const filters: any = {
      page: currentPage.value,
      page_size: pageSize.value,
    }

    // If user is a renter, only get their requests
    if (isRenter.value && authStore.user?.id) {
      // The backend should filter by reported_by, but we'll also filter on frontend
      filters.reported_by = authStore.user.id
    }

    const response = await maintenanceApi.listRequests(filters)
    requests.value = response.requests || []
    totalRequests.value = response.total || 0
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('maintenance:read')
    else console.error('Failed to load maintenance requests:', error)
    requests.value = []
  } finally {
    isLoading.value = false
  }
}

const loadProperties = async () => {
  try {
    // For renters, only load their property
    if (isRenter.value && renter.value?.current_lease?.property_id) {
      try {
        const property = await propertyApi.getPropertyById(renter.value.current_lease.property_id)
        properties.value = [property]
        // Auto-select the property filter
        selectedPropertyId.value = property.id
      } catch (error) {
        console.error('Failed to load renter property:', error)
        properties.value = []
      }
    } else {
      const response = await propertyApi.getProperties({ page_size: 100 })
      properties.value = response.data.properties || []
    }
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('properties:read')
    else console.error('Failed to load properties:', error)
    properties.value = []
  }
}

const loadRenters = async () => {
  if (!isAgency.value) return
  try {
    const response = await renterApi.getRenters({ page_size: 100 })
    renters.value = response.data.renters || []
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('renters:read')
    else console.error('Failed to load renters:', error)
    renters.value = []
  }
}

const getStatusBadgeClass = (status: string) => {
  const statusClasses = {
    pending: 'bg-muted text-muted-foreground',
    approved: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    rejected: 'bg-destructive/10 text-destructive',
    assigned: 'bg-primary/10 text-primary',
    in_progress: 'bg-yellow-100 text-yellow-700 dark:bg-yellow-900 dark:text-yellow-300',
    completed: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    cancelled: 'bg-muted text-muted-foreground',
  }
  return statusClasses[status as keyof typeof statusClasses] || statusClasses.pending
}

const getPriorityBadgeClass = (priority: string) => {
  const priorityClasses = {
    low: 'bg-green-100 text-green-700 dark:bg-green-900 dark:text-green-300',
    medium: 'bg-primary-100 text-primary-700 dark:bg-primary-700 dark:text-primary-300',
    high: 'bg-orange-100 text-orange-700 dark:bg-orange-900 dark:text-orange-300',
    emergency: 'bg-red-100 text-red-700 dark:bg-red-900 dark:text-red-300',
  }
  return priorityClasses[priority as keyof typeof priorityClasses] || priorityClasses.medium
}

const clearFilters = () => {
  selectedStatus.value = 'all'
  selectedPriority.value = 'all'
  selectedPropertyId.value = 'all'
  selectedRenterId.value = 'all'
  selectedCategory.value = 'all'
  emergencyOnly.value = false
  overdueOnly.value = false
  unassignedOnly.value = false
  searchQuery.value = ''
  showFilterSheet.value = false
  loadRequests()
}

const activeFilterChips = computed<ActiveChip[]>(() => {
  const chips: ActiveChip[] = []
  if (selectedStatus.value !== 'all') {
    const label = maintenanceStatusOptions.value.find((o) => o.value === selectedStatus.value)?.label ?? selectedStatus.value
    chips.push({ id: 'status', label: t('maintenance.list.status', 'Status'), summary: `${t('maintenance.list.status', 'Status')}: ${label}` })
  }
  if (selectedPriority.value !== 'all') {
    const label = maintenancePriorityOptions.value.find((o) => o.value === selectedPriority.value)?.label ?? selectedPriority.value
    chips.push({ id: 'priority', label: t('maintenance.list.priority', 'Priority'), summary: `${t('maintenance.list.priority', 'Priority')}: ${label}` })
  }
  if (selectedPropertyId.value !== 'all') chips.push({ id: 'property', label: t('maintenance.list.property', 'Property'), summary: t('maintenance.form.propertyAutoSelected', 'Property selected') })
  if (selectedRenterId.value !== 'all') chips.push({ id: 'renter', label: t('maintenance.list.renter', 'Renter'), summary: t('maintenance.list.renterSelected', 'Renter selected') })
  if (selectedCategory.value !== 'all') chips.push({ id: 'category', label: t('maintenance.list.category', 'Category'), summary: `${t('maintenance.list.category', 'Category')}: ${selectedCategory.value}` })
  if (emergencyOnly.value) chips.push({ id: 'emergencyOnly', label: t('maintenance.list.emergency', 'Emergency'), summary: t('maintenance.list.emergencyOnly', 'Emergency only') })
  if (overdueOnly.value) chips.push({ id: 'overdueOnly', label: t('maintenance.list.overdue', 'Overdue'), summary: t('maintenance.list.overdueOnly', 'Overdue only') })
  if (unassignedOnly.value) chips.push({ id: 'unassignedOnly', label: t('maintenance.list.unassigned', 'Unassigned'), summary: t('maintenance.list.unassignedOnly', 'Unassigned only') })
  return chips
})
const removeFilterChip = (id: string) => {
  if (id === 'status') selectedStatus.value = 'all'
  else if (id === 'priority') selectedPriority.value = 'all'
  else if (id === 'property') selectedPropertyId.value = 'all'
  else if (id === 'renter') selectedRenterId.value = 'all'
  else if (id === 'category') selectedCategory.value = 'all'
  else if (id === 'emergencyOnly') emergencyOnly.value = false
  else if (id === 'overdueOnly') overdueOnly.value = false
  else if (id === 'unassignedOnly') unassignedOnly.value = false
  loadRequests()
}

const createRequest = () => {
  router.push('/maintenance/requests/create')
}

const viewRequest = (id: string) => {
  router.push(`/maintenance/requests/${id}`)
}

onMounted(async () => {
  // Load renter profile first if user is a renter
  if (isRenter.value) {
    await loadRenterProfile()
  }

  // Then load all other data
  await Promise.all([loadRequests(), loadProperties(), loadRenters()])
})
</script>

<template>
  <div class="relative bg-zinc-50 text-foreground">
    <LockOverlay permission="maintenance:read" />
    <div class="max-w-[1920px] mx-auto space-y-8">
      <PageHeader
        :title="t('maintenance.list.title', 'Maintenance Requests')"
        :description="`${totalRequests} ${totalRequests === 1 ? t('maintenance.list.request', 'Request') : t('maintenance.list.requests', 'Requests')}`"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <button
            v-if="canCreateMaintenanceRequest"
            @click="createRequest"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-primary text-white text-xs font-semibold hover:bg-primary/90 transition-colors"
          >
            <Plus class="h-3.5 w-3.5" />
            {{ t('maintenance.list.create', 'Create request') }}
          </button>
        </template>
      </PageHeader>

      <!-- Status Summary Cards -->
      <div class="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-3">
      <button
        @click="selectedStatus = 'all'"
        :class="[
          'p-3 rounded-xl border transition-colors text-left',
          selectedStatus === 'all'
            ? 'bg-slate-100 border-slate-300 text-foreground'
            : 'bg-card border-slate-100 hover:bg-slate-50/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.all }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.status.all', 'All') }}</div>
      </button>
      <button
        @click="selectedStatus = 'pending'"
        :class="[
          'p-3 rounded-xl border transition-colors text-left',
          selectedStatus === 'pending'
            ? 'bg-yellow-100 dark:bg-yellow-900/20 border-yellow-500 text-yellow-700 dark:text-yellow-400'
            : 'bg-card border-slate-100 hover:bg-slate-50/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.pending }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.status.pending', 'Pending') }}</div>
      </button>
      <button
        @click="selectedStatus = 'approved'"
        :class="[
          'p-3 rounded-xl border transition-colors text-left',
          selectedStatus === 'approved'
            ? 'bg-primary-100 dark:bg-primary-700/20 border-primary-500 text-primary-700 dark:text-primary-400'
            : 'bg-card border-slate-100 hover:bg-slate-50/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.approved }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.status.approved', 'Approved') }}</div>
      </button>
      <button
        @click="selectedStatus = 'assigned'"
        :class="[
          'p-3 rounded-xl border transition-colors text-left',
          selectedStatus === 'assigned'
            ? 'bg-purple-100 dark:bg-purple-900/20 border-purple-500 text-purple-700 dark:text-purple-400'
            : 'bg-card border-slate-100 hover:bg-slate-50/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.assigned }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.status.assigned', 'Assigned') }}</div>
      </button>
      <button
        @click="selectedStatus = 'in_progress'"
        :class="[
          'p-3 rounded-xl border transition-colors text-left',
          selectedStatus === 'in_progress'
            ? 'bg-orange-100 dark:bg-orange-900/20 border-orange-500 text-orange-700 dark:text-orange-400'
            : 'bg-card border-slate-100 hover:bg-slate-50/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.in_progress }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.status.in_progress', 'In Progress') }}</div>
      </button>
      <button
        @click="selectedStatus = 'completed'"
        :class="[
          'p-3 rounded-xl border transition-colors text-left',
          selectedStatus === 'completed'
            ? 'bg-green-100 dark:bg-green-900/20 border-green-500 text-green-700 dark:text-green-400'
            : 'bg-card border-slate-100 hover:bg-slate-50/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.completed }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.status.completed', 'Completed') }}</div>
      </button>
      <button
        @click="selectedStatus = 'rejected'"
        :class="[
          'p-3 rounded-xl border transition-colors text-left',
          selectedStatus === 'rejected'
            ? 'bg-red-100 dark:bg-red-900/20 border-red-500 text-red-700 dark:text-red-400'
            : 'bg-card border-slate-100 hover:bg-slate-50/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.rejected }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.status.rejected', 'Rejected') }}</div>
      </button>
      <button
        @click="selectedStatus = 'cancelled'"
        :class="[
          'p-3 rounded-xl border transition-colors text-left',
          selectedStatus === 'cancelled'
            ? 'bg-zinc-100 dark:bg-zinc-800 border-zinc-500 text-zinc-700 dark:text-zinc-400'
            : 'bg-card border-slate-100 hover:bg-slate-50/50'
        ]"
      >
        <div class="text-2xl font-bold">{{ statusCounts.cancelled }}</div>
        <div class="text-xs text-muted-foreground">{{ t('maintenance.status.cancelled', 'Cancelled') }}</div>
      </button>
    </div>

    <!-- Search and Filters -->
    <div class="bg-card border border-slate-100 rounded-xl p-4 shadow-sm">
      <div class="flex items-center gap-3">
        <div class="relative flex-1">
          <input
            v-model="searchQuery"
            type="text"
            :placeholder="t('maintenance.list.searchPlaceholder', 'Search requests...')"
            class="w-full pl-4 pr-4 py-2.5 rounded-lg border border-border bg-background text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:border-ring transition-all"
          />
          <button
            v-if="searchQuery"
            @click="searchQuery = ''"
            class="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
          >
            <X class="h-4 w-4" />
          </button>
        </div>
        <button
          @click="showFilterSheet = true"
          class="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors shrink-0"
          type="button"
        >
          <Filter class="w-4 h-4" />
          {{ t('maintenance.list.filters', 'Filters') }}
        </button>
      </div>
    </div>

    <!-- Filter Sheet - Premium: active summary, chips, footer Clear + Apply -->
    <FilterSheet
      :is-open="showFilterSheet"
      :result-count="totalRequests"
      :is-loading="isLoading"
      :show-clear-in-footer="true"
      @close="showFilterSheet = false"
      @apply="showFilterSheet = false"
      @clear="clearFilters"
    >
      <template #summary>
        <ActiveFilterChips :chips="activeFilterChips" @remove="removeFilterChip" />
      </template>
      <div class="grid grid-cols-1 gap-5 sm:grid-cols-2">
        <FilterSelect
          v-model="selectedStatus"
          :options="maintenanceStatusOptions"
          :label="t('maintenance.list.status', 'Status')"
          all-value="all"
          :placeholder="t('maintenance.status.all', 'All')"
        />
        <FilterSelect
          v-model="selectedPriority"
          :options="maintenancePriorityOptions"
          :label="t('maintenance.list.priority', 'Priority')"
          all-value="all"
          :placeholder="t('maintenance.priority.all', 'All')"
        />
        <FilterSelect
          v-model="selectedCategory"
          :options="maintenanceCategoryOptions"
          :label="t('maintenance.list.category', 'Category')"
          all-value="all"
          :placeholder="t('maintenance.category.all', 'All')"
        />
      </div>
      <div class="mt-5 grid grid-cols-1 sm:grid-cols-3 gap-3">
        <div>
          <label class="block text-sm font-medium mb-1">{{ t('maintenance.list.groupBy', 'Group by') }}</label>
          <select
            v-model="groupBy"
            class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground focus:border-ring focus:outline-none focus:ring-2 focus:ring-ring/20"
          >
            <option value="none">{{ t('maintenance.list.groupByNone', 'No grouping') }}</option>
            <option value="property">{{ t('maintenance.list.groupByProperty', 'Group by property') }}</option>
            <option value="renter">{{ t('maintenance.list.groupByRenter', 'Group by renter') }}</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium mb-1">{{ t('maintenance.list.sortBy', 'Sort by') }}</label>
          <select
            v-model="sortBy"
            class="w-full rounded-lg border border-border bg-background px-3 py-2 text-sm text-foreground focus:border-ring focus:outline-none focus:ring-2 focus:ring-ring/20"
          >
            <option value="requested_date">{{ t('maintenance.list.sortByRequestedDate', 'Requested date') }}</option>
            <option value="priority">{{ t('maintenance.list.sortByPriority', 'Priority') }}</option>
            <option value="status">{{ t('maintenance.list.sortByStatus', 'Status') }}</option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium mb-1">{{ t('maintenance.list.sortOrder', 'Sort order') }}</label>
          <button
            class="w-full px-3 py-2 rounded-lg border border-border bg-card text-sm font-medium hover:bg-muted/50"
            @click="sortOrder = sortOrder === 'asc' ? 'desc' : 'asc'"
          >
            {{ sortOrder === 'asc' ? t('maintenance.list.ascending', 'Ascending') : t('maintenance.list.descending', 'Descending') }}
          </button>
        </div>
      </div>
      <div class="mt-4 grid grid-cols-1 sm:grid-cols-3 gap-2">
        <label class="inline-flex items-center gap-2 text-sm">
          <input v-model="emergencyOnly" type="checkbox" />
          {{ t('maintenance.list.emergencyOnly', 'Emergency only') }}
        </label>
        <label class="inline-flex items-center gap-2 text-sm">
          <input v-model="overdueOnly" type="checkbox" />
          {{ t('maintenance.list.overdueOnly', 'Overdue only') }}
        </label>
        <label class="inline-flex items-center gap-2 text-sm">
          <input v-model="unassignedOnly" type="checkbox" />
          {{ t('maintenance.list.unassignedOnly', 'Unassigned only') }}
        </label>
      </div>
      <div v-if="isAgency" class="mt-5">
        <PermissionAwareField
          permission="properties:read"
          :label="t('maintenance.list.property', 'Property')"
          resource-label="properties"
        >
          <SearchableSelect
            v-model="selectedPropertyId"
            :options="[
              { value: 'all', label: t('maintenance.filters.allProperties', 'All Properties') },
              ...properties.map((p) => ({ value: p.id, label: p.title })),
            ]"
            :placeholder="t('maintenance.filters.allProperties', 'All Properties')"
          />
        </PermissionAwareField>
      </div>
      <div v-if="isAgency" class="mt-5">
        <PermissionAwareField
          permission="renters:read"
          :label="t('maintenance.filters.renter', 'Renter')"
          resource-label="renters"
        >
          <SearchableSelect
            v-model="selectedRenterId"
            :options="[
              { value: 'all', label: t('maintenance.filters.allRenters', 'All Renters') },
              ...renters.map((r) => ({ value: r.id, label: `${r.first_name} ${r.last_name}${r.email ? ` (${r.email})` : ''}` })),
            ]"
            :placeholder="t('maintenance.filters.allRenters', 'All Renters')"
          />
        </PermissionAwareField>
      </div>
    </FilterSheet>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center min-h-[60vh]">
      <div
        class="animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary"
      ></div>
    </div>

    <!-- Empty State -->
    <div v-else-if="paginatedRequests.length === 0" class="bg-card border border-slate-100 rounded-3xl shadow-sm p-12 text-center">
      <Wrench class="w-16 h-16 text-slate-300 mx-auto mb-4" />
      <p class="text-[10px] font-bold text-slate-400 uppercase tracking-[0.2em] mb-2">{{ t('maintenance.list.emptyTitle', 'No maintenance requests') }}</p>
      <h3 class="text-xl font-bold text-foreground mb-2">{{ t('maintenance.list.emptyTitle', 'No maintenance requests') }}</h3>
      <p class="text-sm text-muted-foreground mb-6">
        {{ t('maintenance.list.emptyDescription', 'Create your first maintenance request to get started') }}
      </p>
      <button
        v-if="canCreateMaintenanceRequest"
        @click="createRequest"
        class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 transition-colors"
      >
        <Plus class="w-4 h-4" />
        {{ t('maintenance.list.create', 'Create request') }}
      </button>
    </div>

    <!-- Requests Table -->
    <div v-else class="bg-card border border-slate-100 rounded-3xl shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead class="bg-slate-50/50 border-b border-slate-100">
            <tr>
              <th class="px-6 py-3 text-left text-[10px] font-bold text-slate-500 uppercase tracking-wider">
                {{ t('maintenance.list.request', 'Request') }}
              </th>
              <th class="px-6 py-3 text-left text-[10px] font-bold text-slate-500 uppercase tracking-wider">
                {{ t('maintenance.list.priority', 'Priority') }}
              </th>
              <th class="px-6 py-3 text-left text-[10px] font-bold text-slate-500 uppercase tracking-wider">
                {{ t('maintenance.list.status', 'Status') }}
              </th>
              <th class="hidden sm:table-cell px-6 py-3 text-left text-[10px] font-bold text-slate-500 uppercase tracking-wider">
                {{ t('maintenance.list.property', 'Property') }}
              </th>
              <th class="hidden md:table-cell px-6 py-3 text-left text-[10px] font-bold text-slate-500 uppercase tracking-wider">
                {{ t('maintenance.list.requested', 'Requested') }}
              </th>
              <th class="px-6 py-3 text-right text-[10px] font-bold text-slate-500 uppercase tracking-wider">
                {{ t('maintenance.list.actions', 'Actions') }}
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <template v-if="groupBy !== 'none'">
              <template v-for="group in groupedPaginatedRequests" :key="group.label">
                <tr class="bg-slate-50">
                  <td colspan="6" class="px-6 py-2 text-xs font-bold uppercase tracking-wider text-slate-500">
                    {{ group.label }}
                  </td>
                </tr>
                <tr
                  v-for="request in group.rows"
                  :key="request.id"
                  class="hover:bg-slate-50/50 transition-colors cursor-pointer"
                  @click="viewRequest(request.id)"
                >
                  <td class="px-6 py-3 min-w-0 max-w-[240px]">
                    <div class="min-w-0 space-y-0.5">
                      <div class="font-medium text-foreground truncate block" :title="request.title">{{ request.title }}</div>
                      <div class="text-sm text-muted-foreground truncate block" :title="request.description">
                        {{ request.description }}
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-3 whitespace-nowrap">
                    <span :class="['px-3 py-1 rounded-full text-xs font-medium', getPriorityBadgeClass(request.priority)]">
                      {{ t(`maintenance.priority.${request.priority}`, request.priority) }}
                    </span>
                  </td>
                  <td class="px-6 py-3 whitespace-nowrap">
                    <span :class="['px-3 py-1 rounded-full text-xs font-medium', getStatusBadgeClass(request.status)]">
                      {{ t(`maintenance.status.${request.status}`, request.status) }}
                    </span>
                  </td>
                  <td class="hidden sm:table-cell px-6 py-3 text-sm text-muted-foreground min-w-0 max-w-[180px]">
                    <div class="flex items-center gap-2 min-w-0">
                      <Icon icon="mdi:home-outline" :size="16" class="shrink-0" />
                      <span class="truncate block" :title="properties.find((p) => p.id === request.property_id)?.title || t('common.labels.unknown', 'Unknown')">{{ properties.find((p) => p.id === request.property_id)?.title || t('common.labels.unknown', 'Unknown') }}</span>
                    </div>
                  </td>
                  <td class="hidden md:table-cell px-6 py-3 whitespace-nowrap">
                    <DateTimeDisplay :value="request.requested_date" />
                  </td>
                  <td class="px-6 py-3 whitespace-nowrap text-right">
                    <button
                      @click.stop="viewRequest(request.id)"
                      class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg border border-border bg-card hover:bg-muted/50 text-foreground transition-colors"
                      :title="$t('common.viewDetails')"
                    >
                      <ExternalLink class="w-3.5 h-3.5" />
                      {{ t('common.buttons.view', 'View') }}
                    </button>
                  </td>
                </tr>
              </template>
            </template>
            <template v-else>
            <tr
              v-for="request in paginatedRequests"
              :key="request.id"
              class="hover:bg-slate-50/50 transition-colors cursor-pointer"
              @click="viewRequest(request.id)"
            >
              <td class="px-6 py-3 min-w-0 max-w-[240px]">
                <div class="min-w-0 space-y-0.5">
                  <div class="font-medium text-foreground truncate block" :title="request.title">{{ request.title }}</div>
                  <div class="text-sm text-muted-foreground truncate block" :title="request.description">
                    {{ request.description }}
                  </div>
                </div>
              </td>
              <td class="px-6 py-3 whitespace-nowrap">
                <span
                  :class="[
                    'px-3 py-1 rounded-full text-xs font-medium',
                    getPriorityBadgeClass(request.priority),
                  ]"
                >
                  {{ t(`maintenance.priority.${request.priority}`, request.priority) }}
                </span>
              </td>
              <td class="px-6 py-3 whitespace-nowrap">
                <span
                  :class="[
                    'px-3 py-1 rounded-full text-xs font-medium',
                    getStatusBadgeClass(request.status),
                  ]"
                >
                  {{ t(`maintenance.status.${request.status}`, request.status) }}
                </span>
              </td>
              <td class="hidden sm:table-cell px-6 py-3 text-sm text-muted-foreground min-w-0 max-w-[180px]">
                <div class="flex items-center gap-2 min-w-0">
                  <Icon icon="mdi:home-outline" :size="16" class="shrink-0" />
                  <span class="truncate block" :title="properties.find((p) => p.id === request.property_id)?.title || t('common.labels.unknown', 'Unknown')">{{ properties.find((p) => p.id === request.property_id)?.title || t('common.labels.unknown', 'Unknown') }}</span>
                </div>
              </td>
              <td class="hidden md:table-cell px-6 py-3 whitespace-nowrap">
                <DateTimeDisplay :value="request.requested_date" />
              </td>
              <td class="px-6 py-3 whitespace-nowrap text-right">
                <button
                  @click.stop="viewRequest(request.id)"
                  class="inline-flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg border border-border bg-card hover:bg-muted/50 text-foreground transition-colors"
                  :title="$t('common.viewDetails')"
                >
                  <ExternalLink class="w-3.5 h-3.5" />
                  {{ t('common.buttons.view', 'View') }}
                </button>
              </td>
            </tr>
            </template>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div
        v-if="totalPages > 1"
        class="px-6 py-4 border-t border-slate-100 flex items-center justify-between"
      >
        <div class="text-sm text-muted-foreground">
          <span class="hidden sm:inline">{{ t('common.pagination.showing', 'Showing') }} {{ (currentPage - 1) * pageSize + 1 }} {{ t('common.pagination.to', 'to') }}
          {{ Math.min(currentPage * pageSize, filteredRequests.length) }} {{ t('common.pagination.of', 'of') }}
          {{ filteredRequests.length }} {{ t('common.pagination.results', 'results') }}</span>
          <span class="sm:hidden text-xs font-mono">{{ (currentPage - 1) * pageSize + 1 }}-{{ Math.min(currentPage * pageSize, filteredRequests.length) }}/{{ filteredRequests.length }}</span>
        </div>
        <div class="flex items-center gap-2">
          <button
            @click="currentPage--"
            :disabled="currentPage === 1"
            class="px-3 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <ChevronLeft class="h-4 w-4" />
          </button>
          <span class="sm:hidden text-xs text-zinc-500 font-mono">{{ currentPage }}/{{ totalPages }}</span>
          <template v-for="(page, idx) in getPageNumbers()" :key="typeof page === 'number' ? page : `ellipsis-${idx}`">
            <button
              v-if="typeof page === 'number'"
              @click="currentPage = page"
              :class="[
                'hidden sm:inline-flex px-4 py-2 rounded-lg text-sm font-medium transition-colors',
                page === currentPage
                  ? 'bg-slate-900 text-white'
                  : 'border border-border bg-card text-foreground hover:bg-muted/50',
              ]"
            >
              {{ page }}
            </button>
            <span v-else class="hidden sm:inline px-2 py-2 text-sm text-muted-foreground" aria-hidden="true">…</span>
          </template>
          <button
            @click="currentPage++"
            :disabled="currentPage >= totalPages"
            class="px-3 py-2 rounded-lg border border-border bg-card text-sm font-medium text-foreground hover:bg-muted/50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <ChevronRight class="h-4 w-4" />
          </button>
        </div>
      </div>
    </div>
    </div>
  </div>
</template>
