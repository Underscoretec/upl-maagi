<template>
  <div class="rounded-lg border border-gray-200 bg-white">
    <div class="border-b border-gray-200 bg-gray-50 px-6 py-4">
      <h2 class="text-base font-semibold text-gray-900">
        {{ $t('owner.reports.annualStatement.kpis.title') }}
      </h2>
    </div>

    <div class="p-6">
      <div class="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-4">
        <!-- Recovery Rate -->
        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <span class="text-sm font-medium text-gray-700">
              {{ $t('owner.reports.annualStatement.kpis.recoveryRate') }}
            </span>
            <span class="text-sm font-semibold text-gray-900">{{ kpis.recoveryRate }}%</span>
          </div>
          <div
            class="h-2.5 w-full overflow-hidden rounded-full bg-gray-100"
            role="progressbar"
            :aria-valuenow="kpis.recoveryRate"
            aria-valuemin="0"
            aria-valuemax="100"
            :aria-label="$t('owner.reports.annualStatement.kpis.recoveryRate')"
          >
            <div
              class="h-full rounded-full transition-all duration-500"
              :class="recoveryRateColor"
              :style="{ width: `${Math.min(kpis.recoveryRate, 100)}%` }"
            />
          </div>
          <p class="text-xs text-gray-500">
            {{ $t('owner.reports.annualStatement.kpis.recoveryRateDesc') }}
          </p>
        </div>

        <!-- Net Yield -->
        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <span class="text-sm font-medium text-gray-700">
              {{ $t('owner.reports.annualStatement.kpis.netYield') }}
            </span>
            <span class="text-sm font-semibold text-gray-900">{{ kpis.netYield }}%</span>
          </div>
          <div
            class="h-2.5 w-full overflow-hidden rounded-full bg-gray-100"
            role="progressbar"
            :aria-valuenow="kpis.netYield"
            aria-valuemin="0"
            aria-valuemax="100"
            :aria-label="$t('owner.reports.annualStatement.kpis.netYield')"
          >
            <div
              class="h-full rounded-full bg-blue-500 transition-all duration-500"
              :style="{ width: `${Math.min(kpis.netYield, 100)}%` }"
            />
          </div>
          <p class="text-xs text-gray-500">
            {{ $t('owner.reports.annualStatement.kpis.netYieldDesc') }}
          </p>
        </div>

        <!-- Best Month -->
        <div class="space-y-1">
          <p class="text-sm font-medium text-gray-700">
            {{ $t('owner.reports.annualStatement.kpis.bestMonth') }}
          </p>
          <p class="text-xl font-semibold text-gray-900">{{ bestMonthLabel }}</p>
          <p class="text-xs text-gray-500">{{ formatMoney(bestMonthAmount, currency) }}</p>
        </div>

        <!-- Delinquent Tenants / Occupancy -->
        <div class="space-y-3">
          <div>
            <p class="text-sm font-medium text-gray-700">
              {{ $t('owner.reports.annualStatement.kpis.delinquentTenants') }}
            </p>
            <p class="mt-1 text-xl font-semibold" :class="kpis.delinquentTenants > 0 ? 'text-red-600' : 'text-green-600'">
              {{ kpis.delinquentTenants }}
              <span class="text-sm font-normal text-gray-500">/ {{ kpis.totalTenants }}</span>
            </p>
          </div>
          <div>
            <p class="text-sm font-medium text-gray-700">
              {{ $t('owner.reports.annualStatement.kpis.occupancyRate') }}
            </p>
            <p class="mt-1 text-xl font-semibold text-gray-900">{{ kpis.occupancyRate }}%</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { StatementKPIs, MonthlyTotals } from '@/types/ownerPortal'
import { formatMoney } from '@/utils/currency'

const props = defineProps<{
  kpis: StatementKPIs
  collections: MonthlyTotals
  currency: string
}>()

const { t } = useI18n()

const MONTH_KEYS = [
  'jan', 'feb', 'mar', 'apr', 'may', 'jun',
  'jul', 'aug', 'sep', 'oct', 'nov', 'dec'
] as const

const bestMonthLabel = computed(() => {
  const idx = props.kpis.bestMonth - 1
  if (idx < 0 || idx > 11) return '-'
  return t(`owner.reports.annualStatement.months.${MONTH_KEYS[idx]}`)
})

const bestMonthAmount = computed(() => {
  const idx = props.kpis.bestMonth - 1
  if (idx < 0 || idx > 11) return 0
  return props.collections.months[idx] ?? 0
})

const recoveryRateColor = computed(() => {
  if (props.kpis.recoveryRate >= 80) return 'bg-green-500'
  if (props.kpis.recoveryRate >= 50) return 'bg-amber-500'
  return 'bg-red-500'
})
</script>
