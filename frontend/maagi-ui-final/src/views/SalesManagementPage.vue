<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import {
  Plus,
  Filter,
  Eye,
  Edit,
  TrendingUp,
  MapPin,
  Map,
  List,
  Search,
} from 'lucide-vue-next'
import Icon from '@/components/ui/Icon.vue'
import { listingApi } from '@/services/listingApi'
import type { SalesListing, ListingStatus } from '@/types/listing'
import { Card, CardContent } from '@/components/ui/card'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import ActionsMenu from '@/components/ui/ActionsMenu.vue'
import type { ActionItem } from '@/components/ui/ActionsMenu.vue'
import FilterSheet from '@/components/ui/FilterSheet.vue'
import FilterSelect from '@/components/ui/FilterSelect.vue'
import type { FilterSelectOption } from '@/components/ui/FilterSelect.vue'
import { Skeleton } from '@/components/ui/skeleton'
import { LMap, LTileLayer, LMarker, LPopup } from '@vue-leaflet/vue-leaflet'
import 'leaflet/dist/leaflet.css'
import type { LatLngExpression } from 'leaflet'
import L from 'leaflet'
import { useRolePermissions } from '@/composables/useRolePermissions'
import LockOverlay from '@/components/ui/LockOverlay.vue'
import SearchInput from '@/components/ui/SearchInput.vue'

// Fix for default marker icon in Leaflet
delete (L.Icon.Default.prototype as unknown as { _getIconUrl: unknown })._getIconUrl
L.Icon.Default.mergeOptions({
  iconRetinaUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/images/marker-icon-2x.png',
  iconUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/images/marker-icon.png',
  shadowUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.9.4/images/marker-shadow.png',
})

const { t } = useTranslation()
const router = useRouter()
const { record403Permission, isDenied } = useRolePermissions()
const canCreateListing = computed(() => !isDenied('listings:write'))

const listings = ref<SalesListing[]>([])
const isLoading = ref(true)
const searchQuery = ref('')
const statusFilter = ref<string>('all')
const showFilterSheet = ref(false)
const viewMode = ref<'list' | 'map'>('list')
const mapZoom = ref(12)
const total = ref(0)

const statusColors: Record<string, string> = {
  draft: 'bg-zinc-100 text-zinc-800 border-zinc-200',
  active: 'bg-green-100 text-green-800 border-green-200',
  paused: 'bg-yellow-100 text-yellow-800 border-yellow-200',
  sold: 'bg-primary-100 text-primary-700 border-primary-200',
  rented: 'bg-purple-100 text-purple-800 border-purple-200',
  expired: 'bg-red-100 text-red-800 border-red-200',
  withdrawn: 'bg-zinc-100 text-zinc-600 border-zinc-200',
}

const statusFilterOptions: FilterSelectOption[] = [
  { value: 'all', label: t('listings.filters.all', 'All Status') },
  { value: 'draft', label: t('listings.status.draft', 'Draft') },
  { value: 'active', label: t('listings.status.active', 'Active') },
  { value: 'paused', label: t('listings.status.paused', 'Paused') },
  { value: 'sold', label: t('listings.status.sold', 'Sold') },
  { value: 'expired', label: t('listings.status.expired', 'Expired') },
  { value: 'withdrawn', label: t('listings.status.withdrawn', 'Withdrawn') },
]

const filteredListings = computed(() => {
  let filtered = listings.value
  if (statusFilter.value !== 'all') {
    filtered = filtered.filter((listing) => listing.status === statusFilter.value)
  }
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter((listing: any) => {
      const title = listing.title ?? listing.property?.title ?? ''
      const code = listing.property?.property_code ?? ''
      const desc = listing.description ?? ''
      const city = listing.property?.address?.city ?? ''
      return (
        title.toLowerCase().includes(query) ||
        code.toLowerCase().includes(query) ||
        desc.toLowerCase().includes(query) ||
        city.toLowerCase().includes(query)
      )
    })
  }
  return filtered
})

function getListingPrice(listing: any): { amount: number; currency: string } {
  const p = listing?.asking_price ?? listing?.price
  if (!p) return { amount: 0, currency: 'XOF' }
  return { amount: Number(p.amount ?? 0), currency: p.currency ?? 'XOF' }
}

function getListingDate(listing: any): string {
  return listing?.created_at ?? listing?.listed_at ?? ''
}

const loadListings = async () => {
  isLoading.value = true
  try {
    const response = await listingApi.getSalesListings({ limit: 100, offset: 0 })
    listings.value = response.listings || []
    total.value = response.total || 0
  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('listings:read')
    else console.error('Failed to load sales listings:', error)
  } finally {
    isLoading.value = false
  }
}

const handleSearch = () => {
  // Filtering is reactive via filteredListings
}

const handleClearSearch = () => {
  searchQuery.value = ''
}

const formatCurrency = (amount: number, currency: string = 'XOF') => {
  return `${currency} ${amount.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ')}`
}

const formatDate = (dateString: string) => {
  if (!dateString) return '—'
  return new Date(dateString).toLocaleDateString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

const getStatusLabel = (status: ListingStatus) => {
  const labels: Record<string, string> = {
    draft: t('listings.status.draft', 'Draft'),
    active: t('listings.status.active', 'Active'),
    paused: t('listings.status.paused', 'Paused'),
    sold: t('listings.status.sold', 'Sold'),
    rented: t('listings.status.rented', 'Rented'),
    expired: t('listings.status.expired', 'Expired'),
    withdrawn: t('listings.status.withdrawn', 'Withdrawn'),
  }
  return labels[status] || status
}

const getStatusBadgeClass = (status: string) => {
  return statusColors[status] ?? 'bg-zinc-100 text-zinc-700 border-zinc-200'
}

function getListingActions(listing: SalesListing): ActionItem[] {
  return [
    {
      id: 'view',
      label: t('common.view', 'View'),
      icon: Eye,
      onClick: () => router.push({ name: 'sales-listing-detail', params: { id: listing.id } }),
    },
    {
      id: 'edit',
      label: t('common.edit', 'Edit'),
      icon: Edit,
      onClick: () => router.push({ name: 'sales-listing-edit', params: { id: listing.id } }),
    },
  ]
}

const breadcrumbItems = computed(() => [{ label: t('listings.title', 'Sales Listings') }])

// Map: listings with valid GPS (backend may not include property; map only if we have coords from somewhere)
const listingsWithLocation = computed(() => {
  return filteredListings.value.filter(
    (listing) =>
      listing?.property?.gps?.latitude &&
      typeof listing?.property?.gps?.latitude === 'number' &&
      typeof listing?.property?.gps?.longitude === 'number' &&
      !isNaN(listing?.property?.gps?.latitude) &&
      !isNaN(listing?.property?.gps?.longitude) &&
      listing?.property?.gps?.latitude !== 0 &&
      listing?.property?.gps?.longitude !== 0
  )
})

const calculateMapCenter = computed((): LatLngExpression => {
  if (listingsWithLocation.value.length === 0) {
    return [14.7167, -17.4677] as LatLngExpression
  }
  if (listingsWithLocation.value.length === 1) {
    const listing = listingsWithLocation.value[0]
    return [listing?.property?.gps?.latitude || 0, listing?.property?.gps?.longitude || 0] as LatLngExpression
  }
  const lats = listingsWithLocation.value.map((l) => l.property?.gps?.latitude || 0)
  const lngs = listingsWithLocation.value.map((l) => l.property?.gps?.longitude || 0)
  const centerLat = (Math.min(...lats) + Math.max(...lats)) / 2
  const centerLng = (Math.min(...lngs) + Math.max(...lngs)) / 2
  return [centerLat, centerLng] as LatLngExpression
})

onMounted(() => {
  loadListings()
})
</script>

<template>
  <div class="relative max-w-7xl mx-auto">
    <LockOverlay permission="listings:read" />
    <PageHeader
      :title="t('features.navigation.salesManagement', 'Sales Management')"
      :description="`${total} ${t('listings.stats.total', 'Total Listings')}`"
      :breadcrumbs="breadcrumbItems"
    >
      <template #actions>
        <div class="flex items-center gap-2">
          <div class="flex items-center gap-1 border border-zinc-200 rounded-lg p-1 bg-white">
            <button
              @click="viewMode = 'list'"
              :class="[
                'px-3 py-1.5 rounded-md text-sm font-medium transition-colors flex items-center gap-2',
                viewMode === 'list' ? 'bg-primary text-white' : 'text-zinc-500 hover:text-zinc-900',
              ]"
            >
              <List class="w-4 h-4" />
              {{ t('common.views.list', 'List') }}
            </button>
            <button
              @click="viewMode = 'map'"
              :class="[
                'px-3 py-1.5 rounded-md text-sm font-medium transition-colors flex items-center gap-2',
                viewMode === 'map' ? 'bg-primary text-white' : 'text-zinc-500 hover:text-zinc-900',
              ]"
            >
              <Map class="w-4 h-4" />
              {{ t('common.views.map', 'Map') }}
            </button>
          </div>
          <Button v-if="canCreateListing" @click="router.push({ name: 'sales-listing-create' })">
            <Plus class="h-4 w-4" />
            <span class="hidden sm:inline">{{ t('listings.create', 'Create Listing') }}</span>
            <span class="sm:hidden">{{ t('listings.create', 'New') }}</span>
          </Button>
        </div>
      </template>
    </PageHeader>

    <!-- Stats -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
      <Card>
        <CardContent class="pt-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-zinc-500 mb-1">{{ t('listings.stats.total', 'Total Listings') }}</p>
              <p class="text-2xl font-bold text-zinc-900">{{ total }}</p>
            </div>
            <Icon icon="mdi:home-outline" :size="28" class="text-zinc-400" />
          </div>
        </CardContent>
      </Card>
      <Card>
        <CardContent class="pt-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-zinc-500 mb-1">{{ t('listings.stats.active', 'Active') }}</p>
              <p class="text-2xl font-bold text-zinc-900">{{ listings.filter((l) => l.status === 'active').length }}</p>
            </div>
            <TrendingUp class="w-7 h-7 text-green-500" />
          </div>
        </CardContent>
      </Card>
      <Card>
        <CardContent class="pt-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-zinc-500 mb-1">{{ t('listings.stats.sold', 'Sold') }}</p>
              <p class="text-2xl font-bold text-zinc-900">{{ listings.filter((l) => l.status === 'sold').length }}</p>
            </div>
            <Icon icon="mdi:currency-usd" :size="28" class="text-primary-500" />
          </div>
        </CardContent>
      </Card>
      <Card>
        <CardContent class="pt-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-zinc-500 mb-1">{{ t('listings.stats.views', 'Total Views') }}</p>
              <p class="text-2xl font-bold text-zinc-900">{{ listings.reduce((sum, l) => sum + (l.view_count || 0), 0) }}</p>
            </div>
            <Eye class="w-7 h-7 text-zinc-400" />
          </div>
        </CardContent>
      </Card>
    </div>

    <!-- Search and Filters (list view) -->
    <div v-if="viewMode === 'list'" class="bg-white border border-zinc-200 rounded-lg p-4 mb-6 shadow-sm">
      <div class="flex items-center gap-3">
        <SearchInput
          v-model="searchQuery"
          :placeholder="t('listings.search', 'Search by title, description...')"
          class="flex-1"
          @search="handleSearch"
          @clear="handleClearSearch"
        />
        <Button variant="outline" size="sm" @click="showFilterSheet = true" class="border-zinc-200">
          <Filter class="w-4 h-4" />
          {{ t('common.buttons.filter', 'Filters') }}
        </Button>
      </div>
    </div>

    <FilterSheet
      :is-open="showFilterSheet"
      :result-count="filteredListings.length"
      :is-loading="isLoading"
      :show-clear-in-footer="true"
      @close="showFilterSheet = false"
      @apply="showFilterSheet = false"
      @clear="statusFilter = 'all'"
    >
      <FilterSelect
        v-model="statusFilter"
        :options="statusFilterOptions"
        :label="t('listings.filters.byStatus', 'Filter by Status')"
        all-value="all"
        :placeholder="t('listings.filters.all', 'All Status')"
      />
    </FilterSheet>

    <!-- Map View -->
    <Card v-if="viewMode === 'map'" class="mb-6">
      <CardContent class="p-0">
        <div v-if="isLoading" class="h-[500px] flex items-center justify-center">
          <Skeleton class="h-full w-full" />
        </div>
        <div
          v-else-if="listingsWithLocation.length === 0"
          class="h-[500px] flex flex-col items-center justify-center text-center p-8"
        >
          <MapPin class="w-12 h-12 text-zinc-400 mb-4" />
          <h3 class="text-lg font-medium text-zinc-900 mb-2">
            {{ t('listings.map.noLocations', 'No listings with location data') }}
          </h3>
          <p class="text-sm text-zinc-500">
            {{ t('listings.map.noLocationsDesc', 'Listings need GPS coordinates to be displayed on the map') }}
          </p>
        </div>
        <div v-else class="h-[500px] rounded-lg overflow-hidden border border-zinc-200">
          <LMap
            :zoom="mapZoom"
            :center="calculateMapCenter as [number, number]"
            :use-global-leaflet="false"
            class="w-full h-full"
          >
            <LTileLayer
              url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
              attribution='&copy; OpenStreetMap contributors'
            />
            <LMarker
              v-for="listing in listingsWithLocation"
              :key="listing.id"
              :lat-lng="[listing.property?.gps?.latitude || 0, listing.property?.gps?.longitude || 0] as LatLngExpression"
            >
              <LPopup>
                <div class="p-2 min-w-[200px]">
                  <h3 class="font-semibold text-sm mb-1">
                    {{ (listing as any).title || listing.property?.title || 'Untitled' }}
                  </h3>
                  <p class="text-xs text-zinc-500 mb-2">{{ listing.property?.address?.city || '—' }}</p>
                  <div class="flex items-center gap-2">
                    <span :class="getStatusBadgeClass(listing.status)" class="text-xs font-medium px-2 py-0.5 rounded border">
                      {{ getStatusLabel(listing.status as ListingStatus) }}
                    </span>
                    <span class="text-xs font-medium text-primary">
                      {{ formatCurrency(getListingPrice(listing).amount, getListingPrice(listing).currency) }}
                    </span>
                  </div>
                </div>
              </LPopup>
            </LMarker>
          </LMap>
        </div>
      </CardContent>
    </Card>

    <!-- Loading -->
    <div v-if="viewMode === 'list' && isLoading" class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-2 border-primary border-t-transparent" />
    </div>

    <!-- Empty (list view) -->
    <div
      v-else-if="viewMode === 'list' && filteredListings.length === 0"
      class="flex justify-center min-h-[400px]"
    >
      <div class="max-w-md text-center py-12">
        <div class="w-20 h-20 bg-zinc-50 rounded-full flex items-center justify-center mx-auto mb-4">
          <Icon icon="mdi:home-outline" :size="40" class="text-zinc-400" />
        </div>
        <h2 class="text-xl font-bold text-zinc-900 mb-2">
          {{ t('listings.empty.title', 'No listings found') }}
        </h2>
        <p class="text-zinc-500 mb-6">
          {{ t('listings.empty.description', 'Get started by creating your first sales listing') }}
        </p>
        <Button v-if="canCreateListing" @click="router.push({ name: 'sales-listing-create' })">
          <Plus class="h-4 w-4" />
          {{ t('listings.create', 'Create Listing') }}
        </Button>
      </div>
    </div>

    <!-- Table (list view) -->
    <div
      v-else-if="viewMode === 'list' && filteredListings.length > 0"
      class="bg-white rounded-lg border border-zinc-200 shadow-sm overflow-hidden"
    >
      <div class="overflow-x-auto">
        <table class="w-full">
          <thead class="bg-zinc-50 border-b border-zinc-200">
            <tr>
              <th class="px-6 py-3 text-left text-[11px] font-bold text-zinc-600 uppercase tracking-wider">
                {{ t('listings.table.title', 'Title') }}
              </th>
              <th class="hidden md:table-cell px-6 py-3 text-left text-[11px] font-bold text-zinc-600 uppercase tracking-wider">
                {{ t('properties.property', 'Property') }}
              </th>
              <th class="hidden sm:table-cell px-6 py-3 text-left text-[11px] font-bold text-zinc-600 uppercase tracking-wider">
                {{ t('listings.askingPrice', 'Asking price') }}
              </th>
              <th class="px-6 py-3 text-left text-[11px] font-bold text-zinc-600 uppercase tracking-wider">
                {{ t('listings.table.status', 'Status') }}
              </th>
              <th class="hidden md:table-cell px-6 py-3 text-left text-[11px] font-bold text-zinc-600 uppercase tracking-wider">
                {{ t('listings.listedAt', 'Listed') }}
              </th>
              <th class="hidden md:table-cell px-6 py-3 text-left text-[11px] font-bold text-zinc-600 uppercase tracking-wider">
                {{ t('listings.views', 'Views') }}
              </th>
              <th class="px-6 py-3 text-right text-[11px] font-bold text-zinc-600 uppercase tracking-wider">
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[#E2E8F0]">
            <tr
              v-for="listing in filteredListings"
              :key="listing.id"
              class="hover:bg-zinc-50 transition-colors group"
              style="height: 48px;"
            >
              <td class="px-6 py-2.5 min-w-0 max-w-[220px]">
                <div class="flex items-center gap-3 min-w-0">
                  <div class="w-8 h-8 bg-zinc-50 rounded-lg flex items-center justify-center shrink-0">
                    <Icon icon="mdi:tag-outline" :size="16" class="text-primary" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-zinc-900 truncate">
                      {{ (listing as any).title || (listing as any).property?.title || 'Untitled' }}
                    </p>
                    <p v-if="(listing as any).description" class="text-xs text-zinc-500 truncate max-w-[200px]">
                      {{ (listing as any).description }}
                    </p>
                  </div>
                </div>
              </td>
              <td class="hidden md:table-cell px-6 py-2.5">
                <div v-if="(listing as any).property_id" class="min-w-0">
                  <RouterLink
                    :to="{ name: 'property-detail', params: { id: (listing as any).property_id } }"
                    class="text-sm font-medium text-primary hover:underline truncate block"
                  >
                    {{ t('listings.viewProperty', 'View property') }}
                  </RouterLink>
                </div>
                <span v-else class="text-sm text-zinc-400">—</span>
              </td>
              <td class="hidden sm:table-cell px-6 py-2.5">
                <p class="text-sm font-medium text-zinc-900 font-mono">
                  {{ formatCurrency(getListingPrice(listing).amount, getListingPrice(listing).currency) }}
                </p>
              </td>
              <td class="px-6 py-2.5">
                <span
                  :class="getStatusBadgeClass(listing.status)"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border"
                >
                  {{ getStatusLabel(listing.status as ListingStatus) }}
                </span>
              </td>
              <td class="hidden md:table-cell px-6 py-2.5">
                <span class="text-sm text-zinc-600">
                  {{ getListingDate(listing) ? formatDate(getListingDate(listing)) : '—' }}
                </span>
              </td>
              <td class="hidden md:table-cell px-6 py-2.5">
                <span class="text-sm text-zinc-600">{{ (listing as any).view_count ?? 0 }}</span>
              </td>
              <td class="px-6 py-2.5">
                <div class="flex items-center justify-end gap-2">
                  <div class="flex items-center gap-1 sm:opacity-0 sm:group-hover:opacity-100 transition-opacity">
                    <button
                      @click="router.push({ name: 'sales-listing-detail', params: { id: listing.id } })"
                      class="p-1.5 text-zinc-600 hover:text-primary hover:bg-zinc-50 rounded transition-colors"
                      :title="t('common.view', 'View')"
                    >
                      <Eye class="w-4 h-4" />
                    </button>
                    <button
                      @click="router.push({ name: 'sales-listing-edit', params: { id: listing.id } })"
                      class="p-1.5 text-zinc-600 hover:text-primary hover:bg-zinc-50 rounded transition-colors"
                      :title="t('common.edit', 'Edit')"
                    >
                      <Edit class="w-4 h-4" />
                    </button>
                  </div>
                  <ActionsMenu :actions="getListingActions(listing)" align="right" />
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
