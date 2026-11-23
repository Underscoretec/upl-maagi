<template>
  <div :class="containerClasses">
    <div class="flex items-center space-x-2">
      <component :is="statusIcon" :class="iconClasses" />
      <div :class="textClasses">
        <div class="font-medium">{{ statusLabel }}</div>
        <div v-if="showProgress" class="text-xs text-gray-500 mt-1">
          {{ progressText }}
        </div>
      </div>
      <div v-if="showActions" class="ml-auto">
        <button
          @click="$emit('action', workflowAction)"
          :class="actionButtonClasses"
        >
          {{ actionLabel }}
        </button>
      </div>
    </div>
    
    <!-- Progress Bar for active workflows -->
    <div v-if="showProgressBar" class="mt-2 w-full bg-gray-200 rounded-full h-2">
      <div 
        :class="progressBarClasses" 
        :style="{ width: progressPercentage + '%' }"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import type { Property } from '@/types/property'
import {
  CheckCircleIcon,
  ClockIcon,
  ExclamationTriangleIcon,
  HomeIcon,
  CurrencyDollarIcon,
  WrenchScrewdriverIcon,
  DocumentTextIcon
} from '@heroicons/vue/24/outline'

interface Props {
  property: Property
  size?: 'xs' | 'sm' | 'md' | 'lg'
  showActions?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  size: 'md',
  showActions: true
})

const emit = defineEmits<{
  action: [action: string]
}>()

const { t } = useRoleAwareI18n()

// Workflow status logic based on property
const workflowStatus = computed(() => {
  const property = props.property
  
  // Determine workflow stage based on property status and metadata
  switch (property.status) {
    case 'available':
      return {
        stage: 'ready',
        type: 'ready_for_listing',
        progress: 100,
        icon: CheckCircleIcon,
        color: 'green',
        action: 'list'
      }
    case 'pending':
      return {
        stage: 'in_progress',
        type: 'application_pending',
        progress: 60,
        icon: ClockIcon,
        color: 'yellow',
        action: 'review'
      }
    case 'rented':
      return {
        stage: 'completed',
        type: 'rental_active',
        progress: 100,
        icon: HomeIcon,
        color: 'blue',
        action: 'manage'
      }
    case 'sold':
      return {
        stage: 'completed',
        type: 'sale_completed',
        progress: 100,
        icon: CurrencyDollarIcon,
        color: 'green',
        action: 'complete'
      }
    case 'maintenance':
      return {
        stage: 'blocked',
        type: 'maintenance_required',
        progress: 30,
        icon: WrenchScrewdriverIcon,
        color: 'orange',
        action: 'schedule'
      }
    case 'draft':
      return {
        stage: 'draft',
        type: 'documentation_incomplete',
        progress: 25,
        icon: DocumentTextIcon,
        color: 'gray',
        action: 'complete'
      }
    default:
      return {
        stage: 'unknown',
        type: 'status_unknown',
        progress: 0,
        icon: ExclamationTriangleIcon,
        color: 'red',
        action: 'review'
      }
  }
})

const statusLabel = computed(() => {
  const status = workflowStatus.value
  return t(`properties.workflow.status.${status.type}`)
})

const statusIcon = computed(() => workflowStatus.value.icon)

const progressText = computed(() => {
  const status = workflowStatus.value
  return t(`properties.workflow.progress.${status.stage}`, { 
    progress: status.progress 
  })
})

const actionLabel = computed(() => {
  const status = workflowStatus.value
  return t(`properties.workflow.actions.${status.action}`)
})

const workflowAction = computed(() => workflowStatus.value.action)

const progressPercentage = computed(() => workflowStatus.value.progress)

const showProgress = computed(() => {
  return props.size !== 'xs' && workflowStatus.value.stage !== 'completed'
})

const showProgressBar = computed(() => {
  return props.size === 'lg' && workflowStatus.value.stage === 'in_progress'
})

// Styling
const containerClasses = computed(() => {
  const status = workflowStatus.value
  const baseClasses = 'rounded-lg border'
  
  const sizeClasses = {
    xs: 'p-1',
    sm: 'p-2',
    md: 'p-3',
    lg: 'p-4'
  }[props.size]
  
  const colorClasses = {
    green: 'bg-green-50 border-green-200',
    blue: 'bg-blue-50 border-blue-200',
    yellow: 'bg-yellow-50 border-yellow-200',
    orange: 'bg-orange-50 border-orange-200',
    red: 'bg-red-50 border-red-200',
    gray: 'bg-gray-50 border-gray-200'
  }[status.color]
  
  return `${baseClasses} ${sizeClasses} ${colorClasses}`
})

const iconClasses = computed(() => {
  const status = workflowStatus.value
  
  const sizeClasses = {
    xs: 'h-3 w-3',
    sm: 'h-4 w-4',
    md: 'h-5 w-5',
    lg: 'h-6 w-6'
  }[props.size]
  
  const colorClasses = {
    green: 'text-green-600',
    blue: 'text-blue-600',
    yellow: 'text-yellow-600',
    orange: 'text-orange-600',
    red: 'text-red-600',
    gray: 'text-gray-600'
  }[status.color]
  
  return `${sizeClasses} ${colorClasses}`
})

const textClasses = computed(() => {
  const status = workflowStatus.value
  
  const sizeClasses = {
    xs: 'text-xs',
    sm: 'text-xs',
    md: 'text-sm',
    lg: 'text-base'
  }[props.size]
  
  const colorClasses = {
    green: 'text-green-800',
    blue: 'text-blue-800',
    yellow: 'text-yellow-800',
    orange: 'text-orange-800',
    red: 'text-red-800',
    gray: 'text-gray-800'
  }[status.color]
  
  return `${sizeClasses} ${colorClasses}`
})

const actionButtonClasses = computed(() => {
  const status = workflowStatus.value
  
  const baseClasses = 'px-2 py-1 rounded text-xs font-medium transition-colors'
  
  const colorClasses = {
    green: 'bg-green-100 text-green-700 hover:bg-green-200',
    blue: 'bg-blue-100 text-blue-700 hover:bg-blue-200',
    yellow: 'bg-yellow-100 text-yellow-700 hover:bg-yellow-200',
    orange: 'bg-orange-100 text-orange-700 hover:bg-orange-200',
    red: 'bg-red-100 text-red-700 hover:bg-red-200',
    gray: 'bg-gray-100 text-gray-700 hover:bg-gray-200'
  }[status.color]
  
  return `${baseClasses} ${colorClasses}`
})

const progressBarClasses = computed(() => {
  const status = workflowStatus.value
  
  const baseClasses = 'h-2 rounded-full transition-all duration-300'
  
  const colorClasses = {
    green: 'bg-green-500',
    blue: 'bg-blue-500',
    yellow: 'bg-yellow-500',
    orange: 'bg-orange-500',
    red: 'bg-red-500',
    gray: 'bg-gray-500'
  }[status.color]
  
  return `${baseClasses} ${colorClasses}`
})
</script>