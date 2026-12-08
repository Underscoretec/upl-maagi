<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { formatNumber } from '@/lib/format'

/** "Showing 21–40 of 134" with previous / next. Hidden when there are no rows. */
const props = defineProps<{
  page: number
  pageSize: number
  total: number
  totalPages: number
}>()
const emit = defineEmits<{ 'update:page': [page: number] }>()

const { t, locale } = useI18n()

const range = computed(() => ({
  from: formatNumber((props.page - 1) * props.pageSize + 1, locale.value),
  to: formatNumber(Math.min(props.page * props.pageSize, props.total), locale.value),
  total: formatNumber(props.total, locale.value),
}))
</script>

<template>
  <nav
    v-if="total > 0"
    class="flex flex-wrap items-center justify-between gap-3 text-sm"
    :aria-label="t('common.pagination.label')"
  >
    <p class="text-muted-foreground" data-testid="pagination-summary">
      {{ t('common.pagination.summary', range) }}
    </p>
    <div class="flex items-center gap-2">
      <Button
        variant="outline"
        size="sm"
        :disabled="page <= 1"
        data-testid="pagination-previous"
        @click="emit('update:page', page - 1)"
      >
        <ChevronLeft />
        {{ t('common.pagination.previous') }}
      </Button>
      <Button
        variant="outline"
        size="sm"
        :disabled="page >= totalPages"
        data-testid="pagination-next"
        @click="emit('update:page', page + 1)"
      >
        {{ t('common.pagination.next') }}
        <ChevronRight />
      </Button>
    </div>
  </nav>
</template>
