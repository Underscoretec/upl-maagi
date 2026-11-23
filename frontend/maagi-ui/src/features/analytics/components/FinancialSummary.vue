<template>
  <div v-if="summary" class="space-y-3">
    <!-- Revenue Section -->
    <div>
      <h4 class="text-sm font-medium text-gray-900 mb-2">Revenue</h4>
      <div class="space-y-1">
        <div class="flex items-center justify-between">
          <span class="text-sm text-gray-600">Rental Income</span>
          <span class="text-sm font-medium text-gray-900">${{ summary.rentalIncome.toLocaleString() }}</span>
        </div>
        <div class="flex items-center justify-between">
          <span class="text-sm text-gray-600">Other Income</span>
          <span class="text-sm font-medium text-gray-900">${{ summary.otherIncome.toLocaleString() }}</span>
        </div>
        <div class="flex items-center justify-between border-t pt-1">
          <span class="text-sm font-medium text-gray-900">Total Revenue</span>
          <span class="text-sm font-semibold text-green-600">${{ summary.totalRevenue.toLocaleString() }}</span>
        </div>
      </div>
    </div>

    <!-- Expenses Section -->
    <div class="border-t pt-3">
      <h4 class="text-sm font-medium text-gray-900 mb-2">Expenses</h4>
      <div class="space-y-1">
        <div class="flex items-center justify-between">
          <span class="text-sm text-gray-600">Maintenance</span>
          <span class="text-sm font-medium text-gray-900">${{ summary.maintenanceCosts.toLocaleString() }}</span>
        </div>
        <div class="flex items-center justify-between">
          <span class="text-sm text-gray-600">Utilities</span>
          <span class="text-sm font-medium text-gray-900">${{ summary.utilities.toLocaleString() }}</span>
        </div>
        <div class="flex items-center justify-between">
          <span class="text-sm text-gray-600">Insurance</span>
          <span class="text-sm font-medium text-gray-900">${{ summary.insurance.toLocaleString() }}</span>
        </div>
        <div class="flex items-center justify-between">
          <span class="text-sm text-gray-600">Property Tax</span>
          <span class="text-sm font-medium text-gray-900">${{ summary.propertyTax.toLocaleString() }}</span>
        </div>
        <div class="flex items-center justify-between">
          <span class="text-sm text-gray-600">Management Fees</span>
          <span class="text-sm font-medium text-gray-900">${{ summary.managementFees.toLocaleString() }}</span>
        </div>
        <div class="flex items-center justify-between border-t pt-1">
          <span class="text-sm font-medium text-gray-900">Total Expenses</span>
          <span class="text-sm font-semibold text-red-600">${{ summary.totalExpenses.toLocaleString() }}</span>
        </div>
      </div>
    </div>

    <!-- Net Income Section -->
    <div class="border-t pt-3">
      <div class="space-y-2">
        <div class="flex items-center justify-between">
          <span class="text-sm font-medium text-gray-900">Net Operating Income</span>
          <span class="text-lg font-semibold text-gray-900">${{ summary.netOperatingIncome.toLocaleString() }}</span>
        </div>
        <div class="flex items-center justify-between">
          <span class="text-sm font-medium text-gray-900">Cash Flow</span>
          <span class="text-lg font-semibold" :class="summary.cashFlow >= 0 ? 'text-green-600' : 'text-red-600'">
            ${{ summary.cashFlow.toLocaleString() }}
          </span>
        </div>
      </div>
    </div>

    <!-- Profit Margin Indicator -->
    <div class="border-t pt-3">
      <div class="flex items-center justify-between mb-2">
        <span class="text-sm text-gray-600">Profit Margin</span>
        <span class="text-sm font-medium text-gray-900">
          {{ ((summary.netOperatingIncome / summary.totalRevenue) * 100).toFixed(1) }}%
        </span>
      </div>
      <div class="w-full bg-gray-200 rounded-full h-2">
        <div
          class="h-2 rounded-full"
          :class="getProfitMarginColor(summary.netOperatingIncome / summary.totalRevenue)"
          :style="`width: ${(summary.netOperatingIncome / summary.totalRevenue) * 100}%`"
        ></div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { FinancialSummary } from '@/services/analyticsService'

interface Props {
  summary: FinancialSummary | null
}

defineProps<Props>()

function getProfitMarginColor(margin: number): string {
  if (margin >= 0.7) return 'bg-green-500'
  if (margin >= 0.5) return 'bg-yellow-500'
  return 'bg-red-500'
}
</script>