<template>
  <div class="flex items-center justify-between">
    <!-- Results Info -->
    <div class="text-sm text-gray-700">
      {{ t('common.showing') }}
      <span class="font-medium">{{ startIndex }}</span>
      {{ t('common.to') }}
      <span class="font-medium">{{ endIndex }}</span>
      {{ t('common.of') }}
      <span class="font-medium">{{ propertyStore.totalProperties }}</span>
      {{ t('common.results') }}
    </div>

    <!-- Page Size Selector -->
    <div class="flex items-center space-x-2">
      <label for="pageSize" class="text-sm text-gray-700">{{ t('common.show') }}:</label>
      <select
        id="pageSize"
        :value="propertyStore.pageSize"
        @change="handlePageSizeChange"
        class="border border-gray-300 rounded-md text-sm py-1 px-2 focus:ring-primary-500 focus:border-primary-500"
      >
        <option v-for="size in pageSizeOptions" :key="size" :value="size">
          {{ size }}
        </option>
      </select>
      <span class="text-sm text-gray-700">{{ t('common.perPage') }}</span>
    </div>

    <!-- Pagination Controls -->
    <div class="flex items-center space-x-2">
      <!-- Previous Button -->
      <button
        @click="propertyStore.previousPage()"
        :disabled="propertyStore.isFirstPage || propertyStore.isLoading"
        class="relative inline-flex items-center px-3 py-2 text-sm font-medium text-gray-500 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <ChevronLeftIcon class="h-4 w-4 mr-1" />
        {{ t('common.previous') }}
      </button>

      <!-- Page Numbers -->
      <div class="hidden md:flex items-center space-x-1">
        <!-- First Page -->
        <button
          v-if="showFirstPage"
          @click="propertyStore.setPage(1)"
          class="pagination-button"
          :class="{ 'pagination-button-active': propertyStore.currentPage === 1 }"
        >
          1
        </button>

        <!-- First Ellipsis -->
        <span v-if="showFirstEllipsis" class="px-2 text-gray-500">...</span>

        <!-- Visible Pages -->
        <button
          v-for="page in visiblePages"
          :key="page"
          @click="propertyStore.setPage(page)"
          class="pagination-button"
          :class="{ 'pagination-button-active': propertyStore.currentPage === page }"
        >
          {{ page }}
        </button>

        <!-- Last Ellipsis -->
        <span v-if="showLastEllipsis" class="px-2 text-gray-500">...</span>

        <!-- Last Page -->
        <button
          v-if="showLastPage"
          @click="propertyStore.setPage(propertyStore.totalPages)"
          class="pagination-button"
          :class="{ 'pagination-button-active': propertyStore.currentPage === propertyStore.totalPages }"
        >
          {{ propertyStore.totalPages }}
        </button>
      </div>

      <!-- Mobile Page Info -->
      <div class="md:hidden text-sm text-gray-700">
        {{ propertyStore.currentPage }} / {{ propertyStore.totalPages }}
      </div>

      <!-- Next Button -->
      <button
        @click="propertyStore.nextPage()"
        :disabled="propertyStore.isLastPage || propertyStore.isLoading"
        class="relative inline-flex items-center px-3 py-2 text-sm font-medium text-gray-500 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        {{ t('common.next') }}
        <ChevronRightIcon class="h-4 w-4 ml-1" />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronLeftIcon, ChevronRightIcon } from '@heroicons/vue/24/outline'
import { usePropertyStore } from '@/stores/property'

const { t } = useI18n()
const propertyStore = usePropertyStore()

const pageSizeOptions = [10, 25, 50, 100]

// Computed
const startIndex = computed(() => {
  return (propertyStore.currentPage - 1) * propertyStore.pageSize + 1
})

const endIndex = computed(() => {
  const end = propertyStore.currentPage * propertyStore.pageSize
  return Math.min(end, propertyStore.totalProperties)
})

const visiblePages = computed(() => {
  const current = propertyStore.currentPage
  const total = propertyStore.totalPages
  const maxVisible = 5
  
  if (total <= maxVisible) {
    return Array.from({ length: total }, (_, i) => i + 1)
  }
  
  const half = Math.floor(maxVisible / 2)
  let start = Math.max(1, current - half)
  const end = Math.min(total, start + maxVisible - 1)
  
  if (end - start + 1 < maxVisible) {
    start = Math.max(1, end - maxVisible + 1)
  }
  
  return Array.from({ length: end - start + 1 }, (_, i) => start + i)
})

const showFirstPage = computed(() => {
  return !visiblePages.value.includes(1)
})

const showLastPage = computed(() => {
  return !visiblePages.value.includes(propertyStore.totalPages)
})

const showFirstEllipsis = computed(() => {
  return showFirstPage.value && visiblePages.value[0] > 2
})

const showLastEllipsis = computed(() => {
  return showLastPage.value && visiblePages.value[visiblePages.value.length - 1] < propertyStore.totalPages - 1
})

// Methods
function handlePageSizeChange(event: Event) {
  const target = event.target as HTMLSelectElement
  propertyStore.setPageSize(parseInt(target.value))
}
</script>

<style scoped>
.pagination-button {
  @apply relative inline-flex items-center px-3 py-2 text-sm font-medium text-gray-500 bg-white border border-gray-300 rounded-md hover:bg-gray-50;
}

.pagination-button-active {
  @apply bg-primary-50 border-primary-500 text-primary-600;
}
</style>