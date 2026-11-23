<template>
  <div class="p-4 sm:p-6 lg:p-8">
    <!-- Breadcrumb -->
    <Breadcrumb v-if="breadcrumbItems && breadcrumbItems.length > 0" :items="breadcrumbItems" />

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center min-h-[60vh]">
      <div class="animate-pulse w-full max-w-7xl">
        <div class="h-8 w-48 bg-muted rounded mb-6"></div>
        <div class="overflow-x-auto">
          <div class="min-w-full">
            <div class="h-12 bg-muted rounded mb-4"></div>
            <div v-for="i in 5" :key="i" class="h-16 bg-muted/50 rounded mb-2"></div>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div v-else class="max-w-7xl mx-auto">
      <!-- Page Title -->
      <PageTitle
        :title="title"
        :description="description"
        :count="totalCount"
        size="lg"
      >
        <template #actions>
          <slot name="header-actions" />
        </template>
      </PageTitle>

      <!-- Status Summary Cards (Optional) -->
      <div v-if="statusCounts && Object.keys(statusCounts).length > 0" class="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-7 gap-3 mb-6">
        <button
          v-for="(count, status) in statusCounts"
          :key="status"
          @click="onStatusClick?.(status)"
          :class="[
            'p-3 rounded-lg border transition-colors text-left',
            selectedStatus === status
              ? 'bg-primary/10 border-primary text-primary'
              : 'bg-card border-border hover:bg-accent/50'
          ]"
        >
          <div class="text-2xl font-bold">{{ count }}</div>
          <div class="text-xs text-muted-foreground capitalize">{{ status }}</div>
        </button>
      </div>

      <!-- Search and Filters -->
      <div class="bg-white border border-zinc-100 rounded-2xl p-4 mb-6 shadow-sm">
        <div class="flex items-center gap-3">
          <!-- Integrated Search Bar -->
          <div class="relative flex-1">
            <input
              :value="searchQuery"
              @input="$emit('update:searchQuery', ($event.target as HTMLInputElement).value)"
              type="text"
              :placeholder="searchPlaceholder || t('common.placeholders.search', 'Search...')"
              @keydown.enter="onSearch?.(searchQuery)"
              class="w-full pl-4 pr-4 py-2.5 rounded-lg border border-[#E2E8F0] bg-[#F8FAFC] text-sm text-[#0F172A] placeholder:text-[#94A3B8] focus:outline-none focus:ring-2 focus:ring-primary-500/20 focus:border-primary-500 transition-all"
            />
            <button
              v-if="searchQuery"
              @click="$emit('update:searchQuery', '')"
              class="absolute right-3 top-1/2 -translate-y-1/2 text-[#64748B] hover:text-[#0F172A]"
            >
              <X class="h-4 w-4" />
            </button>
          </div>

          <!-- Filter Button -->
          <Button
            variant="outline"
            size="sm"
            @click="showFilterSheet = true"
            class="shrink-0"
          >
            <Filter class="w-4 h-4" />
            {{ t('common.buttons.filter', 'Filters') }}
          </Button>
        </div>
      </div>

      <!-- Filter Sheet -->
      <FilterSheet
        :isOpen="showFilterSheet"
        @close="showFilterSheet = false"
        @apply="onApplyFilters?.()"
      >
        <slot name="filters" />
      </FilterSheet>

      <!-- Table Content -->
      <div class="bg-white rounded-2xl border border-zinc-100 shadow-sm overflow-hidden">
        <slot name="table" />
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="mt-6 flex items-center justify-between">
        <div class="text-sm text-muted-foreground">
          {{ $t('common.showing', { defaultValue: 'Showing' }) }} {{ (currentPage - 1) * pageSize + 1 }} - {{ Math.min(currentPage * pageSize, totalCount) }} {{ $t('common.of', { defaultValue: 'of' }) }} {{ totalCount }}
        </div>
        <div class="flex items-center gap-2">
          <button
            @click="onPageChange?.(currentPage - 1)"
            :disabled="currentPage === 1"
            class="px-3 py-2 rounded-lg border border-[#E2E8F0] bg-white text-sm font-medium text-[#64748B] hover:bg-[#F8FAFC] disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <ChevronLeft class="h-4 w-4" />
          </button>
          <template v-for="(page, idx) in getPageNumbers()" :key="typeof page === 'number' ? page : `ellipsis-${idx}`">
            <button
              v-if="typeof page === 'number'"
              @click="onPageChange?.(page)"
              :class="[
                'px-4 py-2 rounded-lg text-sm font-medium transition-colors',
                page === currentPage
                  ? 'bg-primary text-white'
                  : 'border border-[#E2E8F0] bg-white text-[#64748B] hover:bg-[#F8FAFC]',
              ]"
            >
              {{ page }}
            </button>
            <span v-else class="px-2 py-2 text-sm text-[#94A3B8]" aria-hidden="true">…</span>
          </template>
          <button
            @click="onPageChange?.(currentPage + 1)"
            :disabled="currentPage === totalPages"
            class="px-3 py-2 rounded-lg border border-[#E2E8F0] bg-white text-sm font-medium text-[#64748B] hover:bg-[#F8FAFC] disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
          >
            <ChevronRight class="h-4 w-4" />
          </button>
        </div>
      </div>

      <!-- Empty State -->
      <div v-if="!isLoading && totalCount === 0" class="mt-12 text-center">
        <slot name="empty-state">
          <div class="py-12">
            <div class="mx-auto h-24 w-24 text-zinc-400 mb-4">
              <slot name="empty-icon">
                <svg fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4" />
                </svg>
              </slot>
            </div>
            <h3 class="text-lg font-medium text-zinc-900 mb-2">
              {{ emptyStateTitle || $t('common.emptyState.title', { defaultValue: 'No items found' }) }}
            </h3>
            <p class="text-zinc-500 mb-6">
              {{ emptyStateDescription || $t('common.emptyState.description', { defaultValue: 'Get started by creating a new item.' }) }}
            </p>
            <slot name="empty-action" />
          </div>
        </slot>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { Filter, X, ChevronLeft, ChevronRight } from 'lucide-vue-next'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import Button from '@/components/ui/Button.vue'
import FilterSheet from '@/components/ui/FilterSheet.vue'
import { useTranslation } from 'i18next-vue'

interface Props {
  title: string
  description?: string
  totalCount: number
  isLoading?: boolean
  breadcrumbItems?: Array<{ label: string; path?: string }>
  searchQuery?: string
  searchPlaceholder?: string
  currentPage?: number
  pageSize?: number
  statusCounts?: Record<string, number>
  selectedStatus?: string
  emptyStateTitle?: string
  emptyStateDescription?: string
  onStatusClick?: (status: string) => void
  onSearch?: (query: string) => void
  onApplyFilters?: () => void
  onPageChange?: (page: number) => void
}

const props = withDefaults(defineProps<Props>(), {
  isLoading: false,
  searchQuery: '',
  searchPlaceholder: 'Search...',
  currentPage: 1,
  pageSize: 10,
  selectedStatus: 'all',
})

const { t } = useTranslation()

const emit = defineEmits<{
  'update:searchQuery': [value: string]
  'update:selectedStatus': [value: string]
}>()

const showFilterSheet = ref(false)

const totalPages = computed(() => Math.ceil(props.totalCount / props.pageSize))

const getPageNumbers = () => {
  const pages: (number | string)[] = []
  const total = totalPages.value

  if (total <= 7) {
    for (let i = 1; i <= total; i++) {
      pages.push(i)
    }
  } else {
    if (props.currentPage <= 4) {
      for (let i = 1; i <= 5; i++) {
        pages.push(i)
      }
      pages.push('...')
      pages.push(total)
    } else if (props.currentPage >= total - 3) {
      pages.push(1)
      pages.push('...')
      for (let i = total - 4; i <= total; i++) {
        pages.push(i)
      }
    } else {
      pages.push(1)
      pages.push('...')
      for (let i = props.currentPage - 1; i <= props.currentPage + 1; i++) {
        pages.push(i)
      }
      pages.push('...')
      pages.push(total)
    }
  }

  return pages
}

// Expose methods for parent components
defineExpose({
  showFilterSheet,
  getPageNumbers,
})
</script>

<script lang="ts">
// Define slots for better type checking
export default {
  slots: {
    'header-actions': {},
    'filters': {},
    'table': {},
    'empty-state': {},
    'empty-icon': {},
    'empty-action': {},
  },
}
</script>
