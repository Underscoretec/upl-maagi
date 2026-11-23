<template>
  <SmartRoleWrapper
    component="section"
    :adaptive-classes="true"
    :adaptive-props="true"
    performance-mode="optimized"
    :requires-ui-profiles="['AGENCY_DASHBOARD']"
  >
    <SmartSection
      variant="panel"
      size="xl"
      :loading="isLoading"
      :error="error"
      :performance-metrics="performanceMetrics"
      @retry="handleRetry"
    >
      <template #header>
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 bg-green-100 rounded-lg">
              <BuildingOfficeIcon class="h-6 w-6 text-green-600" />
            </div>
            <div>
              <h2 class="text-xl font-semibold text-gray-900">
                {{ t('properties.title') }}
              </h2>
              <p class="text-sm text-gray-500">
                {{ t('properties.subtitle') }}
              </p>
            </div>
          </div>

          <div class="flex items-center space-x-3">
            <!-- Quick Stats -->
            <div class="hidden md:flex space-x-4 mr-4">
              <div class="text-center">
                <div class="text-lg font-semibold text-gray-900">{{ stats.total }}</div>
                <div class="text-xs text-gray-500">{{ t('properties.stats.total') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-blue-600">{{ stats.available }}</div>
                <div class="text-xs text-gray-500">{{ t('properties.stats.available') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-green-600">{{ stats.rented }}</div>
                <div class="text-xs text-gray-500">{{ t('properties.stats.rented') }}</div>
              </div>
              <div class="text-center">
                <div class="text-lg font-semibold text-purple-600">{{ stats.sold }}</div>
                <div class="text-xs text-gray-500">{{ t('properties.stats.sold') }}</div>
              </div>
            </div>

            <!-- Action Buttons -->
            <button
              @click="showCreatePropertyModal = true"
              class="btn btn-primary flex items-center space-x-2"
            >
              <PlusIcon class="h-4 w-4" />
              <span>{{ t('properties.actions.createProperty') }}</span>
            </button>

            <button
              @click="toggleViewMode"
              class="btn btn-outline flex items-center space-x-2"
            >
              <component :is="viewMode === 'grid' ? ListBulletIcon : Squares2X2Icon" class="h-4 w-4" />
              <span>{{ t('properties.actions.toggleView') }}</span>
            </button>
          </div>
        </div>
      </template>

      <!-- Search and Filters -->
      <div class="mb-6 space-y-4">
        <div class="flex flex-col lg:flex-row lg:items-center lg:justify-between space-y-4 lg:space-y-0">
          <!-- Search -->
          <div class="flex-1 max-w-md">
            <div class="relative">
              <MagnifyingGlassIcon class="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-gray-400" />
              <input
                v-model="searchQuery"
                type="text"
                :placeholder="t('properties.search.placeholder')"
                class="pl-10 pr-4 py-2 w-full border border-gray-300 rounded-lg focus:ring-2 focus:ring-green-500 focus:border-green-500"
                @input="debouncedSearch"
              />
            </div>
          </div>

          <!-- Filters -->
          <div class="flex flex-wrap items-center space-x-3">
            <select
              v-model="filters.type"
              class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-green-500 focus:border-green-500"
              @change="applyFilters"
            >
              <option value="">{{ t('properties.filters.allTypes') }}</option>
              <option value="apartment">{{ t('properties.types.apartment') }}</option>
              <option value="house">{{ t('properties.types.house') }}</option>
              <option value="commercial">{{ t('properties.types.commercial') }}</option>
              <option value="office">{{ t('properties.types.office') }}</option>
              <option value="land">{{ t('properties.types.land') }}</option>
            </select>

            <select
              v-model="filters.status"
              class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-green-500 focus:border-green-500"
              @change="applyFilters"
            >
              <option value="">{{ t('properties.filters.allStatuses') }}</option>
              <option value="available">{{ t('properties.status.available') }}</option>
              <option value="rented">{{ t('properties.status.rented') }}</option>
              <option value="sold">{{ t('properties.status.sold') }}</option>
              <option value="maintenance">{{ t('properties.status.maintenance') }}</option>
              <option value="draft">{{ t('properties.status.draft') }}</option>
            </select>

            <div class="flex items-center space-x-2">
              <label for="priceRange" class="text-sm text-gray-700">{{ t('properties.filters.priceRange') }}</label>
              <select
                id="priceRange"
                v-model="priceRangeFilter"
                class="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-green-500 focus:border-green-500"
                @change="applyPriceFilter"
              >
                <option value="">{{ t('properties.filters.anyPrice') }}</option>
                <option value="0-500000">0 - 500k XOF</option>
                <option value="500000-1000000">500k - 1M XOF</option>
                <option value="1000000-2000000">1M - 2M XOF</option>
                <option value="2000000+">2M+ XOF</option>
              </select>
            </div>

            <!-- Quick Filter Tags -->
            <div class="flex space-x-2">
              <button
                @click="applyQuickFilter('recently_added')"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  quickFilters.recently_added
                    ? 'bg-green-100 text-green-800'
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                ]"
              >
                {{ t('properties.quickFilters.recentlyAdded') }}
              </button>

              <button
                @click="applyQuickFilter('needs_attention')"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  quickFilters.needs_attention
                    ? 'bg-orange-100 text-orange-800'
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                ]"
              >
                {{ t('properties.quickFilters.needsAttention') }}
              </button>

              <button
                @click="applyQuickFilter('vacant')"
                :class="[
                  'px-3 py-1 rounded-full text-xs font-medium transition-colors',
                  quickFilters.vacant
                    ? 'bg-blue-100 text-blue-800'
                    : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
                ]"
              >
                {{ t('properties.quickFilters.vacant') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Properties List -->
      <div v-if="viewMode === 'list'" class="space-y-4">
        <div
          v-for="property in paginatedProperties"
          :key="property.id"
          class="bg-white border border-gray-200 rounded-lg hover:shadow-md transition-shadow cursor-pointer"
          @click="selectProperty(property)"
        >
          <div class="p-6">
            <div class="flex items-start justify-between">
              <div class="flex items-start space-x-4 flex-1">
                <!-- Property Image -->
                <div class="flex-shrink-0">
                  <img
                    v-if="property.images?.[0]?.url"
                    :src="property.images[0].url"
                    :alt="property.title"
                    class="h-16 w-16 object-cover rounded-lg border border-gray-200"
                  />
                  <div
                    v-else
                    class="h-16 w-16 bg-gradient-to-br from-green-400 to-blue-500 rounded-lg flex items-center justify-center"
                  >
                    <BuildingOfficeIcon class="h-8 w-8 text-white" />
                  </div>
                </div>

                <!-- Property Info -->
                <div class="flex-1 min-w-0">
                  <div class="flex items-center space-x-2 mb-2">
                    <h3 class="text-lg font-medium text-gray-900 truncate">
                      {{ property.title }}
                    </h3>
                    <PropertyStatusBadge :status="property.status" />
                    <PropertyTypeBadge :type="property.type" />
                  </div>

                  <div class="flex items-center space-x-4 text-sm text-gray-500 mb-2">
                    <span class="flex items-center">
                      <MapPinIcon class="h-4 w-4 mr-1" />
                      {{ property.city }}, {{ property.region }}
                    </span>
                    <span class="flex items-center">
                      <HomeIcon class="h-4 w-4 mr-1" />
                      {{ property.bedrooms }}ch {{ property.bathrooms }}sdb
                    </span>
                    <span class="flex items-center">
                      <ScaleIcon class="h-4 w-4 mr-1" />
                      {{ property.area }}m²
                    </span>
                  </div>

                  <p class="text-sm text-gray-600 line-clamp-2">
                    {{ property.description }}
                  </p>
                </div>
              </div>

              <!-- Property Stats and Price -->
              <div class="ml-4 text-right">
                <div class="text-2xl font-bold text-gray-900 mb-1">
                  {{ formatCurrency(property.price) }}
                </div>
                <div class="text-sm text-gray-500 mb-3">
                  {{ property.currency }}
                </div>

                <!-- Rental/Sale Workflow Status -->
                <div v-if="property.status === 'available'" class="mb-3">
                  <WorkflowStatusIndicator
                    :property="property"
                    size="sm"
                  />
                </div>

                <!-- Quick Actions -->
                <div class="flex space-x-2">
                  <button
                    v-if="property.status === 'available'"
                    @click.stop="initiateRentalWorkflow(property)"
                    class="px-3 py-1 text-xs bg-blue-100 text-blue-700 rounded hover:bg-blue-200 transition-colors"
                  >
                    {{ t('properties.actions.rentOut') }}
                  </button>
                  <button
                    v-if="property.status === 'available'"
                    @click.stop="initiateSaleWorkflow(property)"
                    class="px-3 py-1 text-xs bg-green-100 text-green-700 rounded hover:bg-green-200 transition-colors"
                  >
                    {{ t('properties.actions.sellProperty') }}
                  </button>
                  <button
                    @click.stop="showPropertyMenu(property, $event)"
                    class="p-1 text-gray-400 hover:text-gray-600 rounded hover:bg-gray-100"
                  >
                    <EllipsisVerticalIcon class="h-4 w-4" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Grid View -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
        <div
          v-for="property in paginatedProperties"
          :key="property.id"
          class="bg-white border border-gray-200 rounded-lg hover:shadow-lg transition-all cursor-pointer overflow-hidden"
          @click="selectProperty(property)"
        >
          <!-- Property Image -->
          <div class="aspect-w-16 aspect-h-9 bg-gray-200">
            <img
              v-if="property.images?.[0]?.url"
              :src="property.images[0].url"
              :alt="property.title"
              class="w-full h-48 object-cover"
            />
            <div
              v-else
              class="w-full h-48 bg-gradient-to-br from-green-400 to-blue-500 flex items-center justify-center"
            >
              <BuildingOfficeIcon class="h-12 w-12 text-white" />
            </div>
          </div>

          <div class="p-4">
            <!-- Property Header -->
            <div class="flex items-center justify-between mb-2">
              <PropertyStatusBadge :status="property.status" size="sm" />
              <button
                @click.stop="showPropertyMenu(property, $event)"
                class="p-1 text-gray-400 hover:text-gray-600 rounded hover:bg-gray-100"
              >
                <EllipsisVerticalIcon class="h-4 w-4" />
              </button>
            </div>

            <!-- Property Title -->
            <h3 class="text-base font-medium text-gray-900 truncate mb-1">
              {{ property.title }}
            </h3>
            <div class="flex items-center text-sm text-gray-500 mb-2">
              <PropertyTypeBadge :type="property.type" size="xs" />
            </div>

            <!-- Property Details -->
            <div class="text-sm text-gray-600 mb-3">
              <div class="flex items-center mb-1">
                <MapPinIcon class="h-4 w-4 mr-1" />
                <span class="truncate">{{ property.city }}</span>
              </div>
              <div class="flex items-center justify-between">
                <span>{{ property.bedrooms }}ch {{ property.bathrooms }}sdb</span>
                <span>{{ property.area }}m²</span>
              </div>
            </div>

            <!-- Price -->
            <div class="text-lg font-bold text-gray-900 mb-3">
              {{ formatCurrency(property.price) }}
            </div>

            <!-- Workflow Actions -->
            <div v-if="property.status === 'available'" class="flex space-x-2 mb-2">
              <button
                @click.stop="initiateRentalWorkflow(property)"
                class="flex-1 px-2 py-1 text-xs bg-blue-100 text-blue-700 rounded hover:bg-blue-200 transition-colors"
              >
                {{ t('properties.actions.rent') }}
              </button>
              <button
                @click.stop="initiateSaleWorkflow(property)"
                class="flex-1 px-2 py-1 text-xs bg-green-100 text-green-700 rounded hover:bg-green-200 transition-colors"
              >
                {{ t('properties.actions.sell') }}
              </button>
            </div>

            <!-- Workflow Status -->
            <WorkflowStatusIndicator
              v-if="property.status !== 'draft'"
              :property="property"
              size="xs"
            />
          </div>
        </div>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="mt-8 flex justify-center">
        <nav class="flex items-center space-x-2">
          <button
            @click="goToPage(currentPage - 1)"
            :disabled="currentPage === 1"
            class="px-3 py-2 text-sm font-medium text-gray-500 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ t('common.previous') }}
          </button>

          <template v-for="page in visiblePages" :key="page">
            <button
              v-if="page !== '...'"
              @click="goToPage(page)"
              :class="[
                'px-3 py-2 text-sm font-medium rounded-md',
                currentPage === page
                  ? 'bg-green-600 text-white'
                  : 'text-gray-500 bg-white border border-gray-300 hover:bg-gray-50'
              ]"
            >
              {{ page }}
            </button>
            <span v-else class="px-3 py-2 text-sm font-medium text-gray-500">...</span>
          </template>

          <button
            @click="goToPage(currentPage + 1)"
            :disabled="currentPage === totalPages"
            class="px-3 py-2 text-sm font-medium text-gray-500 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ t('common.next') }}
          </button>
        </nav>
      </div>

      <!-- Empty State -->
      <div v-if="!isLoading && paginatedProperties.length === 0" class="text-center py-12">
        <BuildingOfficeIcon class="mx-auto h-12 w-12 text-gray-400 mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">
          {{ t('properties.emptyState.title') }}
        </h3>
        <p class="text-gray-500 mb-4">
          {{ t('properties.emptyState.description') }}
        </p>
        <button
          @click="showCreatePropertyModal = true"
          class="btn btn-primary"
        >
          {{ t('properties.actions.createFirstProperty') }}
        </button>
      </div>

      <!-- Performance Footer -->
      <template #footer>
        <div class="flex justify-between items-center text-xs text-gray-500">
          <div>
            {{ t('common.showing') }} {{ startIndex + 1 }} - {{ endIndex }} {{ t('common.of') }} {{ totalProperties }} {{ t('properties.properties') }}
          </div>
          <div v-if="performanceMetrics?.renderTime">
            {{ t('common.renderTime') }}: {{ performanceMetrics.renderTime }}ms
          </div>
        </div>
      </template>
    </SmartSection>

    <!-- Modals -->
    <CreatePropertyModal
      v-if="showCreatePropertyModal"
      @close="showCreatePropertyModal = false"
      @created="handlePropertyCreated"
    />

    <PropertyDetailsModal
      v-if="selectedProperty"
      :property="selectedProperty"
      @close="selectedProperty = null"
      @updated="handlePropertyUpdated"
    />

    <RentalWorkflowModal
      v-if="showRentalWorkflow"
      :property="workflowProperty"
      @close="showRentalWorkflow = false"
      @initiated="handleRentalInitiated"
    />

    <SaleWorkflowModal
      v-if="showSaleWorkflow"
      :property="workflowProperty"
      @close="showSaleWorkflow = false"
      @initiated="handleSaleInitiated"
    />

    <!-- Context Menu -->
    <PropertyContextMenu
      v-if="contextMenu.show"
      :property="contextMenu.property"
      :position="contextMenu.position"
      @close="contextMenu.show = false"
      @action="handleContextAction"
    />
  </SmartRoleWrapper>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { debounce } from 'lodash-es'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { getDefaultCurrency } from '@/utils/currency'
import { propertyApi } from '@/services/propertyApi'
import type { Property, PropertyFilters } from '@/types/property'

// Icons
import {
  BuildingOfficeIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ListBulletIcon,
  Squares2X2Icon,
  MapPinIcon,
  HomeIcon,
  ScaleIcon,
  EllipsisVerticalIcon
} from '@heroicons/vue/24/outline'

// Components
import SmartRoleWrapper from '../SmartRoleWrapper.vue'
import SmartSection from '../SmartSection.vue'
import PropertyStatusBadge from './components/PropertyStatusBadge.vue'
import PropertyTypeBadge from './components/PropertyTypeBadge.vue'
import WorkflowStatusIndicator from './components/WorkflowStatusIndicator.vue'
import CreatePropertyModal from './modals/CreatePropertyModal.vue'
import PropertyDetailsModal from './modals/PropertyDetailsModal.vue'
import RentalWorkflowModal from './modals/RentalWorkflowModal.vue'
import SaleWorkflowModal from './modals/SaleWorkflowModal.vue'
import PropertyContextMenu from './components/PropertyContextMenu.vue'

// Composables
const { t } = useRoleAwareI18n()

// State
const isLoading = ref(false)
const error = ref<string | null>(null)
const properties = ref<Property[]>([])
const selectedProperty = ref<Property | null>(null)
const workflowProperty = ref<Property | null>(null)
const showCreatePropertyModal = ref(false)
const showRentalWorkflow = ref(false)
const showSaleWorkflow = ref(false)
const viewMode = ref<'list' | 'grid'>('list')
const searchQuery = ref('')
const currentPage = ref(1)
const itemsPerPage = 20
const priceRangeFilter = ref('')

// Context menu
const contextMenu = reactive({
  show: false,
  property: null as Property | null,
  position: { x: 0, y: 0 }
})

// Filters
const filters = reactive<PropertyFilters>({
  type: '',
  status: '',
  city: '',
  minPrice: undefined,
  maxPrice: undefined,
  search: ''
})

const quickFilters = reactive({
  recently_added: false,
  needs_attention: false,
  vacant: false
})

// Performance tracking
const performanceMetrics = ref({
  renderTime: 0,
  apiTime: 0,
  cacheHits: 0
})

// Computed properties
const filteredProperties = computed(() => {
  let result = properties.value

  // Apply search
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(property =>
      property.title.toLowerCase().includes(query) ||
      property.description.toLowerCase().includes(query) ||
      property.city.toLowerCase().includes(query) ||
      property.address.toLowerCase().includes(query)
    )
  }

  // Apply filters
  if (filters.type) {
    result = result.filter(property => property.type === filters.type)
  }
  if (filters.status) {
    result = result.filter(property => property.status === filters.status)
  }
  if (filters.minPrice !== undefined) {
    result = result.filter(property => property.price >= filters.minPrice!)
  }
  if (filters.maxPrice !== undefined) {
    result = result.filter(property => property.price <= filters.maxPrice!)
  }

  // Apply quick filters
  if (quickFilters.recently_added) {
    const oneWeekAgo = new Date()
    oneWeekAgo.setDate(oneWeekAgo.getDate() - 7)
    result = result.filter(property => new Date(property.createdAt) >= oneWeekAgo)
  }
  if (quickFilters.needs_attention) {
    result = result.filter(property => property.status === 'maintenance' || property.status === 'draft')
  }
  if (quickFilters.vacant) {
    result = result.filter(property => property.status === 'available')
  }

  return result
})

const totalProperties = computed(() => filteredProperties.value.length)
const totalPages = computed(() => Math.ceil(totalProperties.value / itemsPerPage))

const paginatedProperties = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return filteredProperties.value.slice(start, end)
})

const startIndex = computed(() => (currentPage.value - 1) * itemsPerPage)
const endIndex = computed(() => Math.min(startIndex.value + itemsPerPage, totalProperties.value))

const visiblePages = computed(() => {
  const total = totalPages.value
  const current = currentPage.value
  const delta = 2

  const range = []
  const rangeWithDots = []

  for (let i = Math.max(2, current - delta); i <= Math.min(total - 1, current + delta); i++) {
    range.push(i)
  }

  if (current - delta > 2) {
    rangeWithDots.push(1, '...')
  } else {
    rangeWithDots.push(1)
  }

  rangeWithDots.push(...range)

  if (current + delta < total - 1) {
    rangeWithDots.push('...', total)
  } else {
    rangeWithDots.push(total)
  }

  return rangeWithDots.filter((item, index, arr) => arr.indexOf(item) === index)
})

const stats = computed(() => {
  return {
    total: properties.value.length,
    available: properties.value.filter(p => p.status === 'available').length,
    rented: properties.value.filter(p => p.status === 'rented').length,
    sold: properties.value.filter(p => p.status === 'sold').length
  }
})

// Methods
const loadProperties = async () => {
  const startTime = performance.now()
  isLoading.value = true
  error.value = null

  try {
    const response = await propertyApi.getProperties(filters)
    properties.value = response.properties
    performanceMetrics.value.apiTime = performance.now() - startTime
  } catch (err) {
    error.value = t('properties.errors.loadFailed')
    console.error('Failed to load properties:', err)
  } finally {
    isLoading.value = false
    performanceMetrics.value.renderTime = performance.now() - startTime
  }
}

const debouncedSearch = debounce(() => {
  currentPage.value = 1
}, 300)

const applyFilters = () => {
  currentPage.value = 1
  loadProperties()
}

const applyPriceFilter = () => {
  if (priceRangeFilter.value) {
    if (priceRangeFilter.value === '2000000+') {
      filters.minPrice = 2000000
      filters.maxPrice = undefined
    } else {
      const [min, max] = priceRangeFilter.value.split('-').map(Number)
      filters.minPrice = min
      filters.maxPrice = max
    }
  } else {
    filters.minPrice = undefined
    filters.maxPrice = undefined
  }
  currentPage.value = 1
}

const applyQuickFilter = (filterType: keyof typeof quickFilters) => {
  quickFilters[filterType] = !quickFilters[filterType]
  currentPage.value = 1
}

const toggleViewMode = () => {
  viewMode.value = viewMode.value === 'list' ? 'grid' : 'list'
}

const selectProperty = (property: Property) => {
  selectedProperty.value = property
}

const initiateRentalWorkflow = (property: Property) => {
  workflowProperty.value = property
  showRentalWorkflow.value = true
}

const initiateSaleWorkflow = (property: Property) => {
  workflowProperty.value = property
  showSaleWorkflow.value = true
}

const showPropertyMenu = (property: Property, event: MouseEvent) => {
  contextMenu.property = property
  contextMenu.position = { x: event.clientX, y: event.clientY }
  contextMenu.show = true
}

const handleContextAction = (action: string) => {
  const property = contextMenu.property
  if (!property) return

  switch (action) {
    case 'view':
      selectProperty(property)
      break
    case 'edit':
      selectedProperty.value = property
      break
    case 'rent':
      initiateRentalWorkflow(property)
      break
    case 'sell':
      initiateSaleWorkflow(property)
      break
    case 'maintenance':
      // Navigate to maintenance section
      console.log('Schedule maintenance for property:', property.id)
      break
  }

  contextMenu.show = false
}

const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
  }
}

const handleRetry = () => {
  loadProperties()
}

const handlePropertyCreated = (newProperty: Property) => {
  properties.value.unshift(newProperty)
  showCreatePropertyModal.value = false
}

const handlePropertyUpdated = (updatedProperty: Property) => {
  const index = properties.value.findIndex(p => p.id === updatedProperty.id)
  if (index !== -1) {
    properties.value[index] = updatedProperty
  }
}

const handleRentalInitiated = (propertyId: string) => {
  const property = properties.value.find(p => p.id === propertyId)
  if (property) {
    property.status = 'pending'
    // Additional rental workflow logic
  }
  showRentalWorkflow.value = false
}

const handleSaleInitiated = (propertyId: string) => {
  const property = properties.value.find(p => p.id === propertyId)
  if (property) {
    property.status = 'pending'
    // Additional sale workflow logic
  }
  showSaleWorkflow.value = false
}

// Utility functions
const formatCurrency = (amount: number): string => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount)
}

// Watchers
watch(searchQuery, debouncedSearch)

// Lifecycle
onMounted(() => {
  loadProperties()
})
</script>

<style scoped>
.btn {
  @apply px-4 py-2 rounded-lg font-medium transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2;
}

.btn-primary {
  @apply bg-green-600 text-white hover:bg-green-700 focus:ring-green-500;
}

.btn-outline {
  @apply border border-gray-300 text-gray-700 bg-white hover:bg-gray-50 focus:ring-green-500;
}

.line-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
