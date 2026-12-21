<template>
  <div class="bg-white shadow-lg rounded-lg">
    <!-- Search Header -->
    <div class="px-6 py-4 border-b border-gray-200">
      <div class="flex items-center justify-between">
        <h2 class="text-xl font-semibold text-gray-900">Advanced Property Search</h2>
        <button
          @click="toggleAdvanced"
          class="text-sm text-primary-600 hover:text-primary-700 font-medium"
        >
          {{ showAdvanced ? 'Simple Search' : 'Advanced Filters' }}
        </button>
      </div>
    </div>

    <form @submit.prevent="performSearch" class="p-6 space-y-6">
      <!-- Basic Search -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <!-- Location Search -->
        <div class="relative">
          <label class="block text-sm font-medium text-gray-700 mb-1">Location</label>
          <div class="relative">
            <input
              v-model="searchForm.locationQuery"
              type="text"
              placeholder="Enter city, neighborhood, or address..."
              data-testid="location-input"
              class="w-full pl-10 pr-10 py-2 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
              @input="handleLocationSearch"
            />
            <MapPinIcon class="absolute left-3 top-2.5 h-5 w-5 text-gray-400" />
            <button
              type="button"
              @click="getCurrentLocation"
              :disabled="gettingLocation"
              class="absolute right-2 top-1.5 p-1 text-gray-400 hover:text-primary-600 focus:outline-none"
              title="Use current location"
            >
              <GlobeAltIcon v-if="!gettingLocation" class="h-5 w-5" />
              <div v-else class="h-5 w-5 animate-spin rounded-full border-2 border-primary-600 border-t-transparent"></div>
            </button>
          </div>
          
          <!-- Location Suggestions -->
          <div 
            v-if="locationSuggestions.length > 0" 
            data-testid="location-suggestions"
            class="absolute z-10 w-full mt-1 bg-white border border-gray-300 rounded-md shadow-lg max-h-60 overflow-auto"
          >
            <button
              v-for="suggestion in locationSuggestions"
              :key="`${suggestion.name}-${suggestion.coordinates.latitude}`"
              type="button"
              @click="selectLocation(suggestion)"
              class="w-full px-4 py-2 text-left hover:bg-gray-50 focus:bg-gray-50 focus:outline-none"
            >
              <div class="font-medium text-gray-900">{{ suggestion.name }}</div>
              <div class="text-sm text-gray-500">{{ suggestion.country }}, {{ suggestion.region }}</div>
            </button>
          </div>
        </div>

        <!-- Property Type -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Property Type</label>
          <select
            v-model="searchForm.type"
            class="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
          >
            <option value="">All Types</option>
            <option value="apartment">Apartment</option>
            <option value="house">House</option>
            <option value="commercial">Commercial</option>
            <option value="land">Land</option>
            <option value="office">Office</option>
            <option value="warehouse">Warehouse</option>
            <option value="retail">Retail</option>
          </select>
        </div>

        <!-- Price Range -->
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Price Range</label>
          <div class="grid grid-cols-2 gap-2">
            <input
              v-model.number="searchForm.minPrice"
              type="number"
              placeholder="Min"
              class="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
            />
            <input
              v-model.number="searchForm.maxPrice"
              type="number"
              placeholder="Max"
              class="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
            />
          </div>
        </div>
      </div>

      <!-- Advanced Filters -->
      <div v-if="showAdvanced" class="space-y-6 pt-6 border-t border-gray-200">
        <!-- Property Details -->
        <div>
          <h3 class="text-lg font-medium text-gray-900 mb-4">Property Details</h3>
          <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Bedrooms</label>
              <select
                v-model="searchForm.minBedrooms"
                class="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
              >
                <option value="">Any</option>
                <option :value="1">1+</option>
                <option :value="2">2+</option>
                <option :value="3">3+</option>
                <option :value="4">4+</option>
                <option :value="5">5+</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Bathrooms</label>
              <select
                v-model="searchForm.minBathrooms"
                class="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
              >
                <option value="">Any</option>
                <option :value="1">1+</option>
                <option :value="2">2+</option>
                <option :value="3">3+</option>
                <option :value="4">4+</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Min Area (sqm)</label>
              <input
                v-model.number="searchForm.minArea"
                type="number"
                placeholder="Min area"
                class="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Max Area (sqm)</label>
              <input
                v-model.number="searchForm.maxArea"
                type="number"
                placeholder="Max area"
                class="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
              />
            </div>
          </div>
        </div>

        <!-- Location Settings -->
        <div>
          <h3 class="text-lg font-medium text-gray-900 mb-4">Location & Distance</h3>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Search Radius (km)</label>
              <select
                v-model.number="searchForm.radius"
                class="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
              >
                <option :value="1">1 km</option>
                <option :value="2">2 km</option>
                <option :value="5">5 km</option>
                <option :value="10">10 km</option>
                <option :value="25">25 km</option>
                <option :value="50">50 km</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Show Distance</label>
              <label class="flex items-center">
                <input
                  v-model="searchForm.showDistance"
                  type="checkbox"
                  class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                />
                <span class="ml-2 text-sm text-gray-700">Display distance from search location</span>
              </label>
            </div>
          </div>
        </div>

        <!-- Amenities -->
        <div>
          <h3 class="text-lg font-medium text-gray-900 mb-4">Property Features</h3>
          <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
            <label class="flex items-center">
              <input
                v-model="searchForm.hasParking"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <span class="ml-2 text-sm text-gray-700">Parking</span>
            </label>
            <label class="flex items-center">
              <input
                v-model="searchForm.hasGarden"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <span class="ml-2 text-sm text-gray-700">Garden</span>
            </label>
            <label class="flex items-center">
              <input
                v-model="searchForm.hasPool"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <span class="ml-2 text-sm text-gray-700">Swimming Pool</span>
            </label>
            <label class="flex items-center">
              <input
                v-model="searchForm.hasBalcony"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <span class="ml-2 text-sm text-gray-700">Balcony</span>
            </label>
            <label class="flex items-center">
              <input
                v-model="searchForm.hasElevator"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <span class="ml-2 text-sm text-gray-700">Elevator</span>
            </label>
            <label class="flex items-center">
              <input
                v-model="searchForm.hasAirConditioning"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <span class="ml-2 text-sm text-gray-700">Air Conditioning</span>
            </label>
            <label class="flex items-center">
              <input
                v-model="searchForm.furnished"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <span class="ml-2 text-sm text-gray-700">Furnished</span>
            </label>
            <label class="flex items-center">
              <input
                v-model="searchForm.hasFireplace"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <span class="ml-2 text-sm text-gray-700">Fireplace</span>
            </label>
          </div>
        </div>

        <!-- Nearby Amenities -->
        <div>
          <h3 class="text-lg font-medium text-gray-900 mb-4">Nearby Amenities</h3>
          <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
            <label class="flex items-center">
              <input
                v-model="searchForm.nearbySchools"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <span class="ml-2 text-sm text-gray-700">Schools</span>
            </label>
            <label class="flex items-center">
              <input
                v-model="searchForm.nearbyTransport"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <span class="ml-2 text-sm text-gray-700">Public Transport</span>
            </label>
            <label class="flex items-center">
              <input
                v-model="searchForm.nearbyShopping"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <span class="ml-2 text-sm text-gray-700">Shopping</span>
            </label>
            <label class="flex items-center">
              <input
                v-model="searchForm.nearbyHealthcare"
                type="checkbox"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <span class="ml-2 text-sm text-gray-700">Healthcare</span>
            </label>
          </div>
        </div>

        <!-- Energy & Environment -->
        <div>
          <h3 class="text-lg font-medium text-gray-900 mb-4">Energy & Environment</h3>
          <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Energy Rating</label>
              <select
                v-model="searchForm.energyRating"
                class="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
              >
                <option value="">Any</option>
                <option value="A">A - Excellent</option>
                <option value="B">B - Good</option>
                <option value="C">C - Average</option>
                <option value="D">D - Below Average</option>
                <option value="E">E - Poor</option>
              </select>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Year Built (From)</label>
              <input
                v-model.number="searchForm.minYearBuilt"
                type="number"
                min="1800"
                :max="new Date().getFullYear()"
                placeholder="e.g. 2000"
                class="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
              />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-1">Year Built (To)</label>
              <input
                v-model.number="searchForm.maxYearBuilt"
                type="number"
                min="1800"
                :max="new Date().getFullYear()"
                placeholder="e.g. 2024"
                class="w-full py-2 px-3 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Search Actions -->
      <div class="flex items-center justify-between pt-6 border-t border-gray-200">
        <div class="flex items-center space-x-4">
          <button
            type="button"
            @click="clearFilters"
            class="text-sm text-gray-500 hover:text-gray-700"
          >
            Clear All Filters
          </button>
          <button
            type="button"
            @click="saveSearch"
            class="text-sm text-primary-600 hover:text-primary-700"
          >
            Save Search
          </button>
        </div>
        <div class="flex items-center space-x-3">
          <button
            type="button"
            @click="$emit('cancel')"
            class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
          >
            Cancel
          </button>
          <button
            type="submit"
            :disabled="isSearching"
            class="px-6 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 disabled:opacity-50"
          >
            <span v-if="!isSearching">Search Properties</span>
            <span v-else class="flex items-center">
              <div class="animate-spin -ml-1 mr-2 h-4 w-4 border-2 border-white border-t-transparent rounded-full"></div>
              Searching...
            </span>
          </button>
        </div>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { useToast } from '@/composables/useToast'
import { ref, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { 
  MapPinIcon, 
  GlobeAltIcon 
} from '@heroicons/vue/24/outline'
import { SearchService } from '@/services/searchService'
import type { AdvancedSearchFilters, GeolocationCoordinates } from '@/services/searchService'

const notify = useToast()

interface LocationSuggestion {
  name: string
  coordinates: GeolocationCoordinates
  type: 'city' | 'neighborhood' | 'address'
  country: string
  region: string
}

interface Emits {
  (e: 'search', filters: AdvancedSearchFilters): void
  (e: 'cancel'): void
}

const { t } = useI18n()
const emit = defineEmits<Emits>()

// State
const showAdvanced = ref(false)
const isSearching = ref(false)
const gettingLocation = ref(false)
const locationSuggestions = ref<LocationSuggestion[]>([])
const selectedLocation = ref<GeolocationCoordinates | null>(null)

// Search form
const searchForm = reactive({
  locationQuery: '',
  type: '',
  minPrice: null as number | null,
  maxPrice: null as number | null,
  minBedrooms: null as number | null,
  minBathrooms: null as number | null,
  minArea: null as number | null,
  maxArea: null as number | null,
  radius: 5,
  showDistance: true,
  
  // Property features
  hasParking: false,
  hasGarden: false,
  hasPool: false,
  hasBalcony: false,
  hasElevator: false,
  hasAirConditioning: false,
  furnished: false,
  hasFireplace: false,
  
  // Nearby amenities
  nearbySchools: false,
  nearbyTransport: false,
  nearbyShopping: false,
  nearbyHealthcare: false,
  
  // Energy & environment
  energyRating: '',
  minYearBuilt: null as number | null,
  maxYearBuilt: null as number | null
})

// Methods
function toggleAdvanced() {
  showAdvanced.value = !showAdvanced.value
}

async function handleLocationSearch() {
  if (searchForm.locationQuery.length < 2) {
    locationSuggestions.value = []
    return
  }

  try {
    const suggestions = await SearchService.searchLocations(searchForm.locationQuery)
    locationSuggestions.value = suggestions
  } catch (error) {
    console.error('Location search error:', error)
  }
}

function selectLocation(suggestion: LocationSuggestion) {
  searchForm.locationQuery = suggestion.name
  selectedLocation.value = suggestion.coordinates
  locationSuggestions.value = []
}

async function getCurrentLocation() {
  gettingLocation.value = true
  
  try {
    const coordinates = await SearchService.getCurrentLocation()
    selectedLocation.value = coordinates
    searchForm.locationQuery = 'Current Location'
  } catch (error) {
    console.error('Geolocation error:', error)
    notify.warning(t('common.notice.locationUnavailable'))
  } finally {
    gettingLocation.value = false
  }
}

async function performSearch() {
  isSearching.value = true
  
  try {
    // Build search filters
    const filters: AdvancedSearchFilters = {
      search: searchForm.locationQuery,
      type: (searchForm.type as any) || undefined,
      minPrice: searchForm.minPrice || undefined,
      maxPrice: searchForm.maxPrice || undefined,
      minBedrooms: searchForm.minBedrooms || undefined,
      minBathrooms: searchForm.minBathrooms || undefined,
      minArea: searchForm.minArea || undefined,
      maxArea: searchForm.maxArea || undefined,
      minYearBuilt: searchForm.minYearBuilt || undefined,
      maxYearBuilt: searchForm.maxYearBuilt || undefined,
      
      // Property features
      hasParking: searchForm.hasParking || undefined,
      hasGarden: searchForm.hasGarden || undefined,
      hasPool: searchForm.hasPool || undefined,
      hasBalcony: searchForm.hasBalcony || undefined,
      furnished: searchForm.furnished || undefined,
      
      // Location
      location: selectedLocation.value ? {
        coordinates: selectedLocation.value,
        radius: searchForm.radius
      } : undefined,
      
      // Nearby amenities
      nearbyAmenities: [
        ...(searchForm.nearbySchools ? ['schools'] : []),
        ...(searchForm.nearbyTransport ? ['transport'] : []),
        ...(searchForm.nearbyShopping ? ['shopping'] : []),
        ...(searchForm.nearbyHealthcare ? ['healthcare'] : [])
      ],
      
      // Environmental factors
      environmentalFactors: searchForm.energyRating ? {
        energyRating: [searchForm.energyRating]
      } : undefined
    }

    emit('search', filters)
  } finally {
    isSearching.value = false
  }
}

function clearFilters() {
  Object.assign(searchForm, {
    locationQuery: '',
    type: '',
    minPrice: null,
    maxPrice: null,
    minBedrooms: null,
    minBathrooms: null,
    minArea: null,
    maxArea: null,
    radius: 5,
    showDistance: true,
    hasParking: false,
    hasGarden: false,
    hasPool: false,
    hasBalcony: false,
    hasElevator: false,
    hasAirConditioning: false,
    furnished: false,
    hasFireplace: false,
    nearbySchools: false,
    nearbyTransport: false,
    nearbyShopping: false,
    nearbyHealthcare: false,
    energyRating: '',
    minYearBuilt: null,
    maxYearBuilt: null
  })
  
  selectedLocation.value = null
  locationSuggestions.value = []
}

function saveSearch() {
  // TODO: Implement save search functionality
  notify.info(t('common.notice.comingSoon'))
}
</script>