<template>
  <div
    :class="[
      'bg-white rounded-lg border border-gray-200 transition-shadow',
      compact ? 'p-3 hover:shadow' : 'p-4 hover:shadow-md',
    ]"
  >
    <div class="flex items-start justify-between gap-3">
      <!-- Left: icon + description -->
      <div class="flex items-start gap-3 min-w-0">
        <div
          class="flex-shrink-0 w-9 h-9 rounded-full bg-primary-50 flex items-center justify-center"
          aria-hidden="true"
        >
          <component :is="categoryIcon" class="h-5 w-5 text-primary-600" />
        </div>
        <div class="min-w-0">
          <p class="text-sm font-medium text-gray-900 truncate">
            {{ expense.description }}
          </p>
          <p v-if="!compact" class="text-xs text-gray-500 mt-0.5">
            {{ t(`expenses.category.${expense.category}`) }}
            <template v-if="expense.vendor_name">
              &mdash; {{ expense.vendor_name }}
            </template>
          </p>
          <p class="text-xs text-gray-400 mt-0.5">
            {{ formatDate(expense.incurred_date) }}
          </p>
        </div>
      </div>

      <!-- Right: amount + status -->
      <div class="flex flex-col items-end gap-1 shrink-0">
        <span class="text-sm font-semibold text-gray-900">
          {{ formatMoney(expense.amount.amount_major ?? expense.amount.amount, expense.amount.currency) }}
        </span>
        <ExpenseStatusBadge :status="expense.status" />
      </div>
    </div>

    <!-- Bearer pill (hidden in compact mode) -->
    <div v-if="!compact" class="mt-3 flex flex-wrap gap-1.5">
      <span
        class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-indigo-50 text-indigo-700"
      >
        {{ t(`expenses.bearer.${expense.bearer_type}`) }}
      </span>
      <span
        v-if="expense.property_id"
        class="inline-flex items-center px-2 py-0.5 rounded text-xs bg-gray-50 text-gray-600"
      >
        {{ t('expenses.card.property') }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  WrenchScrewdriverIcon,
  BoltIcon,
  ShieldCheckIcon,
  BuildingOffice2Icon,
  CalculatorIcon,
  TagIcon,
} from '@heroicons/vue/24/outline'
import ExpenseStatusBadge from './ExpenseStatusBadge.vue'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import type { Expense } from '../types/expense'

const props = defineProps<{
  expense: Expense
  compact?: boolean
}>()

const { t, locale } = useI18n()

const CATEGORY_ICONS: Record<string, typeof WrenchScrewdriverIcon> = {
  maintenance: WrenchScrewdriverIcon,
  repairs: WrenchScrewdriverIcon,
  utilities: BoltIcon,
  insurance: ShieldCheckIcon,
  office_rent: BuildingOffice2Icon,
  accounting: CalculatorIcon,
}

const categoryIcon = computed(
  () => CATEGORY_ICONS[props.expense.category] ?? TagIcon
)

function formatDate(isoDate: string | null | undefined): string {
  return formatCalendarDate(isoDate, { locale: locale.value })
}

// formatMoney is imported from @/utils/currency (shared, uses fr-FR locale)
</script>
