<template>
  <div class="space-y-6">
      <!-- Page Header -->
      <div>
        <h1 class="text-2xl font-bold text-gray-900">Property Search</h1>
        <p class="mt-1 text-sm text-gray-500">
          Find your perfect property with advanced search and location features
        </p>
      </div>

      <!-- Search Form -->
      <AdvancedPropertySearch
        v-if="!searchPerformed || showSearchForm"
        @search="handleSearch"
        @cancel="showSearchForm = false"
      />

      <!-- Quick Search Toggle -->
      <div v-if="searchPerformed && !showSearchForm" class="flex items-center justify-between">
        <button
          @click="showSearchForm = true"
          class="inline-flex items-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500"
        >
          <AdjustmentsHorizontalIcon class="h-4 w-4 mr-2" />
          Modify Search
        </button>
        
        <div v-if="lastSearchQuery" class="text-sm text-gray-500">
          Searched for: <span class="font-medium">{{ lastSearchQuery }}</span>
        </div>
      </div>

      <!-- Search Results -->
      <PropertySearchResults
        v-if="searchPerformed"
        data-testid="search-results"
        :search-response="searchResponse"
        :is-loading="isSearching"
        :current-page="currentPage"
        :page-size="pageSize"
        @page-change="handlePageChange"
        @sort-change="handleSortChange"
        @modify-search="showSearchForm = true"
        @toggle-favorite="handleToggleFavorite"
      />

      <!-- Saved Searches -->
      <div v-if="!searchPerformed && savedSearches.length > 0" class="bg-white shadow rounded-lg p-6">
        <h2 class="text-lg font-medium text-gray-900 mb-4">Saved Searches</h2>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div
            v-for="search in savedSearches"
            :key="search.id"
            class="border border-gray-200 rounded-lg p-4 hover:border-primary-300 cursor-pointer"
            @click="loadSavedSearch(search)"
          >
            <div class="flex items-center justify-between">
              <h3 class="font-medium text-gray-900">{{ search.name }}</h3>
              <span class="text-xs text-gray-500">{{ formatDate(search.createdAt) }}</span>
            </div>
            <p class="text-sm text-gray-600 mt-1">{{ search.description }}</p>
            <div class="flex items-center mt-2 text-xs text-gray-500">
              <span>{{ search.resultCount }} results</span>
              <span class="mx-1">•</span>
              <span>{{ search.location }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Getting Started Guide -->
      <div v-if="!searchPerformed && savedSearches.length === 0" class="bg-gradient-to-r from-primary-50 to-blue-50 rounded-lg p-6">
        <div class="flex items-start">
          <div class="flex-shrink-0">
            <MagnifyingGlassIcon class="h-8 w-8 text-primary-600" />
          </div>
          <div class="ml-4">
            <h2 class="text-lg font-medium text-gray-900">Advanced Property Search</h2>
            <p class="mt-1 text-sm text-gray-600">
              Use our powerful search tools to find properties that match your exact requirements.
            </p>
            <div class="mt-4 grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">
              <div class="flex items-start">
                <MapPinIcon class="h-5 w-5 text-primary-500 mt-0.5 mr-2 flex-shrink-0" />
                <div>
                  <div class="font-medium text-gray-900">Location-Based Search</div>
                  <div class="text-gray-600">Find properties by location, distance, and nearby amenities</div>
                </div>
              </div>
              <div class="flex items-start">
                <AdjustmentsHorizontalIcon class="h-5 w-5 text-primary-500 mt-0.5 mr-2 flex-shrink-0" />
                <div>
                  <div class="font-medium text-gray-900">Advanced Filters</div>
                  <div class="text-gray-600">Filter by features, energy rating, and investment metrics</div>
                </div>
              </div>
              <div class="flex items-start">
                <GlobeAltIcon class="h-5 w-5 text-primary-500 mt-0.5 mr-2 flex-shrink-0" />
                <div>
                  <div class="font-medium text-gray-900">Geolocation</div>
                  <div class="text-gray-600">Use your current location or search specific areas</div>
                </div>
              </div>
              <div class="flex items-start">
                <BookmarkIcon class="h-5 w-5 text-primary-500 mt-0.5 mr-2 flex-shrink-0" />
                <div>
                  <div class="font-medium text-gray-900">Save Searches</div>
                  <div class="text-gray-600">Save and rerun your favorite search criteria</div>
                </div>
              </div>
            </div>
          </div>
        </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { formatCalendarDate } from '@/utils/date'
import {
  MagnifyingGlassIcon,
  MapPinIcon,
  AdjustmentsHorizontalIcon,
  GlobeAltIcon,
  BookmarkIcon
} from '@heroicons/vue/24/outline'
import AdvancedPropertySearch from '../components/AdvancedPropertySearch.vue'
import PropertySearchResults from '../components/PropertySearchResults.vue'
import { SearchService } from '@/services/searchService'
import type { 
  AdvancedSearchFilters, 
  SearchResponse 
} from '@/services/searchService'

interface SavedSearch {
  id: string
  name: string
  description: string
  filters: AdvancedSearchFilters
  resultCount: number
  location: string
  createdAt: string
}

// State
const searchPerformed = ref(false)
const showSearchForm = ref(true)
const isSearching = ref(false)
const searchResponse = ref<SearchResponse | null>(null)
const currentPage = ref(1)
const pageSize = ref(20)
const lastSearchQuery = ref('')
const savedSearches = ref<SavedSearch[]>([])

const currentFilters = ref<AdvancedSearchFilters>({})
const currentSortBy = ref('relevance')
const currentSortOrder = ref<'asc' | 'desc'>('desc')

// Methods
async function handleSearch(filters: AdvancedSearchFilters) {
  isSearching.value = true
  searchPerformed.value = true
  showSearchForm.value = false
  currentFilters.value = filters
  currentPage.value = 1
  lastSearchQuery.value = filters.search || filters.location?.query || 'Advanced search'

  try {
    const response = await SearchService.searchProperties(filters, {
      page: currentPage.value,
      limit: pageSize.value,
      sortBy: currentSortBy.value,
      sortOrder: currentSortOrder.value
    })
    
    searchResponse.value = response
  } catch (error) {
    console.error('Search failed:', error)
    // Handle error - show notification
  } finally {
    isSearching.value = false
  }
}

async function handlePageChange(page: number) {
  currentPage.value = page
  await performSearch()
}

async function handleSortChange(sortBy: string, sortOrder: 'asc' | 'desc') {
  currentSortBy.value = sortBy
  currentSortOrder.value = sortOrder
  currentPage.value = 1
  await performSearch()
}

async function performSearch() {
  if (!currentFilters.value) return
  
  isSearching.value = true
  
  try {
    const response = await SearchService.searchProperties(currentFilters.value, {
      page: currentPage.value,
      limit: pageSize.value,
      sortBy: currentSortBy.value,
      sortOrder: currentSortOrder.value
    })
    
    searchResponse.value = response
  } catch (error) {
    console.error('Search failed:', error)
  } finally {
    isSearching.value = false
  }
}

function handleToggleFavorite(propertyId: string) {
  // TODO: Implement favorite functionality
  console.log('Toggle favorite:', propertyId)
}

function loadSavedSearch(savedSearch: SavedSearch) {
  currentFilters.value = savedSearch.filters
  handleSearch(savedSearch.filters)
}

function loadSavedSearches() {
  // Mock saved searches - in real app, load from API
  savedSearches.value = [
    {
      id: 'search-1',
      name: 'Downtown Apartments',
      description: '2+ bedrooms, parking, near subway',
      filters: {
        search: 'downtown',
        type: 'apartment',
        minBedrooms: 2,
        hasParking: true,
        nearbyAmenities: ['transport']
      },
      resultCount: 23,
      location: 'Downtown',
      createdAt: '2024-03-15T10:00:00Z'
    },
    {
      id: 'search-2',
      name: 'Family Houses',
      description: 'Houses with garden and pool, good schools nearby',
      filters: {
        type: 'house',
        hasGarden: true,
        hasPool: true,
        nearbyAmenities: ['schools']
      },
      resultCount: 15,
      location: 'Suburbs',
      createdAt: '2024-03-10T14:30:00Z'
    }
  ]
}

function formatDate(dateString: string): string {
  return formatCalendarDate(dateString)
}

// Lifecycle
onMounted(() => {
  loadSavedSearches()
})
</script>