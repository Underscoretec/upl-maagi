<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination'
import { Select, SelectContent, SelectItem, SelectTrigger } from '@/components/ui/select'
import { formatNumber } from '@/lib/format'

/**
 * "Showing 21–40 of 134", then the shadcn pagination (previous, pages, next).
 * Hidden when there are no rows. With `pageSizes`, a "Rows: 20" picker follows
 * the summary; the default slot sits after it (e.g. a page-size control of
 * the list's own).
 */
const props = defineProps<{
  page: number
  pageSize: number
  total: number
  totalPages: number
  /** Offer these page sizes (emits update:pageSize). */
  pageSizes?: readonly number[]
}>()
const emit = defineEmits<{ 'update:page': [page: number]; 'update:pageSize': [size: number] }>()

const { t, locale } = useI18n()

const range = computed(() => ({
  from: formatNumber((props.page - 1) * props.pageSize + 1, locale.value),
  to: formatNumber(Math.min(props.page * props.pageSize, props.total), locale.value),
  total: formatNumber(props.total, locale.value),
}))
</script>

<template>
  <div v-if="total > 0" class="flex flex-wrap items-center justify-between gap-3 text-sm">
    <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
      <p class="text-muted-foreground" data-testid="pagination-summary">
        {{ t('common.pagination.summary', range) }}
      </p>
      <template v-if="pageSizes?.length">
        <span class="text-muted-foreground" aria-hidden="true">·</span>
        <Select
          :model-value="String(pageSize)"
          @update:model-value="emit('update:pageSize', Number($event))"
        >
          <SelectTrigger
            size="sm"
            class="h-7 gap-1 border-none px-1.5 text-muted-foreground shadow-none"
            :aria-label="t('common.pagination.rowsLabel')"
            data-testid="pagination-page-size"
          >
            {{ t('common.pagination.rows', { size: pageSize }) }}
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="size in pageSizes" :key="size" :value="String(size)">
              {{ size }}
            </SelectItem>
          </SelectContent>
        </Select>
      </template>
      <slot />
    </div>
    <Pagination
      v-slot="{ page: current }"
      :page="page"
      :total="total"
      :items-per-page="pageSize"
      :sibling-count="1"
      show-edges
      class="mx-0 w-auto"
      :aria-label="t('common.pagination.label')"
      @update:page="emit('update:page', $event)"
    >
      <PaginationContent v-slot="{ items }">
        <PaginationPrevious size="sm" data-testid="pagination-previous">
          <ChevronLeft />
          <span class="hidden sm:block">{{ t('common.pagination.previous') }}</span>
        </PaginationPrevious>
        <template v-for="(item, index) in items" :key="index">
          <PaginationItem
            v-if="item.type === 'page'"
            :value="item.value"
            :is-active="item.value === current"
            :aria-label="t('common.pagination.page', { page: item.value })"
            size="icon-sm"
          >
            {{ formatNumber(item.value, locale) }}
          </PaginationItem>
          <PaginationEllipsis v-else :index="index">
            <span aria-hidden="true">…</span>
            <span class="sr-only">{{ t('common.pagination.more') }}</span>
          </PaginationEllipsis>
        </template>
        <PaginationNext size="sm" data-testid="pagination-next">
          <span class="hidden sm:block">{{ t('common.pagination.next') }}</span>
          <ChevronRight />
        </PaginationNext>
      </PaginationContent>
    </Pagination>
  </div>
</template>
