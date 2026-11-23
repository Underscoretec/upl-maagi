<template>
  <div class="bg-white rounded-lg border border-gray-200 p-4 space-y-4">
    <!-- Search -->
    <div>
      <label for="expense-filter-search" class="block text-xs font-medium text-gray-500 mb-1">
        {{ t('expenses.filter.search') }}
      </label>
      <input
        id="expense-filter-search"
        type="search"
        :value="filters.search ?? ''"
        :placeholder="t('expenses.filter.searchPlaceholder')"
        class="block w-full rounded-md border border-gray-300 text-sm px-3 py-1.5 focus:outline-none focus:ring-2 focus:ring-primary-500"
        @input="setFilter('search', ($event.target as HTMLInputElement).value || undefined)"
      />
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
      <!-- Category -->
      <div>
        <label for="expense-filter-category" class="block text-xs font-medium text-gray-500 mb-1">
          {{ t('expenses.filter.category') }}
        </label>
        <select
          id="expense-filter-category"
          :value="filters.category ?? ''"
          class="block w-full rounded-md border border-gray-300 text-sm py-1.5 pl-2 pr-8 focus:outline-none focus:ring-2 focus:ring-primary-500"
          @change="setFilter('category', ($event.target as HTMLSelectElement).value as ExpenseCategory || undefined)"
        >
          <option value="">{{ t('expenses.filter.allCategories') }}</option>
          <option v-for="cat in allCategories" :key="cat" :value="cat">
            {{ t(`expenses.category.${cat}`) }}
          </option>
        </select>
      </div>

      <!-- Status -->
      <div>
        <label for="expense-filter-status" class="block text-xs font-medium text-gray-500 mb-1">
          {{ t('expenses.filter.status') }}
        </label>
        <select
          id="expense-filter-status"
          :value="filters.status ?? ''"
          class="block w-full rounded-md border border-gray-300 text-sm py-1.5 pl-2 pr-8 focus:outline-none focus:ring-2 focus:ring-primary-500"
          @change="setFilter('status', ($event.target as HTMLSelectElement).value as ExpenseStatus || undefined)"
        >
          <option value="">{{ t('expenses.filter.allStatuses') }}</option>
          <option v-for="st in allStatuses" :key="st" :value="st">
            {{ t(`expenses.status.${st}`) }}
          </option>
        </select>
      </div>

      <!-- Date from -->
      <div>
        <label for="expense-filter-date-from" class="block text-xs font-medium text-gray-500 mb-1">
          {{ t('expenses.filter.dateFrom') }}
        </label>
        <input
          id="expense-filter-date-from"
          type="date"
          :value="filters.date_from ?? ''"
          class="block w-full rounded-md border border-gray-300 text-sm px-3 py-1.5 focus:outline-none focus:ring-2 focus:ring-primary-500"
          @change="setFilter('date_from', ($event.target as HTMLInputElement).value || undefined)"
        />
      </div>

      <!-- Date to -->
      <div>
        <label for="expense-filter-date-to" class="block text-xs font-medium text-gray-500 mb-1">
          {{ t('expenses.filter.dateTo') }}
        </label>
        <input
          id="expense-filter-date-to"
          type="date"
          :value="filters.date_to ?? ''"
          class="block w-full rounded-md border border-gray-300 text-sm px-3 py-1.5 focus:outline-none focus:ring-2 focus:ring-primary-500"
          @change="setFilter('date_to', ($event.target as HTMLInputElement).value || undefined)"
        />
      </div>
    </div>

    <!-- Bearer type chips -->
    <div>
      <p class="text-xs font-medium text-gray-500 mb-1">{{ t('expenses.filter.bearerType') }}</p>
      <div class="flex flex-wrap gap-2">
        <button
          v-for="b in allBearers"
          :key="b"
          type="button"
          :aria-pressed="filters.bearer_type === b"
          :class="[
            'px-2.5 py-1 rounded-full text-xs font-medium border transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500',
            filters.bearer_type === b
              ? 'bg-primary-100 text-primary-800 border-primary-300'
              : 'bg-white text-gray-600 border-gray-300 hover:border-primary-300',
          ]"
          @click="toggleBearer(b)"
        >
          {{ t(`expenses.bearer.${b}`) }}
        </button>
      </div>
    </div>

    <!-- Clear -->
    <div v-if="hasActiveFilters" class="flex justify-end">
      <button
        type="button"
        class="text-xs text-primary-600 hover:text-primary-800 font-medium"
        @click="clearFilters()"
      >
        {{ t('expenses.filter.clear') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useExpenseFilters } from '../composables/useExpenseFilters'
import type { ExpenseCategory, ExpenseStatus, ExpenseBearerType } from '../types/expense'

const { t } = useI18n()
const { filters, setFilter, clearFilters } = useExpenseFilters()

const allCategories: ExpenseCategory[] = [
  'maintenance', 'repairs', 'cleaning', 'landscaping', 'utilities',
  'insurance', 'property_tax', 'security', 'improvements', 'hoa_fees',
  'management_fees', 'marketing', 'legal', 'accounting', 'office_rent',
  'office_supplies', 'software', 'travel', 'financing',
  'renter_damage', 'renter_utilities', 'renter_fees', 'other',
]

const allStatuses: ExpenseStatus[] = [
  'draft', 'pending_approval', 'approved', 'rejected', 'paid', 'voided',
]

const allBearers: ExpenseBearerType[] = ['owner', 'renter', 'agency', 'passthrough']

const hasActiveFilters = computed(() =>
  Object.values(filters.value).some((v) => v !== undefined && v !== '')
)

function toggleBearer(b: ExpenseBearerType) {
  setFilter('bearer_type', filters.value.bearer_type === b ? undefined : b)
}
</script>
