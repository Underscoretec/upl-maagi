<template>
  <div class="property-selector mb-4">
    <!-- Single Property Display -->
    <div 
      v-if="!hasMultipleProperties"
      class="property-display p-3 bg-gray-50 rounded-lg border"
    >
      <div class="flex items-center">
        <HomeIcon class="h-5 w-5 text-gray-600 mr-3 flex-shrink-0" />
        <div class="flex-1 min-w-0">
          <h3 class="text-sm font-medium text-gray-900 truncate">
            {{ currentProperty?.address || $t('renter.property.defaultAddress') }}
          </h3>
          <p class="text-xs text-gray-500 truncate">
            {{ $t('renter.property.unit') }}: {{ currentProperty?.unit || 'N/A' }}
          </p>
        </div>
      </div>
    </div>

    <!-- Multi-Property Selector -->
    <div 
      v-else
      class="property-selector-dropdown"
    >
      <label 
        :for="selectorId"
        class="block text-xs font-medium text-gray-700 mb-1"
      >
        {{ $t('renter.property.selectProperty') }}
      </label>
      
      <div class="relative">
        <select
          :id="selectorId"
          v-model="selectedPropertyId"
          class="block w-full pl-10 pr-8 py-2 text-sm border border-gray-300 rounded-lg bg-white focus:ring-2 focus:ring-blue-500 focus:border-blue-500 appearance-none cursor-pointer transition-colors"
          :class="loadingClasses"
          :disabled="loading || disabled"
          @change="handlePropertyChange"
        >
          <option value="">{{ $t('renter.property.selectPlaceholder') }}</option>
          <option 
            v-for="property in availableProperties"
            :key="property.id"
            :value="property.id"
            :selected="property.id === selectedPropertyId"
          >
            {{ formatPropertyDisplay(property) }}
          </option>
        </select>
        
        <!-- Home Icon -->
        <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
          <HomeIcon 
            class="h-4 w-4 text-gray-500" 
            :class="loading ? 'animate-pulse' : ''"
          />
        </div>
        
        <!-- Dropdown Arrow -->
        <div class="absolute inset-y-0 right-0 flex items-center pr-2 pointer-events-none">
          <ChevronDownIcon 
            class="h-4 w-4 text-gray-400 transition-transform duration-200"
            :class="{ 'animate-spin': loading }"
          />
        </div>
        
        <!-- Loading Indicator -->
        <div 
          v-if="loading"
          class="absolute inset-y-0 right-8 flex items-center pr-2"
        >
          <div class="animate-spin h-3 w-3 border border-gray-300 border-t-blue-600 rounded-full"></div>
        </div>
      </div>
      
      <!-- Property Context Information -->
      <div 
        v-if="selectedProperty && showPropertyContext"
        class="mt-2 p-3 bg-blue-50 rounded-lg border border-blue-200"
      >
        <div class="flex items-start">
          <InformationCircleIcon class="h-4 w-4 text-blue-500 mt-0.5 mr-2 flex-shrink-0" />
          <div class="text-xs text-blue-700">
            <div class="font-medium">{{ $t('renter.property.currentContext') }}</div>
            <div class="mt-1">
              <span>{{ $t('renter.property.lease') }}:</span>
              <span class="font-medium ml-1">{{ selectedProperty.lease_end_date ? formatDate(selectedProperty.lease_end_date) : $t('renter.property.noLease') }}</span>
            </div>
            <div class="mt-1">
              <span>{{ $t('renter.property.status') }}:</span>
              <span 
                class="inline-flex items-center px-1.5 py-0.5 rounded-full text-xs font-medium ml-1"
                :class="getLeaseStatusClasses(selectedProperty.lease_status)"
              >
                {{ $t(`renter.property.leaseStatus.${selectedProperty.lease_status || 'unknown'}`) }}
              </span>
            </div>
          </div>
        </div>
      </div>
      
      <!-- Error State -->
      <div 
        v-if="error"
        class="mt-2 p-3 bg-red-50 rounded-lg border border-red-200"
      >
        <div class="flex items-start">
          <ExclamationTriangleIcon class="h-4 w-4 text-red-500 mt-0.5 mr-2 flex-shrink-0" />
          <div class="text-xs text-red-700">
            {{ error }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch, onMounted } from 'vue'
import { formatCalendarDate } from '@/utils/date'
import { 
  HomeIcon, 
  ChevronDownIcon, 
  InformationCircleIcon,
  ExclamationTriangleIcon 
} from '@heroicons/vue/24/outline'

interface Property {
  id: string
  address: string
  unit?: string
  lease_end_date?: string
  lease_status?: 'active' | 'pending' | 'expired' | 'terminated'
  property_type?: string
  rent_amount?: number
}

interface Props {
  properties: Property[]
  selectedPropertyId?: string | null
  loading?: boolean
  disabled?: boolean
  showPropertyContext?: boolean
  autoSelectSingle?: boolean
}

interface Emits {
  (event: 'property-selected', property: Property | null): void
  (event: 'property-changed', from: Property | null, to: Property | null): void
  (event: 'update:selectedPropertyId', value: string | null): void
}

const props = withDefaults(defineProps<Props>(), {
  selectedPropertyId: null,
  loading: false,
  disabled: false,
  showPropertyContext: true,
  autoSelectSingle: true
})

const emit = defineEmits<Emits>()

// Local state
const error = ref<string | null>(null)
const selectorId = `property-selector-${Math.random().toString(36).substr(2, 9)}`

// Computed properties
const availableProperties = computed(() => {
  return props.properties.filter(property => property && property.id)
})

const hasMultipleProperties = computed(() => {
  return availableProperties.value.length > 1
})

const currentProperty = computed(() => {
  if (availableProperties.value.length === 1) {
    return availableProperties.value[0]
  }
  return selectedProperty.value
})

const selectedProperty = computed(() => {
  if (!props.selectedPropertyId) return null
  return availableProperties.value.find(p => p.id === props.selectedPropertyId) || null
})

const loadingClasses = computed(() => {
  return props.loading ? 'opacity-50 cursor-not-allowed' : ''
})

// Local reactive selected property ID
const selectedPropertyId = computed({
  get: () => props.selectedPropertyId,
  set: (value) => emit('update:selectedPropertyId', value)
})

// Methods
const formatPropertyDisplay = (property: Property): string => {
  let display = property.address || 'Unknown Address'
  
  if (property.unit) {
    display += ` - Unit ${property.unit}`
  }
  
  if (property.property_type) {
    display += ` (${property.property_type})`
  }
  
  return display
}

const formatDate = (dateString: string): string => {
  const result = formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
  return result === '-' ? dateString : result
}

const getLeaseStatusClasses = (status?: string): string => {
  switch (status) {
    case 'active':
      return 'bg-green-100 text-green-800'
    case 'pending':
      return 'bg-yellow-100 text-yellow-800'
    case 'expired':
      return 'bg-red-100 text-red-800'
    case 'terminated':
      return 'bg-gray-100 text-gray-800'
    default:
      return 'bg-gray-100 text-gray-800'
  }
}

const handlePropertyChange = (event: Event) => {
  const target = event.target as HTMLSelectElement
  const newPropertyId = target.value || null
  const previousProperty = selectedProperty.value
  
  error.value = null
  
  try {
    const newProperty = newPropertyId 
      ? availableProperties.value.find(p => p.id === newPropertyId) || null
      : null
    
    emit('property-changed', previousProperty, newProperty)
    emit('property-selected', newProperty)
    emit('update:selectedPropertyId', newPropertyId)
  } catch (err) {
    error.value = 'Failed to switch property. Please try again.'
    console.error('Property selection error:', err)
  }
}

// Auto-select single property if enabled
watch(() => availableProperties.value, (newProperties) => {
  if (props.autoSelectSingle && newProperties.length === 1 && !selectedPropertyId.value) {
    const singleProperty = newProperties[0]
    emit('update:selectedPropertyId', singleProperty.id)
    emit('property-selected', singleProperty)
  }
}, { immediate: true })

// Auto-select on mount if single property
onMounted(() => {
  if (props.autoSelectSingle && availableProperties.value.length === 1 && !selectedPropertyId.value) {
    const singleProperty = availableProperties.value[0]
    emit('update:selectedPropertyId', singleProperty.id)
    emit('property-selected', singleProperty)
  }
})
</script>

<style scoped>
.property-selector {
  /* Ensure consistent spacing */
}

.property-display {
  /* Single property display styling */
  border: 1px solid #e5e7eb;
  background: linear-gradient(to right, #f9fafb, #ffffff);
}

.property-selector-dropdown select {
  /* Enhanced select styling */
  background-image: none; /* Remove default arrow */
}

.property-selector-dropdown select:focus {
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
}

/* Loading animation for property context */
.animate-pulse {
  animation: pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite;
}

@keyframes pulse {
  0%, 100% {
    opacity: 1;
  }
  50% {
    opacity: 0.5;
  }
}

/* Mobile responsiveness */
@media (max-width: 640px) {
  .property-selector-dropdown select {
    padding-left: 2.5rem;
    padding-right: 2rem;
  }
}
</style>