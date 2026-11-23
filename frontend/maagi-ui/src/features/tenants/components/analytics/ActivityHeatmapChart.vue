<template>
  <div class="space-y-4">
    <div v-if="loading" class="flex justify-center py-8">
      <svg class="animate-spin h-6 w-6 text-primary-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
      </svg>
    </div>

    <div v-else class="space-y-2">
      <!-- Hour labels -->
      <div class="flex items-center text-xs text-gray-500">
        <div class="w-12"></div>
        <div v-for="hour in 24" :key="hour" class="w-4 text-center">
          {{ hour % 6 === 1 ? hour - 1 : '' }}
        </div>
      </div>

      <!-- Heatmap grid -->
      <div v-for="day in 7" :key="day" class="flex items-center">
        <div class="w-12 text-xs text-gray-500 text-right pr-2">
          {{ getDayLabel(day - 1) }}
        </div>
        <div class="flex space-x-0.5">
          <div
            v-for="hour in 24"
            :key="`${day}-${hour}`"
            class="w-4 h-4 rounded-sm cursor-pointer transition-all hover:scale-110"
            :style="{ backgroundColor: getActivityColor(getActivityValue(day - 1, hour - 1)) }"
            :title="`${getDayLabel(day - 1)} ${hour - 1}:00 - Activity: ${getActivityValue(day - 1, hour - 1)}`"
          ></div>
        </div>
      </div>

      <!-- Legend -->
      <div class="flex items-center justify-between text-xs text-gray-500 pt-2">
        <span>{{ $t('tenant.analytics.charts.activityHeatmap.less') }}</span>
        <div class="flex space-x-1">
          <div class="w-3 h-3 rounded-sm bg-gray-100"></div>
          <div class="w-3 h-3 rounded-sm bg-green-200"></div>
          <div class="w-3 h-3 rounded-sm bg-green-400"></div>
          <div class="w-3 h-3 rounded-sm bg-green-600"></div>
          <div class="w-3 h-3 rounded-sm bg-green-800"></div>
        </div>
        <span>{{ $t('tenant.analytics.charts.activityHeatmap.more') }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

interface ActivityHeatmapData {
  hour: number
  day: number
  activity: number
}

interface Props {
  data: ActivityHeatmapData[]
  loading: boolean
}

const props = defineProps<Props>()
const { t } = useI18n()

const dayLabels = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun']

const getDayLabel = (day: number) => {
  return dayLabels[day] || ''
}

const getActivityValue = (day: number, hour: number) => {
  const point = props.data.find(d => d.day === day && d.hour === hour)
  return point?.activity || 0
}

const getActivityColor = (activity: number) => {
  if (activity === 0) return '#f3f4f6' // gray-100
  if (activity < 20) return '#bbf7d0' // green-200
  if (activity < 40) return '#86efac' // green-300
  if (activity < 60) return '#4ade80' // green-400
  if (activity < 80) return '#16a34a' // green-600
  return '#15803d' // green-700
}
</script>