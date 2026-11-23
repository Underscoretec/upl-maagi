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
        v-for="resource in data"
        :key="resource.resource"
        class="space-y-2"
      >
        <div class="flex justify-between items-center">
          <span class="text-sm font-medium text-gray-700">{{ resource.resource }}</span>
          <span class="text-sm text-gray-500">{{ resource.used }}/{{ resource.total }}</span>
        </div>
        <div class="w-full bg-gray-200 rounded-full h-2">
          <div
            class="h-2 rounded-full transition-all duration-300"
            :class="getUsageColor(resource.percentage)"
            :style="{ width: `${resource.percentage}%` }"
          ></div>
        </div>
        <div class="text-xs text-gray-500 text-right">{{ resource.percentage }}%</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface ResourceUsageData {
  resource: string
  used: number
  total: number
  percentage: number
}

interface Props {
  data: ResourceUsageData[]
  loading: boolean
}

defineProps<Props>()

const getUsageColor = (percentage: number) => {
  if (percentage >= 90) return 'bg-red-500'
  if (percentage >= 75) return 'bg-yellow-500'
  if (percentage >= 50) return 'bg-blue-500'
  return 'bg-green-500'
}
</script>