<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { Calendar, ChevronLeft, ChevronRight, X } from 'lucide-vue-next'
import { useTranslation } from 'i18next-vue'

interface Props {
  modelValue: string // YYYY-MM-DD or YYYY-MM-DDTHH:mm format
  min?: string
  max?: string
  placeholder?: string
  disabled?: boolean
  required?: boolean
  id?: string
  name?: string
  error?: string
  disablePast?: boolean
  disableFuture?: boolean
  disabledDates?: string[] // Array of YYYY-MM-DD dates to disable
  disabledDaysOfWeek?: number[] // 0=Sunday, 1=Monday, etc.
  size?: 'sm' | 'md' | 'lg'
  locale?: string // Override locale if needed
  format?: 'short' | 'medium' | 'long'
  allowInput?: boolean // Allow typing dates
  showTime?: boolean // Show time picker alongside date
}

const { t, i18next } = useTranslation()

const props = withDefaults(defineProps<Props>(), {
  placeholder: 'Select date',
  disabled: false,
  required: false,
  disablePast: false,
  disableFuture: false,
  size: 'md',
  format: 'short',
  allowInput: false,
  showTime: false,
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

// Translate placeholder when using default
const displayPlaceholder = computed(() =>
  props.placeholder === 'Select date'
    ? t('common.datePicker.selectDate', 'Select date')
    : props.placeholder,
)

// Refs
const isOpen = ref(false)
const wrapperRef = ref<HTMLDivElement | null>(null)
const inputRef = ref<HTMLInputElement | null>(null)
const popoverRef = ref<HTMLDivElement | null>(null)
const popoverStyle = ref<Record<string, string>>({})
const currentMonth = ref(new Date())
const selectedDate = ref<Date | null>(null)
const focusedDate = ref<Date | null>(null)
const showMonthPicker = ref(false)
const showYearPicker = ref(false)
const yearListRef = ref<HTMLDivElement | null>(null)
const inputValue = ref('')

// Time state (HH:mm) — only relevant when showTime is true
const timeValue = ref('00:00')

// Initialize time from modelValue if it contains T
if (props.showTime && props.modelValue?.includes('T')) {
  timeValue.value = props.modelValue.slice(11, 16) || '00:00'
}

/** Build the full emitted value: YYYY-MM-DD or YYYY-MM-DDTHH:mm */
function buildEmitValue(date: Date): string {
  const iso = formatDateToISO(date)
  return props.showTime ? `${iso}T${timeValue.value}` : iso
}

function onTimeChange(newTime: string) {
  timeValue.value = newTime
  if (selectedDate.value) {
    emit('update:modelValue', buildEmitValue(selectedDate.value))
  }
}

// Size variants
const sizeClasses = computed(() => {
  const sizes = {
    sm: 'h-9 text-xs',
    md: 'h-12 text-sm',
    lg: 'h-14 text-base',
  }
  return sizes[props.size]
})

// Date utilities
const parseDate = (dateStr: string): Date | null => {
  if (!dateStr) return null
  const date = new Date(dateStr + 'T00:00:00')
  return isNaN(date.getTime()) ? null : date
}

const formatDateToISO = (date: Date): string => {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

const isSameDay = (date1: Date, date2: Date): boolean => {
  return (
    date1.getDate() === date2.getDate() &&
    date1.getMonth() === date2.getMonth() &&
    date1.getFullYear() === date2.getFullYear()
  )
}

const normalizeDate = (date: Date): Date => {
  const normalized = new Date(date)
  normalized.setHours(0, 0, 0, 0)
  return normalized
}

// Initialize selected date from modelValue
watch(() => props.modelValue, (value) => {
  const dateStr = value?.includes('T') ? value.slice(0, 10) : value
  selectedDate.value = parseDate(dateStr)
  if (selectedDate.value) {
    currentMonth.value = new Date(selectedDate.value.getFullYear(), selectedDate.value.getMonth(), 1)
  }
  // Sync time value when showTime
  if (props.showTime && value?.includes('T')) {
    timeValue.value = value.slice(11, 16) || '00:00'
  }
}, { immediate: true })

// Compute minimum date
const minDate = computed(() => {
  if (props.min) {
    const parsed = parseDate(props.min)
    if (parsed) return normalizeDate(parsed)
  }
  if (props.disablePast) return normalizeDate(new Date())
  return null
})

// Compute maximum date
const maxDate = computed(() => {
  if (props.max) {
    const parsed = parseDate(props.max)
    if (parsed) {
      parsed.setHours(23, 59, 59, 999)
      return parsed
    }
  }
  if (props.disableFuture) {
    const today = new Date()
    today.setHours(23, 59, 59, 999)
    return today
  }
  return null
})

// Get current locale from i18next or use prop override
const currentLocale = computed(() => {
  if (props.locale) return props.locale
  
  // Map i18next locale to Intl locale format
  const i18nLocale = i18next.language || 'en'
  const langCode = i18nLocale.split('-')[0] || 'en'
  
  // Map to proper Intl locale codes
  if (langCode === 'fr') {
    return 'fr-FR' // French locale
  }
  return 'en-GB' // Default to British English
})

// Format date for display
const formatDate = (date: Date): string => {
  const formats = {
    short: { day: '2-digit', month: '2-digit', year: 'numeric' },
    medium: { day: '2-digit', month: 'short', year: 'numeric' },
    long: { day: '2-digit', month: 'long', year: 'numeric' },
  }
  return date.toLocaleDateString(currentLocale.value, formats[props.format] as Intl.DateTimeFormatOptions)
}

const displayValue = computed(() => {
  if (!props.modelValue) return ''
  const dateStr = props.modelValue.includes('T') ? props.modelValue.slice(0, 10) : props.modelValue
  const date = parseDate(dateStr)
  if (!date) return ''
  const formatted = formatDate(date)
  return props.showTime ? `${formatted}, ${timeValue.value}` : formatted
})

// Parse input value when user types
const handleInputChange = (event: Event) => {
  if (!props.allowInput) return

  const target = event.target as HTMLInputElement
  inputValue.value = target.value

  // Try to parse common formats
  const date = parseInputDate(target.value)
  if (date && !isDateDisabled(date)) {
    selectDate(date)
  }
}

const parseInputDate = (value: string): Date | null => {
  // Try various formats: DD/MM/YYYY, DD-MM-YYYY, YYYY-MM-DD
  const patterns = [
    /^(\d{2})[\/\-](\d{2})[\/\-](\d{4})$/, // DD/MM/YYYY or DD-MM-YYYY
    /^(\d{4})[\/\-](\d{2})[\/\-](\d{2})$/, // YYYY-MM-DD or YYYY/MM/DD
  ]

  for (const pattern of patterns) {
    const match = value.match(pattern)
    if (match) {
      let day, month, year
      if (pattern === patterns[0]) {
        [, day, month, year] = match
      } else {
        [, year, month, day] = match
      }

      const date = new Date(Number(year), Number(month) - 1, Number(day))
      if (!isNaN(date.getTime())) {
        return date
      }
    }
  }

  return null
}

// Get calendar days for current month
const calendarDays = computed(() => {
  const year = currentMonth.value.getFullYear()
  const month = currentMonth.value.getMonth()

  const firstDay = new Date(year, month, 1)
  let firstDayOfWeek = firstDay.getDay() - 1
  if (firstDayOfWeek < 0) firstDayOfWeek = 6

  const lastDay = new Date(year, month + 1, 0)
  const daysInMonth = lastDay.getDate()

  const prevMonth = new Date(year, month, 0)
  const daysInPrevMonth = prevMonth.getDate()

  const days: Array<{
    date: Date
    isCurrentMonth: boolean
    isDisabled: boolean
    isSelected: boolean
    isToday: boolean
    isFocused: boolean
  }> = []

  // Previous month days
  for (let i = firstDayOfWeek - 1; i >= 0; i--) {
    const date = new Date(year, month - 1, daysInPrevMonth - i)
    days.push({
      date,
      isCurrentMonth: false,
      isDisabled: isDateDisabled(date),
      isSelected: isDateSelected(date),
      isToday: isToday(date),
      isFocused: isFocusedDate(date),
    })
  }

  // Current month days
  for (let day = 1; day <= daysInMonth; day++) {
    const date = new Date(year, month, day)
    days.push({
      date,
      isCurrentMonth: true,
      isDisabled: isDateDisabled(date),
      isSelected: isDateSelected(date),
      isToday: isToday(date),
      isFocused: isFocusedDate(date),
    })
  }

  // Next month days
  const remainingDays = 42 - days.length
  for (let day = 1; day <= remainingDays; day++) {
    const date = new Date(year, month + 1, day)
    days.push({
      date,
      isCurrentMonth: false,
      isDisabled: isDateDisabled(date),
      isSelected: isDateSelected(date),
      isToday: isToday(date),
      isFocused: isFocusedDate(date),
    })
  }

  return days
})

const isDateDisabled = (date: Date): boolean => {
  const normalized = normalizeDate(date)

  if (minDate.value && normalized < minDate.value) return true
  if (maxDate.value && normalized > maxDate.value) return true

  // Check disabled dates
  if (props.disabledDates?.includes(formatDateToISO(date))) return true

  // Check disabled days of week
  if (props.disabledDaysOfWeek?.includes(date.getDay())) return true

  return false
}

const isDateSelected = (date: Date): boolean => {
  return selectedDate.value ? isSameDay(date, selectedDate.value) : false
}

const isToday = (date: Date): boolean => {
  return isSameDay(date, new Date())
}

const isFocusedDate = (date: Date): boolean => {
  return focusedDate.value ? isSameDay(date, focusedDate.value) : false
}

const selectDate = (date: Date) => {
  if (isDateDisabled(date)) return

  selectedDate.value = date
  focusedDate.value = date
  emit('update:modelValue', buildEmitValue(date))
  // Keep popover open when showTime so user can also pick time; close otherwise
  if (!props.showTime) isOpen.value = false
}

const goToPreviousMonth = () => {
  currentMonth.value = new Date(currentMonth.value.getFullYear(), currentMonth.value.getMonth() - 1, 1)
}

const goToNextMonth = () => {
  currentMonth.value = new Date(currentMonth.value.getFullYear(), currentMonth.value.getMonth() + 1, 1)
}

const goToToday = () => {
  const today = new Date()
  currentMonth.value = new Date(today.getFullYear(), today.getMonth(), 1)
  focusedDate.value = today
  if (!isDateDisabled(today)) {
    selectDate(today)
  }
}

const clearDate = () => {
  selectedDate.value = null
  focusedDate.value = null
  emit('update:modelValue', '')
  isOpen.value = false
}

const updatePopoverPosition = () => {
  if (!wrapperRef.value) return
  const rect = wrapperRef.value.getBoundingClientRect()
  const popoverWidth = 320
  const popoverHeight = 380
  const spaceBelow = window.innerHeight - rect.bottom
  const spaceAbove = rect.top
  const openAbove = spaceBelow < popoverHeight && spaceAbove > popoverHeight

  // Constrain left so popover doesn't overflow right edge
  let left = rect.left
  if (left + popoverWidth > window.innerWidth - 8) {
    left = window.innerWidth - popoverWidth - 8
  }
  if (left < 8) left = 8

  // Constrain top so popover stays within viewport
  let top = openAbove ? rect.top - popoverHeight - 4 : rect.bottom + 4
  if (top + popoverHeight > window.innerHeight - 8) {
    top = window.innerHeight - popoverHeight - 8
  }
  if (top < 8) top = 8

  popoverStyle.value = {
    left: `${left}px`,
    top: `${top}px`,
    width: `${popoverWidth}px`,
  }
}

const openPicker = async () => {
  if (props.disabled) return
  updatePopoverPosition()
  isOpen.value = true
  showMonthPicker.value = false
  showYearPicker.value = false

  // Set initial focus date
  if (!focusedDate.value) {
    focusedDate.value = selectedDate.value || new Date()
  }

  await nextTick()
  // Focus the first enabled date button
  const firstEnabledButton = popoverRef.value?.querySelector('button[data-date]:not([disabled])')
  if (firstEnabledButton) {
    (firstEnabledButton as HTMLElement).focus()
  }
}

// Month picker
const months = computed(() => {
  return Array.from({ length: 12 }, (_, i) => {
    const date = new Date(currentMonth.value.getFullYear(), i, 1)
    return {
      index: i,
      name: date.toLocaleDateString(props.locale, { month: 'short' }),
      isDisabled: isMonthDisabled(i),
    }
  })
})

const isMonthDisabled = (monthIndex: number): boolean => {
  const year = currentMonth.value.getFullYear()
  const firstDay = new Date(year, monthIndex, 1)
  const lastDay = new Date(year, monthIndex + 1, 0)

  if (minDate.value && lastDay < minDate.value) return true
  if (maxDate.value && firstDay > maxDate.value) return true

  return false
}

const selectMonth = (monthIndex: number) => {
  if (isMonthDisabled(monthIndex)) return
  currentMonth.value = new Date(currentMonth.value.getFullYear(), monthIndex, 1)
  showMonthPicker.value = false
}

// Year picker: wide scrollable range so users can scroll to any year (no need to jump 16 at a time)
const YEAR_RANGE_PAST = 100
const YEAR_RANGE_FUTURE = 20

const years = computed(() => {
  const currentYear = currentMonth.value.getFullYear()
  const startYear = minDate.value ? minDate.value.getFullYear() : currentYear - YEAR_RANGE_PAST
  const endYear = maxDate.value ? maxDate.value.getFullYear() : currentYear + YEAR_RANGE_FUTURE
  const length = Math.max(1, endYear - startYear + 1)

  return Array.from({ length }, (_, i) => {
    const year = startYear + i
    return {
      year,
      isDisabled: isYearDisabled(year),
    }
  })
})

const isYearDisabled = (year: number): boolean => {
  const firstDay = new Date(year, 0, 1)
  const lastDay = new Date(year, 11, 31)

  if (minDate.value && lastDay < minDate.value) return true
  if (maxDate.value && firstDay > maxDate.value) return true

  return false
}

const selectYear = (year: number) => {
  if (isYearDisabled(year)) return
  currentMonth.value = new Date(year, currentMonth.value.getMonth(), 1)
  showYearPicker.value = false
}

// Scroll the current/selected year into view when year picker opens
watch(showYearPicker, (visible) => {
  if (!visible) return
  nextTick(() => {
    const container = yearListRef.value
    const targetYear = currentMonth.value.getFullYear()
    const button = container?.querySelector(`button[data-year="${targetYear}"]`)
    if (button) {
      ;(button as HTMLElement).scrollIntoView({ block: 'nearest', behavior: 'auto' })
    }
  })
})

// In year picker, header chevrons scroll the list by one page (no more 16-year jump)
const scrollYearList = (direction: 'up' | 'down') => {
  const container = yearListRef.value
  if (!container) return
  const page = 80
  container.scrollBy({ top: direction === 'up' ? -page : page, behavior: 'smooth' })
}

// Month picker: shift year to show previous/next year's months
const goToPreviousYearRange = () => {
  currentMonth.value = new Date(currentMonth.value.getFullYear() - 1, currentMonth.value.getMonth(), 1)
}

const goToNextYearRange = () => {
  currentMonth.value = new Date(currentMonth.value.getFullYear() + 1, currentMonth.value.getMonth(), 1)
}

// Keyboard navigation
const handleKeyDown = (event: KeyboardEvent) => {
  if (!isOpen.value || showMonthPicker.value || showYearPicker.value) return

  const currentFocus = focusedDate.value || selectedDate.value || new Date()
  let newFocus: Date | null = null

  switch (event.key) {
    case 'ArrowLeft':
      event.preventDefault()
      newFocus = new Date(currentFocus.getFullYear(), currentFocus.getMonth(), currentFocus.getDate() - 1)
      break
    case 'ArrowRight':
      event.preventDefault()
      newFocus = new Date(currentFocus.getFullYear(), currentFocus.getMonth(), currentFocus.getDate() + 1)
      break
    case 'ArrowUp':
      event.preventDefault()
      newFocus = new Date(currentFocus.getFullYear(), currentFocus.getMonth(), currentFocus.getDate() - 7)
      break
    case 'ArrowDown':
      event.preventDefault()
      newFocus = new Date(currentFocus.getFullYear(), currentFocus.getMonth(), currentFocus.getDate() + 7)
      break
    case 'Home':
      event.preventDefault()
      newFocus = new Date(currentFocus.getFullYear(), currentFocus.getMonth(), 1)
      break
    case 'End':
      event.preventDefault()
      newFocus = new Date(currentFocus.getFullYear(), currentFocus.getMonth() + 1, 0)
      break
    case 'PageUp':
      event.preventDefault()
      newFocus = event.shiftKey
        ? new Date(currentFocus.getFullYear() - 1, currentFocus.getMonth(), currentFocus.getDate())
        : new Date(currentFocus.getFullYear(), currentFocus.getMonth() - 1, currentFocus.getDate())
      break
    case 'PageDown':
      event.preventDefault()
      newFocus = event.shiftKey
        ? new Date(currentFocus.getFullYear() + 1, currentFocus.getMonth(), currentFocus.getDate())
        : new Date(currentFocus.getFullYear(), currentFocus.getMonth() + 1, currentFocus.getDate())
      break
    case 'Enter':
    case ' ':
      event.preventDefault()
      if (!isDateDisabled(currentFocus)) {
        selectDate(currentFocus)
      }
      return
    case 'Escape':
      event.preventDefault()
      isOpen.value = false
      inputRef.value?.focus()
      return
  }

  if (newFocus) {
    // Update focused date and month if needed
    if (newFocus.getMonth() !== currentMonth.value.getMonth() ||
        newFocus.getFullYear() !== currentMonth.value.getFullYear()) {
      currentMonth.value = new Date(newFocus.getFullYear(), newFocus.getMonth(), 1)
    }
    focusedDate.value = newFocus

    // Focus the button for this date
    nextTick(() => {
      const dateStr = formatDateToISO(newFocus!)
      const button = popoverRef.value?.querySelector(`button[data-date="${dateStr}"]`)
      if (button) {
        (button as HTMLElement).focus()
      }
    })
  }
}

// Close popover when clicking outside
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as Node
  const inPopover = popoverRef.value?.contains(target)
  const inWrapper = wrapperRef.value?.contains(target)
  if (!inPopover && !inWrapper) {
    isOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  document.addEventListener('keydown', handleKeyDown)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
  document.removeEventListener('keydown', handleKeyDown)
})

// Week day labels - localized
const weekDays = computed(() => {
  // Get localized day names (Monday to Sunday)
  const dayNames: string[] = []
  const date = new Date(2024, 0, 1) // January 1, 2024 is a Monday
  
  for (let i = 0; i < 7; i++) {
    const dayDate = new Date(date)
    dayDate.setDate(date.getDate() + i)
    // Get first letter of day name in current locale
    const dayName = dayDate.toLocaleDateString(currentLocale.value, { weekday: 'short' })
    dayNames.push(dayName.charAt(0).toUpperCase())
  }
  
  return dayNames
})
</script>

<template>
  <div ref="wrapperRef" class="relative">
    <div class="relative pl-10">
      <!-- Calendar Icon -->
      <div class="absolute left-3 top-1/2 pr-6 -translate-y-1/2 pointer-events-none z-10">
        <Calendar :class="['text-[#475569]', size === 'sm' ? 'w-3.5 h-3.5' : size === 'lg' ? 'w-5 h-5' : 'w-4 h-4']" />
      </div>

      <!-- Date Input -->
      <input
        :id="id"
        :name="name"
        :value="displayValue"
        type="text"
        :placeholder="displayPlaceholder"
        :aria-label="displayPlaceholder"
        :disabled="disabled"
        :required="required"
        :readonly="!allowInput"
        @click="!allowInput && openPicker()"
        @input="handleInputChange"
        @focus="allowInput && openPicker()"
        ref="inputRef"
        :aria-expanded="isOpen"
        :aria-haspopup="true"
        role="combobox"
        :class="[
          'w-full pl-10 pr-10',
          sizeClasses,
          allowInput ? 'cursor-text' : 'cursor-pointer',
          'border border-[#E2E8F0] rounded-lg',
          'bg-white text-[#0F172A]',
          'font-medium',
          'focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary',
          'disabled:bg-[#F8FAFC] disabled:text-[#94A3B8] disabled:cursor-not-allowed',
          'transition-all duration-200',
          error ? 'border-red-500 focus:ring-red-500 focus:border-red-500' : '',
          isOpen ? 'border-primary ring-2 ring-primary' : '',
        ]"
      />

      <!-- Clear Button -->
      <button
        v-if="modelValue && !disabled"
        type="button"
        @click.stop="clearDate"
        class="absolute right-3 top-1/2 -translate-y-1/2 p-1 rounded hover:bg-[#F8FAFC] transition-colors"
        aria-label="Clear date"
      >
        <X :class="['text-[#475569]', size === 'sm' ? 'w-3 h-3' : size === 'lg' ? 'w-4 h-4' : 'w-3.5 h-3.5']" />
      </button>
    </div>

    <!-- Date Picker Popover (teleported to body to escape overflow:hidden ancestors) -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition ease-out duration-200"
        enter-from-class="opacity-0 scale-95 -translate-y-2"
        enter-to-class="opacity-100 scale-100 translate-y-0"
        leave-active-class="transition ease-in duration-150"
        leave-from-class="opacity-100 scale-100 translate-y-0"
        leave-to-class="opacity-0 scale-95 -translate-y-2"
      >
        <div
          v-if="isOpen && !disabled"
          ref="popoverRef"
          role="dialog"
          aria-label="Date picker"
          class="fixed z-[9999] w-[320px] bg-white rounded-lg border border-[#E2E8F0] shadow-[0px_20px_25px_-5px_rgba(0,0,0,0.1),0px_10px_10px_-5px_rgba(0,0,0,0.04)]"
          :style="popoverStyle"
        >
        <!-- Calendar Header -->
        <div class="flex items-center justify-between p-4 border-b border-[#E2E8F0]">
          <button
            type="button"
            @click="showYearPicker ? scrollYearList('up') : showMonthPicker ? goToPreviousYearRange() : goToPreviousMonth()"
            class="p-1.5 rounded-lg hover:bg-[#F8FAFC] transition-colors focus:outline-none focus:ring-2 focus:ring-primary"
            :aria-label="showYearPicker ? 'Scroll years up' : showMonthPicker ? 'Previous years' : 'Previous month'"
          >
            <ChevronLeft class="w-4 h-4 text-[#475569]" />
          </button>

          <div class="flex items-center gap-2">
            <button
              type="button"
              @click="showMonthPicker = !showMonthPicker; showYearPicker = false"
              class="px-3 py-1.5 text-sm font-semibold text-[#0F172A] rounded-lg hover:bg-[#F8FAFC] transition-colors focus:outline-none focus:ring-2 focus:ring-primary"
              :aria-label="`Select month, current month is ${currentMonth.toLocaleDateString(currentLocale, { month: 'long' })}`"
            >
              {{ currentMonth.toLocaleDateString(currentLocale, { month: 'long' }) }}
            </button>
            <button
              type="button"
              @click="showYearPicker = !showYearPicker; showMonthPicker = false"
              class="px-3 py-1.5 text-sm font-semibold text-[#0F172A] rounded-lg hover:bg-[#F8FAFC] transition-colors focus:outline-none focus:ring-2 focus:ring-primary"
              :aria-label="`Select year, current year is ${currentMonth.getFullYear()}`"
            >
              {{ currentMonth.getFullYear() }}
            </button>
          </div>

          <button
            type="button"
            @click="showYearPicker ? scrollYearList('down') : showMonthPicker ? goToNextYearRange() : goToNextMonth()"
            class="p-1.5 rounded-lg hover:bg-[#F8FAFC] transition-colors focus:outline-none focus:ring-2 focus:ring-primary"
            :aria-label="showYearPicker ? 'Scroll years down' : showMonthPicker ? 'Next year' : 'Next month'"
          >
            <ChevronRight class="w-4 h-4 text-[#475569]" />
          </button>
        </div>

        <!-- Month Picker -->
        <div v-if="showMonthPicker" class="grid grid-cols-3 gap-2 p-4">
          <button
            v-for="month in months"
            :key="month.index"
            type="button"
            @click="selectMonth(month.index)"
            :disabled="month.isDisabled"
            :class="[
              'py-2 rounded-lg text-sm font-medium transition-colors',
              'focus:outline-none focus:ring-2 focus:ring-primary',
              month.isDisabled
                ? 'cursor-not-allowed opacity-40'
                : 'cursor-pointer hover:bg-[#F0F5F4]',
              month.index === currentMonth.getMonth()
                ? 'bg-primary text-white hover:bg-primary-700'
                : 'text-[#0F172A]',
            ]"
          >
            {{ month.name }}
          </button>
        </div>

        <!-- Year Picker: scrollable list so any year is reachable by scrolling -->
        <div
          v-else-if="showYearPicker"
          ref="yearListRef"
          class="grid grid-cols-4 gap-2 p-4 max-h-[280px] overflow-y-auto overflow-x-hidden overscroll-contain"
        >
          <button
            v-for="yearObj in years"
            :key="yearObj.year"
            type="button"
            :data-year="yearObj.year"
            @click="selectYear(yearObj.year)"
            :disabled="yearObj.isDisabled"
            :class="[
              'py-2 rounded-lg text-sm font-medium transition-colors',
              'focus:outline-none focus:ring-2 focus:ring-primary',
              yearObj.isDisabled
                ? 'cursor-not-allowed opacity-40'
                : 'cursor-pointer hover:bg-[#F0F5F4]',
              yearObj.year === currentMonth.getFullYear()
                ? 'bg-primary text-white hover:bg-primary-700'
                : 'text-[#0F172A]',
            ]"
          >
            {{ yearObj.year }}
          </button>
        </div>

        <!-- Calendar View -->
        <div v-else>
          <!-- Week Day Headers -->
          <div class="grid grid-cols-7 gap-1 px-3 pt-3">
            <div
              v-for="(day, index) in weekDays"
              :key="index"
              class="text-center text-[11px] font-bold text-[#475569] uppercase tracking-[0.05em] py-2"
              role="columnheader"
            >
              {{ day }}
            </div>
          </div>

          <!-- Calendar Grid -->
          <div class="grid grid-cols-7 gap-1 p-3" role="grid">
            <button
              v-for="(day, index) in calendarDays"
              :key="index"
              type="button"
              @click="selectDate(day.date)"
              :disabled="day.isDisabled"
              :data-date="formatDateToISO(day.date)"
              :aria-label="formatDate(day.date)"
              :aria-selected="day.isSelected"
              :tabindex="day.isFocused ? 0 : -1"
              role="gridcell"
              :class="[
                'h-9 rounded text-sm font-medium transition-all duration-200',
                'focus:outline-none focus:ring-2 focus:ring-primary focus:z-10',
                day.isCurrentMonth ? 'text-[#0F172A]' : 'text-[#94A3B8]',
                day.isDisabled
                  ? 'cursor-not-allowed opacity-40'
                  : 'cursor-pointer hover:bg-[#F0F5F4] hover:scale-105',
                day.isSelected
                  ? 'bg-primary text-white hover:bg-primary-700 shadow-md scale-105'
                  : '',
                day.isToday && !day.isSelected
                  ? 'bg-[#F0F5F4] text-primary font-bold ring-2 ring-primary ring-inset'
                  : '',
              ]"
            >
              {{ day.date.getDate() }}
            </button>
          </div>
        </div>

        <!-- Time Picker (when showTime) -->
        <div v-if="showTime" class="flex items-center gap-3 px-4 py-3 border-t border-zinc-200 bg-zinc-50/50">
          <label class="text-xs font-medium text-zinc-500">{{ t('common.datePicker.time', 'Time') }}</label>
          <input
            :value="timeValue"
            type="time"
            class="flex-1 h-9 px-3 rounded-lg border border-zinc-200 bg-white text-sm text-zinc-900 focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
            @input="onTimeChange(($event.target as HTMLInputElement).value)"
          />
          <button
            type="button"
            class="text-xs text-primary font-medium hover:text-primary-700"
            @click="onTimeChange(new Date().toTimeString().slice(0, 5))"
          >
            {{ t('common.datePicker.now', 'Now') }}
          </button>
        </div>

        <!-- Footer Actions -->
        <div class="flex items-center justify-between p-3 border-t border-zinc-200">
          <button
            type="button"
            @click="clearDate"
            class="px-3 py-1.5 text-sm font-medium text-zinc-500 hover:text-zinc-900 rounded-lg hover:bg-zinc-50 transition-colors focus:outline-none focus:ring-2 focus:ring-primary"
            :aria-label="t('common.clear', 'Clear')"
          >
            {{ t('common.clear', 'Clear') }}
          </button>
          <div class="flex items-center gap-2">
            <button
              type="button"
              @click="goToToday"
              :disabled="!!(minDate && new Date() < minDate)"
              class="px-3 py-1.5 text-sm font-medium text-primary hover:text-primary-700 rounded-lg hover:bg-zinc-50 transition-colors disabled:opacity-50 disabled:cursor-not-allowed focus:outline-none focus:ring-2 focus:ring-primary"
              :aria-label="t('common.today', 'Today')"
            >
              {{ t('common.today', 'Today') }}
            </button>
            <button
              v-if="showTime"
              type="button"
              @click="isOpen = false"
              class="px-4 py-1.5 text-sm font-medium text-white bg-primary rounded-lg hover:bg-primary-700 transition-colors focus:outline-none focus:ring-2 focus:ring-primary"
            >
              {{ t('common.buttons.done', 'Done') }}
            </button>
          </div>
        </div>
      </div>
      </Transition>
    </Teleport>

    <!-- Error Message -->
    <p v-if="error" class="mt-1.5 text-xs text-red-600" role="alert">
      {{ error }}
    </p>

    <!-- Helper Text -->
    <p v-else-if="disablePast || disableFuture" class="mt-1.5 text-xs text-[#64748B]">
      <span v-if="disablePast">{{ t('common.pastDatesNotAllowed', 'Past dates are not allowed') }}</span>
      <span v-else-if="disableFuture">{{ t('common.futureDatesNotAllowed', 'Future dates are not allowed') }}</span>
    </p>
  </div>
</template>
