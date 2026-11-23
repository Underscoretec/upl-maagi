<template>
  <component 
    :is="iconComponent" 
    :class="iconClass"
    v-bind="$attrs"
  />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
  CreditCardIcon,
  BanknotesIcon,
  DevicePhoneMobileIcon,
  CurrencyDollarIcon,
  BuildingLibraryIcon
} from '@heroicons/vue/24/outline'

interface Props {
  method: 'card' | 'bank_transfer' | 'orange_money' | 'wave' | 'mtn_momo' | 'mock_momo' | 'crypto' | 'cash' | 'check'
  size?: 'sm' | 'md' | 'lg'
  variant?: 'default' | 'colored'
}

const props = withDefaults(defineProps<Props>(), {
  size: 'md',
  variant: 'default'
})

const iconComponent = computed(() => {
  switch (props.method) {
    case 'card':
      return CreditCardIcon
    case 'bank_transfer':
      return BuildingLibraryIcon
    case 'orange_money':
    case 'wave':
    case 'mtn_momo':
    case 'mock_momo':
      return DevicePhoneMobileIcon
    case 'crypto':
      return CurrencyDollarIcon
    case 'cash':
    case 'check':
      return BanknotesIcon
    default:
      return CreditCardIcon
  }
})

const iconClass = computed(() => {
  const baseClasses = []
  
  // Size classes
  switch (props.size) {
    case 'sm':
      baseClasses.push('h-4 w-4')
      break
    case 'lg':
      baseClasses.push('h-6 w-6')
      break
    default:
      baseClasses.push('h-5 w-5')
  }
  
  // Color classes based on variant and method
  if (props.variant === 'colored') {
    switch (props.method) {
      case 'card':
        baseClasses.push('text-blue-600')
        break
      case 'bank_transfer':
        baseClasses.push('text-green-600')
        break
      case 'orange_money':
        baseClasses.push('text-orange-600')
        break
      case 'wave':
        baseClasses.push('text-purple-600')
        break
      case 'mtn_momo':
        baseClasses.push('text-yellow-600')
        break
      case 'mock_momo':
        baseClasses.push('text-gray-500')
        break
      case 'crypto':
        baseClasses.push('text-amber-600')
        break
      case 'cash':
        baseClasses.push('text-emerald-600')
        break
      case 'check':
        baseClasses.push('text-slate-600')
        break
      default:
        baseClasses.push('text-gray-600')
    }
  } else {
    baseClasses.push('text-gray-600')
  }
  
  return baseClasses.join(' ')
})
</script>