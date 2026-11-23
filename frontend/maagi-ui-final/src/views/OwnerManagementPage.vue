<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { ownerApi } from '@/services/ownerApi'
import type { Owner, OwnerFilters } from '@/types/owner'
import { Plus, Eye, Edit2, Filter, Mail, X, UserMinus, UserPlus, CheckSquare, Square, Users } from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import ImportTypeDropdown from '@/components/owners/ImportTypeDropdown.vue'
import BulkImportWithEditModal from '@/components/import/BulkImportWithEditModal.vue'
import OwnersPropertiesImportModal from '@/components/owners/OwnersPropertiesImportModal.vue'
import OwnersRentersImportModal from '@/components/owners/OwnersRentersImportModal.vue'
import type { ImportType } from '@/components/owners/ImportTypeSelectionModal.vue'
import DateTimeDisplay from '@/components/ui/DateTimeDisplay.vue'
import FilterSheet from '@/components/ui/FilterSheet.vue'
import FilterSelect from '@/components/ui/FilterSelect.vue'
import type { FilterSelectOption } from '@/components/ui/FilterSelect.vue'
import ActiveFilterChips from '@/components/ui/ActiveFilterChips.vue'
import type { ActiveChip } from '@/components/ui/ActiveFilterChips.vue'
import PropertySearchPicker from '@/components/ui/PropertySearchPicker.vue'
import FilterDateRange from '@/components/ui/FilterDateRange.vue'
import type { DateRangeValue } from '@/components/ui/FilterDateRange.vue'
import Button from '@/components/ui/Button.vue'
import ActionsMenu from '@/components/ui/ActionsMenu.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import type { ActionItem } from '@/components/ui/ActionsMenu.vue'
import { toast } from '@/utils/toast'
import { fuzzySearchOwners, OWNER_SEARCH_FETCH_LIMIT } from '@/utils/ownerSearch'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { Lock } from 'lucide-vue-next'
import SearchInput from '@/components/ui/SearchInput.vue'

const { t } = useTranslation()
const { can, isDenied, record403Permission } = useRolePermissions()
const canOnboardOwner = computed(() => can('owners:*') || can('owners:write'))
/** Disable create/onboard after backend 403 (authoritative). */
const createOwnerDisabled = computed(() => isDenied('owners:write'))
const router = useRouter()

// Helper to safely get translation strings
const getLabel = (key: string, fallback: string): string => {
  const result = t(key)
  // If result is an object, return fallback
  if (typeof result === 'object' && result !== null) {
    console.warn(`Translation key "${key}" returned an object:`, result)
    return fallback
  }
  return result || fallback
}

// State
const owners = ref<Owner[]>([])
const isLoading = ref(true)
const searchQuery = ref('')
const selectedType = ref<string>('all')
const selectedStatus = ref<string>('all')
const selectedInvitationStatus = ref<string>('all')
const selectedPropertyId = ref<string>('')
const dateRange = ref<DateRangeValue | null>(null)
const currentPage = ref(1)
const pageSize = ref(10)
const totalOwners = ref(0)
const showOwnersOnlyModal = ref(false)
const showOwnersPropertiesModal = ref(false)
const showOwnersRentersModal = ref(false)
const showFilterSheet = ref(false)
const selectedOwnerIds = ref<Set<string>>(new Set())
const isBulkUpdating = ref(false)

// Computed: filter owners by invitation status (client-side on current page)
const displayedOwners = computed(() => {
  if (selectedInvitationStatus.value === 'all') return owners.value
  return owners.value.filter((o) => {
    const status = (o.invitation_status ?? 'none').toLowerCase()
    if (selectedInvitationStatus.value === 'pending') return status === 'pending'
    if (selectedInvitationStatus.value === 'accepted') return status === 'accepted'
    if (selectedInvitationStatus.value === 'none') return status === 'none' || !o.invitation_status
    if (selectedInvitationStatus.value === 'expired') return status === 'expired'
    return true
  })
})

const totalPages = computed(() => Math.ceil(totalOwners.value / pageSize.value))
const selectedCount = computed(() => selectedOwnerIds.value.size)
const hasSelection = computed(() => selectedOwnerIds.value.size > 0)
const allSelectedOnPage = computed(() => {
  if (displayedOwners.value.length === 0) return false
  return displayedOwners.value.every((o) => selectedOwnerIds.value.has(o.id))
})
const bulkStatusUpdate = ref<'active' | 'inactive' | ''>('')

const breadcrumbItems = computed(() => [{ label: getLabel('features.navigation.propertyOwners', 'Property Owners') }])

// Helper: filter owners by invitation status (client-side)
function filterByInvitationStatus(list: Owner[], invitationFilter: string): Owner[] {
  if (invitationFilter === 'all') return list
  return list.filter((o) => {
    const status = (o.invitation_status ?? 'none').toLowerCase()
    if (invitationFilter === 'pending') return status === 'pending'
    if (invitationFilter === 'accepted') return status === 'accepted'
    if (invitationFilter === 'none') return status === 'none' || !o.invitation_status
    if (invitationFilter === 'expired') return status === 'expired'
    return true
  })
}

// Methods: backend is read-only (no search). When user types a search or sets invitation filter, we fetch a batch and filter client-side.
const fetchOwners = async () => {
  isLoading.value = true
  try {
    const hasSearch = searchQuery.value.trim().length > 0
    const hasInvitationFilter = selectedInvitationStatus.value !== 'all'

    if (hasSearch || hasInvitationFilter) {
      // Client-side filter: fetch a large batch, then filter (search and/or invitation) and paginate locally
      const filters: OwnerFilters = {
        page: 1,
        page_size: OWNER_SEARCH_FETCH_LIMIT,
      }
      if (selectedType.value !== 'all') {
        filters.owner_type = selectedType.value as 'individual' | 'company' | 'trust' | 'partnership'
      }
      if (selectedStatus.value !== 'all') {
        filters.status = selectedStatus.value as 'active' | 'inactive' | 'suspended'
      }
      const response = await ownerApi.getOwners(filters)
      let filtered = hasSearch ? fuzzySearchOwners(response.owners, searchQuery.value.trim()) : response.owners
      filtered = filterByInvitationStatus(filtered, selectedInvitationStatus.value)
      totalOwners.value = filtered.length
      const offset = (currentPage.value - 1) * pageSize.value
      owners.value = filtered.slice(offset, offset + pageSize.value)
    } else {
      // No search, no invitation filter: use backend pagination as-is
      const filters: OwnerFilters = {
        page: currentPage.value,
        page_size: pageSize.value,
      }
      if (selectedType.value !== 'all') {
        filters.owner_type = selectedType.value as 'individual' | 'company' | 'trust' | 'partnership'
      }
      if (selectedStatus.value !== 'all') {
        filters.status = selectedStatus.value as 'active' | 'inactive' | 'suspended'
      }
      const response = await ownerApi.getOwners(filters)
      owners.value = response.owners
      totalOwners.value = response.total
    }
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('owners:read')
    else console.error('Failed to fetch owners:', error)
    owners.value = []
  } finally {
    isLoading.value = false
  }
}

// Watch for filter changes (excluding searchQuery to prevent focus loss)
watch([selectedStatus, selectedType, selectedInvitationStatus], () => {
  currentPage.value = 1
  fetchOwners()
})

// Debounce search: auto-trigger after 400ms of no typing
let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null
watch(searchQuery, () => {
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
  searchDebounceTimer = setTimeout(() => {
    currentPage.value = 1
    fetchOwners()
  }, 400)
})

// Handle search button click / Enter key
const handleSearch = (value: string) => {
  if (searchDebounceTimer) clearTimeout(searchDebounceTimer)
  searchQuery.value = value
  currentPage.value = 1
  fetchOwners()
}

// Handle clear from SearchInput component
const handleClearSearch = () => {
  searchQuery.value = ''
  currentPage.value = 1
  fetchOwners()
}

const clearFilters = () => {
  searchQuery.value = ''
  selectedType.value = 'all'
  selectedStatus.value = 'all'
  selectedInvitationStatus.value = 'all'
  selectedPropertyId.value = ''
  dateRange.value = null
  currentPage.value = 1
  showFilterSheet.value = false
  fetchOwners()
}

// Active filter chips for summary (instant feedback)
const ownerTypeOptions: FilterSelectOption[] = [
  { value: 'all', label: getLabel('owners.filters.all', 'All') },
  { value: 'individual', label: getLabel('owners.ownerType.individual', 'Individual') },
  { value: 'company', label: getLabel('owners.ownerType.company', 'Company') },
  { value: 'trust', label: getLabel('owners.ownerType.trust', 'Trust') },
  { value: 'partnership', label: getLabel('owners.ownerType.partnership', 'Partnership') },
]
const ownerStatusOptions: FilterSelectOption[] = [
  { value: 'all', label: getLabel('owners.filters.all', 'All') },
  { value: 'active', label: getLabel('owners.status.active', 'Active') },
  { value: 'inactive', label: getLabel('owners.status.inactive', 'Inactive') },
  { value: 'suspended', label: getLabel('owners.status.suspended', 'Suspended') },
]
const invitationStatusOptions: FilterSelectOption[] = [
  { value: 'all', label: getLabel('owners.filters.all', 'All') },
  { value: 'pending', label: getLabel('owners.invitationStatus.pending', 'Pending') },
  { value: 'accepted', label: getLabel('owners.invitationStatus.accepted', 'Accepted') },
  { value: 'none', label: getLabel('owners.invitationStatus.none', 'Not sent') },
  { value: 'expired', label: getLabel('owners.invitationStatus.expired', 'Expired') },
]
const activeFilterChips = computed<ActiveChip[]>(() => {
  const chips: ActiveChip[] = []
  if (selectedType.value !== 'all') {
    const label = ownerTypeOptions.find((o) => o.value === selectedType.value)?.label ?? selectedType.value
    chips.push({ id: 'type', label: getLabel('owners.filters.type', 'Type'), summary: `${getLabel('owners.filters.type', 'Type')}: ${label}` })
  }
  if (selectedStatus.value !== 'all') {
    const label = ownerStatusOptions.find((o) => o.value === selectedStatus.value)?.label ?? selectedStatus.value
    chips.push({ id: 'status', label: getLabel('owners.filters.status', 'Status'), summary: `${getLabel('owners.filters.status', 'Status')}: ${label}` })
  }
  if (selectedInvitationStatus.value !== 'all') {
    const label = invitationStatusOptions.find((o) => o.value === selectedInvitationStatus.value)?.label ?? selectedInvitationStatus.value
    chips.push({ id: 'invitation', label: getLabel('owners.filters.invitationStatus', 'Portal'), summary: `${getLabel('owners.filters.invitationStatus', 'Portal')}: ${label}` })
  }
  if (selectedPropertyId.value) {
    chips.push({ id: 'property', label: getLabel('owners.filters.property', 'Property'), summary: getLabel('owners.filters.propertySelected', 'Property selected') })
  }
  if (dateRange.value?.from || dateRange.value?.to) {
    const parts = []
    if (dateRange.value.from) parts.push(dateRange.value.from)
    if (dateRange.value.to) parts.push(dateRange.value.to)
    chips.push({ id: 'date', label: getLabel('owners.filters.joinedDate', 'Joined date'), summary: parts.length ? parts.join(' → ') : getLabel('owners.filters.dateRange', 'Date range') })
  }
  return chips
})
const removeFilterChip = (id: string) => {
  if (id === 'type') selectedType.value = 'all'
  else if (id === 'status') selectedStatus.value = 'all'
  else if (id === 'invitation') selectedInvitationStatus.value = 'all'
  else if (id === 'property') selectedPropertyId.value = ''
  else if (id === 'date') dateRange.value = null
  currentPage.value = 1
  if (id !== 'invitation') fetchOwners()
}

const goToOnboarding = () => {
  router.push('/owner-management/onboard')
}

const viewOwner = (id: string) => {
  router.push(`/owner-management/${id}`)
}

const editOwner = (id: string) => {
  router.push(`/owner-management/${id}/edit`)
}

const emailOwner = (email: string) => {
  if (typeof window !== 'undefined') {
    window.location.href = `mailto:${email}`
  }
}

const deactivateOwner = async (owner: Owner) => {
  try {
    await ownerApi.deactivateOwner(owner.id)
    await fetchOwners()
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) {
      record403Permission('owners:write')
      toast.error(t('common.errors.permissionDenied', "You don't have permission to perform this action."))
    } else {
      console.error('Failed to deactivate owner:', error)
      toast.error(getLabel('owners.deactivateFailed', 'Failed to deactivate owner.'))
    }
  }
}

const activateOwner = async (owner: Owner) => {
  try {
    await ownerApi.activateOwner(owner.id)
    await fetchOwners()
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) {
      record403Permission('owners:write')
      toast.error(t('common.errors.permissionDenied', "You don't have permission to perform this action."))
    } else {
      console.error('Failed to activate owner:', error)
      toast.error(getLabel('owners.activateFailed', 'Failed to activate owner.'))
    }
  }
}

const getOwnerActions = (owner: Owner): ActionItem[] => {
  const status = owner.status || 'active'
  const items: ActionItem[] = [
    {
      id: 'view',
      label: getLabel('owners.viewDetails', 'View Details'),
      icon: Eye,
      onClick: () => viewOwner(owner.id),
    },
    {
      id: 'edit',
      label: getLabel('owners.editOwner', 'Edit'),
      icon: Edit2,
      onClick: () => editOwner(owner.id),
    },
  ]
  // Always show Activate/Deactivate; API 403 is authoritative
  if (status === 'active') {
    items.push({
      id: 'deactivate',
      label: getLabel('owners.deactivateOwner', 'Deactivate'),
      icon: UserMinus,
      onClick: () => deactivateOwner(owner),
    })
  } else {
    items.push({
      id: 'activate',
      label: getLabel('owners.activateOwner', 'Activate'),
      icon: UserPlus,
      onClick: () => activateOwner(owner),
    })
  }
  return items
}

const getOwnerName = (owner: Owner) => {
  if (['company', 'trust', 'partnership'].includes(owner.owner_type) && owner.company_name) {
    return owner.company_name
  }
  return `${owner.first_name || ''} ${owner.last_name || ''}`.trim() || owner.company_name || ''
}

const getOwnerInitials = (owner: Owner) => {
  if (['company', 'trust', 'partnership'].includes(owner.owner_type) && owner.company_name) {
    // For companies, use first 2 letters of company name
    const name = owner.company_name.trim()
    if (name.length >= 2) {
      return name.substring(0, 2).toUpperCase()
    }
    return name[0]?.toUpperCase() || 'C'
  }
  // For individuals, use first letter of first name and last name
  const firstName = owner.first_name?.trim() || ''
  const lastName = owner.last_name?.trim() || ''
  if (firstName && lastName && firstName[0] && lastName[0]) {
    return `${firstName[0]}${lastName[0]}`.toUpperCase()
  }
  if (firstName && firstName[0]) {
    return firstName[0].toUpperCase()
  }
  if (lastName && lastName[0]) {
    return lastName[0].toUpperCase()
  }
  return 'O'
}

const getStatusBadgeClass = (status: string) => {
  const statusMap: Record<string, string> = {
    active: 'bg-zinc-50 text-primary border-primary/20',
    inactive: 'bg-zinc-50 text-zinc-500 border-zinc-200',
    suspended: 'bg-red-50 text-red-600 border-red-600/20',
  }
  return statusMap[status] || 'bg-zinc-50 text-zinc-500 border-zinc-200'
}

const getInvitationStatusLabel = (owner: Owner) => {
  const status = (owner.invitation_status ?? 'none').toLowerCase()
  if (status === 'pending') return getLabel('owners.invitationStatus.pending', 'Pending')
  if (status === 'accepted') return getLabel('owners.invitationStatus.accepted', 'Accepted')
  if (status === 'expired') return getLabel('owners.invitationStatus.expired', 'Expired')
  return getLabel('owners.invitationStatus.none', 'Not sent')
}

const getInvitationStatusBadgeClass = (owner: Owner) => {
  const status = (owner.invitation_status ?? 'none').toLowerCase()
  if (status === 'accepted') return 'bg-zinc-50 text-primary border-primary/20'
  if (status === 'pending') return 'bg-amber-100 text-amber-700 border-amber-500/30'
  if (status === 'expired') return 'bg-red-50 text-red-600 border-red-600/20'
  return 'bg-zinc-50 text-zinc-500 border-zinc-200'
}

const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
    fetchOwners()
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

const handleImportTypeSelect = (type: ImportType) => {
  if (type === 'owners-only') {
    showOwnersOnlyModal.value = true
  } else if (type === 'owners-properties') {
    showOwnersPropertiesModal.value = true
  } else if (type === 'owners-renters') {
    showOwnersRentersModal.value = true
  }
}

const handleImportSuccess = () => {
  showOwnersOnlyModal.value = false
  showOwnersPropertiesModal.value = false
  showOwnersRentersModal.value = false
  fetchOwners()
}

// Row selection
const toggleSelection = (id: string) => {
  const next = new Set(selectedOwnerIds.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selectedOwnerIds.value = next
}

const toggleSelectAll = () => {
  if (allSelectedOnPage.value) {
    const next = new Set(selectedOwnerIds.value)
    displayedOwners.value.forEach((o) => next.delete(o.id))
    selectedOwnerIds.value = next
  } else {
    const next = new Set(selectedOwnerIds.value)
    displayedOwners.value.forEach((o) => next.add(o.id))
    selectedOwnerIds.value = next
  }
}

const clearSelection = () => {
  selectedOwnerIds.value = new Set()
}

const isSelected = (id: string) => selectedOwnerIds.value.has(id)

// Truncate long text for table cells (show full value in title on hover)
const TRUNCATE_EMAIL_AT = 32
const TRUNCATE_NAME_AT = 35
const TRUNCATE_PHONE_AT = 18
const truncate = (str: string | null | undefined, maxLen: number): string => {
  if (str == null || str === '') return '—'
  const s = String(str).trim()
  if (s.length <= maxLen) return s
  return s.slice(0, maxLen) + '…'
}

// Bulk status (backend limit 1–100)
const BULK_LIMIT = 100

const handleBulkStatusUpdate = async () => {
  if (!bulkStatusUpdate.value || selectedOwnerIds.value.size === 0) return
  const status = bulkStatusUpdate.value
  const ids = Array.from(selectedOwnerIds.value).slice(0, BULK_LIMIT)
  isBulkUpdating.value = true
  try {
    const res = await ownerApi.bulkUpdateOwnerStatus(ids, status)
    if (res.failed === 0) {
      toast.success(
        { key: status === 'active' ? 'owners.bulk.activateSuccess' : 'owners.bulk.deactivateSuccess', fallback: `${res.processed} owner(s) updated` },
        { timeout: 4000 },
      )
    } else if (res.processed > 0) {
      toast.warning(
        { key: status === 'active' ? 'owners.bulk.activatePartial' : 'owners.bulk.deactivatePartial', fallback: `${res.processed} updated, ${res.failed} failed` },
        { timeout: 5000 },
      )
    } else {
      toast.error(
        { key: status === 'active' ? 'owners.bulk.activateFailed' : 'owners.bulk.deactivateFailed', fallback: 'Failed to update selected owners' },
        { timeout: 5000 },
      )
    }
    clearSelection()
    bulkStatusUpdate.value = ''
    await fetchOwners()
  } catch (error) {
    console.error('Bulk status update failed:', error)
    toast.error(
      { key: 'owners.bulk.deactivateFailed', fallback: 'Failed to update selected owners' },
      { timeout: 5000 },
    )
  } finally {
    isBulkUpdating.value = false
  }
}

onMounted(() => {
  fetchOwners()
})
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <!-- Full-page lock overlay when backend returned 403 for owners:read -->
    <div
      v-if="isDenied('owners:read')"
      class="absolute inset-0 bg-muted/80 backdrop-blur-[2px] flex flex-col items-center justify-center gap-2 z-10 rounded-lg min-h-[60vh]"
    >
      <Lock class="h-10 w-10 text-muted-foreground" />
      <span class="text-sm font-medium text-muted-foreground text-center px-4">{{ t('features.dashboard.noAccess', 'You don\'t have access to this resource') }}</span>
    </div>
    <PageHeader
      :title="getLabel('owners.title', 'Property Owners')"
      :description="`${totalOwners} ${getLabel('owners.title', 'Property Owners')}`"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <Button
          variant="outline"
          @click="router.push({ name: 'owner-groups' })"
        >
          <Users class="h-5 w-5" />
          {{ getLabel('ownerGroups.title', 'Owner Groups') }}
        </Button>
        <ImportTypeDropdown :disabled="createOwnerDisabled" @select="handleImportTypeSelect" />
        <Button
          variant="default"
          :disabled="createOwnerDisabled"
          @click="goToOnboarding"
        >
          <Plus class="h-5 w-5" />
          <span class="text-white">{{ getLabel('owners.onboardOwner', 'Onboard Owner') }}</span>
        </Button>
      </template>
    </PageHeader>

    <!-- Search and Filters - Unified Control Group -->
    <div class="bg-card border border-slate-200 dark:border-slate-700 rounded-xl p-4 mb-6 shadow-sm">
      <div class="flex items-center gap-3">
        <!-- Integrated Search Bar -->
        <SearchInput
          v-model="searchQuery"
          :placeholder="getLabel('owners.searchOwners', 'Search owners...')"
          class="flex-1"
          @search="handleSearch"
          @clear="handleClearSearch"
        />

        <!-- Filter Button - Grouped with Search -->
        <Button
          variant="outline"
          size="sm"
          @click="showFilterSheet = true"
          class="shrink-0"
        >
          <Filter class="w-4 h-4" />
          Filters
        </Button>
      </div>
    </div>

    <!-- Filter Sheet - Premium: active summary, chips, footer Clear + Apply -->
    <FilterSheet
      :isOpen="showFilterSheet"
      :result-count="totalOwners"
      :is-loading="isLoading"
      :show-clear-in-footer="true"
      @close="showFilterSheet = false"
      @apply="showFilterSheet = false"
      @clear="clearFilters"
    >
      <template #summary>
        <ActiveFilterChips
          :chips="activeFilterChips"
          @remove="removeFilterChip"
        />
      </template>

      <!-- Type + Status + Invitation dropdowns -->
      <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3">
        <FilterSelect
          v-model="selectedType"
          :options="ownerTypeOptions"
          :label="getLabel('owners.filters.filterByType', 'Filter by Type')"
          all-value="all"
          :placeholder="$t('common.all')"
        />
        <FilterSelect
          v-model="selectedStatus"
          :options="ownerStatusOptions"
          :label="getLabel('owners.filters.filterByStatus', 'Filter by Status')"
          all-value="all"
          :placeholder="$t('common.all')"
        />
        <FilterSelect
          v-model="selectedInvitationStatus"
          :options="invitationStatusOptions"
          :label="getLabel('owners.filters.invitationStatus', 'Portal / Invitation')"
          all-value="all"
          :placeholder="$t('common.all')"
        />
      </div>

      <!-- Property search (locked when no access to property list) -->
      <div class="mt-5">
        <PropertySearchPicker
          v-model="selectedPropertyId"
          permission="properties:read"
        />
      </div>

      <!-- Joined date range -->
      <div class="mt-5">
        <FilterDateRange
          v-model="dateRange"
          :label="getLabel('owners.filters.joinedDate', 'Joined date')"
        />
      </div>
    </FilterSheet>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-zinc-900"></div>
    </div>

    <!-- Empty State -->
    <div
      v-else-if="
        totalOwners === 0 && selectedStatus === 'all' && selectedType === 'all' && !searchQuery
      "
      class="flex items-center justify-center min-h-[400px]"
    >
      <div class="max-w-md text-center">
        <div class="mb-6">
          <div
            class="w-20 h-20 bg-zinc-100 rounded-full flex items-center justify-center mx-auto mb-4"
          >
            <Icon icon="mdi:home-outline" :size="40" class="text-zinc-400" />
          </div>
        </div>
        <h2 class="text-2xl font-bold text-zinc-900 mb-3">
          {{ t('owners.emptyState.title') }}
        </h2>
        <p class="text-zinc-600 mb-6">
          {{ t('owners.emptyState.description') }}
        </p>
        <button
          @click="goToOnboarding"
          :disabled="createOwnerDisabled"
          class="inline-flex items-center gap-2 bg-zinc-900 text-white font-medium px-6 py-3 rounded-lg hover:bg-zinc-800 transition-colors disabled:opacity-50 disabled:pointer-events-none"
        >
          <Plus class="h-5 w-5" />
          <span>{{ t('owners.emptyState.button') }}</span>
        </button>
      </div>
    </div>

    <!-- Bulk Actions Toolbar (same design as Lease Management) -->
    <div
      v-if="hasSelection"
      class="bg-zinc-900 text-white rounded-2xl px-6 py-4 mb-6 flex flex-wrap items-center justify-between gap-3 shadow-sm"
    >
      <div class="flex items-center gap-4">
        <span class="text-sm font-medium">
          {{ selectedCount }} {{ getLabel('owners.bulk.selected', 'selected') }}
        </span>
        <div class="flex items-center gap-2">
          <select
            v-model="bulkStatusUpdate"
            class="px-3 py-1.5 rounded border border-white/20 bg-white/10 text-white text-sm focus:outline-none focus:ring-2 focus:ring-white/50"
          >
            <option value="">{{ getLabel('owners.bulk.selectStatus', 'Select status...') }}</option>
            <option value="active">{{ getLabel('owners.status.active', 'Active') }}</option>
            <option value="inactive">{{ getLabel('owners.status.inactive', 'Inactive') }}</option>
          </select>
          <button
            @click="handleBulkStatusUpdate"
            :disabled="!bulkStatusUpdate || isBulkUpdating"
            class="px-4 py-1.5 bg-white text-primary rounded text-sm font-medium hover:bg-white/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            {{ isBulkUpdating ? t('common.updating', 'Updating...') : getLabel('owners.bulk.update', 'Update Status') }}
          </button>
        </div>
      </div>
      <button
        @click="clearSelection"
        class="text-sm text-white/80 hover:text-white underline"
      >
        {{ getLabel('owners.bulk.clearSelection', 'Clear selection') }}
      </button>
    </div>

    <!-- Owners Table (desktop and tablets) -->
    <div
      v-if="owners.length > 0"
      class="relative bg-card rounded-xl border border-slate-200 dark:border-slate-700 shadow-sm overflow-hidden hidden md:block"
    >
      <div
        v-if="isLoading"
        class="absolute inset-0 z-10 flex items-center justify-center bg-white/70"
        aria-hidden="true"
      >
        <div class="h-10 w-10 animate-spin rounded-full border-2 border-zinc-200 border-t-primary" />
      </div>
      <div class="overflow-x-auto">
        <table class="w-full table-fixed min-w-[600px] sm:min-w-[900px]">
          <!-- Table Header: column widths so long values (email, name, phone) don't eat into other columns -->
          <thead class="bg-slate-50 dark:bg-slate-800/50 border-b border-slate-200 dark:border-slate-700">
            <tr>
              <th class="px-6 py-3 w-12">
                <button
                  type="button"
                  @click="toggleSelectAll"
                  class="p-1 hover:bg-zinc-200 rounded transition-colors"
                  :title="allSelectedOnPage ? getLabel('owners.bulk.deselectAll', 'Deselect all') : getLabel('owners.bulk.selectAll', 'Select all')"
                >
                  <CheckSquare v-if="allSelectedOnPage && displayedOwners.length > 0" class="w-4 h-4 text-primary" />
                  <Square v-else class="w-4 h-4 text-zinc-400" />
                </button>
              </th>
              <th class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em] w-[22%] min-w-[140px]">
                {{ t('owners.table.name') }}
              </th>
              <th class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em] w-[20%] min-w-[160px] max-w-[240px]">
                {{ t('owners.table.email') }}
              </th>
              <th class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em] w-[12%] min-w-[100px] max-w-[140px] hidden md:table-cell">
                {{ t('owners.table.phone') }}
              </th>
              <th class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em] w-[9%] min-w-[80px] hidden sm:table-cell">
                {{ t('owners.table.type') }}
              </th>
              <th class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em] w-[9%] min-w-[72px]">
                {{ t('owners.table.status') }}
              </th>
              <th class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em] w-[8%] min-w-[64px] hidden sm:table-cell">
                {{ t('owners.table.propertiesCount') }}
              </th>
              <th class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em] w-[12%] min-w-[100px] hidden md:table-cell">
                {{ t('owners.table.joinedDate') }}
              </th>
              <th class="px-6 py-3 text-right text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em] w-[8%] min-w-[88px]">
                <!-- Actions -->
              </th>
            </tr>
          </thead>

          <!-- Table Body -->
          <tbody class="divide-y divide-slate-200 dark:divide-slate-700">
            <tr
              v-for="owner in displayedOwners"
              :key="owner.id"
              class="hover:bg-slate-50 dark:hover:bg-slate-800/30 transition-colors group"
              :class="{ 'bg-zinc-50': isSelected(owner.id) }"
              style="height: 48px;"
            >
              <!-- Checkbox -->
              <td class="px-6 py-2.5 w-12">
                <button
                  type="button"
                  @click="toggleSelection(owner.id)"
                  class="p-1 hover:bg-zinc-200 rounded transition-colors"
                  :aria-label="isSelected(owner.id) ? 'Deselect owner' : 'Select owner'"
                >
                  <CheckSquare v-if="isSelected(owner.id)" class="w-4 h-4 text-primary" />
                  <Square v-else class="w-4 h-4 text-zinc-400" />
                </button>
              </td>
              <!-- Name: truncate long names so row height stays consistent -->
              <td class="px-6 py-2.5 align-middle">
                <div class="flex items-center gap-3 h-full min-w-0">
                  <div
                    class="w-8 h-8 bg-zinc-50 rounded-full flex items-center justify-center shrink-0"
                  >
                    <span class="text-primary-600 font-medium text-xs">{{ getOwnerInitials(owner) }}</span>
                  </div>
                  <div class="flex flex-col justify-center min-w-0 flex-1">
                    <a
                      @click.prevent="viewOwner(owner.id)"
                      class="text-[13px] font-semibold text-primary-700 hover:text-primary-700 hover:underline cursor-pointer leading-tight block truncate"
                      :title="getOwnerName(owner)"
                    >
                      {{ truncate(getOwnerName(owner), TRUNCATE_NAME_AT) }}
                    </a>
                    <p
                      v-if="['company', 'trust', 'partnership'].includes(owner.owner_type) && owner.manager_name"
                      class="text-xs text-zinc-500 leading-tight mt-0.5 truncate"
                      :title="owner.manager_name"
                    >
                      {{ truncate(owner.manager_name, TRUNCATE_NAME_AT) }}
                    </p>
                    <p v-if="owner.owner_code" class="text-xs font-mono text-zinc-500 leading-tight mt-0.5 truncate" :title="owner.owner_code">
                      {{ t('owners.detail.code', 'Code') }}: {{ owner.owner_code }}
                    </p>
                  </div>
                </div>
              </td>

              <!-- Email: truncate so long emails don't spill into next column -->
              <td class="px-6 py-2.5 align-middle min-w-0">
                <p
                  class="text-[13px] text-zinc-600 leading-tight truncate"
                  :title="owner.email || ''"
                >
                  {{ truncate(owner.email, TRUNCATE_EMAIL_AT) }}
                </p>
              </td>

              <!-- Phone: truncate long numbers -->
              <td class="px-6 py-2.5 align-middle min-w-0 hidden md:table-cell">
                <p
                  class="text-[13px] text-zinc-600 font-mono leading-tight truncate"
                  :title="owner.phone || ''"
                >
                  {{ truncate(owner.phone, TRUNCATE_PHONE_AT) }}
                </p>
              </td>

              <!-- Type -->
              <td class="px-6 py-2.5 align-middle hidden sm:table-cell">
                <span
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-zinc-50 text-zinc-500 border border-zinc-200 leading-tight"
                >
                  {{ t(`owners.ownerType.${owner.owner_type}`) }}
                </span>
              </td>

              <!-- Status -->
              <td class="px-6 py-2.5 align-middle">
                <span
                  :class="getStatusBadgeClass(owner.status)"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border leading-tight"
                >
                  {{ t(`owners.status.${owner.status}`) }}
                </span>
              </td>

              <!-- Properties Count -->
              <td class="px-6 py-2.5 align-middle hidden sm:table-cell">
                <span
                  class="inline-flex items-center justify-center min-w-8 px-2 py-0.5 rounded text-[13px] font-medium bg-zinc-50 text-zinc-900 font-mono leading-tight"
                >
                  {{ owner.properties_count || 0 }}
                </span>
              </td>

              <!-- Joined Date -->
              <td class="px-6 py-2.5 align-middle whitespace-nowrap hidden md:table-cell">
                <DateTimeDisplay :value="owner.created_at" />
              </td>

              <!-- Actions -->
              <td class="px-6 py-2.5 align-middle">
                <div class="flex items-center justify-end gap-2 h-full">
                  <!-- Quick Actions (visible on hover) -->
                  <button
                    @click.stop="editOwner(owner.id)"
                    class="sm:opacity-0 sm:group-hover:opacity-100 p-1.5 rounded hover:bg-zinc-100 text-zinc-500 hover:text-primary transition-all"
                    :aria-label="$t('common.edit')"
                  >
                    <Edit2 class="h-4 w-4" />
                  </button>
                  <button
                    v-if="owner.email"
                    @click.stop="emailOwner(owner.email)"
                    class="sm:opacity-0 sm:group-hover:opacity-100 p-1.5 rounded hover:bg-zinc-100 text-zinc-500 hover:text-primary transition-all"
                    :aria-label="$t('common.email')"
                  >
                    <Mail class="h-4 w-4" />
                  </button>
                  <ActionsMenu
                    :actions="getOwnerActions(owner)"
                    align="right"
                  />
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div class="px-4 sm:px-6 py-4 border-t border-zinc-100">
        <div class="flex items-center justify-between gap-2">
          <div class="text-xs sm:text-sm text-zinc-500 font-mono">
            <span class="hidden sm:inline">{{ t('common.pagination.showing', 'Showing') }} {{ (currentPage - 1) * pageSize + 1 }} {{ t('common.pagination.to', 'to') }}
            {{ Math.min(currentPage * pageSize, totalOwners) }} {{ t('common.pagination.of', 'of') }}</span>
            <span class="sm:hidden">{{ Math.min(currentPage * pageSize, totalOwners) }} /</span> {{ totalOwners }} <span class="hidden sm:inline">{{ t('common.pagination.results', 'results') }}</span>
          </div>
          <div class="flex items-center gap-2">
            <button
              @click="goToPage(currentPage - 1)"
              :disabled="currentPage === 1"
              class="px-3 py-1.5 text-sm border border-zinc-200 rounded-lg hover:bg-zinc-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-zinc-500 hover:text-zinc-900"
            >
              {{ t('common.pagination.previous', 'Previous') }}
            </button>
            <div class="hidden sm:flex items-center gap-1">
              <template v-for="(page, idx) in getPageNumbers()" :key="typeof page === 'number' ? page : `ellipsis-${idx}`">
                <button
                  v-if="typeof page === 'number'"
                  @click="goToPage(page)"
                  :class="[
                    'px-3 py-1.5 text-sm rounded-lg transition-colors font-mono',
                    page === currentPage
                      ? 'bg-primary text-white'
                      : 'border border-zinc-200 hover:bg-zinc-50 text-zinc-500 hover:text-zinc-900',
                  ]"
                >
                  {{ page }}
                </button>
                <span v-else class="px-2 py-1.5 text-sm text-zinc-400 font-mono" aria-hidden="true">…</span>
              </template>
            </div>
            <span class="sm:hidden text-xs text-zinc-500 font-mono">{{ currentPage }}/{{ totalPages }}</span>
            <button
              @click="goToPage(currentPage + 1)"
              :disabled="currentPage === totalPages"
              class="px-3 py-1.5 text-sm border border-zinc-200 rounded-lg hover:bg-zinc-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-zinc-500 hover:text-zinc-900"
            >
              {{ t('common.pagination.next', 'Next') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Owners List – Mobile card layout (compact, tappable) -->
    <div
      v-if="owners.length > 0"
      class="md:hidden space-y-3"
    >
      <div
        v-for="owner in displayedOwners"
        :key="owner.id"
        class="bg-card border border-slate-200 dark:border-slate-700 rounded-2xl px-4 py-3 shadow-sm flex flex-col gap-2.5"
      >
        <!-- Top row: avatar + name + status chips -->
        <div class="flex items-start justify-between gap-3">
          <div class="flex items-center gap-3">
            <div class="w-9 h-9 bg-zinc-50 rounded-full flex items-center justify-center shrink-0">
              <span class="text-primary font-semibold text-xs">{{ getOwnerInitials(owner) }}</span>
            </div>
            <div class="flex flex-col min-w-0">
              <button
                type="button"
                class="text-[13px] font-semibold text-primary text-left leading-tight truncate"
                @click="viewOwner(owner.id)"
              >
                {{ getOwnerName(owner) }}
              </button>
            </div>
          </div>
          <div class="flex flex-col items-end gap-1.5">
            <span
              :class="getStatusBadgeClass(owner.status)"
              class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-semibold border leading-tight"
            >
              {{ t(`owners.status.${owner.status}`) }}
            </span>
            <span
              :class="getInvitationStatusBadgeClass(owner)"
              class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-medium border leading-tight"
            >
              {{ getInvitationStatusLabel(owner) }}
            </span>
          </div>
        </div>
        <!-- Middle row: contact + quick meta -->
        <div class="flex flex-col gap-1 text-[11px] text-zinc-500 mt-1">
          <p v-if="owner.email" class="truncate">
            {{ truncate(owner.email, TRUNCATE_EMAIL_AT) }}
          </p>
          <p v-if="owner.phone" class="truncate font-mono">
            {{ truncate(owner.phone, TRUNCATE_PHONE_AT) }}
          </p>
          <div class="flex items-center justify-between text-[11px] pt-1">
            <span>
              {{ t('owners.table.propertiesCount') }}:
              <span class="font-semibold text-zinc-900">{{ owner.properties_count || 0 }}</span>
            </span>
            <span class="flex items-center gap-1">
              {{ t('owners.table.joinedDate') }}:
              <DateTimeDisplay :value="owner.created_at" />
            </span>
          </div>
        </div>
        <!-- Bottom row: actions -->
        <div class="flex items-center justify-end gap-1.5 pt-1.5">
          <button
            type="button"
            class="px-3 py-1.5 text-[11px] rounded-full border border-zinc-200 text-primary bg-white hover:bg-zinc-50 font-medium"
            @click="editOwner(owner.id)"
          >
            {{ t('owners.editOwner', 'Edit') }}
          </button>
          <button
            v-if="owner.email"
            type="button"
            class="px-3 py-1.5 text-[11px] rounded-full border border-zinc-200 text-primary bg-white hover:bg-zinc-50 font-medium"
            @click="emailOwner(owner.email)"
          >
            {{ t('owners.emailOwner', 'Email') }}
          </button>
          <ActionsMenu
            :actions="getOwnerActions(owner)"
            align="right"
          />
        </div>
      </div>
    </div>

    <!-- No Results -->
    <div
      v-else-if="!isLoading && owners.length === 0"
      class="flex items-center justify-center min-h-[400px]"
    >
      <div class="max-w-md text-center">
        <p class="text-muted-foreground mb-4">{{ t('owners.noOwners') }}</p>
        <button
          @click="clearFilters"
          class="text-sm text-primary hover:underline transition-colors"
        >
          {{ t('owners.filters.clearFilters') }}
        </button>
      </div>
    </div>

    <!-- Import Modals (same component with preview & edit for owners-only; others keep dedicated modals) -->
    <BulkImportWithEditModal
      :is-open="showOwnersOnlyModal"
      entity-type="owners"
      @close="showOwnersOnlyModal = false"
      @success="handleImportSuccess"
    />
    <OwnersPropertiesImportModal
      :is-open="showOwnersPropertiesModal"
      @close="showOwnersPropertiesModal = false"
      @success="handleImportSuccess"
    />
    <OwnersRentersImportModal
      :is-open="showOwnersRentersModal"
      @close="showOwnersRentersModal = false"
      @success="handleImportSuccess"
    />
  </div>
</template>

<style scoped></style>
