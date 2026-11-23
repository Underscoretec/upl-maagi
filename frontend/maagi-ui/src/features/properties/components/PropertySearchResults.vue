<template>
  <div class="space-y-6">
    <!-- Search Summary -->
    <div class="bg-white shadow rounded-lg p-6">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-xl font-semibold text-gray-900">Search Results</h2>
          <p class="mt-1 text-sm text-gray-500">
            {{ searchResponse?.totalCount || 0 }} properties found
            <span v-if="searchResponse?.searchTime">
              in {{ searchResponse.searchTime }}ms
            </span>
          </p>
        </div>
        <div class="flex items-center space-x-2">
          <!-- Sort Options -->
          <select
            v-model="sortBy"
            @change="updateSort"
            class="text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
          >
            <option value="relevance">Relevance</option>
            <option value="price-asc">Price: Low to High</option>
            <option value="price-desc">Price: High to Low</option>
            <option value="distance">Distance</option>
            <option value="area-desc">Area: Largest First</option>
            <option value="year-desc">Newest First</option>
          </select>
          
          <!-- View Toggle -->
          <div class="flex rounded-md shadow-sm">
            <button
              @click="viewMode = 'grid'"
              :class="[
                'px-3 py-2 text-sm font-medium rounded-l-md border',
                viewMode === 'grid' 
                  ? 'bg-primary-50 border-primary-500 text-primary-700' 
                  : 'bg-white border-gray-300 text-gray-700 hover:bg-gray-50'
              ]"
            >
              Grid
            </button>
            <button
              @click="viewMode = 'list'"
              :class="[
                'px-3 py-2 text-sm font-medium rounded-r-md border-l-0 border',
                viewMode === 'list' 
                  ? 'bg-primary-50 border-primary-500 text-primary-700' 
                  : 'bg-white border-gray-300 text-gray-700 hover:bg-gray-50'
              ]"
            >
              List
            </button>
          </div>
        </div>
      </div>

      <!-- Search Facets -->
      <div v-if="searchResponse?.facets" class="mt-4 flex flex-wrap gap-4 text-sm">
        <div v-if="searchResponse.facets.types.length > 0">
          <span class="font-medium text-gray-700">Types:</span>
          <span 
            v-for="facet in searchResponse.facets.types" 
            :key="facet.value"
            class="ml-1 inline-flex items-center px-2 py-1 rounded-full text-xs bg-gray-100 text-gray-800"
          >
            {{ facet.value }} ({{ facet.count }})
          </span>
        </div>
        <div v-if="searchResponse.facets.locations.length > 0">
          <span class="font-medium text-gray-700">Areas:</span>
          <span 
            v-for="facet in searchResponse.facets.locations" 
            :key="facet.area"
            class="ml-1 inline-flex items-center px-2 py-1 rounded-full text-xs bg-blue-100 text-blue-800"
          >
            {{ facet.area }} ({{ facet.count }})
          </span>
        </div>
      </div>
    </div>

    <!-- Results -->
    <div v-if="searchResponse?.results && searchResponse.results.length > 0">
      <!-- Grid View -->
      <div v-if="viewMode === 'grid'" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <PropertySearchCard
          v-for="result in sortedResults"
          :key="result.property.id"
          :result="result"
          @view-details="viewPropertyDetails"
          @toggle-favorite="toggleFavorite"
        />
      </div>

      <!-- List View -->
      <div v-else class="space-y-4">
        <PropertySearchListItem
          v-for="result in sortedResults"
          :key="result.property.id"
          :result="result"
          @view-details="viewPropertyDetails"
          @toggle-favorite="toggleFavorite"
        />
      </div>

      <!-- Pagination -->
      <div class="mt-8 flex items-center justify-between">
        <div class="flex items-center text-sm text-gray-500">
          Showing {{ ((currentPage - 1) * pageSize) + 1 }} to 
          {{ Math.min(currentPage * pageSize, searchResponse?.totalCount || 0) }} of 
          {{ searchResponse?.totalCount || 0 }} results
        </div>
        <div class="flex items-center space-x-2">
          <button
            @click="goToPage(currentPage - 1)"
            :disabled="currentPage === 1"
            class="px-3 py-2 text-sm font-medium text-gray-500 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            Previous
          </button>
          <span class="px-3 py-2 text-sm font-medium text-gray-700">
            Page {{ currentPage }} of {{ totalPages }}
          </span>
          <button
            @click="goToPage(currentPage + 1)"
            :disabled="currentPage === totalPages"
            class="px-3 py-2 text-sm font-medium text-gray-500 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            Next
          </button>
        </div>
      </div>
    </div>

    <!-- No Results -->
    <div v-else-if="!isLoading" class="bg-white shadow rounded-lg p-12 text-center">
      <div class="mx-auto h-24 w-24 text-gray-400">
        <svg fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
        </svg>
      </div>
      <h3 class="mt-4 text-lg font-medium text-gray-900">No properties found</h3>
      <p class="mt-2 text-sm text-gray-500">
        Try adjusting your search criteria or expanding your search area.
      </p>
      <button
        @click="$emit('modify-search')"
        class="mt-4 inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700"
      >
        Modify Search
      </button>
    </div>

    <!-- Loading -->
    <div v-else class="bg-white shadow rounded-lg p-12 text-center">
      <div class="animate-spin mx-auto h-12 w-12 border-4 border-primary-600 border-t-transparent rounded-full"></div>
      <p class="mt-4 text-sm text-gray-500">Searching properties...</p>
    </div>

    <!-- Map View Modal -->
    <PropertyMapModal
      v-if="showMapModal"
      :results="sortedResults"
      :center="mapCenter"
      @close="showMapModal = false"
      @select-property="viewPropertyDetails"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import PropertySearchCard from './PropertySearchCard.vue'
import PropertySearchListItem from './PropertySearchListItem.vue'
import PropertyMapModal from './PropertyMapModal.vue'
import type { SearchResponse, SearchResult, GeolocationCoordinates } from '@/services/searchService'

interface Props {
  searchResponse: SearchResponse | null
  isLoading: boolean
  currentPage: number
  pageSize: number
}

interface Emits {
  (e: 'page-change', page: number): void
  (e: 'sort-change', sortBy: string, sortOrder: 'asc' | 'desc'): void
  (e: 'modify-search'): void
  (e: 'toggle-favorite', propertyId: string): void
}

const { t } = useI18n()
const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const router = useRouter()

// State
const viewMode = ref<'grid' | 'list'>('grid')
const sortBy = ref('relevance')
const showMapModal = ref(false)
const favorites = ref<Set<string>>(new Set())

// Computed
const totalPages = computed(() => {
  if (!props.searchResponse) return 0
  return Math.ceil(props.searchResponse.totalCount / props.pageSize)
})

const sortedResults = computed(() => {
  if (!props.searchResponse?.results) return []
  
  const results = [...props.searchResponse.results]
  
  switch (sortBy.value) {
    case 'price-asc':
      return results.sort((a, b) => a.property.price - b.property.price)
    case 'price-desc':
      return results.sort((a, b) => b.property.price - a.property.price)
    case 'distance':
      return results.sort((a, b) => (a.distance || Infinity) - (b.distance || Infinity))
    case 'area-desc':
      return results.sort((a, b) => b.property.area - a.property.area)
    case 'year-desc':
      return results.sort((a, b) => b.property.yearBuilt - a.property.yearBuilt)
    case 'relevance':
    default:
      return results.sort((a, b) => b.relevanceScore - a.relevanceScore)
  }
})

const mapCenter = computed((): GeolocationCoordinates | null => {
  if (!props.searchResponse?.results.length) return null
  
  // Use first result with coordinates as center
  const firstResult = props.searchResponse.results[0]
  // For demo, return NYC coordinates
  return { latitude: 40.7128, longitude: -74.0060 }
})

// Methods
function updateSort() {
  const [field, order] = sortBy.value.includes('-') 
    ? sortBy.value.split('-') 
    : [sortBy.value, 'desc']
  
  emit('sort-change', field, order as 'asc' | 'desc')
}

function goToPage(page: number) {
  if (page >= 1 && page <= totalPages.value) {
    emit('page-change', page)
  }
}

function viewPropertyDetails(result: SearchResult) {
  router.push({
    name: 'properties-detail',
    params: { id: result.property.id }
  })
}

function toggleFavorite(propertyId: string) {
  if (favorites.value.has(propertyId)) {
    favorites.value.delete(propertyId)
  } else {
    favorites.value.add(propertyId)
  }
  emit('toggle-favorite', propertyId)
}

function openMapView() {
  showMapModal.value = true
}

// Load favorites from localStorage on mount
function loadFavorites() {
  try {
    const stored = localStorage.getItem('property-favorites')
    if (stored) {
      favorites.value = new Set(JSON.parse(stored))
    }
  } catch (error) {
    console.error('Failed to load favorites:', error)
  }
}

// Save favorites to localStorage
watch(favorites, (newFavorites) => {
  try {
    localStorage.setItem('property-favorites', JSON.stringify([...newFavorites]))
  } catch (error) {
    console.error('Failed to save favorites:', error)
  }
}, { deep: true })

// Initialize
loadFavorites()
</script>