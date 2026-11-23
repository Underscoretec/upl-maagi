<template>
  <div class="flex flex-col md:flex-row md:items-center gap-4">
    <!-- Filter Presets -->
    <div class="flex items-center gap-2 overflow-x-auto">
      <button
        v-for="preset in filterPresets"
        :key="preset.key"
        @click="$emit('preset-change', preset.key)"
        :class="[
          'px-3 py-1.5 text-sm font-medium rounded-full whitespace-nowrap transition-colors',
          activePreset === preset.key
            ? 'bg-primary-600 text-white'
            : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
        ]"
      >
        {{ preset.label }}
        <span v-if="preset.count !== undefined" class="ml-1 opacity-75">({{ preset.count }})</span>
      </button>
    </div>

    <div class="flex-1" />

    <!-- Type Filter -->
    <select
      :value="filters.engagement_type || ''"
      @change="handleTypeFilter(($event.target as HTMLSelectElement).value)"
      class="rounded-md border-gray-300 text-sm focus:ring-primary-500 focus:border-primary-500"
    >
      <option value="">{{ t('engagements.filters.allTypes') }}</option>
      <option value="rental">{{ t('engagements.types.rental') }}</option>
      <option value="sales">{{ t('engagements.types.sales') }}</option>
      <option value="tax">{{ t('engagements.types.tax') }}</option>
    </select>

    <!-- Search -->
    <div class="relative">
      <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
      <input
        type="text"
        :placeholder="t('engagements.filters.searchPlaceholder')"
        :value="filters.search || ''"
        @input="handleSearch(($event.target as HTMLInputElement).value)"
        class="pl-9 pr-4 py-2 rounded-md border-gray-300 text-sm focus:ring-primary-500 focus:border-primary-500 w-full md:w-64"
      />
    </div>

    <!-- View Toggle -->
    <div class="flex items-center border rounded-md">
      <button
        @click="$emit('view-change', 'table')"
        :class="[
          'p-2 rounded-l-md',
          viewMode === 'table' ? 'bg-primary-50 text-primary-600' : 'text-gray-400 hover:text-gray-600'
        ]"
      >
        <TableCellsIcon class="h-5 w-5" />
      </button>
      <button
        @click="$emit('view-change', 'card')"
        :class="[
          'p-2 rounded-r-md',
          viewMode === 'card' ? 'bg-primary-50 text-primary-600' : 'text-gray-400 hover:text-gray-600'
        ]"
      >
        <Squares2X2Icon class="h-5 w-5" />
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import {
  MagnifyingGlassIcon,
  TableCellsIcon,
  Squares2X2Icon
} from '@heroicons/vue/24/outline'
import type { EngagementListFilters } from '@/types/engagement'

defineProps<{
  viewMode: 'table' | 'card'
  activePreset: string
  filterPresets: Array<{ key: string; label: string; count?: number }>
  filters: EngagementListFilters
}>()

const emit = defineEmits<{
  'view-change': [mode: 'table' | 'card']
  'preset-change': [preset: string]
  'filter-change': [filters: Partial<EngagementListFilters>]
  'search': [query: string]
}>()

const { t } = useI18n()

let searchTimeout: ReturnType<typeof setTimeout> | null = null

function handleSearch(value: string) {
  if (searchTimeout) clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    emit('search', value)
  }, 300)
}

function handleTypeFilter(value: string) {
  emit('filter-change', {
    engagement_type: value ? value as EngagementListFilters['engagement_type'] : undefined
  })
}
</script>
