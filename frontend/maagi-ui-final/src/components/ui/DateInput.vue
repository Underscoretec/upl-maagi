<script setup lang="ts">
import { computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Calendar } from 'lucide-vue-next'

const { t } = useTranslation()

interface Props {
  modelValue: string
  min?: string // Minimum date (YYYY-MM-DD format)
  max?: string // Maximum date (YYYY-MM-DD format)
  placeholder?: string
  disabled?: boolean
  required?: boolean
  id?: string
  name?: string
  label?: string
  error?: string
  // Disable past dates (for lease creation, etc.)
  disablePast?: boolean
  // Disable future dates (for historical records, etc.)
  disableFuture?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  placeholder: 'Select date',
  disabled: false,
  required: false,
  disablePast: false,
  disableFuture: false,
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

// Compute minimum date
const computedMin = computed(() => {
  // If explicit min is provided, use it (takes precedence)
  if (props.min) return props.min
  
  // If disablePast is true and no explicit min, use today
  if (props.disablePast) {
    // Set to today (start of day)
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    return today.toISOString().split('T')[0]
  }
  
  return undefined
})

// Compute maximum date
const computedMax = computed(() => {
  if (props.max) return props.max
  if (props.disableFuture) {
    // Set to today (end of day)
    const today = new Date()
    today.setHours(23, 59, 59, 999)
    return today.toISOString().split('T')[0]
  }
  return undefined
})

// Format date for display (if needed for custom styling)
const displayValue = computed(() => {
  if (!props.modelValue) return ''
  // Return as-is for native date input
  return props.modelValue
})

const handleInput = (event: Event) => {
  const target = event.target as HTMLInputElement
  emit('update:modelValue', target.value)
}

const handleChange = (event: Event) => {
  const target = event.target as HTMLInputElement
  const value = target.value
  
  // Validate date is not in the past if disablePast is true
  if (props.disablePast && value) {
    const selectedDate = new Date(value)
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    
    if (selectedDate < today) {
      // Reset to empty or today
      emit('update:modelValue', '')
      return
    }
  }
  
  // Validate date is not in the future if disableFuture is true
  if (props.disableFuture && value) {
    const selectedDate = new Date(value)
    const today = new Date()
    today.setHours(23, 59, 59, 999)
    
    if (selectedDate > today) {
      // Reset to empty or today
      emit('update:modelValue', '')
      return
    }
  }
  
  emit('update:modelValue', value)
}
</script>

<template>
  <div class="relative">
    <div class="relative">
      <!-- Calendar Icon -->
      <div class="absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none z-10">
        <Calendar class="w-4 h-4 text-[#475569]" />
      </div>
      
      <!-- Date Input -->
      <input
        :id="id"
        :name="name"
        :value="displayValue"
        type="date"
        :min="computedMin"
        :max="computedMax"
        :placeholder="placeholder"
        :disabled="disabled"
        :required="required"
        :class="[
          'w-full h-12 pl-10 pr-4',
          'border border-[#E2E8F0] rounded-lg',
          'bg-white text-[#0F172A]',
          'text-sm font-medium',
          'focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary',
          'disabled:bg-[#F8FAFC] disabled:text-[#94A3B8] disabled:cursor-not-allowed',
          'transition-colors duration-200',
          error ? 'border-red-500 focus:ring-red-500 focus:border-red-500' : '',
        ]"
        @input="handleInput"
        @change="handleChange"
      />
    </div>
    
    <!-- Error Message -->
    <p v-if="error" class="mt-1 text-xs text-red-600">
      {{ error }}
    </p>
    
    <!-- Helper Text -->
    <p v-if="!error && disablePast" class="mt-1 text-xs text-[#64748B]">
      {{ t('common.pastDatesNotAllowed', 'Past dates are not allowed') }}
    </p>
    <p v-if="!error && disableFuture" class="mt-1 text-xs text-[#64748B]">
      {{ t('common.futureDatesNotAllowed', 'Future dates are not allowed') }}
    </p>
  </div>
</template>
