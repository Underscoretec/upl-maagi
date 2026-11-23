<!--
  Usage Statistics Panel Component

  Displays platform usage metrics including storage, active users,
  properties, leases, and payment transactions with visual indicators.
-->
<template>
  <div class="usage-statistics-panel bg-white dark:bg-gray-800 rounded-lg shadow">
    <div class="p-6">
      <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-6">
        {{ tr('analytics.usage.title') }}
      </h2>

      <div class="space-y-6">
        <!-- Storage Usage -->
        <div class="usage-metric">
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center gap-2">
              <Icon name="server" size="sm" class="text-gray-600 dark:text-gray-400" />
              <span class="text-sm font-medium text-gray-900 dark:text-white">
                {{ tr('analytics.usage.storage') }}
              </span>
            </div>
            <div class="flex items-center gap-2">
              <span class="text-sm font-bold text-gray-900 dark:text-white">
                {{ formatBytes(usageStats.storage.total_bytes) }}
              </span>
              <span
                :class="[
                  'flex items-center gap-1 text-xs font-medium',
                  usageStats.storage.growth_rate >= 0 ? 'text-green-600' : 'text-red-600'
                ]"
              >
                <Icon
                  :name="usageStats.storage.growth_rate >= 0 ? 'trending-up' : 'trending-down'"
                  size="sm"
                />
                {{ formatPercentage(usageStats.storage.growth_rate) }}
              </span>
            </div>
          </div>
          <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
            <div
              class="h-2 rounded-full transition-all duration-500"
              :class="getProgressColor(storageUtilization)"
              :style="{ width: `${Math.min(storageUtilization, 100)}%` }"
              role="progressbar"
              :aria-valuenow="storageUtilization"
              aria-valuemin="0"
              aria-valuemax="100"
            ></div>
          </div>
          <p class="mt-1 text-xs text-gray-600 dark:text-gray-400">
            {{ formatBytes(usageStats.storage.average_per_tenant) }} {{ tr('analytics.usage.avgPerTenant') }}
          </p>
        </div>

        <!-- Active Users -->
        <div class="usage-metric">
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center gap-2">
              <Icon name="users" size="sm" class="text-gray-600 dark:text-gray-400" />
              <span class="text-sm font-medium text-gray-900 dark:text-white">
                {{ tr('analytics.usage.activeUsers') }}
              </span>
            </div>
            <div class="flex items-center gap-2">
              <span class="text-sm font-bold text-gray-900 dark:text-white">
                {{ formatNumber(usageStats.active_users.monthly_average) }}
              </span>
              <span
                :class="[
                  'flex items-center gap-1 text-xs font-medium',
                  usageStats.active_users.growth_rate >= 0 ? 'text-green-600' : 'text-red-600'
                ]"
              >
                <Icon
                  :name="usageStats.active_users.growth_rate >= 0 ? 'trending-up' : 'trending-down'"
                  size="sm"
                />
                {{ formatPercentage(usageStats.active_users.growth_rate) }}
              </span>
            </div>
          </div>
          <div class="flex items-center justify-between text-xs text-gray-600 dark:text-gray-400">
            <span>{{ tr('analytics.usage.dailyAvg') }}</span>
            <span class="font-medium">{{ formatNumber(usageStats.active_users.daily_average) }}</span>
          </div>
          <div class="flex items-center justify-between text-xs text-gray-600 dark:text-gray-400 mt-1">
            <span>{{ tr('analytics.usage.monthlyAvg') }}</span>
            <span class="font-medium">{{ formatNumber(usageStats.active_users.monthly_average) }}</span>
          </div>
        </div>

        <!-- Properties -->
        <div class="usage-metric">
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center gap-2">
              <Icon name="building-storefront" size="sm" class="text-gray-600 dark:text-gray-400" />
              <span class="text-sm font-medium text-gray-900 dark:text-white">
                {{ tr('analytics.usage.properties') }}
              </span>
            </div>
            <div class="flex items-center gap-2">
              <span class="text-sm font-bold text-gray-900 dark:text-white">
                {{ formatNumber(usageStats.properties.total_count) }}
              </span>
              <span
                :class="[
                  'flex items-center gap-1 text-xs font-medium',
                  usageStats.properties.growth_rate >= 0 ? 'text-green-600' : 'text-red-600'
                ]"
              >
                <Icon
                  :name="usageStats.properties.growth_rate >= 0 ? 'trending-up' : 'trending-down'"
                  size="sm"
                />
                {{ formatPercentage(usageStats.properties.growth_rate) }}
              </span>
            </div>
          </div>
          <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
            <div
              class="h-2 rounded-full bg-purple-500 transition-all duration-500"
              :style="{ width: `${Math.min((usageStats.properties.total_count / 1000) * 100, 100)}%` }"
              role="progressbar"
              :aria-valuenow="(usageStats.properties.total_count / 1000) * 100"
              aria-valuemin="0"
              aria-valuemax="100"
            ></div>
          </div>
          <p class="mt-1 text-xs text-gray-600 dark:text-gray-400">
            {{ formatNumber(usageStats.properties.average_per_tenant) }} {{ tr('analytics.usage.avgPerTenant') }}
          </p>
        </div>

        <!-- Active Leases -->
        <div class="usage-metric">
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center gap-2">
              <Icon name="document-text" size="sm" class="text-gray-600 dark:text-gray-400" />
              <span class="text-sm font-medium text-gray-900 dark:text-white">
                {{ tr('analytics.usage.leases') }}
              </span>
            </div>
            <div class="flex items-center gap-2">
              <span class="text-sm font-bold text-gray-900 dark:text-white">
                {{ formatNumber(usageStats.leases.active_count) }}
              </span>
              <span
                :class="[
                  'flex items-center gap-1 text-xs font-medium',
                  usageStats.leases.growth_rate >= 0 ? 'text-green-600' : 'text-red-600'
                ]"
              >
                <Icon
                  :name="usageStats.leases.growth_rate >= 0 ? 'trending-up' : 'trending-down'"
                  size="sm"
                />
                {{ formatPercentage(usageStats.leases.growth_rate) }}
              </span>
            </div>
          </div>
          <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
            <div
              class="h-2 rounded-full bg-yellow-500 transition-all duration-500"
              :style="{ width: `${Math.min((usageStats.leases.active_count / 500) * 100, 100)}%` }"
              role="progressbar"
              :aria-valuenow="(usageStats.leases.active_count / 500) * 100"
              aria-valuemin="0"
              aria-valuemax="100"
            ></div>
          </div>
          <p class="mt-1 text-xs text-gray-600 dark:text-gray-400">
            {{ formatNumber(usageStats.leases.average_per_tenant) }} {{ tr('analytics.usage.avgPerTenant') }}
          </p>
        </div>

        <!-- Payment Transactions -->
        <div class="usage-metric">
          <div class="flex items-center justify-between mb-2">
            <div class="flex items-center gap-2">
              <Icon name="credit-card" size="sm" class="text-gray-600 dark:text-gray-400" />
              <span class="text-sm font-medium text-gray-900 dark:text-white">
                {{ tr('analytics.usage.payments') }}
              </span>
            </div>
            <div class="flex items-center gap-2">
              <span class="text-sm font-bold text-gray-900 dark:text-white">
                {{ formatNumber(usageStats.payments.transaction_count) }}
              </span>
              <span
                :class="[
                  'flex items-center gap-1 text-xs font-medium',
                  usageStats.payments.growth_rate >= 0 ? 'text-green-600' : 'text-red-600'
                ]"
              >
                <Icon
                  :name="usageStats.payments.growth_rate >= 0 ? 'trending-up' : 'trending-down'"
                  size="sm"
                />
                {{ formatPercentage(usageStats.payments.growth_rate) }}
              </span>
            </div>
          </div>
          <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
            <div
              class="h-2 rounded-full bg-blue-500 transition-all duration-500"
              :style="{ width: `${Math.min((usageStats.payments.transaction_count / 1000) * 100, 100)}%` }"
              role="progressbar"
              :aria-valuenow="(usageStats.payments.transaction_count / 1000) * 100"
              aria-valuemin="0"
              aria-valuemax="100"
            ></div>
          </div>
          <p class="mt-1 text-xs text-gray-600 dark:text-gray-400">
            {{ formatNumber(usageStats.payments.average_per_tenant) }} {{ tr('analytics.usage.avgPerTenant') }}
          </p>
        </div>
      </div>

      <!-- Summary -->
      <div class="mt-6 pt-6 border-t border-gray-200 dark:border-gray-700">
        <div class="grid grid-cols-2 gap-4">
          <div>
            <p class="text-xs text-gray-600 dark:text-gray-400">{{ tr('analytics.usage.overallGrowth') }}</p>
            <p class="mt-1 text-lg font-bold text-gray-900 dark:text-white">
              {{ formatPercentage(calculateOverallGrowth()) }}
            </p>
          </div>
          <div>
            <p class="text-xs text-gray-600 dark:text-gray-400">{{ tr('analytics.usage.healthStatus') }}</p>
            <div class="mt-1 flex items-center gap-2">
              <div class="flex-1 bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                <div
                  class="h-2 rounded-full transition-all duration-500"
                  :class="getProgressColor(getHealthScore())"
                  :style="{ width: `${getHealthScore()}%` }"
                ></div>
              </div>
              <span class="text-sm font-medium text-gray-900 dark:text-white">
                {{ getHealthScore().toFixed(0) }}%
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import type { UsageStatistics } from '@/services/healthApi'
import Icon from '@/components/BaseIcon.vue'

// Props
interface Props {
  usageStats: UsageStatistics
}

const props = defineProps<Props>()

// Composables
const { tr } = useRoleAwareI18n()

// Computed
const storageUtilization = computed(() => {
  // Assume 1TB (1099511627776 bytes) as max capacity for visualization
  const maxCapacity = 1099511627776
  return (props.usageStats.storage.total_bytes / maxCapacity) * 100
})

// Methods
const formatNumber = (value: number): string => {
  return new Intl.NumberFormat('en-US').format(Math.round(value))
}

const formatPercentage = (value: number): string => {
  const formatted = (value * 100).toFixed(1)
  return `${value >= 0 ? '+' : ''}${formatted}%`
}

const formatBytes = (bytes: number): string => {
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let size = bytes
  let unitIndex = 0

  while (size >= 1024 && unitIndex < units.length - 1) {
    size /= 1024
    unitIndex++
  }

  return `${size.toFixed(1)} ${units[unitIndex]}`
}

const getProgressColor = (percentage: number): string => {
  if (percentage >= 80) return 'bg-red-500'
  if (percentage >= 60) return 'bg-yellow-500'
  return 'bg-green-500'
}

const calculateOverallGrowth = (): number => {
  const growthRates = [
    props.usageStats.storage.growth_rate,
    props.usageStats.active_users.growth_rate,
    props.usageStats.properties.growth_rate,
    props.usageStats.leases.growth_rate,
    props.usageStats.payments.growth_rate
  ]

  const average = growthRates.reduce((sum, rate) => sum + rate, 0) / growthRates.length
  return average
}

const getHealthScore = (): number => {
  // Calculate health score based on growth rates
  const growth = calculateOverallGrowth()
  const baseScore = 70

  // Adjust score based on growth (positive growth increases score)
  const adjustedScore = baseScore + (growth * 100 * 0.3)

  return Math.max(0, Math.min(100, adjustedScore))
}
</script>

<style scoped>
.usage-metric {
  @apply relative;
}

/* Smooth progress bar transitions */
.usage-metric [role="progressbar"] {
  transition: width 0.5s ease-in-out;
}
</style>
