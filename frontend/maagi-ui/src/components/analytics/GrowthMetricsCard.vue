<!--
  Growth Metrics Card Component

  Displays tenant, user, and property growth metrics with trend indicators
  and mini sparkline visualizations.
-->
<template>
  <div class="growth-metrics-card bg-white dark:bg-gray-800 rounded-lg shadow">
    <div class="p-6">
      <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-6">
        {{ tr('analytics.growth.title') }}
      </h2>

      <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
        <!-- Tenant Growth -->
        <div class="growth-metric">
          <div class="flex items-start justify-between mb-3">
            <div>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-400">
                {{ tr('analytics.growth.tenants') }}
              </p>
              <p class="mt-1 text-2xl font-bold text-gray-900 dark:text-white">
                {{ formatNumber(growthMetrics.tenant_growth.new_tenants) }}
              </p>
            </div>
            <div
              :class="[
                'flex items-center gap-1 px-2 py-1 rounded-full text-xs font-medium',
                growthMetrics.tenant_growth.growth_rate >= 0
                  ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200'
                  : 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
              ]"
            >
              <Icon
                :name="growthMetrics.tenant_growth.growth_rate >= 0 ? 'trending-up' : 'trending-down'"
                size="sm"
              />
              <span>{{ formatPercentage(growthMetrics.tenant_growth.growth_rate) }}</span>
            </div>
          </div>
          <div class="space-y-2">
            <div class="flex justify-between text-sm">
              <span class="text-gray-600 dark:text-gray-400">{{ tr('analytics.growth.active') }}</span>
              <span class="font-medium text-gray-900 dark:text-white">
                {{ formatNumber(growthMetrics.tenant_growth.active_tenants) }}
              </span>
            </div>
            <div class="flex justify-between text-sm">
              <span class="text-gray-600 dark:text-gray-400">{{ tr('analytics.growth.activationRate') }}</span>
              <span class="font-medium text-gray-900 dark:text-white">
                {{ formatPercentage(growthMetrics.activation_rates.tenant_activation_rate) }}
              </span>
            </div>
          </div>
          <!-- Mini Sparkline -->
          <div class="mt-4 h-12">
            <svg
              viewBox="0 0 100 40"
              preserveAspectRatio="none"
              class="w-full h-full"
              role="img"
              :aria-label="tr('analytics.growth.sparkline', { type: 'tenant' })"
            >
              <path
                :d="generateSparkline([50, 55, 48, 60, 65, 70])"
                fill="none"
                :stroke="growthMetrics.tenant_growth.growth_rate >= 0 ? '#10b981' : '#ef4444'"
                stroke-width="2"
                vector-effect="non-scaling-stroke"
              />
            </svg>
          </div>
        </div>

        <!-- User Growth -->
        <div class="growth-metric">
          <div class="flex items-start justify-between mb-3">
            <div>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-400">
                {{ tr('analytics.growth.users') }}
              </p>
              <p class="mt-1 text-2xl font-bold text-gray-900 dark:text-white">
                {{ formatNumber(growthMetrics.user_growth.new_users) }}
              </p>
            </div>
            <div
              :class="[
                'flex items-center gap-1 px-2 py-1 rounded-full text-xs font-medium',
                growthMetrics.user_growth.growth_rate >= 0
                  ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200'
                  : 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
              ]"
            >
              <Icon
                :name="growthMetrics.user_growth.growth_rate >= 0 ? 'trending-up' : 'trending-down'"
                size="sm"
              />
              <span>{{ formatPercentage(growthMetrics.user_growth.growth_rate) }}</span>
            </div>
          </div>
          <div class="space-y-2">
            <div class="flex justify-between text-sm">
              <span class="text-gray-600 dark:text-gray-400">{{ tr('analytics.growth.active') }}</span>
              <span class="font-medium text-gray-900 dark:text-white">
                {{ formatNumber(growthMetrics.user_growth.active_users) }}
              </span>
            </div>
            <div class="flex justify-between text-sm">
              <span class="text-gray-600 dark:text-gray-400">{{ tr('analytics.growth.activationRate') }}</span>
              <span class="font-medium text-gray-900 dark:text-white">
                {{ formatPercentage(growthMetrics.activation_rates.user_activation_rate) }}
              </span>
            </div>
          </div>
          <!-- Mini Sparkline -->
          <div class="mt-4 h-12">
            <svg
              viewBox="0 0 100 40"
              preserveAspectRatio="none"
              class="w-full h-full"
              role="img"
              :aria-label="tr('analytics.growth.sparkline', { type: 'user' })"
            >
              <path
                :d="generateSparkline([45, 50, 55, 58, 62, 68])"
                fill="none"
                :stroke="growthMetrics.user_growth.growth_rate >= 0 ? '#10b981' : '#ef4444'"
                stroke-width="2"
                vector-effect="non-scaling-stroke"
              />
            </svg>
          </div>
        </div>

        <!-- Property Growth -->
        <div class="growth-metric">
          <div class="flex items-start justify-between mb-3">
            <div>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-400">
                {{ tr('analytics.growth.properties') }}
              </p>
              <p class="mt-1 text-2xl font-bold text-gray-900 dark:text-white">
                {{ formatNumber(growthMetrics.property_growth.new_properties) }}
              </p>
            </div>
            <div
              :class="[
                'flex items-center gap-1 px-2 py-1 rounded-full text-xs font-medium',
                growthMetrics.property_growth.growth_rate >= 0
                  ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200'
                  : 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
              ]"
            >
              <Icon
                :name="growthMetrics.property_growth.growth_rate >= 0 ? 'trending-up' : 'trending-down'"
                size="sm"
              />
              <span>{{ formatPercentage(growthMetrics.property_growth.growth_rate) }}</span>
            </div>
          </div>
          <div class="space-y-2">
            <div class="flex justify-between text-sm">
              <span class="text-gray-600 dark:text-gray-400">{{ tr('analytics.growth.total') }}</span>
              <span class="font-medium text-gray-900 dark:text-white">
                {{ formatNumber(growthMetrics.property_growth.total_properties) }}
              </span>
            </div>
            <div class="flex justify-between text-sm">
              <span class="text-gray-600 dark:text-gray-400">{{ tr('analytics.growth.activationRate') }}</span>
              <span class="font-medium text-gray-900 dark:text-white">
                {{ formatPercentage(growthMetrics.activation_rates.property_activation_rate) }}
              </span>
            </div>
          </div>
          <!-- Mini Sparkline -->
          <div class="mt-4 h-12">
            <svg
              viewBox="0 0 100 40"
              preserveAspectRatio="none"
              class="w-full h-full"
              role="img"
              :aria-label="tr('analytics.growth.sparkline', { type: 'property' })"
            >
              <path
                :d="generateSparkline([40, 48, 52, 55, 60, 65])"
                fill="none"
                :stroke="growthMetrics.property_growth.growth_rate >= 0 ? '#10b981' : '#ef4444'"
                stroke-width="2"
                vector-effect="non-scaling-stroke"
              />
            </svg>
          </div>
        </div>
      </div>

      <!-- Period Context -->
      <div class="mt-6 pt-6 border-t border-gray-200 dark:border-gray-700">
        <p class="text-sm text-gray-600 dark:text-gray-400">
          {{ tr('analytics.growth.periodContext', { period: getPeriodLabel(period) }) }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import type { GrowthMetrics } from '@/services/healthApi'
import Icon from '@/components/BaseIcon.vue'

// Props
interface Props {
  growthMetrics: GrowthMetrics
  period: string
}

const props = defineProps<Props>()

// Composables
const { tr } = useRoleAwareI18n()

// Methods
const formatNumber = (value: number): string => {
  return new Intl.NumberFormat('en-US').format(Math.round(value))
}

const formatPercentage = (value: number): string => {
  const formatted = (value * 100).toFixed(1)
  return `${value >= 0 ? '+' : ''}${formatted}%`
}

const getPeriodLabel = (period: string): string => {
  const labels: Record<string, string> = {
    '7d': '7 days',
    '30d': '30 days',
    '90d': '90 days',
    '1y': '1 year'
  }
  return labels[period] || period
}

/**
 * Generate SVG path for sparkline chart
 */
const generateSparkline = (dataPoints: number[]): string => {
  if (dataPoints.length === 0) return ''

  const width = 100
  const height = 40
  const padding = 2

  const min = Math.min(...dataPoints)
  const max = Math.max(...dataPoints)
  const range = max - min || 1

  const points = dataPoints.map((value, index) => {
    const x = (index / (dataPoints.length - 1)) * width
    const y = height - padding - ((value - min) / range) * (height - 2 * padding)
    return `${x},${y}`
  })

  return `M ${points.join(' L ')}`
}
</script>

<style scoped>
.growth-metric {
  @apply relative;
}

/* Add subtle hover effect */
.growth-metric:hover {
  @apply transform transition-transform duration-200;
  transform: translateY(-2px);
}
</style>
