<script setup lang="ts">
import { computed } from 'vue'
import { X } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ClearFiltersButton from '@/components/ClearFiltersButton.vue'
import DatePicker from '@/components/DatePicker.vue'
import FilterPill from '@/components/FilterPill.vue'
import ListSearch from '@/components/ListSearch.vue'
import { Button } from '@/components/ui/button'
import { EXPENSE_BEARER_TYPES, EXPENSE_CATEGORIES, EXPENSE_STATUSES } from '@/features/owners/types'
import { formatDate } from '@/lib/format'
import type { ExpenseFilterName } from '../composables/useExpenseList'
import type { ExpenseListFilters } from '../types'

/** The filter row of the expenses list. It holds no state: the list owns the values. */
defineProps<{ filters: ExpenseListFilters; narrowed: boolean; searching: boolean }>()
const emit = defineEmits<{
  change: [name: ExpenseFilterName, value: string | null]
  clear: []
  /** Both ends at once: two separate URL changes would undo each other. */
  clearPeriod: []
}>()

const { t, locale } = useI18n()

const options = (group: string, values: readonly string[]) =>
  values.map((value) => ({ value, label: t(`owners.expenses.${group}.${value}`) }))
const categories = computed(() => options('categories', EXPENSE_CATEGORIES))
const statuses = computed(() => options('statuses', EXPENSE_STATUSES))
const bearers = computed(() => options('bearers', EXPENSE_BEARER_TYPES))

/** The picker's name says which end it is and the day picked. */
function dayLabel(field: 'from' | 'to', day: string | undefined) {
  return t('finance.list.filters.dayLabel', {
    field: t(`finance.list.filters.${field}`),
    date: day ? formatDate(day, locale.value) : t('finance.list.filters.noDay'),
  })
}
</script>

<template>
  <div class="flex flex-wrap items-center gap-2">
    <FilterPill
      :model-value="filters.category ?? null"
      :label="t('finance.list.filters.category')"
      :placeholder="t('finance.list.filters.all_category')"
      :options="categories"
      data-testid="expenses-filter-category"
      @update:model-value="emit('change', 'category', $event ?? null)"
    />
    <FilterPill
      :model-value="filters.status ?? null"
      :label="t('finance.list.filters.status')"
      :placeholder="t('finance.list.filters.all_status')"
      :options="statuses"
      data-testid="expenses-filter-status"
      @update:model-value="emit('change', 'status', $event ?? null)"
    />
    <div
      class="flex flex-wrap items-center gap-2"
      role="group"
      :aria-label="t('finance.list.filters.period')"
    >
      <DatePicker
        :model-value="filters.incurredFrom ?? ''"
        :max="filters.incurredTo"
        :placeholder="t('finance.list.filters.datePlaceholder')"
        :aria-label="dayLabel('from', filters.incurredFrom)"
        class="h-8 w-40 rounded-full text-[0.8125rem]"
        data-testid="expenses-from"
        @update:model-value="emit('change', 'from', $event ?? null)"
      />
      <DatePicker
        :model-value="filters.incurredTo ?? ''"
        :min="filters.incurredFrom"
        :placeholder="t('finance.list.filters.datePlaceholder')"
        :aria-label="dayLabel('to', filters.incurredTo)"
        class="h-8 w-40 rounded-full text-[0.8125rem]"
        data-testid="expenses-to"
        @update:model-value="emit('change', 'to', $event ?? null)"
      />
      <Button
        v-if="filters.incurredFrom || filters.incurredTo"
        variant="ghost"
        size="icon-sm"
        :aria-label="t('finance.list.filters.clearPeriod')"
        data-testid="expenses-period-clear"
        @click="emit('clearPeriod')"
      >
        <X />
      </Button>
    </div>
    <FilterPill
      :model-value="filters.bearerType ?? null"
      :label="t('finance.list.filters.bearer')"
      :options="bearers"
      data-testid="expenses-filter-bearer"
      @update:model-value="emit('change', 'bearer', $event ?? null)"
    />
    <ClearFiltersButton v-if="narrowed" data-testid="expenses-clear" @click="emit('clear')" />
    <ListSearch
      :model-value="filters.search ?? ''"
      :label="t('finance.list.search')"
      :placeholder="t('finance.list.searchPlaceholder')"
      :busy="searching"
      class="sm:ml-auto"
      @update:model-value="emit('change', 'q', $event)"
    />
  </div>
</template>
