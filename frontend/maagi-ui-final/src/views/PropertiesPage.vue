<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import {
  Plus,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Eye,
  Edit,
  Filter,
  Map,
  List,
  Trash2,
  Search,
  X,
  RefreshCw,
} from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import { propertyApi } from '@/services/propertyApi'
import { ownerApi } from '@/services/ownerApi'
import type { Property, PropertyFilters, PropertyImage } from '@/types/property'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'
import BulkImportWithEditModal from '@/components/import/BulkImportWithEditModal.vue'
import PropertyMapView from '@/components/properties/PropertyMapView.vue'
import FilterSheet from '@/components/ui/FilterSheet.vue'
import FilterSelect from '@/components/ui/FilterSelect.vue'
import type { FilterSelectOption } from '@/components/ui/FilterSelect.vue'
import ActiveFilterChips from '@/components/ui/ActiveFilterChips.vue'
import type { ActiveChip } from '@/components/ui/ActiveFilterChips.vue'
import Button from '@/components/ui/Button.vue'
import ActionsMenu from '@/components/ui/ActionsMenu.vue'
import type { ActionItem } from '@/components/ui/ActionsMenu.vue'
import ImagePlaceholder from '@/components/ui/ImagePlaceholder.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import PropertyStatusChangeDialog from '@/components/properties/PropertyStatusChangeDialog.vue'
import { customConfirm } from '@/utils/confirm'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { Lock } from 'lucide-vue-next'
import SearchInput from '@/components/ui/SearchInput.vue'

const { t } = useTranslation()
const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const { isDenied, record403Permission } = useRolePermissions()

// Check if user is an owner
const isOwner = computed(() => {
  const user = authStore.user
  if (!user) return false
  const roles = (user.roles || []) as Array<{ name?: string; slug?: string }>
  return roles.some((role) => {
    const slug = role.slug?.toLowerCase() || ''
    const name = role.name?.toLowerCase() || ''
    // Only match property_owner, not agency_owner or other agency roles
    if (slug.includes('agency')) return false
    return slug === 'property_owner' || slug.includes('owner')
      || (name.includes('owner') && !name.includes('agency'))
  })
})

const showBulkImportModal = ref(false)
const showImportDropdown = ref(false)
const importDropdownRef = ref<HTMLElement | null>(null)
const showFilterSheet = ref(false)
const viewMode = ref<'table' | 'map'>('table')
const propertyToChangeStatus = ref<Property | null>(null)

const properties = ref<Property[]>([])
const isLoading = ref(true)
const totalProperties = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const hasInitialLoad = ref(false)

/** Resolved owner id for owner portal: set after getMyHome() or fallback to metadata/user id */
const resolvedOwnerId = ref<string | null>(null)

// Filters
const selectedStatus = ref<string>('all')
const selectedType = ref<string>('all')
const searchQuery = ref<string>('')
const selectedCity = ref<string>('')
const minPrice = ref<number | undefined>(undefined)
const maxPrice = ref<number | undefined>(undefined)
const ownerId = ref<string>('')

function handleImportDropdownClickOutside(event: MouseEvent) {
  if (importDropdownRef.value && !importDropdownRef.value.contains(event.target as Node)) {
    showImportDropdown.value = false
  }
}

function openBulkImport() {
  showImportDropdown.value = false
  showBulkImportModal.value = true
}

onMounted(async () => {
  // Owner: resolve owner id from /owners/me/home (owner_profile.id) so we call GET /properties/owner/{ownerId}
  if (isOwner.value && authStore.user) {
    let id: string | undefined
    try {
      const home = await ownerApi.getMyHome()
      id = (home?.owner_profile as { id?: string } | undefined)?.id
    } catch {
      // /owners/me/home unavailable
    }
    // Fallback: search owners list by email to find the real owner record
    if (!id && authStore.user.email) {
      try {
        const { owners } = await ownerApi.getOwners({ search: authStore.user.email, page: 1, page_size: 10 })
        const match = owners.find(
          (o) => (o.email || '').toLowerCase() === authStore.user!.email!.toLowerCase(),
        )
        if (match) id = match.id
      } catch {
        // owners list not available
      }
    }
    if (id) {
      resolvedOwnerId.value = id
    } else {
      const meta = authStore.user.metadata as { owner_id?: string } | undefined
      resolvedOwnerId.value = meta?.owner_id ?? authStore.user.id ?? null
    }
  }
  await fetchProperties()
  if (route.name === 'properties-search') {
    showFilterSheet.value = true
  }
  document.addEventListener('click', handleImportDropdownClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleImportDropdownClickOutside)
})

/** Owner id for signed-in owner: resolved from getMyHome() on mount, or metadata.owner_id / user.id fallback */
const ownerIdForOwner = computed(() => {
  if (!isOwner.value || !authStore.user) return null
  if (resolvedOwnerId.value) return resolvedOwnerId.value
  const meta = authStore.user.metadata as { owner_id?: string } | undefined
  return meta?.owner_id ?? authStore.user.id ?? null
})

const fetchProperties = async () => {
  isLoading.value = true
  try {
    // Owner: GET /api/v1/properties/owner/{owner_id}?limit=&offset= using resolved owner id
    const oid = ownerIdForOwner.value
    if (isOwner.value && oid) {
      const limit = 6
      const response = await propertyApi.getPropertiesByOwner(
        oid,
        currentPage.value,
        limit,
      )
      properties.value = response.data?.properties ?? []
      totalProperties.value = response.data?.total ?? 0
      hasInitialLoad.value = true
      return
    }
    if (isOwner.value) {
      properties.value = []
      totalProperties.value = 0
      hasInitialLoad.value = true
      return
    }

    const filters: PropertyFilters = {
      page: currentPage.value,
      page_size: pageSize.value,
    }

    if (selectedStatus.value !== 'all') {
      filters.status = selectedStatus.value as PropertyFilters['status']
    }

    if (selectedType.value !== 'all') {
      filters.property_type = selectedType.value as PropertyFilters['property_type']
    }

    if (searchQuery.value.trim()) {
      filters.search = searchQuery.value.trim()
    }

    if (selectedCity.value.trim()) {
      filters.city = selectedCity.value.trim()
    }

    if (minPrice.value !== undefined && minPrice.value > 0) {
      filters.min_price = minPrice.value
    }

    if (maxPrice.value !== undefined && maxPrice.value > 0) {
      filters.max_price = maxPrice.value
    }

    if (ownerId.value.trim()) {
      filters.owner_id = ownerId.value.trim()
    }

    const response = await propertyApi.getProperties(filters)
    properties.value = response.data.properties || []
    totalProperties.value = response.data.total || 0
    hasInitialLoad.value = true
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('properties:read')
    else console.error('Failed to fetch properties:', error)
    properties.value = []
    hasInitialLoad.value = true
  } finally {
    isLoading.value = false
  }
}

// Watch for filter changes (excluding searchQuery to prevent focus loss)
watch(
  [selectedStatus, selectedType, selectedCity, minPrice, maxPrice, ownerId],
  () => {
    currentPage.value = 1 // Reset to first page
    fetchProperties()
  },
)

// Handle search from SearchInput component - only trigger API call on search button click
const handleSearch = (value: string) => {
  searchQuery.value = value.trim()
  currentPage.value = 1
  fetchProperties()
}

// Handle clear from SearchInput component
const handleClearSearch = () => {
  searchQuery.value = ''
}

// Watch for page changes
watch(currentPage, () => {
  fetchProperties()
})

const totalPages = computed(() => Math.ceil(totalProperties.value / pageSize.value))

const breadcrumbItems = computed(() => [{ label: t('features.navigation.properties', 'Properties') }])

const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

const handleListProperty = () => {
  router.push('/properties/create')
}

function handleBulkImportSuccess() {
  showBulkImportModal.value = false
  fetchProperties()
}

const clearFilters = () => {
  selectedStatus.value = 'all'
  selectedType.value = 'all'
  searchQuery.value = ''
  selectedCity.value = ''
  minPrice.value = undefined
  maxPrice.value = undefined
  ownerId.value = ''
  showFilterSheet.value = false
  fetchProperties()
}

const propertyStatusOptions: FilterSelectOption[] = [
  { value: 'all', label: t('features.properties.filters.all') },
  { value: 'available', label: t('features.properties.status.available') },
  { value: 'rented', label: t('features.properties.status.rented') },
  { value: 'sold', label: t('features.properties.status.sold') },
  { value: 'maintenance', label: t('features.properties.status.maintenance') },
  { value: 'under_construction', label: t('features.properties.status.underConstruction') },
]
const propertyTypeOptions: FilterSelectOption[] = [
  { value: 'all', label: t('features.properties.filters.all') },
  { value: 'apartment', label: t('features.properties.propertyType.apartment') },
  { value: 'house', label: t('features.properties.propertyType.house') },
  { value: 'building', label: t('features.properties.propertyType.building') },
  { value: 'villa', label: t('features.properties.propertyType.villa') },
  { value: 'office', label: t('features.properties.propertyType.office') },
  { value: 'commercial', label: t('features.properties.propertyType.commercial') },
  { value: 'retail', label: t('features.properties.propertyType.retail') },
  { value: 'warehouse', label: t('features.properties.propertyType.warehouse') },
  { value: 'land', label: t('features.properties.propertyType.land') },
  { value: 'hotel', label: t('features.properties.propertyType.hotel') },
  { value: 'other', label: t('features.properties.propertyType.other') },
]
const activeFilterChips = computed<ActiveChip[]>(() => {
  const chips: ActiveChip[] = []
  if (selectedStatus.value !== 'all') {
    const label = propertyStatusOptions.find((o) => o.value === selectedStatus.value)?.label ?? selectedStatus.value
    chips.push({ id: 'status', label: t('features.properties.filters.status', 'Status'), summary: `${t('features.properties.filters.status', 'Status')}: ${label}` })
  }
  if (selectedType.value !== 'all') {
    const label = propertyTypeOptions.find((o) => o.value === selectedType.value)?.label ?? selectedType.value
    chips.push({ id: 'type', label: t('features.properties.filters.propertyType', 'Type'), summary: `${t('features.properties.filters.propertyType', 'Type')}: ${label}` })
  }
  if (selectedCity.value.trim()) chips.push({ id: 'city', label: t('features.properties.filters.city', 'City'), summary: `${t('features.properties.filters.city', 'City')}: ${selectedCity.value}` })
  if (minPrice.value !== undefined && minPrice.value > 0) chips.push({ id: 'minPrice', label: t('common.labels.minPrice', 'Min price'), summary: `${t('common.labels.min', 'Min')}: ${minPrice.value}` })
  if (maxPrice.value !== undefined && maxPrice.value > 0) chips.push({ id: 'maxPrice', label: t('common.labels.maxPrice', 'Max price'), summary: `${t('common.labels.max', 'Max')}: ${maxPrice.value}` })
  if (ownerId.value.trim()) chips.push({ id: 'owner', label: t('common.labels.owner', 'Owner'), summary: t('features.properties.filters.ownerFilter', 'Owner filter') })
  return chips
})
const removeFilterChip = (id: string) => {
  if (id === 'status') selectedStatus.value = 'all'
  else if (id === 'type') selectedType.value = 'all'
  else if (id === 'city') selectedCity.value = ''
  else if (id === 'minPrice') minPrice.value = undefined
  else if (id === 'maxPrice') maxPrice.value = undefined
  else if (id === 'owner') ownerId.value = ''
  currentPage.value = 1
  fetchProperties()
}

const formatAddress = (property: Property) => {
  // Match the PoC list-view convention: neighborhood, district, city — a single
  // human-readable line. Falls back gracefully when any segment is missing.
  const parts = [
    property.neighborhood,
    property.address?.district,
    property.city || property.address?.city,
  ]
  return parts.filter(Boolean).join(', ')
}

const getPropertyImage = (property: Property): string | null => {
  if (property.images && property.images.length > 0) {
    // Try to find primary image first
    const primaryImage = property.images.find((img) => img.is_primary)
    if (primaryImage) {
      // Check image_url, thumbnail_url, or file_url (for PropertyDocument compatibility)
      const primaryImg = primaryImage as PropertyImage & { file_url?: string }
      return buildAuthenticatedFileUrl(primaryImg.image_url || primaryImg.thumbnail_url || primaryImg.file_url) || null
    }
    // Otherwise, use the first image
    const firstImage = property.images[0]
    if (firstImage) {
      // Check image_url, thumbnail_url, or file_url
      const firstImg = firstImage as PropertyImage & { file_url?: string }
      return buildAuthenticatedFileUrl(firstImg.image_url || firstImg.thumbnail_url || firstImg.file_url) || null
    }
  }
  // Return null when no images (use placeholder component)
  return null
}

const getStatusBadgeClass = (status: string) => {
  const statusMap: Record<string, string> = {
    available: 'bg-primary-50 text-primary-700 border-primary-200',
    partially_rented: 'bg-sky-50 text-sky-700 border-sky-200',
    fully_rented: 'bg-primary-50 text-primary-700 border-primary-200',
    rented: 'bg-primary-50 text-primary-700 border-primary-200',
    leased: 'bg-primary-50 text-primary-700 border-primary-200',
    sold: 'bg-slate-100 text-slate-500 border-slate-200',
    maintenance: 'bg-orange-50 text-orange-700 border-orange-200',
    under_construction: 'bg-amber-50 text-amber-700 border-amber-200',
    terminated: 'bg-red-50 text-red-700 border-red-200',
    pending: 'bg-yellow-50 text-yellow-700 border-yellow-200',
    inactive: 'bg-rose-50 text-rose-600 border-rose-200',
  }
  return statusMap[status.toLowerCase()] || 'bg-slate-50 text-slate-500 border-slate-200'
}

const translateStatus = (status: string) => {
  // Try the exact key first (e.g. "fully_rented"), then a camelCase variant
  const s = status.toLowerCase()
  const exactKey = `features.properties.status.${s}`
  const translated = t(exactKey)
  // If i18next returns the key itself, it means no translation found — use formatted fallback
  if (translated !== exactKey) return translated
  return status.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())
}

const translatePropertyType = (type: string) => {
  const typeMap: Record<string, string> = {
    apartment: 'features.properties.propertyType.apartment',
    house: 'features.properties.propertyType.house',
    building: 'features.properties.propertyType.building',
    office: 'features.properties.propertyType.office',
    retail: 'features.properties.propertyType.retail',
    commercial: 'features.properties.propertyType.commercial',
    warehouse: 'features.properties.propertyType.warehouse',
    land: 'features.properties.propertyType.land',
    hotel: 'features.properties.propertyType.hotel',
    villa: 'features.properties.propertyType.villa',
    other: 'features.properties.propertyType.other',
  }
  const key = typeMap[type.toLowerCase()]
  return key ? t(key) : type
}

const handleDeleteProperty = async (property: Property) => {
  const confirmed = await customConfirm(
    t(
      'features.properties.messages.deleteConfirm',
      'Are you sure you want to delete this property? This action cannot be undone.',
    ),
    {
      title: t('features.properties.messages.deleteTitle', 'Delete Property'),
      type: 'danger',
      confirmText: t('common.buttons.delete', 'Delete'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )

  if (!confirmed) {
    return
  }

  try {
    await propertyApi.deleteProperty(property.id)
    await fetchProperties()
  } catch (error: unknown) {
    // Error is already handled by propertyApi with toast notification
    // Just log for debugging in development
    if (import.meta.env.DEV) {
      console.error('Failed to delete property:', error)
    }
  }
}

const getPropertyActions = (property: Property): ActionItem[] => {
  const actions: ActionItem[] = [
    {
      id: 'view',
      label: t('common.view') || 'View',
      icon: Eye,
      onClick: () => router.push(`/properties/${property.id}`),
    },
  ]

  // Show edit/delete/change-status for all non-owners; API returns 403 if no permission
  if (!isOwner.value) {
    actions.push(
      {
        id: 'change-status',
        label: t('features.properties.statusChange.action', 'Change status') || 'Change status',
        icon: RefreshCw,
        onClick: () => { propertyToChangeStatus.value = property },
      },
      {
        id: 'edit',
        label: t('common.buttons.edit') || 'Edit',
        icon: Edit,
        onClick: () => router.push(`/properties/${property.id}/edit`),
      },
      {
        id: 'delete',
        label: t('common.buttons.delete', 'Delete') || 'Delete',
        icon: Trash2,
        onClick: () => handleDeleteProperty(property),
        variant: 'destructive',
      }
    )
  }

  return actions
}

const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  const now = new Date()
  const diffTime = now.getTime() - date.getTime()
  const diffDays = Math.floor(diffTime / (1000 * 60 * 60 * 24))

  if (diffDays === 0) {
    return t('features.properties.lastModified.today')
  } else if (diffDays === 1) {
    return t('features.properties.lastModified.yesterday')
  } else {
    return date.toLocaleDateString('en-GB', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
    })
  }
}

// Format status change date with relative time
const formatStatusChangeDate = (dateString: string) => {
  const date = new Date(dateString)
  const now = new Date()
  const diffTime = now.getTime() - date.getTime()
  const diffDays = Math.floor(diffTime / (1000 * 60 * 60 * 24))

  const formattedDate = date.toLocaleDateString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })

  if (diffDays === 0) {
    return { date: formattedDate, relative: t('common.time.today', 'Today') }
  } else if (diffDays === 1) {
    return { date: formattedDate, relative: t('common.time.oneDayAgo', '1 day ago') }
  } else if (diffDays < 7) {
    return { date: formattedDate, relative: t('common.time.daysAgo', '{count} days ago', { count: diffDays }) }
  } else {
    return { date: formattedDate, relative: null }
  }
}

// Pagination helper functions
const getPageNumbers = () => {
  const pages = []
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
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <!-- Full-page lock overlay when backend returned 403 for properties:read -->
    <div
      v-if="isDenied('properties:read')"
      class="absolute inset-0 bg-muted/80 backdrop-blur-[2px] flex flex-col items-center justify-center gap-2 z-10 rounded-lg min-h-[60vh]"
    >
      <Lock class="h-10 w-10 text-muted-foreground" />
      <span class="text-sm font-medium text-muted-foreground text-center px-4">{{ t('features.dashboard.noAccess', 'You don\'t have access to this resource') }}</span>
    </div>
    <!-- Full-page loading only on initial load (not when filtering) -->
    <div v-if="isLoading && !hasInitialLoad" class="flex items-center justify-center min-h-[60vh]">
      <div class="animate-pulse w-full max-w-7xl">
        <div class="h-8 w-48 bg-muted rounded mb-6"></div>
        <div class="overflow-x-auto">
          <div class="min-w-full">
            <div class="h-12 bg-muted rounded mb-4"></div>
            <div v-for="i in 5" :key="i" class="h-16 bg-muted/50 rounded mb-2"></div>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content (always show after first load; when filtering we show shimmer in table area) -->
    <div v-else class="max-w-7xl mx-auto">
      <PageHeader
        :title="t('features.properties.title')"
        :count="totalProperties"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <!-- View Toggle -->
          <div class="flex items-center border border-zinc-200 rounded-lg overflow-hidden">
            <button
              @click="viewMode = 'table'"
              :class="[
                'px-3 py-2 text-sm font-medium transition-colors',
                viewMode === 'table'
                  ? 'bg-primary text-white'
                  : 'bg-white text-zinc-500 hover:bg-zinc-50',
              ]"
              :title="t('common.viewMode.table', 'Table View')"
            >
              <List class="w-4 h-4" />
            </button>
            <button
              @click="viewMode = 'map'"
              :class="[
                'px-3 py-2 text-sm font-medium transition-colors',
                viewMode === 'map'
                  ? 'bg-primary text-white'
                  : 'bg-white text-zinc-500 hover:bg-zinc-50',
              ]"
              :title="t('common.viewMode.map', 'Map View')"
            >
              <Map class="w-4 h-4" />
            </button>
          </div>
          <!-- Import Actions dropdown (same UX as Property Owners: choose option → open modal) -->
          <div v-if="!isOwner" ref="importDropdownRef" class="relative inline-block">
            <button
              type="button"
              @click.stop="showImportDropdown = !showImportDropdown"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-zinc-200 bg-white text-sm font-medium text-zinc-500 hover:bg-zinc-50 hover:text-zinc-900 transition-colors disabled:opacity-50 disabled:pointer-events-none"
            >
              <Icon icon="mdi:upload" :size="16" />
              <span class="hidden sm:inline">{{ t('features.properties.importActions') || 'Import Actions' }}</span>
              <ChevronDown class="w-4 h-4" :class="{ 'rotate-180': showImportDropdown }" />
            </button>
            <Transition
              enter-active-class="transition ease-out duration-100"
              enter-from-class="transform opacity-0 scale-95"
              enter-to-class="transform opacity-100 scale-100"
              leave-active-class="transition ease-in duration-75"
              leave-from-class="transform opacity-100 scale-100"
              leave-to-class="transform opacity-0 scale-95"
            >
              <div
                v-if="showImportDropdown"
                class="absolute right-0 mt-2 w-72 rounded-xl bg-white border border-zinc-200 shadow-lg z-50 overflow-hidden"
              >
                <div class="p-2">
                  <div class="px-3 py-2 text-xs font-semibold text-zinc-500 uppercase tracking-wider">
                    {{ t('features.properties.bulkImport.selectType') || 'Select import' }}
                  </div>
                  <button
                    @click="openBulkImport"
                    class="w-full group flex items-start gap-3 p-3 rounded-lg hover:bg-zinc-50 transition-colors text-left"
                  >
                    <div class="shrink-0 w-9 h-9 rounded-lg flex items-center justify-center bg-primary-50 group-hover:bg-primary-100 transition-colors text-primary-700">
                      <Icon icon="mdi:file-document-multiple" :size="20" />
                    </div>
                    <div class="flex-1 min-w-0">
                      <h3 class="text-sm font-semibold text-zinc-900 group-hover:text-primary transition-colors">
                        {{ t('features.properties.bulkImport.button') || 'Bulk Import' }}
                      </h3>
                      <p class="text-xs text-zinc-500 mt-0.5 line-clamp-2">
                        {{ t('features.properties.bulkImport.dropdownDescription') || 'Import multiple properties from a CSV file.' }}
                      </p>
                    </div>
                  </button>
                </div>
              </div>
            </Transition>
          </div>
          <Button
            v-if="!isOwner"
            variant="default"
            @click="handleListProperty"
          >
            <Plus class="h-5 w-5" />
            <span class="text-white">{{ t('features.properties.emptyState.buttonAdd') }}</span>
          </Button>
        </template>
      </PageHeader>

      <!-- Search and Filters (table and map view) - Standardized Design -->
      <div class="bg-white border border-zinc-100 rounded-xl p-4 mb-6 shadow-sm">
        <div class="flex items-center gap-3">
          <!-- Integrated Search Bar -->
          <SearchInput
            v-model="searchQuery"
            :placeholder="t('features.properties.search.placeholder', 'Search by title, code, owner, or city...')"
            class="flex-1"
            @search="handleSearch"
            @clear="handleClearSearch"
          />

          <!-- Filter Button - Standardized -->
          <Button
            variant="outline"
            size="sm"
            @click="showFilterSheet = true"
            class="shrink-0"
          >
            <Filter class="w-4 h-4" />
            <span class="text-zinc-500">{{ t('common.buttons.filter', 'Filters') }}</span>
          </Button>
        </div>
      </div>

      <!-- Map View -->
      <div v-if="viewMode === 'map'" class="bg-white border border-zinc-200 rounded-lg overflow-hidden shadow-sm" style="height: calc(100vh - 300px); min-height: 600px;">
        <PropertyMapView :properties="properties" />
      </div>

      <!-- Table View -->
      <div v-else>
        <!-- Filter Sheet - Premium: active summary, chips, footer Clear + Apply -->
        <FilterSheet
          :is-open="showFilterSheet"
          :result-count="totalProperties"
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
          :options="propertyStatusOptions"
          :label="t('features.properties.filters.status')"
          all-value="all"
          :placeholder="$t('common.all')"
        />
        <FilterSelect
          v-model="selectedType"
          :options="propertyTypeOptions"
          :label="t('features.properties.filters.propertyType')"
          all-value="all"
          :placeholder="$t('common.all')"
        />
      </div>

          <div class="mt-5">
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('features.properties.filters.city', 'City') }}</label>
            <input
              v-model="selectedCity"
              type="text"
              :placeholder="t('features.properties.filters.cityPlaceholder', 'Enter city name')"
              class="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 placeholder:text-zinc-400 focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary/20"
            />
          </div>

          <div class="mt-5">
            <label class="block text-sm font-medium text-zinc-900 mb-2">{{ t('features.properties.filters.priceRange', 'Price Range') }}</label>
            <div class="grid grid-cols-2 gap-2">
              <input
                v-model.number="minPrice"
                type="number"
                min="0"
                :placeholder="t('features.properties.filters.minPricePlaceholder', '0')"
                class="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 placeholder:text-zinc-400 focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary/20"
              />
              <input
                v-model.number="maxPrice"
                type="number"
                min="0"
                :placeholder="t('features.properties.filters.maxPricePlaceholder', '1000000')"
                class="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 placeholder:text-zinc-400 focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary/20"
              />
            </div>
          </div>

          <div class="mt-5">
            <label class="block text-sm font-medium text-zinc-900 mb-1">{{ t('features.properties.filters.ownerId', 'Owner ID') }}</label>
            <input
              v-model="ownerId"
              type="text"
              :placeholder="t('features.properties.filters.ownerIdPlaceholder', 'Enter owner ID (UUID)')"
              class="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2 text-sm text-zinc-900 placeholder:text-zinc-400 focus:border-primary focus:outline-none focus:ring-1 focus:ring-primary/20"
            />
          </div>
        </FilterSheet>

      <!-- Table (shimmer overlay when refetching; never blank white) -->
      <div class="relative overflow-hidden rounded-xl border border-zinc-100 bg-white shadow-sm">
        <!-- Shimmer when filtering/refetching (hasInitialLoad && isLoading) -->
        <div
          v-if="isLoading && hasInitialLoad"
          class="absolute inset-0 z-10 flex items-center justify-center bg-white/80 rounded-xl"
          aria-hidden="true"
        >
          <div class="h-10 w-10 animate-spin rounded-full border-2 border-zinc-200 border-t-primary" />
        </div>

        <!-- Loading State (initial, no table yet) -->
        <div v-else-if="isLoading" class="py-12 px-6 text-center">
          <div
            class="inline-block animate-spin rounded-full h-12 w-12 border-4 border-border border-t-primary mb-4"
          ></div>
          <p class="text-sm text-muted-foreground font-medium">
            {{ t('features.properties.loading') }}
          </p>
        </div>

        <!-- No Results from Filters -->
        <div
          v-else-if="
            totalProperties === 0 &&
            hasInitialLoad &&
            (selectedStatus !== 'all' || selectedType !== 'all')
          "
          class="py-16 px-6 text-center"
        >
          <div class="inline-flex items-center justify-center w-16 h-16 rounded-full bg-muted mb-4">
            <Icon icon="mdi:home-outline" :size="32" class="text-muted-foreground" />
          </div>
          <h3 class="text-lg font-medium text-foreground mb-2">
            {{ t('features.properties.noResults') }}
          </h3>
          <p class="text-sm text-muted-foreground mb-6">
            {{ t('features.properties.filters.tryDifferentFilters') }}
          </p>
          <button
            @click="clearFilters"
            class="inline-flex items-center justify-center whitespace-nowrap rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 border border-input bg-background hover:bg-accent hover:text-accent-foreground h-10 px-4 py-2"
          >
            {{ t('features.properties.filters.clearFilters') }}
          </button>
        </div>

        <!-- True Empty State (No properties at all) -->
        <div
          v-else-if="
            !isLoading &&
            totalProperties === 0 &&
            hasInitialLoad &&
            selectedStatus === 'all' &&
            selectedType === 'all'
          "
          class="flex items-center justify-center min-h-[500px]"
        >
          <div class="max-w-lg text-center">
            <div class="mb-8">
              <img
                src="/no-property.png"
                alt="No properties"
                class="w-full max-w-md mx-auto"
                loading="lazy"
              />
            </div>
            <h2 class="text-2xl sm:text-3xl font-bold text-foreground mb-3">
              {{ t('features.properties.emptyState.title') }}
            </h2>
            <p class="text-muted-foreground mb-8 text-base sm:text-lg">
              {{ t('features.properties.emptyState.description') }}
            </p>
            <button
              v-if="!isOwner"
              @click="handleListProperty"
              class="inline-flex items-center justify-center whitespace-nowrap rounded-md text-sm font-medium ring-offset-background transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:pointer-events-none disabled:opacity-50 bg-primary text-white hover:bg-primary/90 h-10 px-4 py-2 gap-2"
            >
              <Plus class="h-5 w-5" />
              <span>{{ t('features.properties.emptyState.button') }}</span>
            </button>
          </div>
        </div>

        <div
          v-else-if="totalProperties > 0"
          class="overflow-hidden"
        >
          <!-- Mobile card view -->
          <div class="md:hidden space-y-3 p-3">
            <div
              v-for="property in properties"
              :key="'m-' + property.id"
              class="bg-white border border-zinc-200 rounded-2xl p-4 shadow-sm"
              @click="router.push(`/properties/${property.id}`)"
            >
              <div class="flex items-start gap-3">
                <div class="w-14 h-14 rounded-xl overflow-hidden shrink-0 border border-zinc-200 bg-zinc-50">
                  <img v-if="getPropertyImage(property)" :src="getPropertyImage(property) || undefined" :alt="property.title" class="w-full h-full object-cover" />
                  <div v-else class="w-full h-full flex items-center justify-center">
                    <Home class="w-6 h-6 text-zinc-300" />
                  </div>
                </div>
                <div class="flex-1 min-w-0">
                  <p class="text-sm font-semibold text-zinc-900 truncate">{{ property.title }}</p>
                  <p class="text-xs text-zinc-500 truncate mt-0.5">{{ formatAddress(property) || '—' }}</p>
                  <div class="flex items-center gap-2 mt-1.5 flex-wrap">
                    <span :class="getStatusBadgeClass(property.property_status)" class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-semibold border">
                      {{ translateStatus(property.property_status) }}
                    </span>
                    <span class="text-[10px] text-zinc-400">{{ t(`features.properties.types.${property.property_type}`, property.property_type) }}</span>
                    <span v-if="property.characteristics?.bedrooms" class="text-[10px] text-zinc-400">{{ property.characteristics.bedrooms }} {{ t('features.properties.table.bedrooms', 'Bed') }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Desktop table view -->
          <div class="hidden md:block overflow-x-auto">
            <table class="w-full">
              <thead class="bg-zinc-50 border-b border-zinc-100">
                <tr>
                  <th
                    class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
                  >
                    {{ t('features.properties.table.listing') }}
                  </th>
                  <th
                    class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
                  >
                    {{ t('features.properties.table.status') }}
                  </th>
                  <th
                    class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
                  >
                    {{ t('features.properties.table.type') }}
                  </th>
                  <th
                    class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
                  >
                    {{ t('features.properties.table.bedrooms') }}
                  </th>
                  <th
                    class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
                  >
                    {{ t('features.properties.table.bathrooms') }}
                  </th>
                  <!-- Location column removed — combined neighborhood/district/city
                       now lives under the property title in the Listing cell. -->
                  <th
                    class="px-6 py-3 text-left text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
                  >
                    {{ t('features.properties.table.lastUpdated', 'Last updated') }}
                  </th>
                  <th
                    class="px-6 py-3 text-right text-[11px] font-bold text-zinc-500 uppercase tracking-[0.05em]"
                  >
                    <!-- Actions column - intentionally blank -->
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-zinc-100">
                <tr
                  v-for="property in properties"
                  :key="property.id"
                  class="hover:bg-zinc-50 transition-colors group"
                  style="height: 48px;"
                >
                  <!-- Enhanced Listing Column - Stacked Title & Address -->
                  <td class="px-6 py-2.5 min-w-0 max-w-[240px]">
                    <div class="flex items-center gap-3 min-w-0">
                      <!-- Thumbnail - 8px border-radius -->
                      <div
                        class="w-12 h-12 rounded-lg overflow-hidden shrink-0 border border-zinc-200 bg-zinc-50"
                      >
                        <img
                          v-if="getPropertyImage(property)"
                          :src="getPropertyImage(property) || undefined"
                          :alt="property.title"
                          class="w-full h-full object-cover"
                        />
                        <div v-else class="w-full h-full flex items-center justify-center">
                          <Home class="w-5 h-5 text-zinc-400" />
                        </div>
                      </div>
                      <!-- Title and Address - Stacked -->
                      <div class="flex-1 min-w-0">
                        <a
                          @click.prevent="router.push(`/properties/${property.id}`)"
                          class="text-[13px] font-semibold text-zinc-900 hover:text-primary hover:underline cursor-pointer leading-tight block truncate"
                          :title="property.title"
                        >
                          {{ property.title }}
                        </a>
                        <p v-if="property.property_code" class="text-[11px] font-mono text-zinc-500 mt-0.5 leading-tight truncate" :title="property.property_code">
                          {{ property.property_code }}
                        </p>
                        <p class="text-xs text-zinc-500 truncate mt-0.5 leading-tight" :title="formatAddress(property)">
                          {{ formatAddress(property) }}
                        </p>
                        <!-- Quick View Link - Visible on Hover -->
                        <a
                          @click.stop="router.push(`/properties/${property.id}`)"
                          class="opacity-0 group-hover:opacity-100 text-xs text-primary hover:underline transition-opacity mt-0.5 inline-block"
                        >
                          {{ $t('properties.quickView') }}
                        </a>
                      </div>
                    </div>
                  </td>

                  <!-- Status Column - Square-ish Badge (4px radius) -->
                  <td class="px-6 py-2.5">
                    <span
                      :class="getStatusBadgeClass(property.property_status)"
                      class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border"
                    >
                      {{ translateStatus(property.property_status) }}
                    </span>
                  </td>

                  <!-- Type Column -->
                  <td class="px-6 py-2.5">
                    <span
                      class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-zinc-50 text-zinc-500 border border-zinc-200"
                    >
                      {{ translatePropertyType(property.property_type) }}
                    </span>
                  </td>

                  <!-- Bedrooms Column - Tabular Numbers -->
                  <td class="px-6 py-2.5">
                    <span class="text-[13px] text-zinc-900 font-mono leading-tight">{{
                      property.characteristics?.bedrooms || '—'
                    }}</span>
                  </td>

                  <!-- Bathrooms Column - Tabular Numbers -->
                  <td class="px-6 py-2.5">
                    <span class="text-[13px] text-zinc-900 font-mono leading-tight">{{
                      property.characteristics?.bathrooms || '—'
                    }}</span>
                  </td>

                  <!-- Last updated Column -->
                  <td class="px-6 py-2.5">
                    <div class="flex flex-col">
                      <span class="text-[13px] text-zinc-600 font-mono leading-tight">{{
                        formatStatusChangeDate(property.updated_at).date
                      }}</span>
                      <span
                        v-if="formatStatusChangeDate(property.updated_at).relative"
                        class="text-xs text-zinc-400 leading-tight mt-0.5"
                      >
                        {{ formatStatusChangeDate(property.updated_at).relative }}
                      </span>
                    </div>
                  </td>

                  <!-- Actions Column -->
                  <td class="px-6 py-2.5">
                    <div class="flex items-center justify-end gap-2">
                      <!-- Quick Actions (visible on hover) -->
                      <button
                        v-if="!isOwner"
                        @click.stop="router.push(`/properties/${property.id}/edit`)"
                        class="opacity-0 group-hover:opacity-100 p-1.5 rounded hover:bg-zinc-100 text-zinc-500 hover:text-primary transition-all"
                        :aria-label="$t('common.edit')"
                      >
                        <Edit class="h-4 w-4" />
                      </button>
                      <ActionsMenu
                        :actions="getPropertyActions(property)"
                        align="right"
                      />
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Pagination -->
        <div
          v-if="totalPages > 1 && totalProperties > 0"
          class="px-6 py-4 border-t border-zinc-100 flex items-center justify-between"
        >
          <!-- Page Info -->
          <div class="text-sm text-zinc-500 font-mono">
            {{ t('features.properties.pagination.showing') }}
            <span class="font-medium">
              {{ (currentPage - 1) * pageSize + 1 }} -
              {{ Math.min(currentPage * pageSize, totalProperties) }}
            </span>
            {{ t('features.properties.pagination.of') }}
            <span class="font-medium">{{ totalProperties }}</span>
          </div>

          <!-- Page Numbers -->
          <div class="flex items-center gap-2">
            <!-- Previous Button -->
            <button
              @click="goToPage(currentPage - 1)"
              :disabled="currentPage === 1"
              class="px-3 py-1.5 text-sm border border-zinc-200 rounded-lg hover:bg-zinc-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-zinc-500 hover:text-zinc-900"
            >
              <ChevronLeft class="w-4 h-4" />
            </button>

            <!-- Page Numbers -->
            <template v-for="(page, idx) in getPageNumbers()" :key="typeof page === 'number' ? page : `ellipsis-${idx}`">
              <button
                v-if="typeof page === 'number'"
                @click="goToPage(page)"
                :class="[
                  'px-3 py-1.5 text-sm rounded-lg transition-colors font-mono',
                  currentPage === page
                    ? 'bg-primary text-white'
                    : 'border border-zinc-200 hover:bg-zinc-50 text-zinc-500 hover:text-zinc-900',
                ]"
              >
                {{ page }}
              </button>
              <span v-else class="px-2 py-1.5 text-sm text-zinc-400 font-mono" aria-hidden="true">…</span>
            </template>

            <!-- Next Button -->
            <button
              @click="goToPage(currentPage + 1)"
              :disabled="currentPage === totalPages"
              class="px-3 py-1.5 text-sm border border-zinc-200 rounded-lg hover:bg-zinc-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-zinc-500 hover:text-zinc-900"
            >
              <ChevronRight class="w-4 h-4" />
            </button>
          </div>
        </div>
      </div>
    </div>

      <!-- Bulk Import Modal -->
      <BulkImportWithEditModal
        :is-open="showBulkImportModal"
        entity-type="properties"
        @close="showBulkImportModal = false"
        @success="handleBulkImportSuccess"
      />

      <PropertyStatusChangeDialog
        :open="!!propertyToChangeStatus"
        :property-id="propertyToChangeStatus?.id ?? ''"
        :property-title="propertyToChangeStatus?.title"
        :current-status="propertyToChangeStatus?.property_status"
        @update:open="(v) => { if (!v) propertyToChangeStatus = null }"
        @saved="fetchProperties(); propertyToChangeStatus = null"
      />
    </div>
  </div>
</template>

<style scoped></style>
