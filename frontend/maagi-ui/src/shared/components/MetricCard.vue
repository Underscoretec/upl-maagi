<template>
  <div
    class="bg-white rounded-lg shadow p-6 transition-shadow"
    :class="clickable ? 'cursor-pointer hover:shadow-md hover:ring-1 hover:ring-gray-200' : ''"
    :data-testid="dataTestId"
    @click="handleClick"
  >
    <div class="flex items-center justify-between">
      <div>
        <p class="text-sm font-medium text-gray-500">{{ title }}</p>
        <p class="mt-1 text-3xl font-semibold text-gray-900">{{ formattedValue }}</p>
        <p v-if="description" class="mt-1 text-xs text-gray-500">{{ description }}</p>
      </div>
      <div v-if="icon" class="flex-shrink-0">
        <component :is="icon" class="h-8 w-8" :class="iconClass" />
      </div>
    </div>
    <div v-if="trend != null" class="mt-4 flex items-center" :data-testid="`trend-${dataTestId}`">
      <template v-if="typeof trend === 'number' && !isNaN(trend)">
        <span
          class="text-sm font-medium"
          :class="trend > 0 ? 'text-green-600' : trend < 0 ? 'text-red-600' : 'text-gray-500'"
        >
          <span v-if="trend > 0">↑</span>
          <span v-else-if="trend < 0">↓</span>
          {{ Math.abs(trend) }}%
        </span>
      </template>
      <template v-else>
        <span class="text-sm font-medium text-gray-400">&ndash;</span>
      </template>
      <span class="ml-2 text-sm text-gray-500">{{ trendLabel }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { getDefaultCurrency } from '@/utils/currency'

interface Props {
  title: string
  value: number | string
  description?: string
  icon?: any
  iconClass?: string
  format?: 'number' | 'currency' | 'percentage'
  trend?: number
  trendLabel?: string
  dataTestId?: string
  clickable?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  format: 'number',
  iconClass: 'text-gray-400',
  clickable: false
})

const emit = defineEmits<{
  click: []
}>()

function handleClick() {
  if (props.clickable) {
    emit('click')
  }
}

const formattedValue = computed(() => {
  if (typeof props.value === 'string') return props.value
  
  switch (props.format) {
    case 'currency':
      return new Intl.NumberFormat('en-US', {
        style: 'currency',
        currency: getDefaultCurrency()
      }).format(props.value)
    case 'percentage':
      return `${props.value}%`
    default:
      return props.value.toLocaleString()
  }
})
</script>