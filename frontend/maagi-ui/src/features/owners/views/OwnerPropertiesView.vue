<template>
  <div class="p-6">
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('owner.properties.title') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('owner.properties.description') }}
      </p>
    </div>

    <!-- Search and Filters -->
    <div class="card p-6 mb-6">
      <div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
        <!-- Search -->
        <div class="flex-1 min-w-0">
          <div class="relative">
            <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
              <MagnifyingGlassIcon class="h-5 w-5 text-gray-400" />
            </div>
            <input
              v-model="searchQuery"
              type="text"
              class="block w-full pl-10 pr-3 py-2 border border-gray-300 rounded-md leading-5 bg-white placeholder-gray-500 focus:outline-none focus:placeholder-gray-400 focus:ring-1 focus:ring-primary-500 focus:border-primary-500 text-sm"
              :placeholder="$t('owner.properties.searchPlaceholder')"
              @input="handleSearch"
            />
          </div>
        </div>

        <!-- Filter Toggle -->
        <button
          type="button"
          @click="showFilters = !showFilters"
          class="btn-outline"
        >
          <FunnelIcon class="h-5 w-5 mr-2" />
          {{ $t('owner.properties.filter') }}
          <span v-if="activeFiltersCount > 0" class="ml-2 bg-primary-600 text-white rounded-full px-2 py-1 text-xs">
            {{ activeFiltersCount }}
          </span>
        </button>

        <!-- Refresh Button -->
        <button
          type="button"
          @click="refreshProperties"
          class="btn-outline"
          :disabled="propertiesLoading"
        >
          <ArrowPathIcon class="h-5 w-5 mr-2" :class="{ 'animate-spin': propertiesLoading }" />
          {{ $t('owner.properties.refresh') }}
        </button>
      </div>

      <!-- Advanced Filters -->
      <div v-show="showFilters" class="mt-6 border-t border-gray-200 pt-6">
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <!-- Property Type -->
          <div>
            <label class="label">{{ $t('owner.properties.propertyType') }}</label>
            <select
              v-model="filters.property_type"
              @change="applyFilters"
              class="input"
            >
              <option value="">{{ $t('owner.properties.allTypes') }}</option>
              <option value="residential">{{ $t('property.type.residential') }}</option>
              <option value="apartment">{{ $t('property.type.apartment') }}</option>
              <option value="house">{{ $t('property.type.house') }}</option>
              <option value="villa">{{ $t('property.type.villa') }}</option>
              <option value="studio">{{ $t('property.type.studio') }}</option>
              <option value="building">{{ $t('property.type.building') }}</option>
              <option value="concession">{{ $t('property.type.concession') }}</option>
              <option value="commercial">{{ $t('property.type.commercial') }}</option>
              <option value="land">{{ $t('property.type.land') }}</option>
              <option value="office">{{ $t('property.type.office') }}</option>
              <option value="warehouse">{{ $t('property.type.warehouse') }}</option>
              <option value="retail">{{ $t('property.type.retail') }}</option>
              <option value="venue">{{ $t('property.type.venue') }}</option>
            </select>
          </div>

          <!-- Status -->
          <div>
            <label class="label">{{ $t('owner.properties.status') }}</label>
            <select
              v-model="filters.status"
              @change="applyFilters"
              class="input"
            >
              <option value="">{{ $t('owner.properties.allStatuses') }}</option>
              <option value="available">{{ $t('property.status.available') }}</option>
              <option value="rented">{{ $t('property.status.rented') }}</option>
              <option value="maintenance">{{ $t('property.status.maintenance') }}</option>
            </select>
          </div>

          <!-- City -->
          <div>
            <label class="label">{{ $t('owner.properties.city') }}</label>
            <input
              v-model="filters.city"
              type="text"
              class="input"
              :placeholder="$t('owner.properties.enterCityName')"
              @input="debounceApplyFilters"
            />
          </div>

          <!-- Clear Filters -->
          <div class="flex items-end">
            <button
              type="button"
              @click="clearFilters"
              class="btn-outline w-full"
            >
              {{ $t('owner.properties.clearFilters') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Properties Grid -->
    <div class="card overflow-hidden">
      <!-- Header -->
      <div class="px-6 py-4 border-b border-gray-200 bg-gray-50">
        <div class="flex items-center justify-between">
          <h3 class="text-lg font-medium text-gray-900">
            {{ $t('owner.properties.myProperties') }}
            <span v-if="activeProperties.length > 0" class="text-sm font-normal text-gray-500">
              ({{ filteredProperties.length }}{{ filteredProperties.length !== activeProperties.length ? ' / ' + activeProperties.length : '' }} {{ $t('owner.properties.total') }})
            </span>
          </h3>

          <!-- View Toggle -->
          <div class="flex items-center space-x-2">
            <button
              @click="viewMode = 'table'"
              :class="['p-2 rounded-md', viewMode === 'table' ? 'bg-primary-100 text-primary-600' : 'text-gray-400 hover:text-gray-600']"
            >
              <Bars3Icon class="h-5 w-5" />
            </button>
            <button
              @click="viewMode = 'grid'"
              :class="['p-2 rounded-md', viewMode === 'grid' ? 'bg-primary-100 text-primary-600' : 'text-gray-400 hover:text-gray-600']"
            >
              <Squares2X2Icon class="h-5 w-5" />
            </button>
          </div>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="propertiesLoading" class="p-8 text-center">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto"></div>
        <p class="mt-2 text-sm text-gray-500">{{ $t('owner.properties.loading') }}</p>
      </div>

      <!-- Error State -->
      <div v-else-if="propertiesError" class="p-8 text-center">
        <ExclamationCircleIcon class="mx-auto h-12 w-12 text-red-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('owner.properties.errorTitle') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ propertiesError }}</p>
        <div class="mt-6">
          <button @click="refreshProperties" class="btn-primary">
            <ArrowPathIcon class="h-5 w-5 mr-2" />
            {{ $t('owner.properties.retry') }}
          </button>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="!filteredProperties || filteredProperties.length === 0" class="p-8 text-center">
        <BuildingOfficeIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('owner.properties.noPropertiesFound') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('owner.properties.noPropertiesDescription') }}</p>
      </div>

      <!-- Table View -->
      <div v-else-if="viewMode === 'table'" class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="table-header">{{ $t('owner.properties.property') }}</th>
              <th class="table-header">{{ $t('owner.properties.type') }}</th>
              <th class="table-header">{{ $t('owner.properties.status') }}</th>
              <th class="table-header">{{ $t('owner.properties.unitsColumn') }}</th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="property in filteredProperties"
              :key="property.property_id"
              class="hover:bg-gray-50 transition-colors cursor-pointer"
              @click="router.push({ name: 'owner-portal-property-detail', params: { id: property.property_id } })"
            >
              <!-- Property (name + location + code — matching agency view) -->
              <td class="table-cell">
                <div class="flex items-center">
                  <div class="h-10 w-10 flex-shrink-0">
                    <img
                      v-if="property.image_url"
                      class="h-10 w-10 rounded-md object-cover"
                      :src="property.image_url"
                      :alt="property.title"
                    />
                    <div
                      v-else
                      class="h-10 w-10 rounded-md bg-gray-200 flex items-center justify-center"
                    >
                      <BuildingOfficeIcon class="h-6 w-6 text-gray-400" />
                    </div>
                  </div>
                  <div class="ml-4">
                    <div class="flex items-center gap-2">
                      <span class="text-sm font-medium text-gray-900">
                        {{ property.title }}
                      </span>
                      <PropertyCodeDisplay
                        v-if="property.property_code"
                        :code="property.property_code"
                        size="xs"
                        variant="badge"
                        :show-q-r="false"
                        @click.stop
                      />
                    </div>
                    <div class="text-sm text-gray-500">
                      {{ [property.address?.neighborhood, property.address?.city].filter(Boolean).join(', ') }}
                    </div>
                  </div>
                </div>
              </td>

              <!-- Type -->
              <td class="table-cell">
                <span :class="propertyTypeClasses(property.property_type)" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium">
                  {{ $t(`properties.types.${property.property_type}`, property.property_type) }}
                </span>
              </td>

              <!-- Status -->
              <td class="table-cell">
                <PropertyStatusBadge :status="property.status" />
              </td>

              <!-- Units / Ownership -->
              <td class="table-cell">
                <div class="text-sm font-medium text-gray-900">
                  {{ property.total_units || 1 }} {{ $t('owner.properties.units') }}
                </div>
                <div v-if="property.ownership_percentage && property.ownership_percentage < 100" class="text-xs text-gray-500">
                  {{ property.ownership_percentage }}% {{ $t('owner.properties.ownership') }}
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Grid View -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 p-6">
        <div
          v-for="property in filteredProperties"
          :key="property.property_id"
          class="card overflow-hidden hover:shadow-lg transition-shadow cursor-pointer"
          @click="router.push({ name: 'owner-portal-property-detail', params: { id: property.property_id } })"
        >
          <!-- Property Image -->
          <div class="h-48 bg-gray-200 relative">
            <img
              v-if="property.image_url"
              :src="property.image_url"
              :alt="property.title"
              class="w-full h-full object-cover"
            />
            <div v-else class="w-full h-full flex items-center justify-center">
              <BuildingOfficeIcon class="h-16 w-16 text-gray-400" />
            </div>

            <!-- Status Badge -->
            <div class="absolute top-3 right-3">
              <PropertyStatusBadge :status="property.status" />
            </div>
          </div>

          <!-- Property Details -->
          <div class="p-5">
            <div class="flex items-start justify-between mb-2">
              <div>
                <h3 class="text-lg font-semibold text-gray-900 mb-1">
                  {{ property.title }}
                </h3>
                <p v-if="property.property_code" class="text-sm text-gray-500">
                  {{ property.property_code }}
                </p>
              </div>
              <span :class="propertyTypeClasses(property.property_type)" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium">
                {{ $t(`properties.types.${property.property_type}`, property.property_type) }}
              </span>
            </div>

            <p v-if="property.description" class="text-sm text-gray-600 mb-4 line-clamp-2">
              {{ property.description }}
            </p>

            <div class="space-y-2 mb-4">
              <div class="flex items-center text-sm text-gray-500">
                <MapPinIcon class="h-4 w-4 mr-2" />
                {{ property.address.street }}, {{ property.address.city }}
              </div>
              <div v-if="property.bedrooms || property.bathrooms || property.area" class="flex items-center text-sm text-gray-500">
                <HomeIcon class="h-4 w-4 mr-2" />
                <span v-if="property.bedrooms">{{ property.bedrooms }} bd</span>
                <span v-if="property.bathrooms">{{ property.bedrooms ? ' • ' : '' }}{{ property.bathrooms }} ba</span>
                <span v-if="property.area">{{ (property.bedrooms || property.bathrooms) ? ' • ' : '' }}{{ property.area }} m²</span>
              </div>
            </div>

            <div class="flex items-center justify-between pt-4 border-t border-gray-200">
              <div>
                <p class="text-sm font-medium text-gray-900">{{ property.total_units || 1 }} {{ $t('owner.properties.units') }}</p>
                <p class="text-xs text-gray-500">{{ getOccupancyLabel(property) }}</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Pagination -->
      <div v-if="filteredProperties && filteredProperties.length > 0 && totalPages > 1" class="px-6 py-4 border-t border-gray-200 bg-gray-50">
        <div class="flex items-center justify-between">
          <div class="text-sm text-gray-500">
            {{ $t('owner.properties.showing') }} {{ ((currentPage - 1) * pageSize) + 1 }} - {{ Math.min(currentPage * pageSize, totalProperties) }} {{ $t('owner.properties.of') }} {{ totalProperties }}
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="goToPage(currentPage - 1)"
              :disabled="currentPage === 1"
              class="btn-outline disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ $t('owner.properties.previous') }}
            </button>
            <button
              @click="goToPage(currentPage + 1)"
              :disabled="currentPage >= totalPages"
              class="btn-outline disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ $t('owner.properties.next') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  MagnifyingGlassIcon,
  FunnelIcon,
  ArrowPathIcon,
  BuildingOfficeIcon,
  Bars3Icon,
  Squares2X2Icon,
  ExclamationCircleIcon,
  MapPinIcon,
  HomeIcon,
} from '@heroicons/vue/24/outline'
import { useOwnerPortal } from '@/composables/useOwnerPortal'
import PropertyCodeDisplay from '@/components/PropertyCodeDisplay.vue'
import PropertyStatusBadge from '@/features/properties/components/PropertyStatusBadge.vue'
import type { PropertyFilters } from '@/types/ownerPortal'

const { t } = useI18n()
const router = useRouter()
const {
  properties,
  propertiesLoading,
  propertiesError,
  fetchProperties,
  formatMoney
} = useOwnerPortal()

// Component state
const searchQuery = ref('')
const showFilters = ref(false)
const viewMode = ref<'table' | 'grid'>('table')
const currentPage = ref(1)
const pageSize = ref(12)
const totalProperties = ref(0)
const totalPages = computed(() => Math.ceil(totalProperties.value / pageSize.value))

// Filter state
const filters = ref<PropertyFilters>({
  property_type: undefined,
  status: undefined,
  city: undefined,
  search: undefined,
  page: 1,
  limit: pageSize.value
})

// Property type color classes (matching agency view)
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

// Build location display string (estate/neighborhood, city)
function propertyLocation(property: any): { primary: string; secondary: string } {
  const parts = [
    property.address?.estate,
    property.address?.neighborhood,
    property.address?.district
  ].filter(Boolean)
  const primary = parts.length > 0 ? parts.join(', ') : property.address?.city || ''
  const secondary = parts.length > 0 ? property.address?.city || '' : property.address?.region || ''
  return { primary, secondary }
}

// All non-terminated properties (base set)
const activeProperties = computed(() => {
  const all = properties.value as any[]
  if (!all) return []
  return all.filter((p: any) => p.status !== 'terminated')
})

// Client-side filtered properties (search + type + status + city)
const filteredProperties = computed(() => {
  let result = activeProperties.value

  const q = searchQuery.value.trim().toLowerCase()
  if (q) {
    result = result.filter((p: any) =>
      (p.title || '').toLowerCase().includes(q) ||
      (p.property_type || '').toLowerCase().includes(q) ||
      (p.status || '').toLowerCase().includes(q) ||
      (p.address?.city || '').toLowerCase().includes(q) ||
      (p.address?.street || '').toLowerCase().includes(q) ||
      (p.property_code || '').toLowerCase().includes(q)
    )
  }

  if (filters.value.property_type) {
    result = result.filter((p: any) => p.property_type === filters.value.property_type)
  }
  if (filters.value.status) {
    result = result.filter((p: any) => p.status === filters.value.status)
  }
  if (filters.value.city) {
    const cityQ = filters.value.city.toLowerCase()
    result = result.filter((p: any) => (p.address?.city || '').toLowerCase().includes(cityQ))
  }

  return result
})

// Computed
const activeFiltersCount = computed(() => {
  let count = 0
  if (filters.value.property_type) count++
  if (filters.value.status) count++
  if (filters.value.city) count++
  if (searchQuery.value) count++
  return count
})

// Methods
function handleSearch() {
  // Client-side filtering is reactive via filteredProperties computed — no API call needed
}

function applyFilters() {
  currentPage.value = 1
}

let filterTimeout: ReturnType<typeof setTimeout> | null = null

function debounceApplyFilters() {
  if (filterTimeout) {
    clearTimeout(filterTimeout)
  }

  filterTimeout = setTimeout(() => {
    applyFilters()
  }, 500)
}

function clearFilters() {
  filters.value = {
    property_type: undefined,
    status: undefined,
    city: undefined,
    search: undefined,
    page: 1,
    limit: pageSize.value
  }
  searchQuery.value = ''
  currentPage.value = 1
  loadProperties()
}

async function loadProperties() {
  try {
    // Fetch all properties (client-side filtering handles search/type/status/city)
    const response = await fetchProperties({ page: 1, limit: 100 })
    totalProperties.value = response.total
  } catch (error) {
    console.error('Failed to load properties:', error)
  }
}

function refreshProperties() {
  loadProperties()
}

function goToPage(page: number) {
  if (page < 1 || page > totalPages.value) return
  currentPage.value = page
  filters.value.page = page
  loadProperties()
}

// Lifecycle
onMounted(() => {
  loadProperties()
})
</script>

<style scoped>
.table-header {
  @apply px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider;
}

.table-cell {
  @apply px-6 py-4 whitespace-nowrap;
}

.line-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
