<template>
  <div
    v-if="totalPages > 1"
    class="mt-6 px-6 py-4 border-t border-gray-200 flex items-center justify-between bg-gray-50 rounded-b-lg"
    data-testid="list-pagination"
  >
    <div class="flex items-center space-x-2">
      <span class="text-sm font-medium text-gray-700">
        {{ t('common.pageOf', { current: page, total: totalPages }) }}
      </span>
    </div>

    <div class="flex items-center space-x-2">
      <button
        type="button"
        :disabled="page === 1"
        class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
        @click="go(1)"
      >
        {{ t('common.first') }}
      </button>
      <button
        type="button"
        :disabled="page === 1"
        :aria-label="t('common.previous')"
        class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
        @click="go(page - 1)"
      >
        <ChevronLeftIcon class="h-4 w-4" aria-hidden="true" />
      </button>

      <div class="flex items-center space-x-1">
        <button
          v-for="p in visiblePages"
          :key="p"
          type="button"
          :aria-current="p === page ? 'page' : undefined"
          :class="[
            'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
            p === page
              ? 'bg-primary-600 text-white shadow-sm'
              : 'border border-gray-300 bg-white text-gray-700 shadow-sm hover:bg-gray-100'
          ]"
          @click="go(p)"
        >
          {{ p }}
        </button>
      </div>

      <button
        type="button"
        :disabled="page >= totalPages"
        :aria-label="t('common.next')"
        class="px-2 py-1.5 text-sm rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
        @click="go(page + 1)"
      >
        <ChevronRightIcon class="h-4 w-4" aria-hidden="true" />
      </button>
      <button
        type="button"
        :disabled="page >= totalPages"
        class="px-3 py-1.5 text-sm font-medium rounded-md border border-gray-300 bg-white text-gray-700 shadow-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-gray-100 transition-colors"
        @click="go(totalPages)"
      >
        {{ t('common.last') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * Page footer for list views: page x of y, first / previous / numbers / next / last.
 * Same look as the expense list's footer; hidden when everything fits on one page.
 */
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronLeftIcon, ChevronRightIcon } from '@heroicons/vue/24/outline'

const props = defineProps<{
  page: number
  total: number
  limit: number
}>()
const emit = defineEmits<{ (e: 'update:page', page: number): void }>()

const { t } = useI18n()

const totalPages = computed(() => Math.max(1, Math.ceil(props.total / Math.max(1, props.limit))))

const visiblePages = computed(() => {
  const pages: number[] = []
  let start = Math.max(1, props.page - 2)
  const end = Math.min(totalPages.value, start + 4)
  if (end - start < 4) start = Math.max(1, end - 4)
  for (let i = start; i <= end; i++) pages.push(i)
  return pages
})

function go(p: number) {
  const next = Math.min(Math.max(1, p), totalPages.value)
  if (next !== props.page) emit('update:page', next)
}
</script>
