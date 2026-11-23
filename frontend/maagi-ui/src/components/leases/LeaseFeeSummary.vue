<template>
  <div class="card">
    <div class="px-4 py-3 border-b border-gray-200">
      <h3 class="text-lg font-medium text-gray-900">
        {{ $t('leases.fees.summary.title') }}
      </h3>
    </div>
    <div class="p-4 space-y-4">
      <!-- Monthly Charges Section -->
      <div>
        <h4 class="text-sm font-medium text-gray-700 mb-2">
          {{ $t('leases.fees.summary.monthlyCharges') }}
        </h4>
        <div class="space-y-2">
          <!-- Base Rent -->
          <div class="flex justify-between text-sm">
            <span class="text-gray-600">{{ $t('leases.fees.summary.baseRent') }}</span>
            <span class="font-medium">{{ formatCurrency(monthlyRent) }}</span>
          </div>

          <!-- Recurring Fees -->
          <div
            v-for="fee in monthlyRecurringFees"
            :key="fee.name"
            class="flex justify-between text-sm"
          >
            <span class="text-gray-600">
              {{ fee.name }}
              <span v-if="fee.mandatory" class="text-xs text-gray-400">({{ $t('leases.fees.mandatory') }})</span>
            </span>
            <span class="font-medium">{{ formatCurrency(fee.amount) }}</span>
          </div>

          <!-- Monthly Total -->
          <div class="flex justify-between text-sm font-semibold pt-2 border-t border-gray-200">
            <span class="text-gray-900">{{ $t('leases.fees.summary.totalMonthly') }}</span>
            <span class="text-blue-600">{{ formatCurrency(totalMonthly) }}</span>
          </div>
        </div>
      </div>

      <!-- Non-Monthly Recurring Fees (if any) -->
      <div v-if="nonMonthlyRecurringFees.length > 0">
        <h4 class="text-sm font-medium text-gray-700 mb-2">
          {{ $t('leases.fees.summary.otherRecurring') }}
        </h4>
        <div class="space-y-2">
          <div
            v-for="fee in nonMonthlyRecurringFees"
            :key="fee.name"
            class="flex justify-between text-sm"
          >
            <span class="text-gray-600">
              {{ fee.name }}
              <span class="text-xs text-gray-400">({{ getFrequencyLabel(fee.frequency) }})</span>
            </span>
            <span class="font-medium">{{ formatCurrency(fee.amount) }}</span>
          </div>
        </div>
      </div>

      <!-- Move-In Costs Section -->
      <div class="pt-4 border-t border-gray-200">
        <h4 class="text-sm font-medium text-gray-700 mb-2">
          {{ $t('leases.fees.summary.moveInCosts') }}
        </h4>
        <div class="space-y-2">
          <!-- First Month Rent -->
          <div class="flex justify-between text-sm">
            <span class="text-gray-600">{{ $t('leases.fees.summary.firstMonthRent') }}</span>
            <span class="font-medium">{{ formatCurrency(totalMonthly) }}</span>
          </div>

          <!-- Security Deposit -->
          <div class="flex justify-between text-sm">
            <span class="text-gray-600">
              {{ $t('leases.fees.summary.securityDeposit') }}
              <span v-if="securityDepositRefundable" class="text-xs text-green-600">({{ $t('leases.fees.refundable') }})</span>
            </span>
            <span class="font-medium">{{ formatCurrency(securityDeposit) }}</span>
          </div>

          <!-- One-Time Fees -->
          <div
            v-for="fee in fees.oneTimeFees"
            :key="fee.name"
            class="flex justify-between text-sm"
          >
            <span class="text-gray-600">
              {{ fee.name }}
              <span v-if="fee.refundable" class="text-xs text-green-600">({{ $t('leases.fees.refundable') }})</span>
            </span>
            <span class="font-medium">{{ formatCurrency(fee.amount) }}</span>
          </div>

          <!-- Move-In Total -->
          <div class="flex justify-between text-base font-bold pt-2 border-t border-gray-200">
            <span class="text-gray-900">{{ $t('leases.fees.summary.moveInTotal') }}</span>
            <span class="text-green-600">{{ formatCurrency(moveInTotal) }}</span>
          </div>
        </div>
      </div>

      <!-- Refundable Amount Section -->
      <div v-if="refundableAmount > 0" class="pt-4 border-t border-gray-200">
        <div class="flex justify-between text-sm">
          <span class="text-gray-600">
            <InformationCircleIcon class="h-4 w-4 inline mr-1 text-blue-500" />
            {{ $t('leases.fees.summary.refundableAtEnd') }}
          </span>
          <span class="font-medium text-green-600">{{ formatCurrency(refundableAmount) }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import { InformationCircleIcon } from '@heroicons/vue/24/outline'
import type { RentalFees, RentalFee, RecurringFrequency } from '@/types/lease'

interface Props {
  monthlyRent: number
  securityDeposit: number
  securityDepositRefundable?: boolean
  fees: RentalFees
  currency?: string
}

const props = withDefaults(defineProps<Props>(), {
  securityDepositRefundable: true,
  currency: getDefaultCurrency()
})

const { t } = useI18n()

const formatCurrency = (amount: number): string => {
  const formatter = new Intl.NumberFormat('fr-FR', {
    style: 'decimal',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  })

  const symbols: Record<string, string> = {
    XOF: 'FCFA',
    USD: '$',
    EUR: '€',
    GBP: '£'
  }
  const symbol = symbols[props.currency] || props.currency

  return `${formatter.format(amount)} ${symbol}`
}

const getFrequencyLabel = (frequency?: RecurringFrequency): string => {
  const labels: Record<string, string> = {
    monthly: t('common.frequency.monthly'),
    quarterly: t('common.frequency.quarterly'),
    annually: t('common.frequency.yearly')
  }
  return labels[frequency || 'monthly'] || frequency || ''
}

// Filter monthly recurring fees
const monthlyRecurringFees = computed((): RentalFee[] => {
  return props.fees.recurringFees.filter(fee => fee.frequency === 'monthly')
})

// Filter non-monthly recurring fees
const nonMonthlyRecurringFees = computed((): RentalFee[] => {
  return props.fees.recurringFees.filter(fee => fee.frequency !== 'monthly')
})

// Calculate total monthly amount (rent + monthly recurring fees)
const totalMonthly = computed((): number => {
  const recurringTotal = monthlyRecurringFees.value.reduce((sum, fee) => sum + (fee.amount || 0), 0)
  return props.monthlyRent + recurringTotal
})

// Calculate total one-time fees
const oneTimeFeesTotal = computed((): number => {
  return props.fees.oneTimeFees.reduce((sum, fee) => sum + (fee.amount || 0), 0)
})

// Calculate move-in total (first month + security deposit + one-time fees)
const moveInTotal = computed((): number => {
  return totalMonthly.value + props.securityDeposit + oneTimeFeesTotal.value
})

// Calculate refundable amount
const refundableAmount = computed((): number => {
  let total = 0

  // Security deposit if refundable
  if (props.securityDepositRefundable) {
    total += props.securityDeposit
  }

  // Refundable one-time fees
  props.fees.oneTimeFees.forEach(fee => {
    if (fee.refundable) {
      total += fee.amount || 0
    }
  })

  return total
})
</script>

<style scoped>
.card {
  @apply bg-white rounded-lg shadow-sm border border-gray-200;
}
</style>
