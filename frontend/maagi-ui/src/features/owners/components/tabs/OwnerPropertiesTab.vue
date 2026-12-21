<template>
  <div class="space-y-6">
    <!-- Statistics Cards (from backend API for accurate unit-based calculations) -->
    <OwnerPropertyStatistics :stats="ownerStats" />

    <!-- Action Bar -->
    <div class="card p-4">
      <div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
        <!-- View Toggle -->
        <div class="flex items-center space-x-2">
          <span class="text-sm font-medium text-gray-700">
            {{ $t('owner.propertiesTab.view') }}:
          </span>
          <button
            @click="viewMode = 'list'"
            :class="[
              'p-2 rounded-md transition-colors',
              viewMode === 'list'
                ? 'bg-primary-100 text-primary-600'
                : 'text-gray-400 hover:text-gray-600'
            ]"
            :title="$t('owner.propertiesTab.listView')"
          >
            <Bars3Icon class="h-5 w-5" />
          </button>
          <button
            @click="viewMode = 'grid'"
            :class="[
              'p-2 rounded-md transition-colors',
              viewMode === 'grid'
                ? 'bg-primary-100 text-primary-600'
                : 'text-gray-400 hover:text-gray-600'
            ]"
            :title="$t('owner.propertiesTab.gridView')"
          >
            <Squares2X2Icon class="h-5 w-5" />
          </button>
        </div>

        <!-- Add Property Button -->
        <router-link
          :to="{ name: 'properties-create', params: { ownerId: ownerId } }"
          class="btn-primary"
        >
          <PlusIcon class="h-5 w-5 mr-2" />
          {{ $t('owner.propertiesTab.addProperty') }}
        </router-link>
      </div>
    </div>

    <!-- Filters -->
    <div class="card p-4">
      <PropertyFilters v-model="filters" @change="handleFilterChange" />
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="card p-12 text-center">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-500">{{ $t('owner.propertiesTab.loading') }}</p>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="card p-12 text-center">
      <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-red-400" />
      <h3 class="mt-4 text-lg font-medium text-gray-900">{{ $t('common.error') }}</h3>
      <p class="mt-2 text-gray-500">{{ error }}</p>
      <div class="mt-6">
        <button @click="loadProperties" class="btn-primary">
          {{ $t('common.retry') }}
        </button>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else-if="filteredProperties.length === 0" class="card p-12 text-center">
      <BuildingOffice2Icon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-4 text-lg font-medium text-gray-900">
        {{ hasActiveFilters ? $t('owner.propertiesTab.noPropertiesMatchFilter') : $t('owner.propertiesTab.noProperties') }}
      </h3>
      <p class="mt-2 text-gray-500">
        {{ hasActiveFilters ? $t('owner.propertiesTab.noPropertiesMatchFilterDesc') : $t('owner.propertiesTab.noPropertiesDesc') }}
      </p>
      <div class="mt-6 flex justify-center gap-3">
        <button v-if="hasActiveFilters" @click="clearFilters" class="btn-outline">
          {{ $t('owner.propertiesTab.clearFilters') }}
        </button>
        <router-link
          :to="{ name: 'properties-create', params: { ownerId: ownerId } }"
          class="btn-primary"
        >
          <PlusIcon class="h-5 w-5 mr-2" />
          {{ $t('owner.propertiesTab.addFirstProperty') }}
        </router-link>
      </div>
    </div>

    <!-- Grid View -->
    <div v-else-if="viewMode === 'grid'" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <OwnerPropertyCard
        v-for="property in paginatedProperties"
        :key="property.id"
        :property="property"
      />
    </div>

    <!-- List View -->
    <div v-else class="card overflow-hidden">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="table-header">{{ $t('property.list.property') }}</th>
              <th class="table-header">{{ $t('property.type.title') }}</th>
              <th class="table-header">{{ $t('property.status.title') }}</th>
              <th class="table-header">{{ $t('property.price') }}</th>
              <th class="table-header">{{ $t('property.specs') }}</th>
              <th class="table-header">{{ $t('property.location') }}</th>
              <th class="table-header">{{ $t('property.list.actions') }}</th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="property in paginatedProperties"
              :key="property.id"
              class="hover:bg-gray-50 transition-colors"
            >
              <!-- Property (Title + Code combined) -->
              <td class="table-cell">
                <div class="flex items-center">
                  <div class="h-10 w-10 flex-shrink-0">
                    <img
                      v-if="property.images && property.images.length > 0"
                      class="h-10 w-10 rounded-md object-cover"
                      :src="getPrimaryImage(property)?.url"
                      :alt="property.title"
                    />
                    <div
                      v-else
                      class="h-10 w-10 rounded-md bg-gray-200 flex items-center justify-center"
                    >
                      <BuildingOffice2Icon class="h-6 w-6 text-gray-400" />
                    </div>
                  </div>
                  <div class="ml-4">
                    <div class="flex items-center gap-2">
                      <router-link
                        :to="{ name: 'properties-detail', params: { id: property.id } }"
                        class="text-sm font-medium text-gray-900 hover:text-primary-600"
                      >
                        {{ property.title }}
                      </router-link>
                      <PropertyCodeDisplay
                        v-if="property.propertyCode"
                        :code="property.propertyCode"
                        size="xs"
                        variant="badge"
                        :show-icon="false"
                        :show-q-r="false"
                        @copied="handleCodeCopied"
                      />
                    </div>
                    <div class="text-sm text-gray-500 truncate max-w-xs">
                      {{ [property.neighborhood, property.district, property.city].filter(Boolean).join(', ') }}
                    </div>
                  </div>
                </div>
              </td>

              <!-- Type -->
              <td class="table-cell">
                <span :class="propertyTypeClasses(property.type)" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium">
                  {{ $t(`property.type.${property.type}`) }}
                </span>
              </td>

              <!-- Status -->
              <td class="table-cell">
                <PropertyStatusBadge :status="property.status" />
              </td>

              <!-- Price -->
              <td class="table-cell">
                <div class="text-sm font-medium text-gray-900">
                  {{ formatCurrency(property.price) }}
                </div>
              </td>

              <!-- Specs -->
              <td class="table-cell">
                <div class="text-sm text-gray-900">
                  {{ property.area }} m²
                </div>
                <div class="text-sm text-gray-500">
                  {{ property.bedrooms }}br • {{ property.bathrooms }}ba
                </div>
              </td>

              <!-- Location -->
              <td class="table-cell">
                <div class="text-sm text-gray-900">{{ property.city }}</div>
                <div class="text-sm text-gray-500">{{ property.region }}</div>
              </td>

              <!-- Actions -->
              <td class="table-cell">
                <router-link
                  :to="{ name: 'properties-detail', params: { id: property.id } }"
                  class="text-primary-600 hover:text-primary-900"
                  :title="$t('owner.propertiesTab.viewDetails')"
                >
                  <EyeIcon class="h-5 w-5" />
                </router-link>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="filteredProperties.length > pageSize" class="card p-4">
      <div class="flex items-center justify-between">
        <div class="text-sm text-gray-700">
          {{ $t('owner.propertiesTab.showing') }}
          <span class="font-medium">{{ startIndex + 1 }}</span>
          {{ $t('owner.propertiesTab.to') }}
          <span class="font-medium">{{ endIndex }}</span>
          {{ $t('owner.propertiesTab.of') }}
          <span class="font-medium">{{ filteredProperties.length }}</span>
          {{ $t('owner.propertiesTab.properties') }}
        </div>
        <div class="flex space-x-2">
          <button
            @click="previousPage"
            :disabled="currentPage === 1"
            :class="[
              'px-3 py-2 border rounded-md text-sm font-medium',
              currentPage === 1
                ? 'border-gray-200 text-gray-400 cursor-not-allowed'
                : 'border-gray-300 text-gray-700 hover:bg-gray-50'
            ]"
          >
            {{ $t('owner.propertiesTab.previous') }}
          </button>
          <button
            @click="nextPage"
            :disabled="currentPage >= totalPages"
            :class="[
              'px-3 py-2 border rounded-md text-sm font-medium',
              currentPage >= totalPages
                ? 'border-gray-200 text-gray-400 cursor-not-allowed'
                : 'border-gray-300 text-gray-700 hover:bg-gray-50'
            ]"
          >
            {{ $t('owner.propertiesTab.next') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Bars3Icon,
  Squares2X2Icon,
  PlusIcon,
  BuildingOffice2Icon,
  ExclamationTriangleIcon,
  EyeIcon
} from '@heroicons/vue/24/outline'
import OwnerPropertyStatistics from '../OwnerPropertyStatistics.vue'
import OwnerPropertyCard from '../OwnerPropertyCard.vue'
import PropertyFilters from '@/features/properties/components/PropertyFilters.vue'
import PropertyStatusBadge from '@/features/properties/components/PropertyStatusBadge.vue'
import PropertyCodeDisplay from '@/components/PropertyCodeDisplay.vue'
import { useOwnerStore } from '@/stores/owner'
import { propertyApi } from '@/services/propertyApi'
import type { Property } from '@/types/property'
import { getDefaultCurrency } from '@/utils/currency'

interface Props {
  ownerId: string
}

const props = defineProps<Props>()

const { t } = useI18n()
const ownerStore = useOwnerStore()

// Component state
const viewMode = ref<'list' | 'grid'>('grid')
const filters = ref({
  search: '',
  status: '',
  type: '',
  listingType: ''
})
function propertyTypeClasses(type: string): string {
  const map: Record<string, string> = {
    villa: 'bg-emerald-100 text-emerald-800',
    apartment: 'bg-purple-100 text-purple-800',
    residential: 'bg-blue-100 text-blue-800',
    building: 'bg-amber-100 text-amber-800',
    commercial: 'bg-rose-100 text-rose-800',
    concession: 'bg-teal-100 text-teal-800',
    house: 'bg-sky-100 text-sky-800',
    studio: 'bg-indigo-100 text-indigo-800',
    land: 'bg-lime-100 text-lime-800',
    office: 'bg-slate-100 text-slate-800',
    warehouse: 'bg-orange-100 text-orange-800',
    retail: 'bg-pink-100 text-pink-800',
    venue: 'bg-cyan-100 text-cyan-800',
  }
  return map[type] || 'bg-gray-100 text-gray-800'
}

const isLoading = ref(false)
const error = ref<string | null>(null)
const properties = ref<Property[]>([])
const currentPage = ref(1)
const pageSize = ref(12)
const hasLoadedOnce = ref(false)
const ownerStats = ref<any>(null)

// Load view preference from localStorage
onMounted(async () => {
  const savedViewMode = localStorage.getItem('ownerPropertiesViewMode')
  if (savedViewMode === 'list' || savedViewMode === 'grid') {
    viewMode.value = savedViewMode
  }
  // Load properties and stats in parallel
  await Promise.all([
    loadProperties(),
    loadOwnerStats()
  ])
})

// Load owner property statistics from backend API
async function loadOwnerStats() {
  try {
    ownerStats.value = await propertyApi.getOwnerPropertyStats(props.ownerId)
  } catch (err) {
    console.error('Failed to load owner stats:', err)
    // Stats are optional - don't fail if unavailable
  }
}

// Watch view mode changes and save to localStorage
watch(viewMode, (newValue) => {
  localStorage.setItem('ownerPropertiesViewMode', newValue)
})

// Computed properties
const filteredProperties = computed(() => {
  let result = [...properties.value]

  // Apply search filter
  if (filters.value.search) {
    const searchLower = filters.value.search.toLowerCase()
    result = result.filter(
      p =>
        matchesSearch(p.title, searchLower) ||
        matchesSearch(p.address, searchLower) ||
        matchesSearch(p.city, searchLower) ||
        matchesSearch(p.propertyCode, searchLower)
    )
  }

  // Apply status filter
  if (filters.value.status) {
    result = result.filter(p => p.status === filters.value.status)
  }

  // Apply type filter
  if (filters.value.type) {
    result = result.filter(p => p.type === filters.value.type)
  }

  // Apply listing type filter
  if (filters.value.listingType) {
    if (filters.value.listingType === 'sale') {
      result = result.filter(p => p.status === 'available' || p.status === 'sold')
    } else if (filters.value.listingType === 'rent') {
      result = result.filter(p => p.status === 'rented' || p.status === 'available')
    }
  }

  return result
})

const hasActiveFilters = computed(() => {
  return !!(
    filters.value.search ||
    filters.value.status ||
    filters.value.type ||
    filters.value.listingType
  )
})

const totalPages = computed(() => Math.ceil(filteredProperties.value.length / pageSize.value))

const startIndex = computed(() => (currentPage.value - 1) * pageSize.value)

const endIndex = computed(() =>
  Math.min(startIndex.value + pageSize.value, filteredProperties.value.length)
)

const paginatedProperties = computed(() => {
  return filteredProperties.value.slice(startIndex.value, endIndex.value)
})

// Methods
async function loadProperties() {
  // Prevent duplicate calls - skip if already loading or has loaded before
  if (isLoading.value || hasLoadedOnce.value) {
    return
  }

  isLoading.value = true
  error.value = null

  try {
    // Use property store to fetch properties filtered by owner
    const result = await ownerStore.fetchOwnerProperties(props.ownerId)

    if (result && Array.isArray(result)) {
      properties.value = result
      hasLoadedOnce.value = true
    } else {
      // Fallback to empty array if no properties found
      properties.value = []
      hasLoadedOnce.value = true
    }
  } catch (err: any) {
    error.value = err.message || t('owner.propertiesTab.loadError')
    console.error('Failed to load owner properties:', err)

    // Set empty array on error to show empty state
    properties.value = []
    hasLoadedOnce.value = true
  } finally {
    isLoading.value = false
  }
}

function handleFilterChange() {
  // Reset to first page when filters change
  currentPage.value = 1
}

function clearFilters() {
  filters.value = {
    search: '',
    status: '',
    type: '',
    listingType: ''
  }
  currentPage.value = 1
}

function previousPage() {
  if (currentPage.value > 1) {
    currentPage.value--
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

function nextPage() {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

function getPrimaryImage(property: Property) {
  if (!property.images || property.images.length === 0) return null
  return property.images.find(img => img.isPrimary) || property.images[0]
}

function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

function handleCodeCopied(code: string) {
  // Could show a toast notification here
  console.log('Property code copied:', code)
}

</script>

<style scoped>
.table-header {
  @apply px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider;
}

.table-cell {
  @apply px-6 py-4 whitespace-nowrap;
}
</style>
