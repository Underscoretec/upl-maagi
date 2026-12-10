<!--
  StatementsPagination — "Showing x to y of n" with previous/next, for the
  statement lists (they page in the browser over the month's rows).
-->
<template>
  <div v-if="total > pageSize" class="flex flex-wrap items-center justify-between gap-3 border-t border-gray-200 bg-white px-4 py-3">
    <p class="text-sm text-gray-700">
      {{ t('common.showing') }} <span class="font-medium">{{ from }}</span> {{ t('common.to') }}
      <span class="font-medium">{{ to }}</span> {{ t('common.of') }} <span class="font-medium">{{ total }}</span>
    </p>
    <div class="flex items-center gap-2">
      <button type="button" class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50" :disabled="page <= 1" data-testid="page-prev" @click="$emit('update:page', page - 1)">
        {{ t('common.previous') }}
      </button>
      <span class="text-sm text-gray-700 tabular-nums">{{ page }} / {{ pages }}</span>
      <button type="button" class="rounded-md border border-gray-300 bg-white px-3 py-1.5 text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50" :disabled="page >= pages" data-testid="page-next" @click="$emit('update:page', page + 1)">
        {{ t('common.next') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ page: number; pageSize: number; total: number }>()
defineEmits<{ (e: 'update:page', page: number): void }>()
const { t } = useI18n()
const pages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))
const from = computed(() => (props.total === 0 ? 0 : (props.page - 1) * props.pageSize + 1))
const to = computed(() => Math.min(props.total, props.page * props.pageSize))
</script>
