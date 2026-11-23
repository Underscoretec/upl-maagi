<template>
  <div data-testid="agency-period-summary" class="mb-6">
    <!-- Summary cards -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <!-- Commission Earned -->
      <div
        data-testid="card-commission-earned"
        class="bg-white rounded-lg border border-green-200 bg-green-50 p-4"
      >
        <p class="text-sm font-medium text-green-700">
          {{ $t('accounts.agencySummary.commissionEarned') }}
        </p>
        <p
          data-testid="value-commission-earned"
          class="mt-1 text-2xl font-bold text-green-900"
        >
          {{ formattedCommission }}
        </p>
      </div>

      <!-- Fees Earned (agency fee revenue, distinct from commission) -->
      <div
        data-testid="card-fees-earned"
        class="bg-white rounded-lg border border-indigo-200 bg-indigo-50 p-4"
      >
        <p class="text-sm font-medium text-indigo-700">
          {{ $t('accounts.agencySummary.feesEarned') }}
        </p>
        <p
          data-testid="value-fees-earned"
          class="mt-1 text-2xl font-bold text-indigo-900"
        >
          {{ formattedFees }}
        </p>
      </div>

      <!-- Operating Outflow -->
      <div
        data-testid="card-operating-outflow"
        class="bg-white rounded-lg border border-red-200 bg-red-50 p-4"
      >
        <p class="text-sm font-medium text-red-700">
          {{ $t('accounts.agencySummary.operatingOutflow') }}
        </p>
        <p
          data-testid="value-operating-outflow"
          class="mt-1 text-2xl font-bold text-red-900"
        >
          {{ formattedOutflow }}
        </p>
      </div>

      <!-- Net Position -->
      <div
        data-testid="card-net-position"
        :class="netPositionCardClass"
        class="bg-white rounded-lg border p-4"
      >
        <p :class="netPositionLabelClass" class="text-sm font-medium">
          {{ $t('accounts.agencySummary.netPosition') }}
        </p>
        <p
          data-testid="value-net-position"
          :class="netPositionValueClass"
          class="mt-1 text-2xl font-bold"
        >
          {{ formattedNet }}
        </p>
      </div>
    </div>

    <!-- Period sub-line -->
    <p
      v-if="periodStart && periodEnd"
      data-testid="period-range"
      class="mt-3 text-xs text-gray-500"
    >
      {{ isCustomPeriod ? $t('accounts.agencySummary.period') : $t('accounts.agencySummary.monthToDate') }} —
      {{ periodStart }} → {{ periodEnd }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatMoney } from '@/utils/currency'
import type { AgencyPeriodSummary } from '@/types/account'

const props = withDefaults(
  defineProps<{
    summary: AgencyPeriodSummary | null
    // When true, the period sub-line reads "Period" (an explicit date range is
    // active) instead of "Month to date" (the backend default). #1172 UI.
    isCustomPeriod?: boolean
  }>(),
  { isCustomPeriod: false }
)

const { t } = useI18n()

// Formatted money values — fall back to zero display when summary is not yet loaded.
const formattedCommission = computed(() =>
  props.summary
    ? formatMoney(props.summary.commissionEarned)
    : formatMoney({ amount: 0, currency: 'XOF' })
)

const formattedFees = computed(() =>
  props.summary
    ? formatMoney(props.summary.feesEarned)
    : formatMoney({ amount: 0, currency: 'XOF' })
)

const formattedOutflow = computed(() =>
  props.summary
    ? formatMoney(props.summary.operatingOutflow)
    : formatMoney({ amount: 0, currency: 'XOF' })
)

const formattedNet = computed(() =>
  props.summary
    ? formatMoney(props.summary.netPosition)
    : formatMoney({ amount: 0, currency: 'XOF' })
)

const netAmount = computed(() => props.summary?.netPosition?.amount ?? 0)

// Period strings
const periodStart = computed(() => props.summary?.periodStart ?? '')
const periodEnd = computed(() => props.summary?.periodEnd ?? '')

// Dynamic colour based on net position sign.
const netPositionCardClass = computed(() => {
  if (netAmount.value > 0) return 'border-green-200 bg-green-50'
  if (netAmount.value < 0) return 'border-red-200 bg-red-50'
  return 'border-gray-200'
})

const netPositionLabelClass = computed(() => {
  if (netAmount.value > 0) return 'text-green-700'
  if (netAmount.value < 0) return 'text-red-700'
  return 'text-gray-500'
})

const netPositionValueClass = computed(() => {
  if (netAmount.value > 0) return 'text-green-900'
  if (netAmount.value < 0) return 'text-red-900'
  return 'text-gray-900'
})
</script>
