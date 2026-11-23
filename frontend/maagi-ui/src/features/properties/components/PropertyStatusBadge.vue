<template>
  <span :class="statusClasses">
    {{ statusText }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PropertyStatus } from '@/types/property'

interface Props {
  status: PropertyStatus
}

const props = defineProps<Props>()
const { t } = useI18n()

const statusText = computed(() => {
  switch (props.status) {
    case 'available':
      return t('properties.status.available')
    case 'partially_rented':
      return t('properties.status.partially_rented')
    case 'fully_rented':
      return t('properties.status.fully_rented')
    case 'rented':
      return t('properties.status.rented')
    case 'managed':
      return t('properties.status.managed')
    case 'sold':
      return t('properties.status.sold')
    case 'under_construction':
      return t('properties.status.under_construction')
    case 'maintenance':
      return t('properties.status.maintenance')
    case 'inactive':
      return t('properties.status.inactive')
    case 'pending':
      return t('properties.status.pending')
    case 'draft':
      return t('properties.status.draft')
    case 'terminated':
      return t('properties.status.terminated')
    default:
      return props.status || 'Unknown'
  }
})

const statusClasses = computed(() => {
  const baseClasses = 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium'

  switch (props.status) {
    case 'available':
      return `${baseClasses} bg-green-100 text-green-800`
    case 'partially_rented':
      return `${baseClasses} bg-indigo-100 text-indigo-800`
    case 'fully_rented':
      return `${baseClasses} bg-purple-100 text-purple-800`
    case 'rented':
      return `${baseClasses} bg-purple-100 text-purple-800`
    case 'managed':
      return `${baseClasses} bg-teal-100 text-teal-800`
    case 'sold':
      return `${baseClasses} bg-blue-100 text-blue-800`
    case 'under_construction':
      return `${baseClasses} bg-amber-100 text-amber-800`
    case 'maintenance':
      return `${baseClasses} bg-yellow-100 text-yellow-800`
    case 'inactive':
      return `${baseClasses} bg-gray-100 text-gray-500`
    case 'pending':
      return `${baseClasses} bg-orange-100 text-orange-800`
    case 'draft':
      return `${baseClasses} bg-gray-100 text-gray-800`
    case 'terminated':
      return `${baseClasses} bg-red-100 text-red-800`
    default:
      return `${baseClasses} bg-gray-100 text-gray-800`
  }
})
</script>