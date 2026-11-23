<template>
  <div class="space-y-4">
    <!-- Search Input -->
    <div>
      <label class="label">{{ $t('property.filters.search') }}</label>
      <div class="relative">
        <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
          <MagnifyingGlassIcon class="h-5 w-5 text-gray-400" />
        </div>
        <input
          v-model="localFilters.search"
          type="text"
          class="block w-full pl-10 pr-3 py-2 border border-gray-300 rounded-md leading-5 bg-white placeholder-gray-500 focus:outline-none focus:placeholder-gray-400 focus:ring-1 focus:ring-primary-500 focus:border-primary-500 text-sm"
          :placeholder="$t('property.filters.searchPlaceholder')"
          @input="handleSearchInput"
        />
      </div>
    </div>

    <!-- Filter Grid -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <!-- Status Filter -->
      <div>
        <label class="label">{{ $t('property.filters.status') }}</label>
        <select
          v-model="localFilters.status"
          @change="handleFilterChange"
          class="input"
        >
          <option value="">{{ $t('property.filters.allStatuses') }}</option>
          <option value="available">{{ $t('properties.status.available') }}</option>
          <option value="partially_rented">{{ $t('properties.status.partially_rented') }}</option>
          <option value="fully_rented">{{ $t('properties.status.fully_rented') }}</option>
          <option value="rented">{{ $t('properties.status.rented') }}</option>
          <option value="sold">{{ $t('properties.status.sold') }}</option>
          <option value="under_construction">{{ $t('properties.status.under_construction') }}</option>
          <option value="maintenance">{{ $t('properties.status.maintenance') }}</option>
          <option value="inactive">{{ $t('properties.status.inactive') }}</option>
        </select>
      </div>

      <!-- Type Filter -->
      <div>
        <label class="label">{{ $t('property.filters.type') }}</label>
        <select
          v-model="localFilters.type"
          @change="handleFilterChange"
          class="input"
        >
          <option value="">{{ $t('property.filters.allTypes') }}</option>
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

      <!-- Listing Type Filter -->
      <div>
        <label class="label">{{ $t('property.filters.listingType') }}</label>
        <select
          v-model="localFilters.listingType"
          @change="handleFilterChange"
          class="input"
        >
          <option value="">{{ $t('property.filters.allListingTypes') }}</option>
          <option value="sale">{{ $t('property.filters.forSale') }}</option>
          <option value="rent">{{ $t('property.filters.forRent') }}</option>
        </select>
      </div>
    </div>

    <!-- Clear Filters Button -->
    <div class="flex justify-end">
      <button
        v-if="hasActiveFilters"
        @click="handleClearFilters"
        class="text-sm text-gray-500 hover:text-gray-700 flex items-center"
      >
        <XMarkIcon class="h-4 w-4 mr-1" />
        {{ $t('property.filters.clearAll') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { MagnifyingGlassIcon, XMarkIcon } from '@heroicons/vue/24/outline'

interface PropertyFilters {
  search?: string
  status?: string
  type?: string
  listingType?: string
}

interface Props {
  modelValue?: PropertyFilters
}

interface Emits {
  (e: 'update:modelValue', value: PropertyFilters): void
  (e: 'change', value: PropertyFilters): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()

// Local state
const localFilters = ref<PropertyFilters>({
  search: props.modelValue?.search || '',
  status: props.modelValue?.status || '',
  type: props.modelValue?.type || '',
  listingType: props.modelValue?.listingType || ''
})

// Debounce timer for search input
let searchTimeout: ReturnType<typeof setTimeout> | null = null

// Computed
const hasActiveFilters = computed(() => {
  return !!(
    localFilters.value.search ||
    localFilters.value.status ||
    localFilters.value.type ||
    localFilters.value.listingType
  )
})

// Methods
function handleSearchInput() {
  if (searchTimeout) {
    clearTimeout(searchTimeout)
  }

  // Debounce search input by 300ms
  searchTimeout = setTimeout(() => {
    emitChange()
  }, 300)
}

function handleFilterChange() {
  emitChange()
}

function emitChange() {
  const filters: PropertyFilters = {
    search: localFilters.value.search || undefined,
    status: localFilters.value.status || undefined,
    type: localFilters.value.type || undefined,
    listingType: localFilters.value.listingType || undefined
  }

  emit('update:modelValue', filters)
  emit('change', filters)
}

function handleClearFilters() {
  localFilters.value = {
    search: '',
    status: '',
    type: '',
    listingType: ''
  }
  emitChange()
}

// Watch for external changes to modelValue
watch(() => props.modelValue, (newValue) => {
  if (newValue) {
    localFilters.value = {
      search: newValue.search || '',
      status: newValue.status || '',
      type: newValue.type || '',
      listingType: newValue.listingType || ''
    }
  }
}, { deep: true })
</script>
