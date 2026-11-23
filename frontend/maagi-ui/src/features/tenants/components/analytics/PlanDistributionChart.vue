<template>
  <div class="space-y-4">
    <div v-if="loading" class="flex justify-center py-8">
      <svg class="animate-spin h-6 w-6 text-primary-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
      </svg>
    </div>

    <div v-else class="space-y-3">
      <div
        v-for="plan in data"
        :key="plan.plan"
        class="flex items-center justify-between p-3 rounded-lg border border-gray-200 hover:bg-gray-50"
      >
        <div class="flex items-center space-x-3">
          <div
            class="w-4 h-4 rounded-full"
            :style="{ backgroundColor: getPlanColor(plan.plan) }"
          ></div>
          <div>
            <div class="text-sm font-medium text-gray-900">{{ plan.plan }}</div>
            <div class="text-xs text-gray-500">{{ plan.count }} {{ $t('tenant.analytics.charts.planDistribution.tenants') }}</div>
          </div>
        </div>
        <div class="text-right">
          <div class="text-sm font-semibold text-gray-900">{{ plan.percentage.toFixed(1) }}%</div>
          <div class="text-xs text-gray-500">{{ formatRevenue(plan.revenue) }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'

interface PlanDistributionData {
  plan: string
  count: number
  percentage: number
  revenue: number
}

interface Props {
  data: PlanDistributionData[]
  loading: boolean
}

defineProps<Props>()
const { t } = useI18n()

const planColors = {
  'Starter': '#3b82f6',
  'Professional': '#10b981',
  'Enterprise': '#8b5cf6'
}

const getPlanColor = (plan: string) => {
  return planColors[plan as keyof typeof planColors] || '#6b7280'
}

const formatRevenue = (revenue: number) => {
  return new Intl.NumberFormat('fr-FR', {
    style: 'currency',
    currency: getDefaultCurrency(),
    minimumFractionDigits: 0
  }).format(revenue)
}
</script>