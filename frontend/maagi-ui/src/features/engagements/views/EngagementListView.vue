<template>
  <div class="p-6">
    <!-- Page Header -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ t('engagements.title') }}</h1>
          <p class="mt-1 text-sm text-gray-500">{{ t('engagements.subtitle') }}</p>
        </div>
        <router-link
          :to="{ name: 'engagements-create' }"
          class="btn-primary flex items-center gap-2"
        >
          <PlusIcon class="h-5 w-5" />
          {{ t('engagements.createEngagement') }}
        </router-link>
      </div>
    </div>

    <!-- Statistics Summary — Status Overview -->
    <div v-if="!isLoadingStats" class="grid grid-cols-2 md:grid-cols-5 gap-4 mb-4">
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-gray-900">{{ statistics.total }}</p>
        <p class="text-sm text-gray-500">{{ t('engagements.dashboard.totalEngagements') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-green-600">{{ statistics.by_status?.active || 0 }}</p>
        <p class="text-sm text-gray-500">{{ t('engagements.dashboard.activeEngagements') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-yellow-600">{{ statistics.by_status?.paused || 0 }}</p>
        <p class="text-sm text-gray-500">{{ t('engagements.dashboard.pausedEngagements') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-gray-600">{{ statistics.by_status?.draft || 0 }}</p>
        <p class="text-sm text-gray-500">{{ t('engagements.dashboard.draftEngagements') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-red-600">{{ statistics.by_status?.closed || 0 }}</p>
        <p class="text-sm text-gray-500">{{ t('engagements.dashboard.closedEngagements') }}</p>
      </div>
    </div>

    <!-- Statistics Summary — Engagement KPIs -->
    <div v-if="!isLoadingStats" class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-blue-600">{{ statistics.by_type?.rental || 0 }}</p>
        <p class="text-sm text-gray-500">{{ t('engagements.dashboard.rentalEngagements') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-purple-600">{{ statistics.by_type?.sales || 0 }}</p>
        <p class="text-sm text-gray-500">{{ t('engagements.dashboard.salesEngagements') }}</p>
      </div>
      <div class="bg-white rounded-lg border p-4">
        <p class="text-2xl font-bold text-amber-600">{{ statistics.by_type?.tax || 0 }}</p>
        <p class="text-sm text-gray-500">{{ t('engagements.dashboard.taxEngagements') }}</p>
      </div>
      <div class="bg-white rounded-lg border-l-4 border-l-amber-400 border p-4">
        <p class="text-2xl font-bold text-amber-600">{{ statistics.expiring_soon }}</p>
        <p class="text-sm text-gray-500">{{ t('engagements.dashboard.expiringSoon') }}</p>
      </div>
    </div>

    <!-- Filters -->
    <div class="bg-white rounded-lg border p-4 mb-6">
      <EngagementFilters
        :view-mode="viewMode"
        :active-preset="activePreset"
        :filter-presets="filterPresets"
        :filters="filters"
        @view-change="handleViewChange"
        @preset-change="handlePresetChange"
        @filter-change="handleFilterChange"
        @search="handleSearch"
      />
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto"></div>
      <p class="mt-4 text-gray-600">{{ t('common.loading') }}</p>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="text-center py-12 bg-white rounded-lg border">
      <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
      <p class="text-gray-600 mb-4">{{ t('engagements.errors.fetchFailed') }}</p>
      <button @click="fetchEngagements()" class="btn-outline">
        {{ t('common.retry') }}
      </button>
    </div>

    <!-- Engagement List -->
    <div v-else>
      <!-- Table View -->
      <div v-if="viewMode === 'table'" class="bg-white rounded-lg border overflow-hidden">
        <EngagementTable
          :engagements="engagements"
          :sort-by="sortBy"
          :sort-direction="sortDirection"
          @row-click="handleEngagementClick"
          @sort="handleSort"
          @action="handleAction"
        />
      </div>

      <!-- Card View -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        <div
          v-for="engagement in engagements"
          :key="engagement.id"
          @click="handleEngagementClick(engagement)"
          class="bg-white rounded-lg border p-4 hover:shadow-md transition-all cursor-pointer"
        >
          <div class="flex items-center justify-between mb-3">
            <EngagementTypeBadge :type="engagement.engagement_type" />
            <EngagementStatusBadge :status="engagement.status" />
          </div>
          <p class="text-sm text-gray-500 mb-1">Property: {{ engagement.property_id.slice(-8) }}</p>
          <p class="text-sm text-gray-500 mb-2">Owner: {{ engagement.owner_id.slice(-8) }}</p>
          <div class="flex items-center justify-between text-xs text-gray-400">
            <span>{{ formatDate(engagement.start_date) }}</span>
            <span v-if="engagement.commission_rate">{{ formatCommission(engagement.commission_rate) }}</span>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-if="engagements.length === 0 && !isLoading" class="text-center py-12 bg-white rounded-lg border">
        <DocumentTextIcon class="h-16 w-16 text-gray-300 mx-auto mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">{{ t('engagements.empty.title') }}</h3>
        <p class="text-gray-500 mb-6">{{ t('engagements.empty.description') }}</p>
        <router-link
          :to="{ name: 'engagements-create' }"
          class="btn-primary inline-flex items-center gap-2"
        >
          <PlusIcon class="h-5 w-5" />
          {{ t('engagements.createEngagement') }}
        </router-link>
      </div>

      <!-- Pagination -->
      <div v-if="hasEngagements && pagination.totalPages > 1" class="mt-6 px-6 py-4 border-t border-gray-200 flex items-center justify-between bg-gray-50 rounded-b-lg">
        <span class="text-sm font-medium text-gray-700">
          Page {{ pagination.page }} of {{ pagination.totalPages }}
        </span>

        <div class="flex items-center space-x-2">
          <button
            @click="goToPage(1)"
            :disabled="pagination.page === 1"
            class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            First
          </button>
          <button
            @click="goToPage(pagination.page - 1)"
            :disabled="pagination.page === 1"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            <ChevronLeftIcon class="h-4 w-4" />
          </button>

          <button
            v-for="page in visiblePages"
            :key="page"
            @click="goToPage(page)"
            :class="[
              'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
              page === pagination.page
                ? 'bg-primary-600 text-white shadow-sm'
                : 'border border-gray-300 bg-white text-gray-700 shadow-sm hover:bg-gray-100'
            ]"
          >
            {{ page }}
          </button>

          <button
            @click="goToPage(pagination.page + 1)"
            :disabled="pagination.page >= pagination.totalPages"
            class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            <ChevronRightIcon class="h-4 w-4" />
          </button>
          <button
            @click="goToPage(pagination.totalPages)"
            :disabled="pagination.page >= pagination.totalPages"
            class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
          >
            Last
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  PlusIcon,
  ExclamationTriangleIcon,
  DocumentTextIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'
import EngagementFilters from '../components/EngagementFilters.vue'
import EngagementTable from '../components/EngagementTable.vue'
import EngagementStatusBadge from '../components/EngagementStatusBadge.vue'
import EngagementTypeBadge from '../components/EngagementTypeBadge.vue'
import { useRouter } from 'vue-router'
import { useEngagement } from '../composables/useEngagement'
import { useEngagementNavigation } from '../composables/useEngagementNavigation'
import { useEngagementStore } from '@/stores/engagementStore'
import type { Engagement, EngagementListFilters } from '@/types/engagement'

const { t } = useI18n()

const engagementStore = useEngagementStore()

const {
  engagements,
  statistics,
  isLoading,
  isLoadingStats,
  error,
  pagination,
  filters,
  hasEngagements,
  filterPresets,
  fetchEngagements,
  loadStatistics,
  activateEngagement,
  pauseEngagement,
  closeEngagement,
  formatDate,
  formatCommission,
  setFilters,
  setPreset,
  setPage
} = useEngagement()

const router = useRouter()
const { navigateToEngagement, navigateToEngagementEdit, navigateToProperty } = useEngagementNavigation()

const viewMode = ref<'table' | 'card'>('table')
const activePreset = ref('all')
const sortBy = ref<string>('')
const sortDirection = ref<'asc' | 'desc'>('asc')

const visiblePages = computed(() => {
  const pages: number[] = []
  const total = pagination.value.totalPages
  const current = pagination.value.page
  let start = Math.max(1, current - 2)
  const end = Math.min(total, start + 4)
  if (end - start < 4) start = Math.max(1, end - 4)
  for (let i = start; i <= end; i++) pages.push(i)
  return pages
})

function goToPage(page: number) {
  if (page >= 1 && page <= pagination.value.totalPages) setPage(page)
}

function handleViewChange(mode: 'table' | 'card') {
  viewMode.value = mode
}

function handlePresetChange(preset: string) {
  activePreset.value = preset
  setPreset(preset)
}

function handleFilterChange(newFilters: Partial<EngagementListFilters>) {
  setFilters(newFilters)
}

function handleSearch(query: string) {
  setFilters({ search: query })
}

function handleSort(field: string) {
  if (sortBy.value === field) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortBy.value = field
    sortDirection.value = 'asc'
  }
  setFilters({ sortBy: sortBy.value, sortOrder: sortDirection.value })
}

function handleEngagementClick(engagement: Engagement) {
  navigateToEngagement(engagement.id)
}

async function handleAction(action: string, engagement: Engagement) {
  switch (action) {
    case 'view':
      navigateToEngagement(engagement.id)
      break
    case 'edit':
      navigateToEngagementEdit(engagement.id)
      break
    case 'activate':
      await activateEngagement(engagement.id)
      await fetchEngagements()
      await loadStatistics()
      break
    case 'pause':
      await pauseEngagement(engagement.id)
      await fetchEngagements()
      await loadStatistics()
      break
    case 'close':
      await closeEngagement(engagement.id)
      await fetchEngagements()
      await loadStatistics()
      break
    case 'viewProperty':
      navigateToProperty(engagement.property_id)
      break
    case 'viewOwner':
      router.push({ name: 'owners-detail', params: { id: engagement.owner_id } })
      break
  }
}

onMounted(async () => {
  engagementStore.reset()
  await fetchEngagements()
  await loadStatistics()
})
</script>
