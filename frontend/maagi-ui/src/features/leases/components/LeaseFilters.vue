<template>
  <div class="space-y-4">
    <!-- Search & View Toggle -->
    <div class="flex flex-col sm:flex-row gap-4">
      <!-- Search Input -->
      <div class="relative flex-1">
        <MagnifyingGlassIcon
          class="absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400"
        />
        <input
          v-model="searchQuery"
          type="text"
          :placeholder="t('leases.filters.searchPlaceholder')"
          class="w-full pl-10 pr-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
          @input="debouncedSearch"
        />
        <button
          v-if="searchQuery"
          @click="clearSearch"
          class="absolute right-3 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600"
        >
          <XMarkIcon class="h-5 w-5" />
        </button>
      </div>

      <!-- View Toggle -->
      <div class="flex items-center gap-2">
        <button
          @click="emit('view-change', 'table')"
          class="p-2 rounded-lg"
          :class="viewMode === 'table' ? 'bg-primary-100 text-primary-700' : 'text-gray-500 hover:bg-gray-100'"
          :aria-label="t('common.tableView')"
        >
          <Bars3Icon class="h-5 w-5" />
        </button>
        <button
          @click="emit('view-change', 'card')"
          class="p-2 rounded-lg"
          :class="viewMode === 'card' ? 'bg-primary-100 text-primary-700' : 'text-gray-500 hover:bg-gray-100'"
          :aria-label="t('common.cardView')"
        >
          <Squares2X2Icon class="h-5 w-5" />
        </button>
      </div>
    </div>

    <!-- Filter Tabs -->
    <div class="flex flex-wrap gap-2">
      <button
        v-for="preset in filterPresets"
        :key="preset.key"
        @click="emit('preset-change', preset.key)"
        class="px-4 py-2 rounded-lg text-sm font-medium transition-all"
        :class="activePreset === preset.key
          ? 'bg-primary-100 text-primary-700 ring-1 ring-primary-300'
          : 'bg-gray-100 text-gray-600 hover:bg-gray-200'"
      >
        {{ preset.label }}
        <span
          v-if="preset.count !== undefined"
          class="ml-2 px-1.5 py-0.5 text-xs rounded-full"
          :class="activePreset === preset.key ? 'bg-primary-200' : 'bg-gray-200'"
        >
          {{ preset.count }}
        </span>
      </button>
    </div>

    <!-- Advanced Filters -->
    <div v-if="showAdvancedFilters" class="flex flex-wrap gap-4 pt-4 border-t border-gray-200">
      <!-- Status Filter -->
      <div class="w-48">
        <label class="block text-xs font-medium text-gray-700 mb-1">
          {{ t('leases.filters.filterByStatus') }}
        </label>
        <select
          v-model="selectedStatus"
          class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:ring-2 focus:ring-primary-500"
          @change="handleStatusChange"
        >
          <option value="">{{ t('common.all') }}</option>
          <option v-for="status in statusOptions" :key="status.value" :value="status.value">
            {{ status.label }}
          </option>
        </select>
      </div>

      <!-- Property Filter -->
      <div class="w-48">
        <label class="block text-xs font-medium text-gray-700 mb-1">
          {{ t('leases.filters.filterByProperty') }}
        </label>
        <select
          v-model="selectedProperty"
          class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:ring-2 focus:ring-primary-500"
          @change="handlePropertyChange"
        >
          <option value="">{{ t('common.all') }}</option>
          <option v-for="property in propertyOptions" :key="property.id" :value="property.id">
            {{ property.name }}
          </option>
        </select>
      </div>

      <!-- Clear Filters -->
      <div class="flex items-end">
        <button
          @click="clearFilters"
          class="px-4 py-2 text-sm text-gray-600 hover:text-gray-900"
        >
          {{ t('leases.filters.clearFilters') }}
        </button>
      </div>
    </div>

    <!-- Toggle Advanced Filters -->
    <button
      @click="showAdvancedFilters = !showAdvancedFilters"
      class="text-sm text-primary-600 hover:text-primary-700 flex items-center gap-1"
    >
      <AdjustmentsHorizontalIcon class="h-4 w-4" />
      {{ showAdvancedFilters ? t('common.hideFilters') : t('common.showFilters') }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  MagnifyingGlassIcon,
  XMarkIcon,
  Bars3Icon,
  Squares2X2Icon,
  AdjustmentsHorizontalIcon
} from '@heroicons/vue/24/outline'
import type { LeaseStatus, LeaseListFilters } from '@/types/lease'

interface FilterPreset {
  key: string
  label: string
  count?: number
}

interface PropertyOption {
  id: string
  name: string
}

const props = withDefaults(defineProps<{
  viewMode?: 'table' | 'card'
  activePreset?: string
  filterPresets?: FilterPreset[]
  propertyOptions?: PropertyOption[]
  filters?: Partial<LeaseListFilters>
}>(), {
  viewMode: 'table',
  activePreset: 'all',
  filterPresets: () => [],
  propertyOptions: () => []
})

const emit = defineEmits<{
  'view-change': [mode: 'table' | 'card']
  'preset-change': [preset: string]
  'filter-change': [filters: Partial<LeaseListFilters>]
  'search': [query: string]
}>()

const { t } = useI18n()

// Local state
const searchQuery = ref(props.filters?.search || '')
const selectedStatus = ref<LeaseStatus | ''>(props.filters?.status?.[0] || '')
const selectedProperty = ref(props.filters?.propertyId || '')
const showAdvancedFilters = ref(false)

// Status options
const statusOptions = computed(() => [
  { value: 'draft', label: t('leases.status.draft') },
  { value: 'pending_approval', label: t('leases.status.pending_approval') },
  { value: 'active', label: t('leases.status.active') },
  { value: 'expiring_soon', label: t('leases.status.expiring_soon') },
  { value: 'expired', label: t('leases.status.expired') },
  { value: 'terminated', label: t('leases.status.terminated') },
  { value: 'renewed', label: t('leases.status.renewed') }
])

// Debounced search
let searchTimeout: ReturnType<typeof setTimeout>
function debouncedSearch() {
  clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    emit('search', searchQuery.value)
    emitFilterChange()
  }, 300)
}

// Clear search
function clearSearch() {
  searchQuery.value = ''
  emit('search', '')
  emitFilterChange()
}

// Handle status change
function handleStatusChange() {
  emitFilterChange()
}

// Handle property change
function handlePropertyChange() {
  emitFilterChange()
}

// Clear all filters
function clearFilters() {
  searchQuery.value = ''
  selectedStatus.value = ''
  selectedProperty.value = ''
  emit('preset-change', 'all')
  emitFilterChange()
}

// Emit consolidated filter change
function emitFilterChange() {
  const filters: Partial<LeaseListFilters> = {}

  if (searchQuery.value) {
    filters.search = searchQuery.value
  }
  if (selectedStatus.value) {
    filters.status = [selectedStatus.value]
  }
  if (selectedProperty.value) {
    filters.propertyId = selectedProperty.value
  }

  emit('filter-change', filters)
}

// Watch for external filter changes
watch(() => props.filters, (newFilters) => {
  if (newFilters?.search !== undefined) {
    searchQuery.value = newFilters.search
  }
  if (newFilters?.status !== undefined) {
    selectedStatus.value = newFilters.status[0] || ''
  }
  if (newFilters?.propertyId !== undefined) {
    selectedProperty.value = newFilters.propertyId
  }
}, { deep: true })
</script>
