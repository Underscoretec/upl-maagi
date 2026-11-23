<template>
  <div class="fixed inset-0 z-50 overflow-y-auto">
    <div class="flex min-h-screen items-center justify-center px-4 pt-4 pb-20 text-center sm:block sm:p-0">
      <!-- Background overlay -->
      <div
        class="fixed inset-0 bg-gray-900 bg-opacity-75 transition-opacity"
        @click="$emit('close')"
      ></div>

      <!-- Modal panel -->
      <div class="inline-block transform overflow-hidden rounded-lg bg-white text-left align-bottom shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-6xl sm:align-middle">
        <!-- Header -->
        <div class="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
          <div class="flex items-center justify-between">
            <h3 class="text-lg font-medium leading-6 text-gray-900">
              Property Locations
            </h3>
            <button
              @click="$emit('close')"
              class="inline-flex items-center p-2 border border-transparent rounded-md text-gray-400 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
            >
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>
        </div>

        <!-- Map Content -->
        <div class="px-4 pb-4 sm:px-6 sm:pb-6">
          <div class="h-96 bg-gray-100 rounded-lg flex items-center justify-center relative">
            <!-- Placeholder for actual map integration -->
            <div class="text-center">
              <MapIcon class="mx-auto h-16 w-16 text-gray-400 mb-4" />
              <h3 class="text-lg font-medium text-gray-900 mb-2">Interactive Map</h3>
              <p class="text-sm text-gray-500 mb-4">
                Map integration with providers like Google Maps, Mapbox, or OpenStreetMap would be displayed here.
              </p>
              <div class="text-xs text-gray-400">
                Center: {{ center?.latitude.toFixed(4) }}, {{ center?.longitude.toFixed(4) }}
              </div>
            </div>

            <!-- Mock Property Markers -->
            <div class="absolute inset-0 pointer-events-none">
              <div
                v-for="(result, index) in results.slice(0, 5)"
                :key="result.property.id"
                class="absolute"
                :style="getMarkerPosition(index)"
              >
                <div 
                  class="w-6 h-6 bg-primary-600 rounded-full flex items-center justify-center text-white text-xs font-bold shadow-lg pointer-events-auto cursor-pointer hover:bg-primary-700"
                  @click="$emit('select-property', result)"
                  :title="result.property.title"
                >
                  {{ index + 1 }}
                </div>
              </div>
            </div>
          </div>

          <!-- Property List -->
          <div class="mt-6">
            <h4 class="text-sm font-medium text-gray-900 mb-3">Properties on Map</h4>
            <div class="max-h-64 overflow-y-auto space-y-2">
              <div
                v-for="(result, index) in results"
                :key="result.property.id"
                class="flex items-center p-3 border border-gray-200 rounded-lg hover:bg-gray-50 cursor-pointer"
                @click="$emit('select-property', result)"
              >
                <div class="w-6 h-6 bg-primary-600 rounded-full flex items-center justify-center text-white text-xs font-bold mr-3">
                  {{ index + 1 }}
                </div>
                <div class="flex-1 min-w-0">
                  <p class="text-sm font-medium text-gray-900 truncate">
                    {{ result.property.title }}
                  </p>
                  <p class="text-sm text-gray-500 truncate">
                    {{ result.property.address }}, {{ result.property.city }}
                  </p>
                </div>
                <div class="text-right">
                  <p class="text-sm font-medium text-primary-600">
                    {{ formatPrice(result.property.price, result.property.currency) }}
                  </p>
                  <p v-if="result.distance" class="text-xs text-gray-500">
                    {{ formatDistance(result.distance) }}
                  </p>
                </div>
              </div>
            </div>
          </div>

          <!-- Map Controls -->
          <div class="mt-6 flex items-center justify-between">
            <div class="flex items-center space-x-4 text-sm text-gray-500">
              <div class="flex items-center">
                <div class="w-3 h-3 bg-primary-600 rounded-full mr-2"></div>
                Available Properties
              </div>
              <div class="flex items-center">
                <div class="w-3 h-3 bg-gray-400 rounded-full mr-2"></div>
                Search Center
              </div>
            </div>
            <div class="text-sm text-gray-500">
              Showing {{ results.length }} properties
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import {
  XMarkIcon,
  MapIcon
} from '@heroicons/vue/24/outline'
import type { SearchResult, GeolocationCoordinates } from '@/services/searchService'

interface Props {
  results: SearchResult[]
  center: GeolocationCoordinates | null
}

interface Emits {
  (e: 'close'): void
  (e: 'select-property', result: SearchResult): void
}

const { t } = useI18n()
const props = defineProps<Props>()
defineEmits<Emits>()

// Methods
function getMarkerPosition(index: number): { left: string; top: string } {
  // Mock positioning - in real implementation, this would calculate based on coordinates
  const positions = [
    { left: '30%', top: '40%' },
    { left: '60%', top: '30%' },
    { left: '45%', top: '60%' },
    { left: '70%', top: '50%' },
    { left: '25%', top: '70%' }
  ]
  
  return positions[index] || { left: '50%', top: '50%' }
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
</script>