<template>
  <div class="space-y-6">
    <!-- Search and Filters -->
    <div class="card p-6">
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
              class="block w-full pl-10 pr-8 py-2 border border-gray-300 rounded-md leading-5 bg-white placeholder-gray-500 focus:outline-none focus:placeholder-gray-400 focus:ring-1 focus:ring-primary-500 focus:border-primary-500 text-sm"
              :placeholder="$t('property.list.searchPlaceholder')"
              @input="handleSearch"
            />
            <button
              v-if="searchQuery"
              type="button"
              @click="clearSearch"
              class="absolute inset-y-0 right-0 pr-3 flex items-center text-gray-400 hover:text-gray-600"
            >
              <XMarkIcon class="h-4 w-4" />
            </button>
          </div>
        </div>

        <!-- Filter Toggle -->
        <button
          type="button"
          @click="showFilters = !showFilters"
          class="btn-outline"
        >
          <FunnelIcon class="h-5 w-5 mr-2" />
          {{ $t('property.list.filter') }}
          <span v-if="activeFiltersCount > 0" class="ml-2 bg-primary-600 text-white rounded-full px-2 py-1 text-xs">
            {{ activeFiltersCount }}
          </span>
        </button>

        <!-- Actions -->
        <div class="flex items-center space-x-3">
          <button
            type="button"
            @click="refreshProperties"
            class="btn-outline"
            :disabled="propertyStore.isLoading"
          >
            <ArrowPathIcon class="h-5 w-5 mr-2" :class="{ 'animate-spin': propertyStore.isLoading }" />
            {{ $t('property.list.refresh') }}
          </button>

          <button
            type="button"
            @click="handleExportAll"
            class="btn-outline"
            :disabled="exportingAll"
          >
            <ArrowDownTrayIcon class="h-5 w-5 mr-2" :class="{ 'animate-pulse': exportingAll }" />
            {{ $t('property.list.exportAll') }}
          </button>

          <router-link
            :to="{ name: 'properties-create' }"
            class="btn-primary"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            {{ $t('property.list.addProperty') }}
          </router-link>
        </div>
      </div>

      <!-- Advanced Filters -->
      <div v-show="showFilters" class="mt-6 border-t border-gray-200 pt-6">
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
          <!-- Property Type -->
          <div>
            <label class="label">{{ $t('property.list.propertyType') }}</label>
            <select
              v-model="filters.type"
              @change="handleFilterChange"
              class="input"
            >
              <option value="">{{ $t('property.list.allTypes') }}</option>
              <option v-for="type in propertyTypes" :key="type.value" :value="type.value">
                {{ type.label }}
              </option>
            </select>
          </div>

          <!-- Status -->
          <div>
            <label class="label">{{ $t('property.list.status') }}</label>
            <select
              v-model="filters.status"
              @change="handleFilterChange"
              class="input"
            >
              <option value="">{{ $t('property.list.allStatuses') }}</option>
              <option v-for="status in propertyStatuses" :key="status.value" :value="status.value">
                {{ status.label }}
              </option>
            </select>
          </div>

          <!-- Price Range -->
          <div>
            <label class="label">{{ $t('property.list.priceRange') }}</label>
            <div class="flex space-x-2">
              <input
                v-model.number="filters.minPrice"
                type="number"
                min="0"
                class="input"
                :placeholder="$t('property.list.minPrice')"
                @input="debounceFilterChange"
              />
              <input
                v-model.number="filters.maxPrice"
                type="number"
                min="0"
                class="input"
                :placeholder="$t('property.list.maxPrice')"
                @input="debounceFilterChange"
              />
            </div>
          </div>

          <!-- Bedrooms -->
          <div>
            <label class="label">{{ $t('property.list.bedrooms') }}</label>
            <select
              v-model="filters.minBedrooms"
              @change="handleFilterChange"
              class="input"
            >
              <option value="">{{ $t('property.list.any') }}</option>
              <option v-for="n in 6" :key="n" :value="n">{{ $t('property.list.bedroomsPlural', {n}) }}</option>
            </select>
          </div>

          <!-- Area Range -->
          <div>
            <label class="label">{{ $t('property.list.areaRange') }}</label>
            <div class="flex space-x-2">
              <input
                v-model.number="filters.minArea"
                type="number"
                min="0"
                class="input"
                :placeholder="$t('property.list.minArea')"
                @input="debounceFilterChange"
              />
              <input
                v-model.number="filters.maxArea"
                type="number"
                min="0"
                class="input"
                :placeholder="$t('property.list.maxArea')"
                @input="debounceFilterChange"
              />
            </div>
          </div>

          <!-- City -->
          <div>
            <label class="label">{{ $t('property.list.city') }}</label>
            <input
              v-model="filters.city"
              type="text"
              class="input"
              :placeholder="$t('property.list.enterCityName')"
              @input="debounceFilterChange"
            />
          </div>

          <!-- Owner -->
          <div>
            <label class="label">{{ $t('property.list.owner') }}</label>
            <select
              v-model="filters.ownerId"
              @change="handleFilterChange"
              class="input"
            >
              <option value="">{{ $t('property.list.allOwners') }}</option>
              <option v-for="owner in ownerOptions" :key="owner.value" :value="owner.value">
                {{ owner.label }}
              </option>
            </select>
          </div>

          <!-- Features -->
          <div class="md:col-span-2">
            <label class="label">{{ $t('property.list.features') }}</label>
            <div class="flex flex-wrap gap-4">
              <label v-for="feature in quickFilters" :key="feature.key" class="flex items-center">
                <input
                  v-model="filters[feature.key]"
                  type="checkbox"
                  @change="handleFilterChange"
                  class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                />
                <span class="ml-2 text-sm text-gray-900">{{ feature.label }}</span>
              </label>
            </div>
          </div>
        </div>

        <!-- Clear Filters -->
        <div class="mt-4 flex justify-end">
          <button
            type="button"
            @click="clearFilters"
            class="text-sm text-gray-500 hover:text-gray-700"
          >
            {{ $t('property.list.clearAllFilters') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Active Search/Filter Indicator -->
    <div v-if="searchQuery || activeFiltersCount > 0" class="flex items-center justify-between bg-blue-50 border border-blue-200 rounded-lg px-4 py-2">
      <div class="flex items-center gap-2 text-sm text-blue-700">
        <FunnelIcon class="h-4 w-4" />
        <span v-if="searchQuery">
          {{ $t('property.list.searchingFor') }}: <strong>"{{ searchQuery }}"</strong>
        </span>
        <span v-if="searchQuery && activeFiltersCount > 0"> &middot; </span>
        <span v-if="activeFiltersCount > 0">
          {{ activeFiltersCount }} {{ $t('property.list.activeFilters') }}
        </span>
        <span class="text-blue-500">&mdash; {{ propertyStore.totalProperties }} {{ $t('property.list.results') }}</span>
      </div>
      <button
        type="button"
        @click="clearFilters"
        class="text-sm text-blue-600 hover:text-blue-800 font-medium flex items-center gap-1"
      >
        <XMarkIcon class="h-4 w-4" />
        {{ $t('property.list.clearAll') }}
      </button>
    </div>

    <!-- Stats Cards -->
    <div class="mb-6 grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-4">
      <div class="card p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <BuildingOfficeIcon class="h-8 w-8 text-primary-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500 truncate">{{ $t('property.stats.total') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ propertyStore.totalProperties }}</p>
          </div>
        </div>
      </div>

      <div class="card p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CheckCircleIcon class="h-8 w-8 text-green-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500 truncate">{{ $t('property.stats.available') }}</p>
            <p class="text-2xl font-semibold text-green-600">{{ availableCount }}</p>
          </div>
        </div>
      </div>

      <div class="card p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <HomeIcon class="h-8 w-8 text-blue-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500 truncate">{{ $t('property.stats.rented') }}</p>
            <p class="text-2xl font-semibold text-blue-600">{{ rentedCount }}</p>
          </div>
        </div>
      </div>

      <div class="card p-6">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CurrencyDollarIcon class="h-8 w-8 text-amber-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-gray-500 truncate">{{ $t('property.stats.sold') }}</p>
            <p class="text-2xl font-semibold text-amber-600">{{ soldCount }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Properties Table -->
    <div class="card overflow-hidden">
      <!-- Table Header -->
      <div class="px-6 py-4 border-b border-gray-200 bg-gray-50">
        <div class="flex items-center justify-between">
          <h3 class="text-lg font-medium text-gray-900">
            {{ $t('property.list.properties') }}
            <span v-if="propertyStore.totalProperties > 0" class="text-sm font-normal text-gray-500">
              ({{ propertyStore.totalProperties }} {{ $t('property.list.total') }})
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
      <div v-if="propertyStore.isLoading" class="p-8 text-center">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600 mx-auto"></div>
        <p class="mt-2 text-sm text-gray-500">{{ $t('property.list.loading') }}</p>
      </div>

      <!-- Empty State -->
      <div v-else-if="!propertyStore.hasProperties" class="p-8 text-center">
        <BuildingOfficeIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('property.list.noPropertiesFound') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('property.list.noPropertiesDescription') }}</p>
        <div class="mt-6">
          <router-link :to="{ name: 'properties-create' }" class="btn-primary">
            <PlusIcon class="h-5 w-5 mr-2" />
            {{ $t('property.list.addProperty') }}
          </router-link>
        </div>
      </div>

      <!-- Table View -->
      <div v-else-if="viewMode === 'table'" class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <!-- Select All Checkbox -->
              <th class="table-header w-12">
                <input
                  type="checkbox"
                  :checked="allSelected"
                  @change="toggleSelectAll"
                  class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                />
              </th>
              <th class="table-header cursor-pointer" @click="handleSort('title')">
                <div class="flex items-center">
                  {{ $t('property.list.property') }}
                  <ChevronUpDownIcon class="ml-1 h-4 w-4" />
                </div>
              </th>
              <th class="table-header cursor-pointer" @click="handleSort('type')">
                <div class="flex items-center">
                  {{ $t('property.list.type') }}
                  <ChevronUpDownIcon class="ml-1 h-4 w-4" />
                </div>
              </th>
              <th class="table-header cursor-pointer" @click="handleSort('status')">
                <div class="flex items-center">
                  {{ $t('property.list.status') }}
                  <ChevronUpDownIcon class="ml-1 h-4 w-4" />
                </div>
              </th>
              <th class="table-header cursor-pointer" @click="handleSort('price')">
                <div class="flex items-center">
                  {{ $t('property.list.price') }}
                  <ChevronUpDownIcon class="ml-1 h-4 w-4" />
                </div>
              </th>
              <th class="table-header cursor-pointer" @click="handleSort('area')">
                <div class="flex items-center">
                  {{ $t('property.list.area') }}
                  <ChevronUpDownIcon class="ml-1 h-4 w-4" />
                </div>
              </th>
              <th class="table-header cursor-pointer" @click="handleSort('ownerId')">
                <div class="flex items-center">
                  {{ $t('property.list.owner') }}
                  <ChevronUpDownIcon class="ml-1 h-4 w-4" />
                </div>
              </th>
              <th class="table-header cursor-pointer" @click="handleSort('createdAt')">
                <div class="flex items-center">
                  {{ $t('property.list.created') }}
                  <ChevronUpDownIcon class="ml-1 h-4 w-4" />
                </div>
              </th>
              <th class="table-header">{{ $t('property.list.actions') }}</th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr
              v-for="property in propertyStore.properties"
              :key="property.id"
              :class="[
                'transition-colors',
                propertyStore.selectedProperties.has(property.id)
                  ? 'bg-primary-50 hover:bg-primary-100'
                  : 'hover:bg-gray-50'
              ]"
            >
              <!-- Checkbox -->
              <td class="table-cell w-12">
                <input
                  type="checkbox"
                  :checked="propertyStore.selectedProperties.has(property.id)"
                  @change="togglePropertySelection(property.id)"
                  class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                  :aria-label="$t('property.list.selectProperty', { title: property.title })"
                />
              </td>
              <!-- Property (Title + Code combined) -->
              <td class="table-cell">
                <div class="flex items-center">
                  <div class="h-10 w-10 flex-shrink-0">
                    <img
                      v-if="property.images && property.images.length > 0"
                      class="h-10 w-10 rounded-md object-cover"
                      :src="buildAuthenticatedFileUrl(property.images.find(img => img.isPrimary)?.url || property.images[0]?.url)"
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
                  {{ t(`properties.types.${property.type}`, property.type) }}
                </span>
              </td>

              <!-- Status -->
              <td class="table-cell">
                <PropertyStatusBadge :status="property.status" />
              </td>

              <!-- Price -->
              <td class="table-cell">
                <div class="text-sm font-medium text-gray-900">
                  {{ formatPrice(property.price, property.currency) }}
                </div>
              </td>

              <!-- Area -->
              <td class="table-cell">
                <div class="text-sm text-gray-900">{{ property.area }} m²</div>
                <div class="text-sm text-gray-500">
                  {{ property.bedrooms }}br • {{ property.bathrooms }}ba
                </div>
              </td>

              <!-- Owner -->
              <td class="table-cell">
                <router-link
                  v-if="property.ownerId"
                  :to="{ name: 'owners-detail', params: { id: property.ownerId } }"
                  class="text-sm text-primary-600 hover:text-primary-900 hover:underline"
                >
                  {{ getOwnerDisplayName(property.ownerId) || $t('property.list.unassigned') }}
                </router-link>
                <span v-else class="text-sm text-gray-400 italic">
                  {{ $t('property.list.unassigned') }}
                </span>
              </td>

              <!-- Created Date -->
              <td class="table-cell">
                <div class="text-sm text-gray-900">{{ formatDate(property.createdAt) }}</div>
              </td>

              <!-- Actions -->
              <td class="table-cell">
                <div class="flex items-center space-x-1">
                  <router-link
                    :to="{ name: 'properties-detail', params: { id: property.id } }"
                    class="p-2 text-primary-600 hover:text-primary-900 hover:bg-primary-50 rounded-full transition-colors"
                    :title="$t('property.list.view')"
                  >
                    <EyeIcon class="h-4 w-4" />
                  </router-link>
                  <router-link
                    :to="{ name: 'properties-edit', params: { id: property.id } }"
                    class="p-2 text-gray-600 hover:text-gray-900 hover:bg-gray-100 rounded-full transition-colors"
                    :title="$t('property.list.edit')"
                  >
                    <PencilIcon class="h-4 w-4" />
                  </router-link>
                  <button
                    @click="handleDelete(property)"
                    class="p-2 text-red-600 hover:text-red-900 hover:bg-red-50 rounded-full transition-colors"
                    :title="$t('property.list.delete')"
                  >
                    <TrashIcon class="h-4 w-4" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Grid View -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 p-6">
        <PropertyCard
          v-for="property in propertyStore.properties"
          :key="property.id"
          :property="property"
          @view="handleView"
          @edit="handleEdit"
          @delete="handleDelete"
        />
      </div>

      <!-- Pagination -->
      <div v-if="propertyStore.hasProperties" class="px-6 py-4 border-t border-gray-200 bg-gray-50">
        <PropertyPagination />
      </div>
    </div>

    <!-- Delete Confirmation Modal -->
    <PropertyDeleteModal
      v-if="showDeleteModal"
      :property="propertyToDelete"
      @confirm="confirmDelete"
      @cancel="showDeleteModal = false"
    />

    <!-- Bulk Operations Toolbar -->
    <BulkOperationsToolbar
      :selected-count="selectedCount"
      :loading="bulkOperationLoading"
      @import="handleImport"
      @export="handleExport"
      @update-status="handleUpdateStatus"
      @delete="handleBulkDelete"
      @clear-selection="clearSelection"
    />

    <!-- Import Wizard Modal -->
    <BulkImportWizard
      :is-open="showImportWizard"
      initial-type="properties"
      @update:is-open="showImportWizard = $event"
      @import-completed="handleImportSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import {
  MagnifyingGlassIcon,
  FunnelIcon,
  ArrowPathIcon,
  ArrowDownTrayIcon,
  PlusIcon,
  BuildingOfficeIcon,
  ChevronUpDownIcon,
  Bars3Icon,
  Squares2X2Icon,
  EyeIcon,
  PencilIcon,
  TrashIcon,
  CheckCircleIcon,
  HomeIcon,
  CurrencyDollarIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { usePropertyStore } from '@/stores/property'
import { useOwnerStore } from '@/stores/owner'
import PropertyStatusBadge from './PropertyStatusBadge.vue'
import PropertyCard from './PropertyCard.vue'
import PropertyPagination from './PropertyPagination.vue'
import PropertyDeleteModal from './PropertyDeleteModal.vue'
import PropertyCodeDisplay from '@/components/PropertyCodeDisplay.vue'
import BulkOperationsToolbar from './BulkOperationsToolbar.vue'
import BulkImportWizard from '@/features/import/components/BulkImportWizard.vue'
import { propertyApi } from '@/services/propertyApi'
import type { Property, PropertyFilters } from '@/types/property'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'
import { getDefaultCurrency } from '@/utils/currency'

const router = useRouter()
const propertyStore = usePropertyStore()
const ownerStore = useOwnerStore()
const { t } = useI18n()

// Component state
const searchQuery = ref('')
const showFilters = ref(false)
const viewMode = ref<'table' | 'grid'>('table')
const showDeleteModal = ref(false)
const propertyToDelete = ref<Property | null>(null)
const bulkOperationLoading = ref(false)
const showImportWizard = ref(false)
const exportingAll = ref(false)

// Filter state
const filters = ref<any>({
  type: undefined,
  status: undefined,
  minPrice: undefined,
  maxPrice: undefined,
  minBedrooms: undefined,
  minArea: undefined,
  maxArea: undefined,
  city: '',
  ownerId: '',
  hasParking: false,
  hasGarden: false,
  hasPool: false,
  furnished: false
})

// Static data - computed to use i18n
const propertyTypes = computed(() => [
  { value: 'residential', label: t('property.type.residential') },
  { value: 'apartment', label: t('property.type.apartment') },
  { value: 'house', label: t('property.type.house') },
  { value: 'villa', label: t('property.type.villa') },
  { value: 'studio', label: t('property.type.studio') },
  { value: 'building', label: t('property.type.building') },
  { value: 'concession', label: t('property.type.concession') },
  { value: 'commercial', label: t('property.type.commercial') },
  { value: 'land', label: t('property.type.land') },
  { value: 'office', label: t('property.type.office') },
  { value: 'warehouse', label: t('property.type.warehouse') },
  { value: 'retail', label: t('property.type.retail') },
  { value: 'venue', label: t('property.type.venue') }
])

const propertyStatuses = computed(() => [
  { value: 'available', label: t('property.status.available') },
  { value: 'rented', label: t('property.status.rented') },
  { value: 'maintenance', label: t('property.status.maintenance') },
  { value: 'terminated', label: t('property.status.terminated') },
  { value: 'sold', label: t('property.status.sold') },
  { value: 'pending', label: t('property.status.pending') },
  { value: 'draft', label: t('property.status.draft') }
])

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

const quickFilters = computed(() => [
  { key: 'hasParking', label: t('property.quickFilters.hasParking') },
  { key: 'hasGarden', label: t('property.quickFilters.hasGarden') },
  { key: 'hasPool', label: t('property.quickFilters.hasPool') },
  { key: 'furnished', label: t('property.quickFilters.furnished') }
])

// Owner options for filter dropdown
const ownerOptions = computed(() => {
  return ownerStore.owners.map(owner => {
    let label: string
    // Check for all non-individual types that use companyName
    if ((owner.ownerType === 'company' || owner.ownerType === 'corporate' ||
         owner.ownerType === 'trust' || owner.ownerType === 'partnership' ||
         owner.ownerType === 'joint_tenancy') && owner.companyName) {
      label = owner.companyName
    } else {
      label = `${owner.firstName} ${owner.lastName}`.trim()
    }
    return { value: owner.id, label: label || owner.email }
  }).sort((a, b) => a.label.localeCompare(b.label))
})

// Computed - Stats
const availableCount = computed(() =>
  propertyStore.properties.filter(p => p.status === 'available').length
)

const rentedCount = computed(() =>
  propertyStore.properties.filter(p => p.status === 'rented').length
)

const soldCount = computed(() =>
  propertyStore.properties.filter(p => p.status === 'sold').length
)

// Computed - Filters
const activeFiltersCount = computed(() => {
  let count = 0
  if (filters.value.type) count++
  if (filters.value.status) count++
  if (filters.value.minPrice) count++
  if (filters.value.maxPrice) count++
  if (filters.value.minBedrooms) count++
  if (filters.value.minArea) count++
  if (filters.value.maxArea) count++
  if (filters.value.city) count++
  if (filters.value.ownerId) count++
  if (filters.value.hasParking) count++
  if (filters.value.hasGarden) count++
  if (filters.value.hasPool) count++
  if (filters.value.furnished) count++
  return count
})

const selectedCount = computed(() => propertyStore.selectedProperties.size)

const allSelected = computed(() => {
  if (propertyStore.properties.length === 0) return false
  return propertyStore.properties.every(p => propertyStore.selectedProperties.has(p.id))
})

// Methods
let searchTimeout: ReturnType<typeof setTimeout> | null = null

function handleSearch() {
  if (searchTimeout) {
    clearTimeout(searchTimeout)
  }

  searchTimeout = setTimeout(() => {
    propertyStore.setSearchQuery(searchQuery.value)
  }, 500)
}

function clearSearch() {
  searchQuery.value = ''
  propertyStore.setSearchQuery('')
}

function handleFilterChange() {
  const activeFilters: Partial<PropertyFilters> = {}
  
  Object.entries(filters.value).forEach(([key, value]) => {
    if (value !== '' && value !== undefined && value !== null && value !== false) {
      (activeFilters as any)[key] = value
    }
  })
  
  propertyStore.setFilters(activeFilters)
}

let filterTimeout: ReturnType<typeof setTimeout> | null = null

function debounceFilterChange() {
  if (filterTimeout) {
    clearTimeout(filterTimeout)
  }
  
  filterTimeout = setTimeout(() => {
    handleFilterChange()
  }, 500)
}

function clearFilters() {
  filters.value = {
    type: undefined,
    status: undefined,
    minPrice: undefined,
    maxPrice: undefined,
    minBedrooms: undefined,
    minArea: undefined,
    maxArea: undefined,
    city: '',
    ownerId: '',
    hasParking: false,
    hasGarden: false,
    hasPool: false,
    furnished: false
  }
  searchQuery.value = ''
  propertyStore.clearFilters()
}

function handleSort(field: string) {
  const currentSort = propertyStore.filters.sortBy
  const currentOrder = propertyStore.filters.sortOrder
  
  let newOrder: 'asc' | 'desc' = 'asc'
  if (currentSort === field && currentOrder === 'asc') {
    newOrder = 'desc'
  }
  
  propertyStore.setSorting(field, newOrder)
}

function refreshProperties() {
  propertyStore.fetchProperties()
}

async function handleExportAll() {
  exportingAll.value = true
  try {
    const blob = await propertyApi.exportPropertiesCSV()

    // Create download link
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.setAttribute('download', `properties_export_${new Date().toISOString().split('T')[0]}.csv`)
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)

    console.log('Properties exported successfully')
  } catch (error: any) {
    console.error('Failed to export properties:', error)
  } finally {
    exportingAll.value = false
  }
}

function handleView(property: Property) {
  router.push({ name: 'properties-detail', params: { id: property.id } })
}

function handleEdit(property: Property) {
  router.push({ name: 'properties-edit', params: { id: property.id } })
}

function handleDelete(property: Property) {
  propertyToDelete.value = property
  showDeleteModal.value = true
}

async function confirmDelete() {
  if (propertyToDelete.value) {
    try {
      await propertyStore.deleteProperty(propertyToDelete.value.id)
      showDeleteModal.value = false
      propertyToDelete.value = null
      // The property will be marked as inactive and filtered out automatically
      // Fetch fresh data to ensure consistency
      await propertyStore.fetchProperties()
    } catch (error) {
      console.error('Failed to delete property:', error)
      // Don't show error for "already inactive" properties
      if (!error.message?.includes('already inactive')) {
        // You could show a toast notification here if you have a notification system
      }
    }
  }
}

function handleCodeCopied(code: string) {
  // You could show a toast notification here
  console.log('Property code copied:', code)
  // Example: showToast('Property code copied!', 'success')
}

// Computed map of owner names for reactivity
const ownerNamesMap = computed(() => {
  const map = new Map<string, string>()
  for (const owner of ownerStore.owners) {
    let displayName: string
    // Check for all non-individual types that use companyName
    if ((owner.ownerType === 'company' || owner.ownerType === 'corporate' ||
         owner.ownerType === 'trust' || owner.ownerType === 'partnership' ||
         owner.ownerType === 'joint_tenancy') && owner.companyName) {
      displayName = owner.companyName
    } else {
      displayName = `${owner.firstName} ${owner.lastName}`.trim()
    }
    if (displayName) {
      map.set(owner.id, displayName)
    }
  }
  return map
})

// Utility functions
function getOwnerDisplayName(ownerId: string | undefined): string | null {
  if (!ownerId) return null
  return ownerNamesMap.value.get(ownerId) || null
}

function formatPrice(price: number, currency: string): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: currency || getDefaultCurrency()
  }).format(price)
}

function formatDate(date: string): string {
  return formatCalendarDate(date, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}

// Bulk selection methods
function togglePropertySelection(propertyId: string) {
  propertyStore.togglePropertySelection(propertyId)
}

function toggleSelectAll() {
  if (allSelected.value) {
    propertyStore.clearSelection()
  } else {
    propertyStore.selectAll()
  }
}

function clearSelection() {
  propertyStore.clearSelection()
}

// Bulk operations handlers
async function handleImport() {
  showImportWizard.value = true
}

async function handleExport() {
  if (selectedCount.value === 0) return

  bulkOperationLoading.value = true
  try {
    const propertyIds = Array.from(propertyStore.selectedProperties)
    await propertyStore.exportProperties(propertyIds)
    console.log('Exported', selectedCount.value, 'properties')
  } catch (error: any) {
    console.error('Failed to export properties:', error)
  } finally {
    bulkOperationLoading.value = false
  }
}

async function handleUpdateStatus(status: string) {
  if (selectedCount.value === 0) return

  bulkOperationLoading.value = true
  try {
    const propertyIds = Array.from(propertyStore.selectedProperties)
    const result = await propertyStore.bulkUpdateStatus(propertyIds, status)

    const message = result.failed > 0
      ? `${result.success} properties updated, ${result.failed} failed`
      : `Successfully updated ${result.success} properties to status: ${status}`

    console.log(message)
  } catch (error: any) {
    console.error('Failed to bulk update property status:', error)
  } finally {
    bulkOperationLoading.value = false
  }
}

async function handleBulkDelete() {
  if (selectedCount.value === 0) return

  bulkOperationLoading.value = true
  try {
    const propertyIds = Array.from(propertyStore.selectedProperties)
    const result = await propertyStore.bulkDelete(propertyIds)

    const message = result.failed > 0
      ? `${result.success} properties deleted, ${result.failed} failed`
      : `Successfully deleted ${result.success} properties`

    console.log(message)
  } catch (error: any) {
    console.error('Failed to bulk delete properties:', error)
  } finally {
    bulkOperationLoading.value = false
  }
}

function handleImportSuccess() {
  showImportWizard.value = false
  propertyStore.fetchProperties() // Refresh the list
  console.log('Import completed successfully')
}

// Lifecycle
onMounted(() => {
  // Always start fresh — clear any persisted search/filters from previous sessions
  propertyStore.clearFilters()
  searchQuery.value = ''
  ownerStore.fetchOwners() // Fetch owners to display owner names in the property list
})

// Watchers
watch(() => propertyStore.searchQuery, (newQuery) => {
  searchQuery.value = newQuery
})

watch(() => propertyStore.filters, (newFilters) => {
  // Sync local filters with store filters
  Object.keys(filters.value).forEach(key => {
    if (newFilters[key as keyof PropertyFilters] !== undefined) {
      filters.value[key as keyof PropertyFilters] = newFilters[key as keyof PropertyFilters]
    }
  })
}, { deep: true })
</script>

<style scoped>
.table-header {
  @apply px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider;
}

.table-cell {
  @apply px-6 py-4 whitespace-nowrap;
}
</style>