<template>
  <div class="rounded-lg border border-gray-200 bg-white">
    <div class="border-b border-gray-200 bg-gray-50 px-6 py-4">
      <h2 class="text-base font-semibold text-gray-900">
        {{ $t('owner.reports.annualStatement.expenses') }}
      </h2>
    </div>

    <div class="overflow-x-auto">
      <table class="min-w-full divide-y divide-gray-200 text-sm">
        <thead class="bg-gray-50">
          <tr>
            <!-- Sticky first column -->
            <th
              scope="col"
              class="sticky left-0 z-10 min-w-[180px] bg-gray-50 px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-600"
            >
              {{ $t('owner.reports.annualStatement.table.category') }}
            </th>
            <th
              v-for="(month, idx) in MONTH_KEYS"
              :key="month"
              scope="col"
              class="min-w-[72px] px-2 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-600"
            >
              {{ $t(`owner.reports.annualStatement.months.${month}`) }}
            </th>
            <th
              scope="col"
              class="min-w-[96px] px-4 py-3 text-right text-xs font-semibold uppercase tracking-wide text-gray-700"
            >
              {{ $t('owner.reports.annualStatement.total') }}
            </th>
          </tr>
        </thead>

        <tbody class="divide-y divide-gray-100 bg-white">
          <template v-for="(category, catIdx) in expenses" :key="catIdx">
            <!-- Category row -->
            <tr
              class="hover:bg-gray-50"
              :class="{ 'cursor-pointer': category.details && category.details.length > 0 }"
              @click="category.details && category.details.length > 0 && toggleExpanded(catIdx)"
            >
              <td class="sticky left-0 z-10 bg-white px-4 py-3 font-medium text-gray-900 hover:bg-gray-50">
                <div class="flex items-center gap-2">
                  <button
                    v-if="category.details && category.details.length > 0"
                    type="button"
                    class="flex-shrink-0 text-gray-400 hover:text-gray-600 focus:outline-none"
                    :aria-label="expandedRows.has(catIdx) ? $t('owner.reports.annualStatement.collapse') : $t('owner.reports.annualStatement.expand')"
                    :aria-expanded="expandedRows.has(catIdx)"
                    @click.stop="toggleExpanded(catIdx)"
                  >
                    <ChevronRightIcon
                      class="h-4 w-4 transition-transform"
                      :class="{ 'rotate-90': expandedRows.has(catIdx) }"
                    />
                  </button>
                  <span :class="{ 'ml-6': !category.details || category.details.length === 0 }">
                    {{ category.label }}
                  </span>
                </div>
              </td>
              <td
                v-for="(amount, mIdx) in category.months"
                :key="mIdx"
                class="px-2 py-3 text-right tabular-nums text-gray-700"
              >
                {{ amount ? compactMoney(amount, currency) : '—' }}
              </td>
              <td class="px-4 py-3 text-right font-medium tabular-nums text-gray-900">
                {{ category.total ? compactMoney(category.total, currency) : '—' }}
              </td>
            </tr>

            <!-- Expandable detail rows -->
            <template v-if="expandedRows.has(catIdx) && category.details && category.details.length > 0">
              <tr
                v-for="(detail, dIdx) in category.details"
                :key="`${catIdx}-detail-${dIdx}`"
                class="bg-gray-50"
              >
                <td class="sticky left-0 z-10 bg-gray-50 px-4 py-2 pl-12 text-gray-600">
                  <p class="text-xs font-medium">{{ detail.description }}</p>
                  <p class="text-xs text-gray-400">{{ formatDate(detail.date) }}</p>
                </td>
                <td
                  v-for="(_, mIdx) in category.months"
                  :key="mIdx"
                  class="px-2 py-2 text-right tabular-nums text-gray-400"
                >
                  <!-- Detail amounts don't map to individual months in this view -->
                </td>
                <td class="px-4 py-2 text-right tabular-nums text-gray-700">
                  {{ compactMoney(detail.amount, currency) }}
                </td>
              </tr>
            </template>
          </template>

          <!-- Total row -->
          <tr class="border-t-2 border-gray-300 bg-gray-50 font-semibold">
            <td class="sticky left-0 z-10 bg-gray-50 px-4 py-3 text-gray-900">
              {{ $t('owner.reports.annualStatement.totalExpenses') }}
            </td>
            <td
              v-for="(amount, mIdx) in expenseTotals.months"
              :key="mIdx"
              class="px-2 py-3 text-right tabular-nums text-gray-900"
            >
              {{ amount ? compactMoney(amount, currency) : '—' }}
            </td>
            <td class="px-4 py-3 text-right tabular-nums text-gray-900">
              {{ compactMoney(expenseTotals.total, currency) }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronRightIcon } from '@heroicons/vue/24/outline'
import type { ExpenseCategory, MonthlyTotals } from '@/types/ownerPortal'
import { formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

defineProps<{
  expenses: ExpenseCategory[]
  expenseTotals: MonthlyTotals
  currency: string
}>()

const { locale } = useI18n()

const MONTH_KEYS = [
  'jan', 'feb', 'mar', 'apr', 'may', 'jun',
  'jul', 'aug', 'sep', 'oct', 'nov', 'dec'
] as const

const expandedRows = ref<Set<number>>(new Set())

function toggleExpanded(idx: number): void {
  if (expandedRows.value.has(idx)) {
    expandedRows.value.delete(idx)
  } else {
    expandedRows.value.add(idx)
  }
}

function compactMoney(amount: number, currency: string): string {
  if (amount === 0) return '—'
  if (Math.abs(amount) >= 1_000_000) {
    return `${(amount / 1_000_000).toFixed(1)} M`
  }
  if (Math.abs(amount) >= 1_000) {
    return `${Math.round(amount / 1_000)} k`
  }
  return formatMoney(amount, currency)
}

function formatDate(dateString: string | null | undefined): string {
  return formatCalendarDate(dateString, { locale: locale.value })
}
</script>
