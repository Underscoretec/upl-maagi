<template>
  <div class="bg-white rounded-lg shadow-md overflow-hidden hover:shadow-lg transition-shadow duration-200">
    <!-- Property Image -->
    <div class="relative h-48">
      <img
        v-if="primaryImage"
        :src="buildAuthenticatedFileUrl(primaryImage.url)"
        :alt="property.title"
        class="w-full h-full object-cover"
      />
      <div
        v-else
        class="w-full h-full bg-gray-200 flex items-center justify-center"
      >
        <HomeIcon class="h-12 w-12 text-gray-400" />
      </div>
      
      <!-- Property Type Badge -->
      <div class="absolute top-3 left-3">
        <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-white bg-opacity-90 text-gray-800">
          {{ formatPropertyType(property.type) }}
        </span>
      </div>
      
      <!-- Favorite Button -->
      <button
        @click.stop="$emit('toggle-favorite', property.id)"
        class="absolute top-3 right-3 p-1.5 rounded-full bg-white bg-opacity-90 hover:bg-opacity-100 transition-all duration-200"
      >
        <HeartIcon 
          :class="[
            'h-5 w-5',
            isFavorite ? 'text-red-500 fill-current' : 'text-gray-400'
          ]"
        />
      </button>
      
      <!-- Distance Badge -->
      <div v-if="result.distance" class="absolute bottom-3 left-3">
        <span class="inline-flex items-center px-2 py-1 rounded-full text-xs font-medium bg-primary-600 text-white">
          <MapPinIcon class="h-3 w-3 mr-1" />
          {{ formatDistance(result.distance) }}
        </span>
      </div>
      
      <!-- Status Badge -->
      <div class="absolute bottom-3 right-3">
        <span 
          :class="[
            'inline-flex items-center px-2 py-1 rounded-full text-xs font-medium',
            getStatusClass(property.status)
          ]"
        >
          {{ formatStatus(property.status) }}
        </span>
      </div>
    </div>

    <!-- Property Details -->
    <div class="p-4">
      <!-- Title and Price -->
      <div class="flex items-start justify-between mb-2">
        <h3 class="text-lg font-semibold text-gray-900 line-clamp-1">
          {{ property.title }}
        </h3>
        <div class="text-right ml-2">
          <div class="text-xl font-bold text-primary-600">
            {{ formatPrice(property.price, property.currency) }}
          </div>
          <div v-if="pricePerSqm" class="text-xs text-gray-500">
            {{ formatPrice(pricePerSqm, property.currency) }}/m²
          </div>
        </div>
      </div>

      <!-- Location -->
      <div class="flex items-center text-sm text-gray-600 mb-3">
        <MapPinIcon class="h-4 w-4 mr-1 flex-shrink-0" />
        <span class="truncate">{{ property.address }}, {{ property.city }}</span>
      </div>

      <!-- Property Info -->
      <div class="grid grid-cols-3 gap-2 mb-3 text-sm">
        <div class="flex items-center text-gray-600">
          <HomeIcon class="h-4 w-4 mr-1" />
          <span>{{ property.bedrooms }} BR</span>
        </div>
        <div class="flex items-center text-gray-600">
          <span class="w-4 h-4 mr-1 text-center">🚿</span>
          <span>{{ property.bathrooms }} BA</span>
        </div>
        <div class="flex items-center text-gray-600">
          <span class="w-4 h-4 mr-1 text-center">📐</span>
          <span>{{ property.area }}m²</span>
        </div>
      </div>

      <!-- Key Features -->
      <div v-if="keyFeatures.length > 0" class="mb-3">
        <div class="flex flex-wrap gap-1">
          <span
            v-for="feature in keyFeatures.slice(0, 3)"
            :key="feature"
            class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-gray-100 text-gray-700"
          >
            {{ feature }}
          </span>
          <span
            v-if="keyFeatures.length > 3"
            class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-gray-100 text-gray-500"
          >
            +{{ keyFeatures.length - 3 }} more
          </span>
        </div>
      </div>

      <!-- Nearby Amenities -->
      <div v-if="result.nearbyAmenities && result.nearbyAmenities.length > 0" class="mb-3">
        <div class="text-xs text-gray-500 mb-1">Nearby:</div>
        <div class="flex flex-wrap gap-1">
          <span
            v-for="amenity in result.nearbyAmenities.slice(0, 2)"
            :key="amenity.name"
            class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-blue-100 text-blue-700"
          >
            {{ amenity.name }} ({{ formatDistance(amenity.distance) }})
          </span>
        </div>
      </div>

      <!-- Relevance Score -->
      <div v-if="result.relevanceScore > 0" class="mb-3">
        <div class="flex items-center justify-between text-xs text-gray-500">
          <span>Match Score</span>
          <div class="flex items-center">
            <div class="w-12 bg-gray-200 rounded-full h-1.5 mr-2">
              <div 
                class="bg-primary-600 h-1.5 rounded-full transition-all duration-300"
                :style="{ width: `${result.relevanceScore * 100}%` }"
              ></div>
            </div>
            <span>{{ Math.round(result.relevanceScore * 100) }}%</span>
          </div>
        </div>
      </div>

      <!-- Actions -->
      <div class="flex items-center justify-between pt-3 border-t border-gray-100">
        <div class="text-xs text-gray-500">
          Listed {{ formatDate(property.createdAt) }}
        </div>
        <button
          @click="$emit('view-details', result)"
          class="px-4 py-2 bg-primary-600 text-white text-sm font-medium rounded-md hover:bg-primary-700 transition-colors duration-200"
        >
          View Details
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import {
  HomeIcon, 
  HeartIcon, 
  MapPinIcon 
} from '@heroicons/vue/24/outline'
import type { SearchResult } from '@/services/searchService'
import { buildAuthenticatedFileUrl } from '@/utils/fileUrl'
import { getDefaultCurrency } from '@/utils/currency'

interface Props {
  result: SearchResult
  isFavorite?: boolean
}

interface Emits {
  (e: 'view-details', result: SearchResult): void
  (e: 'toggle-favorite', propertyId: string): void
}

const { t } = useI18n()
const props = defineProps<Props>()
defineEmits<Emits>()

// Computed
const property = computed(() => props.result.property)

const primaryImage = computed(() => {
  return property.value.images.find(img => img.isPrimary) || property.value.images[0]
})

const pricePerSqm = computed(() => {
  if (property.value.area > 0) {
    return Math.round(property.value.price / property.value.area)
  }
  return null
})

const keyFeatures = computed(() => {
  const features: string[] = []
  const chars = property.value.characteristics
  
  if (chars.hasParking) features.push('Parking')
  if (chars.hasGarden) features.push('Garden')
  if (chars.hasPool) features.push('Pool')
  if (chars.hasBalcony) features.push('Balcony')
  if (chars.hasElevator) features.push('Elevator')
  if (chars.hasAirConditioning) features.push('A/C')
  if (chars.furnished) features.push('Furnished')
  if (chars.hasFireplace) features.push('Fireplace')
  if (chars.energyRating) features.push(`Energy ${chars.energyRating}`)
  
  return features
})

// Methods
function formatPropertyType(type: string): string {
  const types: Record<string, string> = {
    apartment: 'Apartment',
    house: 'House',
    commercial: 'Commercial',
    land: 'Land',
    office: 'Office',
    warehouse: 'Warehouse',
    retail: 'Retail'
  }
  return types[type] || type
}

function formatStatus(status: string): string {
  const statuses: Record<string, string> = {
    available: 'Available',
    sold: 'Sold',
    rented: 'Rented',
    maintenance: 'Maintenance',
    pending: 'Pending',
    draft: 'Draft'
  }
  return statuses[status] || status
}

function getStatusClass(status: string): string {
  const classes: Record<string, string> = {
    available: 'bg-green-100 text-green-800',
    sold: 'bg-red-100 text-red-800',
    rented: 'bg-blue-100 text-blue-800',
    maintenance: 'bg-yellow-100 text-yellow-800',
    pending: 'bg-orange-100 text-orange-800',
    draft: 'bg-gray-100 text-gray-800'
  }
  return classes[status] || 'bg-gray-100 text-gray-800'
}

function formatPrice(price: number, currency: string): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: currency || getDefaultCurrency(),
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(price)
}

function formatDistance(distance: number): string {
  if (distance < 1) {
    return `${Math.round(distance * 1000)}m`
  }
  return `${distance.toFixed(1)}km`
}

function formatDate(dateString: string): string {
  return formatCalendarDate(dateString)
}
</script>