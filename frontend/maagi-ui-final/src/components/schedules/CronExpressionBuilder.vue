<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useTranslation } from 'i18next-vue'

interface Props {
  modelValue: string
}

interface Emits {
  (e: 'update:modelValue', value: string): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useTranslation()

// Frequency options (like Google Calendar)
const frequency = ref<'daily' | 'weekly' | 'monthly' | 'yearly'>('daily')

// Time selection
const selectedHour = ref<number>(9)
const selectedMinute = ref<number>(0)
const amPm = ref<'AM' | 'PM'>('AM')

// Weekly options
const selectedWeekdays = ref<number[]>([1]) // Monday by default

// Monthly options
const monthlyDay = ref<number>(1) // 1st of month
const monthlyType = ref<'dayOfMonth' | 'dayOfWeek'>('dayOfMonth')
const monthlyWeekday = ref<number>(1) // Monday
const monthlyWeekPosition = ref<number>(1) // First week

// Yearly options
const yearlyMonth = ref<number>(1) // January
const yearlyDay = ref<number>(1) // 1st

// Weekday names
const weekdayNames = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
const weekdayShortNames = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']
const monthNames = [
  'January', 'February', 'March', 'April', 'May', 'June',
  'July', 'August', 'September', 'October', 'November', 'December'
]

// Week position names
const weekPositionNames = ['First', 'Second', 'Third', 'Fourth', 'Last']

// Convert 12-hour to 24-hour format
const get24Hour = (hour: number, amPm: 'AM' | 'PM'): number => {
  if (amPm === 'AM') {
    return hour === 12 ? 0 : hour
  } else {
    return hour === 12 ? 12 : hour + 12
  }
}

// Generate cron expression based on frequency
const generateCron = (): string => {
  const hour24 = get24Hour(selectedHour.value, amPm.value)
  const minute = selectedMinute.value

  switch (frequency.value) {
    case 'daily':
      return `${minute} ${hour24} * * *`

    case 'weekly':
      // If multiple weekdays selected, use comma-separated list
      const weekdays = selectedWeekdays.value.length > 0
        ? selectedWeekdays.value.join(',')
        : '*'
      return `${minute} ${hour24} * * ${weekdays}`

    case 'monthly':
      if (monthlyType.value === 'dayOfMonth') {
        return `${minute} ${hour24} ${monthlyDay.value} * *`
      } else {
        // First Monday, Second Tuesday, etc.
        // Format: minute hour * month weekday
        // For "first Monday": 0 9 * * 1 (weekday 1 = Monday)
        return `${minute} ${hour24} * * ${monthlyWeekday.value}`
      }

    case 'yearly':
      return `${minute} ${hour24} ${yearlyDay.value} ${yearlyMonth.value} *`

    default:
      return `${minute} ${hour24} * * *`
  }
}

// Get human-readable description
const getDescription = (): string => {
  const timeStr = `${selectedHour.value}:${selectedMinute.value.toString().padStart(2, '0')} ${amPm.value}`

  switch (frequency.value) {
    case 'daily':
      return `Runs daily at ${timeStr}`

    case 'weekly':
      if (selectedWeekdays.value.length === 0) {
        return `Runs weekly at ${timeStr}`
      } else if (selectedWeekdays.value.length === 1) {
        const dayIndex = selectedWeekdays.value[0]
        if (dayIndex !== undefined && dayIndex >= 0 && dayIndex < weekdayNames.length) {
          const dayName = weekdayNames[dayIndex]
          return `Runs every ${dayName} at ${timeStr}`
        }
        return `Runs weekly at ${timeStr}`
      } else {
        const dayNames = selectedWeekdays.value.map(d => weekdayShortNames[d]).join(', ')
        return `Runs every ${dayNames} at ${timeStr}`
      }

    case 'monthly':
      if (monthlyType.value === 'dayOfMonth') {
        const suffix = getDaySuffix(monthlyDay.value)
        return `Runs monthly on the ${monthlyDay.value}${suffix} at ${timeStr}`
      } else {
        const weekdayIndex = monthlyWeekday.value
        if (weekdayIndex !== undefined && weekdayIndex >= 0 && weekdayIndex < weekdayNames.length) {
          const dayName = weekdayNames[weekdayIndex]
          const positionName = weekPositionNames[monthlyWeekPosition.value - 1] || 'First'
          return `Runs monthly on the ${positionName} ${dayName} at ${timeStr}`
        }
        return `Runs monthly at ${timeStr}`
      }

    case 'yearly':
      const monthName = monthNames[yearlyMonth.value - 1]
      const suffix = getDaySuffix(yearlyDay.value)
      return `Runs yearly on ${monthName} ${yearlyDay.value}${suffix} at ${timeStr}`

    default:
      return `Runs at ${timeStr}`
  }
}

// Get day suffix (1st, 2nd, 3rd, etc.)
const getDaySuffix = (day: number): string => {
  if (day >= 11 && day <= 13) return 'th'
  const lastDigit = day % 10
  if (lastDigit === 1) return 'st'
  if (lastDigit === 2) return 'nd'
  if (lastDigit === 3) return 'rd'
  return 'th'
}

// Toggle weekday selection
const toggleWeekday = (day: number) => {
  const index = selectedWeekdays.value.indexOf(day)
  if (index > -1) {
    selectedWeekdays.value.splice(index, 1)
  } else {
    selectedWeekdays.value.push(day)
    selectedWeekdays.value.sort()
  }
  updateCronExpression()
}

// Update cron expression
const updateCronExpression = () => {
  const cron = generateCron()
  emit('update:modelValue', cron)
}

// Watch for changes
watch([frequency, selectedHour, selectedMinute, amPm, selectedWeekdays, monthlyDay, monthlyType, monthlyWeekday, monthlyWeekPosition, yearlyMonth, yearlyDay], () => {
  updateCronExpression()
})

// Parse existing cron expression
const parseCron = (cron: string) => {
  if (!cron || cron.trim() === '') return

  const parts = cron.trim().split(/\s+/)
  if (parts.length !== 5) return

  const [min, hour, day, month, weekday] = parts

  // Validate all parts exist
  if (!min || !hour || !day || !month || !weekday) {
    return
  }

  // Convert 24-hour to 12-hour
  const hour24 = parseInt(hour)
  if (!isNaN(hour24)) {
    if (hour24 === 0) {
      selectedHour.value = 12
      amPm.value = 'AM'
    } else if (hour24 < 12) {
      selectedHour.value = hour24
      amPm.value = 'AM'
    } else if (hour24 === 12) {
      selectedHour.value = 12
      amPm.value = 'PM'
    } else {
      selectedHour.value = hour24 - 12
      amPm.value = 'PM'
    }
  }

  const minute = parseInt(min)
  if (!isNaN(minute)) {
    selectedMinute.value = minute
  }

  // Determine frequency
  if (day === '*' && month === '*' && weekday === '*') {
    frequency.value = 'daily'
  } else if (day === '*' && month === '*' && weekday !== '*') {
    frequency.value = 'weekly'
    if (weekday.includes(',')) {
      selectedWeekdays.value = weekday.split(',').map(w => parseInt(w)).filter(w => !isNaN(w))
    } else {
      selectedWeekdays.value = [parseInt(weekday)].filter(w => !isNaN(w))
    }
  } else if (day !== '*' && month === '*' && weekday === '*') {
    frequency.value = 'monthly'
    monthlyType.value = 'dayOfMonth'
    monthlyDay.value = parseInt(day) || 1
  } else if (day !== '*' && month !== '*' && weekday === '*') {
    frequency.value = 'yearly'
    yearlyMonth.value = parseInt(month) || 1
    yearlyDay.value = parseInt(day) || 1
  }
}

// Initialize from modelValue
watch(() => props.modelValue, (newValue) => {
  if (newValue) {
    parseCron(newValue)
  }
}, { immediate: true })
</script>

<template>
  <div class="space-y-4">
    <!-- Frequency Selection (Like Google Calendar) -->
    <div>
      <label class="block text-sm font-medium text-zinc-700 mb-2">
        {{ t('schedules.cronBuilder.repeat', 'Repeat') }}
      </label>
      <div class="grid grid-cols-2 md:grid-cols-4 gap-2">
        <button
          type="button"
          @click="frequency = 'daily'"
          :class="[
            'px-4 py-2 text-sm font-medium rounded-lg border transition-colors',
            frequency === 'daily'
              ? 'border-primary bg-primary-50 text-primary-900'
              : 'border-zinc-200 bg-white hover:border-primary-300 hover:bg-primary-50 text-zinc-700'
          ]"
        >
          {{ t('schedules.cronBuilder.daily', 'Daily') }}
        </button>
        <button
          type="button"
          @click="frequency = 'weekly'"
          :class="[
            'px-4 py-2 text-sm font-medium rounded-lg border transition-colors',
            frequency === 'weekly'
              ? 'border-primary bg-primary-50 text-primary-900'
              : 'border-zinc-200 bg-white hover:border-primary-300 hover:bg-primary-50 text-zinc-700'
          ]"
        >
          {{ t('schedules.cronBuilder.weekly', 'Weekly') }}
        </button>
        <button
          type="button"
          @click="frequency = 'monthly'"
          :class="[
            'px-4 py-2 text-sm font-medium rounded-lg border transition-colors',
            frequency === 'monthly'
              ? 'border-primary bg-primary-50 text-primary-900'
              : 'border-zinc-200 bg-white hover:border-primary-300 hover:bg-primary-50 text-zinc-700'
          ]"
        >
          {{ t('schedules.cronBuilder.monthly', 'Monthly') }}
        </button>
        <button
          type="button"
          @click="frequency = 'yearly'"
          :class="[
            'px-4 py-2 text-sm font-medium rounded-lg border transition-colors',
            frequency === 'yearly'
              ? 'border-primary bg-primary-50 text-primary-900'
              : 'border-zinc-200 bg-white hover:border-primary-300 hover:bg-primary-50 text-zinc-700'
          ]"
        >
          {{ t('schedules.cronBuilder.yearly', 'Yearly') }}
        </button>
      </div>
    </div>

    <!-- Time Selection -->
    <div>
      <label class="block text-sm font-medium text-zinc-700 mb-2">
        {{ t('schedules.cronBuilder.time', 'Time') }}
      </label>
      <div class="flex items-center gap-2">
        <select
          v-model.number="selectedHour"
          @change="updateCronExpression"
          class="px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-background text-foreground"
        >
          <option v-for="h in 12" :key="h" :value="h">{{ h }}</option>
        </select>
        <span class="text-zinc-500">:</span>
        <select
          v-model.number="selectedMinute"
          @change="updateCronExpression"
          class="px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-background text-foreground"
        >
          <option v-for="m in [0, 15, 30, 45]" :key="m" :value="m">{{ m.toString().padStart(2, '0') }}</option>
        </select>
        <select
          v-model="amPm"
          @change="updateCronExpression"
          class="px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-background text-foreground"
        >
          <option value="AM">AM</option>
          <option value="PM">PM</option>
        </select>
      </div>
    </div>

    <!-- Weekly Options -->
    <div v-if="frequency === 'weekly'">
      <label class="block text-sm font-medium text-zinc-700 mb-2">
        {{ t('schedules.cronBuilder.onDays', 'On days') }}
      </label>
      <div class="flex flex-wrap gap-2">
        <button
          v-for="(dayName, index) in weekdayShortNames"
          :key="index"
          type="button"
          @click="toggleWeekday(index)"
          :class="[
            'px-4 py-2 text-sm font-medium rounded-lg border transition-colors',
            selectedWeekdays.includes(index)
              ? 'border-primary bg-primary-600 text-white'
              : 'border-zinc-200 bg-white hover:border-primary-300 hover:bg-primary-50 text-zinc-700'
          ]"
        >
          {{ dayName }}
        </button>
      </div>
    </div>

    <!-- Monthly Options -->
    <div v-if="frequency === 'monthly'" class="space-y-3">
      <div>
        <label class="block text-sm font-medium text-zinc-700 mb-2">
          {{ t('schedules.cronBuilder.on', 'On') }}
        </label>
        <div class="flex gap-4">
          <label class="flex items-center">
            <input
              type="radio"
              v-model="monthlyType"
              value="dayOfMonth"
              @change="updateCronExpression"
              class="mr-2"
            />
            <span class="text-sm text-zinc-700">{{ t('schedules.cronBuilder.dayOfMonth', 'Day of month') }}</span>
          </label>
          <label class="flex items-center">
            <input
              type="radio"
              v-model="monthlyType"
              value="dayOfWeek"
              @change="updateCronExpression"
              class="mr-2"
            />
            <span class="text-sm text-zinc-700">{{ t('schedules.cronBuilder.dayOfWeek', 'Day of week') }}</span>
          </label>
        </div>
      </div>

      <div v-if="monthlyType === 'dayOfMonth'">
        <select
          v-model.number="monthlyDay"
          @change="updateCronExpression"
          class="w-full px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-background text-foreground"
        >
          <option v-for="d in 31" :key="d" :value="d">
            {{ d }}{{ getDaySuffix(d) }}
          </option>
        </select>
      </div>

      <div v-else class="grid grid-cols-2 gap-3">
        <select
          v-model.number="monthlyWeekPosition"
          @change="updateCronExpression"
          class="px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-background text-foreground"
        >
          <option v-for="(pos, index) in weekPositionNames" :key="index" :value="index + 1">
            {{ pos }}
          </option>
        </select>
        <select
          v-model.number="monthlyWeekday"
          @change="updateCronExpression"
          class="px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-background text-foreground"
        >
          <option v-for="(day, index) in weekdayNames" :key="index" :value="index">
            {{ day }}
          </option>
        </select>
      </div>
    </div>

    <!-- Yearly Options -->
    <div v-if="frequency === 'yearly'" class="grid grid-cols-2 gap-3">
      <div>
        <label class="block text-sm font-medium text-zinc-700 mb-2">
          {{ t('schedules.cronBuilder.month', 'Month') }}
        </label>
        <select
          v-model.number="yearlyMonth"
          @change="updateCronExpression"
          class="w-full px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-background text-foreground"
        >
          <option v-for="(month, index) in monthNames" :key="index" :value="index + 1">
            {{ month }}
          </option>
        </select>
      </div>
      <div>
        <label class="block text-sm font-medium text-zinc-700 mb-2">
          {{ t('schedules.cronBuilder.day', 'Day') }}
        </label>
        <select
          v-model.number="yearlyDay"
          @change="updateCronExpression"
          class="w-full px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-background text-foreground"
        >
          <option v-for="d in 31" :key="d" :value="d">
            {{ d }}{{ getDaySuffix(d) }}
          </option>
        </select>
      </div>
    </div>

    <!-- Schedule Description -->
    <div v-if="modelValue" class="p-3 bg-primary-50 border border-primary-200 rounded-lg">
      <p class="text-sm font-medium text-primary-900">
        {{ getDescription() }}
      </p>
    </div>
  </div>
</template>
