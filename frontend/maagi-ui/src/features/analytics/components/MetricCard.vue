<template>
  <div class="bg-white rounded-lg shadow p-4 lg:p-6">
    <div class="flex items-center">
      <div class="flex-shrink-0">
        <div
          class="p-2 lg:p-3 rounded-full"
          :class="iconClasses"
        >
          <component :is="iconComponent" class="h-5 w-5 lg:h-6 lg:w-6 text-white" />
        </div>
      </div>
      <div class="ml-3 lg:ml-5 w-0 flex-1 min-w-0">
        <dl>
          <dt class="text-sm font-medium text-gray-500 truncate">
            {{ title }}
          </dt>
          <dd class="flex items-baseline">
            <div class="text-xl lg:text-2xl font-semibold text-gray-900 truncate">
              {{ value }}
            </div>
            <div
              v-if="change !== undefined"
              class="ml-1 lg:ml-2 flex items-baseline text-xs lg:text-sm font-semibold flex-shrink-0"
              :class="changeColor"
            >
              <component
                :is="change >= 0 ? ArrowUpIcon : ArrowDownIcon"
                class="self-center flex-shrink-0 h-3 w-3 lg:h-4 lg:w-4"
                :class="change >= 0 ? 'text-green-500' : 'text-red-500'"
              />
              <span class="ml-1">{{ Math.abs(change) }}%</span>
            </div>
          </dd>
        </dl>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
  ArrowUpIcon,
  ArrowDownIcon,
  BuildingOfficeIcon,
  ChartBarIcon,
  CurrencyDollarIcon,
  ArrowTrendingUpIcon
} from '@heroicons/vue/20/solid'

interface Props {
  title: string
  value: string | number
  change?: number
  icon: 'building' | 'chart' | 'currency' | 'trending'
  color: 'blue' | 'green' | 'indigo' | 'purple'
}

const props = defineProps<Props>()

const iconComponent = computed(() => {
  const icons = {
    building: BuildingOfficeIcon,
    chart: ChartBarIcon,
    currency: CurrencyDollarIcon,
    trending: ArrowTrendingUpIcon
  }
  return icons[props.icon]
})

const iconClasses = computed(() => {
  const colors = {
    blue: 'bg-blue-500',
    green: 'bg-green-500',
    indigo: 'bg-indigo-500',
    purple: 'bg-purple-500'
  }
  return colors[props.color]
})

const changeColor = computed(() => {
  if (props.change === undefined) return ''
  return props.change >= 0 ? 'text-green-600' : 'text-red-600'
})
</script>