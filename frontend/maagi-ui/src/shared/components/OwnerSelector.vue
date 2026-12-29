<template>
  <div class="owner-selector">
    <!-- Search and Quick Actions Bar -->
    <div class="flex items-center space-x-2 p-4 border-b border-gray-200">
      <div class="flex-1 relative">
        <MagnifyingGlassIcon class="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-gray-400" />
        <input
          v-model="searchQuery"
          type="text"
          :placeholder="$t('ownerSelector.searchPlaceholder')"
          class="w-full pl-10 pr-4 py-2 border border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
          @input="debouncedSearch"
        />
      </div>
      <button
        @click="showRecent = !showRecent"
        :class="[
          'px-3 py-2 text-xs font-medium rounded-md transition-colors',
          showRecent ? 'bg-primary-100 text-primary-700' : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
        ]"
      >
        ⚡ {{ $t('ownerSelector.recent') }}
      </button>
      <button
        @click="showFavorites = !showFavorites"
        :class="[
          'px-3 py-2 text-xs font-medium rounded-md transition-colors',
          showFavorites ? 'bg-primary-100 text-primary-700' : 'bg-gray-100 text-gray-600 hover:bg-gray-200'
        ]"
      >
        ⭐ {{ $t('ownerSelector.favorites') }}
      </button>
      <SortDropdown v-model="sortBy" />
    </div>

    <!-- Selected Owner Context Bar -->
    <div v-if="selectedOwner" class="p-4 bg-primary-50 border-b border-primary-200">
      <div class="flex items-center justify-between">
        <div class="flex items-center space-x-4">
          <div class="flex items-center space-x-2">
            <span class="font-medium text-primary-900">{{ titledPartyName(selectedOwner, t) }}</span>
            <button
              @click="clearSelection"
              class="text-primary-600 hover:text-primary-800"
            >
              <XMarkIcon class="h-4 w-4" />
            </button>
          </div>
          <div class="text-sm text-primary-700">
            📊 {{ selectedOwner.propertyCount }} {{ $t('ownerSelector.properties') }} |
            💰 ${{ formatCurrency(selectedOwner.monthlyRevenue) }} {{ $t('ownerSelector.monthly') }}
            <span v-if="selectedOwner.alertCount > 0">
              | 🔔 {{ selectedOwner.alertCount }} {{ $t('ownerSelector.alerts') }}
            </span>
          </div>
        </div>
        <button
          @click="toggleFavorite(selectedOwner)"
          :class="[
            'p-1 rounded-full transition-colors',
            selectedOwner.isFavorite ? 'text-yellow-500 hover:text-yellow-600' : 'text-gray-400 hover:text-gray-500'
          ]"
        >
          <StarIcon :class="selectedOwner.isFavorite ? 'fill-current' : ''" class="h-4 w-4" />
        </button>
      </div>

      <!-- Quick Metrics -->
      <div class="mt-2 grid grid-cols-4 gap-4 text-xs text-primary-700">
        <div>
          {{ $t('ownerSelector.properties') }}: {{ selectedOwner.propertyCount }} 
          ({{ selectedOwner.rentedCount }} {{ $t('ownerSelector.rented') }}, {{ selectedOwner.vacantCount }} {{ $t('ownerSelector.vacant') }})
        </div>
        <div>{{ $t('ownerSelector.monthlyRevenue') }}: ${{ formatCurrency(selectedOwner.monthlyRevenue) }}</div>
        <div>{{ $t('ownerSelector.outstandingIssues') }}: {{ selectedOwner.issueCount }}</div>
        <div>{{ $t('ownerSelector.lastActivity') }}: {{ formatLastActivity(selectedOwner.lastActivity) }}</div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="p-8 text-center text-gray-500">
      <div class="animate-spin h-6 w-6 border-2 border-primary-500 border-t-transparent rounded-full mx-auto mb-2"></div>
      <p>{{ $t('ownerSelector.loading', 'Loading owners...') }}</p>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="p-8 text-center text-red-500">
      <div class="mb-2">❌</div>
      <p>{{ error }}</p>
      <button 
        @click="loadOwners" 
        class="mt-2 px-4 py-2 bg-primary-500 text-white rounded-md hover:bg-primary-600 transition-colors"
      >
        {{ $t('ownerSelector.retry', 'Retry') }}
      </button>
    </div>

    <!-- Owner Groups -->
    <div v-else class="max-h-96 overflow-y-auto">
      <!-- Favorites Group -->
      <OwnerGroup 
        v-if="showFavorites || filteredFavorites.length > 0"
        :title="`⭐ ${$t('ownerSelector.favorites')} (${filteredFavorites.length})`"
        :owners="filteredFavorites"
        :is-expanded="expandedGroups.favorites"
        @toggle="toggleGroup('favorites')"
        @select="selectOwner"
        @toggle-favorite="toggleFavorite"
      />

      <!-- Recently Accessed Group -->
      <OwnerGroup 
        v-if="showRecent || filteredRecent.length > 0"
        :title="`⚡ ${$t('ownerSelector.recentlyAccessed')} (${filteredRecent.length})`"
        :owners="filteredRecent"
        :is-expanded="expandedGroups.recent"
        @toggle="toggleGroup('recent')"
        @select="selectOwner"
        @toggle-favorite="toggleFavorite"
      />

      <!-- Needs Attention Group -->
      <OwnerGroup 
        v-if="filteredNeedsAttention.length > 0"
        :title="`🚨 ${$t('ownerSelector.needsAttention')} (${filteredNeedsAttention.length})`"
        :owners="filteredNeedsAttention"
        :is-expanded="expandedGroups.attention"
        badge-color="red"
        @toggle="toggleGroup('attention')"
        @select="selectOwner"
        @toggle-favorite="toggleFavorite"
      />

      <!-- High Activity Group -->
      <OwnerGroup 
        v-if="filteredHighActivity.length > 0"
        :title="`💰 ${$t('ownerSelector.highActivity')} (${filteredHighActivity.length})`"
        :owners="filteredHighActivity"
        :is-expanded="expandedGroups.highActivity"
        badge-color="yellow"
        @toggle="toggleGroup('highActivity')"
        @select="selectOwner"
        @toggle-favorite="toggleFavorite"
      />

      <!-- Corporate Owners Group -->
      <OwnerGroup 
        v-if="filteredCorporate.length > 0"
        :title="`🏢 ${$t('ownerSelector.corporateOwners')} (${filteredCorporate.length})`"
        :owners="filteredCorporate"
        :is-expanded="expandedGroups.corporate"
        @toggle="toggleGroup('corporate')"
        @select="selectOwner"
        @toggle-favorite="toggleFavorite"
      />

      <!-- Individual Owners Group -->
      <OwnerGroup 
        v-if="filteredIndividual.length > 0"
        :title="`👤 ${$t('ownerSelector.individualOwners')} (${filteredIndividual.length})`"
        :owners="filteredIndividual"
        :is-expanded="expandedGroups.individual"
        @toggle="toggleGroup('individual')"
        @select="selectOwner"
        @toggle-favorite="toggleFavorite"
      />

      <!-- New Owners Group -->
      <OwnerGroup 
        v-if="filteredNewOwners.length > 0"
        :title="`📝 ${$t('ownerSelector.newOwners')} (${filteredNewOwners.length})`"
        :owners="filteredNewOwners"
        :is-expanded="expandedGroups.newOwners"
        badge-color="blue"
        @toggle="toggleGroup('newOwners')"
        @select="selectOwner"
        @toggle-favorite="toggleFavorite"
      />
    </div>

    <!-- No Results -->
    <div v-if="hasNoResults" class="p-8 text-center text-gray-500">
      <div class="mb-2">🔍</div>
      <p>{{ $t('ownerSelector.noOwnersFound') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import { matchesSearch } from '@/utils/searchKey'
import { isNaturalPersonCategory, isOrganizationCategory } from '@/utils/partyCategory'
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { debounce } from '@/utils/debounce'
import {
  MagnifyingGlassIcon,
  XMarkIcon,
  StarIcon
} from '@heroicons/vue/24/outline'
import OwnerGroup from './OwnerGroup.vue'
import SortDropdown from './SortDropdown.vue'
import { ownerService } from '@/services/ownerService'
import type { OwnerSelectorItem } from '@/types/owner'

const props = defineProps<{
  selectedOwnerId?: string
  autoLoad?: boolean
}>()

const emit = defineEmits<{
  select: [owner: OwnerSelectorItem]
  toggleFavorite: [owner: OwnerSelectorItem]
  loading: [isLoading: boolean]
  error: [error: string | null]
}>()

const { t } = useI18n()

// State
const owners = ref<OwnerSelectorItem[]>([])
const isLoading = ref(false)
const error = ref<string | null>(null)
const searchQuery = ref('')
const selectedOwner = ref<OwnerSelectorItem | null>(null)
const showRecent = ref(false)
const showFavorites = ref(false)
const sortBy = ref('name')
const expandedGroups = ref({
  favorites: true,
  recent: true,
  attention: true,
  highActivity: false,
  corporate: false,
  individual: false,
  newOwners: true
})

// Search functionality
const debouncedSearch = debounce(() => {
  // Search logic handled by computed properties
}, 300)

// API Functions
const loadOwners = async () => {
  if (isLoading.value) return
  
  try {
    isLoading.value = true
    error.value = null
    emit('loading', true)
    emit('error', null)
    
    const ownerData = await ownerService.getOwnersForSelector()
    owners.value = ownerData
  } catch (err) {
    const errorMessage = err instanceof Error ? err.message : 'Failed to load owners'
    error.value = errorMessage
    emit('error', errorMessage)
    console.error('Failed to load owners:', err)
  } finally {
    isLoading.value = false
    emit('loading', false)
  }
}

// Computed properties for filtering
const searchFiltered = computed(() => {
  if (!searchQuery.value) return owners.value
  
  const query = searchQuery.value.toLowerCase()
  return owners.value.filter(owner =>
    matchesSearch(owner.name, query) ||
    owner.propertyCount.toString().includes(query)
  )
})

const sortedOwners = computed(() => {
  const filteredOwners = [...searchFiltered.value]
  
  switch (sortBy.value) {
    case 'name':
      return filteredOwners.sort((a, b) => a.name.localeCompare(b.name))
    case 'properties':
      return filteredOwners.sort((a, b) => b.propertyCount - a.propertyCount)
    case 'revenue':
      return filteredOwners.sort((a, b) => b.monthlyRevenue - a.monthlyRevenue)
    case 'activity':
      return filteredOwners.sort((a, b) => new Date(b.lastActivity).getTime() - new Date(a.lastActivity).getTime())
    default:
      return filteredOwners
  }
})

const filteredFavorites = computed(() => sortedOwners.value.filter(o => o.isFavorite))
const filteredRecent = computed(() => sortedOwners.value.filter(o => o.isRecent && !o.isFavorite))
const filteredNeedsAttention = computed(() => sortedOwners.value.filter(o => o.needsAttention))
const filteredHighActivity = computed(() => sortedOwners.value.filter(o => o.isHighActivity))
const filteredCorporate = computed(() => sortedOwners.value.filter(o => isOrganizationCategory(o.owner_type)))
const filteredIndividual = computed(() => sortedOwners.value.filter(o => isNaturalPersonCategory(o.owner_type)))
const filteredNewOwners = computed(() => sortedOwners.value.filter(o => o.isNew))

const hasNoResults = computed(() => {
  return searchQuery.value && sortedOwners.value.length === 0
})

// Methods
const selectOwner = (owner: OwnerSelectorItem) => {
  selectedOwner.value = owner
  emit('select', owner)
}

const clearSelection = () => {
  selectedOwner.value = null
}

const toggleFavorite = (owner: OwnerSelectorItem) => {
  // Toggle favorite status locally
  owner.isFavorite = !owner.isFavorite
  emit('toggleFavorite', owner)
}

const toggleGroup = (groupName: string) => {
  expandedGroups.value[groupName] = !expandedGroups.value[groupName]
}

const formatCurrency = (amount: number) => {
  return new Intl.NumberFormat('en-US').format(amount)
}

const formatLastActivity = (date: Date) => {
  const now = new Date()
  const diff = now.getTime() - new Date(date).getTime()
  const hours = Math.floor(diff / (1000 * 60 * 60))
  
  if (hours < 1) return t('ownerSelector.justNow', 'Just now')
  if (hours === 1) return `1 ${t('ownerSelector.hourAgo', 'hour ago')}`
  return `${hours} ${t('ownerSelector.hoursAgo')}`
}

// Initialize selected owner
watch(() => props.selectedOwnerId, (newId) => {
  if (newId) {
    const owner = owners.value.find(o => o.id === newId)
    if (owner) {
      selectedOwner.value = owner
    }
  }
}, { immediate: true })

// Watch for owners load to select initial owner
watch(() => owners.value, (newOwners) => {
  if (newOwners.length > 0 && !selectedOwner.value) {
    const firstFavorite = newOwners.find(o => o.isFavorite)
    const firstRecent = newOwners.find(o => o.isRecent)
    selectedOwner.value = firstFavorite || firstRecent || newOwners[0]
  }
})

onMounted(() => {
  // Load owners if autoLoad is enabled (default true)
  if (props.autoLoad !== false) {
    loadOwners()
  }
})
</script>

<style scoped>
.owner-selector {
  @apply bg-white border border-gray-200 rounded-lg shadow-lg;
}
</style>