<script setup lang="ts">
import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Select from '@/components/ui/select/Select.vue'
import SelectContent from '@/components/ui/select/SelectContent.vue'
import SelectItem from '@/components/ui/select/SelectItem.vue'
import SelectTrigger from '@/components/ui/select/SelectTrigger.vue'
import SelectValue from '@/components/ui/select/SelectValue.vue'
import { cn } from '@/lib/utils'

interface Props {
  currentPage: number
  pageSize: number
  totalItems: number
  itemsPerPageOptions?: number[]
  showItemsPerPage?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  itemsPerPageOptions: () => [10, 20, 50, 100],
  showItemsPerPage: true,
})

const emit = defineEmits<{
  'update:currentPage': [page: number]
  'update:pageSize': [size: number]
}>()

const { t } = useTranslation()

const totalPages = computed(() => Math.ceil(props.totalItems / props.pageSize))

const startItem = computed(() => {
  if (props.totalItems === 0) return 0
  return (props.currentPage - 1) * props.pageSize + 1
})

const endItem = computed(() => {
  return Math.min(props.currentPage * props.pageSize, props.totalItems)
})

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

const goToPage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    emit('update:currentPage', page)
  }
}

const handlePageSizeChange = (value: string) => {
  const newSize = parseInt(value, 10)
  emit('update:pageSize', newSize)
  // Reset to first page when page size changes
  emit('update:currentPage', 1)
}
</script>

<template>
  <div
    v-if="totalPages > 1 || showItemsPerPage"
    class="flex flex-col sm:flex-row items-center justify-between gap-4 px-6 py-4 border-t border-border bg-zinc-50"
  >
    <!-- Page Info -->
    <div class="text-sm text-muted-foreground">
      {{ t('common.pagination.showing', 'Showing') }}
      <span class="font-medium">{{ startItem }}</span>
      {{ t('common.pagination.to', 'to') }}
      <span class="font-medium">{{ endItem }}</span>
      {{ t('common.pagination.of', 'of') }}
      <span class="font-medium">{{ totalItems }}</span>
      {{ t('common.pagination.results', 'results') }}
    </div>

    <div class="flex items-center gap-4">
      <!-- Items Per Page Selector -->
      <div v-if="showItemsPerPage" class="flex items-center gap-2">
        <label class="text-sm text-muted-foreground whitespace-nowrap">
          {{ t('common.pagination.itemsPerPage', 'Items per page') }}:
        </label>
        <Select :value="pageSize.toString()" @update:value="handlePageSizeChange">
          <SelectTrigger class="w-20 h-9">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem
              v-for="option in itemsPerPageOptions"
              :key="option"
              :value="option.toString()"
            >
              {{ option }}
            </SelectItem>
          </SelectContent>
        </Select>
      </div>

      <!-- Page Navigation -->
      <div v-if="totalPages > 1" class="flex items-center gap-1">
        <!-- Previous Button -->
        <button
          @click="goToPage(currentPage - 1)"
          :disabled="currentPage === 1"
          :aria-label="t('common.pagination.previous', 'Previous page')"
          :class="
            cn(
              'px-3 py-1.5 text-sm border border-zinc-200/60 rounded-md hover:bg-accent disabled:opacity-50 disabled:cursor-not-allowed transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2',
            )
          "
        >
          <ChevronLeft class="w-4 h-4" />
        </button>

        <!-- Page Numbers -->
        <template v-for="(page, idx) in getPageNumbers()" :key="typeof page === 'number' ? page : `ellipsis-${idx}`">
          <button
            v-if="typeof page === 'number'"
            @click="goToPage(page)"
            :aria-label="`${t('common.pagination.page', 'Page')} ${page}`"
            :aria-current="page === currentPage ? 'page' : undefined"
            :class="
              cn(
                'px-3 py-1.5 text-sm rounded-md transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 min-w-[2.5rem]',
                page === currentPage
                  ? 'bg-primary text-white font-semibold'
                  : 'border border-zinc-200/60 hover:bg-accent',
              )
            "
          >
            {{ page }}
          </button>
          <span
            v-else
            class="px-2 text-muted-foreground"
            aria-hidden="true"
          >
            …
          </span>
        </template>

        <!-- Next Button -->
        <button
          @click="goToPage(currentPage + 1)"
          :disabled="currentPage >= totalPages"
          :aria-label="t('common.pagination.next', 'Next page')"
          :class="
            cn(
              'px-3 py-1.5 text-sm border border-zinc-200/60 rounded-md hover:bg-accent disabled:opacity-50 disabled:cursor-not-allowed transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2',
            )
          "
        >
          <ChevronRight class="w-4 h-4" />
        </button>
      </div>
    </div>
  </div>
</template>













