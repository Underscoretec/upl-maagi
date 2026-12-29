<template>
  <div class="flex flex-wrap items-center gap-3" data-testid="owner-toolbar">
    <label class="relative min-w-0 flex-1 basis-48 sm:basis-64">
      <span class="sr-only">{{ t('ownerDirectory.toolbar.search') }}</span>
      <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400" aria-hidden="true" />
      <input
        :value="searchText"
        type="search"
        class="h-11 w-full rounded-lg border border-gray-300 bg-white pl-9 pr-3 text-sm text-gray-900 placeholder-gray-500 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
        :placeholder="compact ? t('ownerDirectory.toolbar.searchShort') : t('ownerDirectory.toolbar.search')"
        :aria-label="t('ownerDirectory.toolbar.search')"
        data-testid="owner-search"
        autocomplete="off"
        @input="emit('update:search-text', ($event.target as HTMLInputElement).value)"
        @keydown.enter.prevent="emit('commit-search')"
      />
    </label>
    <DsButton
      variant="secondary"
      :class="filterCount > 0 ? '!border-primary-300 !bg-surface-selected !text-primary-700' : ''"
      :aria-label="filterCount > 0 ? t('ownerDirectory.toolbar.filtersCount', { count: filterCount }) : t('ownerDirectory.toolbar.filters')"
      data-testid="owner-filters-button"
      @click="emit('open-filters')"
    >
      <template #icon><AdjustmentsHorizontalIcon class="h-5 w-5" /></template>
      {{ filterCount > 0 ? t('ownerDirectory.toolbar.filtersCount', { count: filterCount }) : t('ownerDirectory.toolbar.filters') }}
    </DsButton>
    <DsButton variant="secondary" class="hidden md:inline-flex" :aria-label="t('ownerDirectory.toolbar.columns')" data-testid="owner-columns-button" @click="emit('open-columns')">
      <template #icon><ViewColumnsIcon class="h-5 w-5" /></template>
      {{ t('ownerDirectory.toolbar.columns') }}
    </DsButton>
  </div>
</template>

<script setup lang="ts">
/** Search, Filters and Columns: nothing else lives in the toolbar. */
import { useI18n } from 'vue-i18n'
import { MagnifyingGlassIcon } from '@heroicons/vue/20/solid'
import { DsButton } from '@/shared/components/ds'
import { AdjustmentsHorizontalIcon, ViewColumnsIcon } from '@heroicons/vue/24/outline'

defineProps<{ searchText: string; filterCount: number; compact?: boolean }>()
const emit = defineEmits<{
  (e: 'update:search-text', value: string): void
  (e: 'commit-search'): void
  (e: 'open-filters'): void
  (e: 'open-columns'): void
}>()
const { t } = useI18n()
</script>
