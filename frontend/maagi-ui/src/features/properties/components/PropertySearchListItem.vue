<template>
  <div class="bg-white rounded-lg shadow-md overflow-hidden hover:shadow-lg transition-shadow duration-200">
    <div class="flex">
      <!-- Property Image -->
      <div class="relative w-32 h-32 flex-shrink-0">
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
          <HomeIcon class="h-8 w-8 text-gray-400" />
        </div>
        
        <!-- Status Badge -->
        <div class="absolute top-2 left-2">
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
      <div class="flex-1 p-4">
        <div class="flex items-start justify-between">
          <!-- Left Column -->
          <div class="flex-1 min-w-0">
            <!-- Title and Location -->
            <div class="mb-2">
              <h3 class="text-lg font-semibold text-gray-900 truncate">
                {{ property.title }}
              </h3>
              <div class="flex items-center text-sm text-gray-600 mt-1">
                <MapPinIcon class="h-4 w-4 mr-1 flex-shrink-0" />
                <span class="truncate">{{ property.address }}, {{ property.city }}</span>
                <span v-if="result.distance" class="ml-2 text-primary-600 font-medium">
                  ({{ formatDistance(result.distance) }})
                </span>
              </div>
            </div>

            <!-- Property Info -->
            <div class="flex items-center space-x-4 text-sm text-gray-600 mb-2">
              <div class="flex items-center">
                <HomeIcon class="h-4 w-4 mr-1" />
                <span>{{ property.bedrooms }} bedrooms</span>
              </div>
              <div class="flex items-center">
                <span class="w-4 h-4 mr-1 text-center">🚿</span>
                <span>{{ property.bathrooms }} bathrooms</span>
              </div>
              <div class="flex items-center">
                <span class="w-4 h-4 mr-1 text-center">📐</span>
                <span>{{ property.area }}m²</span>
              </div>
              <div v-if="property.yearBuilt" class="flex items-center">
                <span class="w-4 h-4 mr-1 text-center">🏗️</span>
                <span>{{ property.yearBuilt }}</span>
              </div>
            </div>

            <!-- Key Features -->
            <div v-if="keyFeatures.length > 0" class="mb-2">
              <div class="flex flex-wrap gap-1">
                <span
                  v-for="feature in keyFeatures.slice(0, 5)"
                  :key="feature"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-gray-100 text-gray-700"
                >
                  {{ feature }}
                </span>
                <span
                  v-if="keyFeatures.length > 5"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-gray-100 text-gray-500"
                >
                  +{{ keyFeatures.length - 5 }} more
                </span>
              </div>
            </div>

            <!-- Nearby Amenities -->
            <div v-if="result.nearbyAmenities && result.nearbyAmenities.length > 0" class="mb-2">
              <div class="text-xs text-gray-500 mb-1">Nearby amenities:</div>
              <div class="flex flex-wrap gap-1">
                <span
                  v-for="amenity in result.nearbyAmenities.slice(0, 3)"
                  :key="amenity.name"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-blue-100 text-blue-700"
                >
                  {{ amenity.name }} ({{ formatDistance(amenity.distance) }})
                </span>
              </div>
            </div>

            <!-- Matching Criteria -->
            <div v-if="result.matchingCriteria.length > 0" class="text-xs text-gray-500">
              Matches: {{ result.matchingCriteria.join(', ') }}
            </div>
          </div>

          <!-- Right Column -->
          <div class="ml-4 flex flex-col items-end">
            <!-- Price -->
            <div class="text-right mb-2">
              <div class="text-2xl font-bold text-primary-600">
                {{ formatPrice(property.price, property.currency) }}
              </div>
              <div v-if="pricePerSqm" class="text-sm text-gray-500">
                {{ formatPrice(pricePerSqm, property.currency) }}/m²
              </div>
            </div>

            <!-- Relevance Score -->
            <div v-if="result.relevanceScore > 0" class="mb-3">
              <div class="flex items-center text-xs text-gray-500">
                <span class="mr-2">Match</span>
                <div class="w-16 bg-gray-200 rounded-full h-1.5 mr-2">
                  <div 
                    class="bg-primary-600 h-1.5 rounded-full transition-all duration-300"
                    :style="{ width: `${result.relevanceScore * 100}%` }"
                  ></div>
                </div>
                <span>{{ Math.round(result.relevanceScore * 100) }}%</span>
              </div>
            </div>

            <!-- Actions -->
            <div class="flex items-center space-x-2">
              <button
                @click.stop="$emit('toggle-favorite', property.id)"
                class="p-2 rounded-full hover:bg-gray-100 transition-colors duration-200"
              >
                <HeartIcon 
                  :class="[
                    'h-5 w-5',
                    isFavorite ? 'text-red-500 fill-current' : 'text-gray-400'
                  ]"
                />
              </button>
              <button
                @click="$emit('view-details', result)"
                class="px-4 py-2 bg-primary-600 text-white text-sm font-medium rounded-md hover:bg-primary-700 transition-colors duration-200"
              >
                View Details
              </button>
            </div>

            <!-- Listed Date -->
            <div class="text-xs text-gray-500 mt-2">
              Listed {{ formatDate(property.createdAt) }}
            </div>
          </div>
        </div>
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