<template>
  <div class="space-y-4">
    <!-- Section Header -->
    <div class="flex items-center justify-between">
      <label class="block text-sm font-medium text-gray-700">
        {{ t('schedules.form.cron.title') }} <span class="text-red-500">*</span>
      </label>
      <button
        type="button"
        @click="toggleMode"
        class="text-sm text-blue-600 hover:text-blue-700 font-medium transition-colors"
      >
        {{ useCustomCron ? t('schedules.form.cron.usePreset') : t('schedules.form.cron.useCustom') }}
      </button>
    </div>

    <!-- Preset Mode -->
    <div v-if="!useCustomCron" class="space-y-3">
      <div class="grid grid-cols-2 gap-3">
        <button
          v-for="preset in CRON_PRESETS"
          :key="preset.value"
          type="button"
          @click="handlePresetSelect(preset.value)"
          :class="[
            'px-4 py-3 text-left border rounded-lg transition-all',
            selectedPreset === preset.value
              ? 'border-blue-500 bg-blue-50 ring-2 ring-blue-500 ring-opacity-50'
              : 'border-gray-300 hover:border-gray-400 bg-white'
          ]"
        >
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <div class="font-medium text-gray-900">{{ t(`schedules.form.cron.presets.${preset.key}`) }}</div>
              <div class="text-xs text-gray-600 mt-1">{{ t(`schedules.form.cron.descriptions.${preset.key}`) }}</div>
            </div>
            <svg
              v-if="selectedPreset === preset.value"
              class="w-5 h-5 text-blue-600 flex-shrink-0 ml-2"
              fill="currentColor"
              viewBox="0 0 20 20"
            >
              <path
                fill-rule="evenodd"
                d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z"
                clip-rule="evenodd"
              />
            </svg>
          </div>
        </button>
      </div>

      <!-- Selected Preset Details -->
      <div
        v-if="selectedPresetObject"
        class="p-4 bg-gray-50 border border-gray-200 rounded-lg"
      >
        <div class="flex items-start gap-3">
          <svg
            class="w-5 h-5 text-gray-500 flex-shrink-0 mt-0.5"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
            />
          </svg>
          <div class="flex-1">
            <div class="text-sm font-medium text-gray-900">
              {{ t('schedules.form.cron.cronExpression') }}
              <code class="ml-2 px-2 py-1 bg-white border border-gray-300 rounded font-mono text-xs">
                {{ selectedPresetObject.value }}
              </code>
            </div>
            <div class="text-sm text-gray-600 mt-1">
              {{ t(`schedules.form.cron.descriptions.${selectedPresetObject.key}`) }}
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Custom Mode -->
    <div v-else class="space-y-3">
      <div class="space-y-2">
        <input
          :value="customCron"
          @input="handleCustomInput"
          type="text"
          placeholder="0 9 * * 1-5"
          class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 font-mono text-sm"
          required
        />
        <p class="text-xs text-gray-600">
          {{ t('schedules.form.cron.customHelp') }} (<code class="px-1 py-0.5 bg-gray-100 rounded">0 9 * * 1-5</code>)
        </p>
      </div>

      <!-- Cron Expression Helper -->
      <div class="p-4 bg-blue-50 border border-blue-200 rounded-lg">
        <div class="flex items-start gap-3">
          <svg
            class="w-5 h-5 text-blue-600 flex-shrink-0 mt-0.5"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
            />
          </svg>
          <div class="flex-1">
            <div class="text-sm font-medium text-blue-900 mb-2">
              {{ t('schedules.form.cron.format.title') }}
            </div>
            <div class="text-xs text-blue-800 font-mono bg-white border border-blue-200 rounded p-2 mb-2">
              <div class="grid grid-cols-5 gap-2 text-center">
                <div>
                  <div class="font-semibold">{{ t('schedules.form.cron.format.minute') }}</div>
                  <div class="text-blue-600">0-59</div>
                </div>
                <div>
                  <div class="font-semibold">{{ t('schedules.form.cron.format.hour') }}</div>
                  <div class="text-blue-600">0-23</div>
                </div>
                <div>
                  <div class="font-semibold">{{ t('schedules.form.cron.format.day') }}</div>
                  <div class="text-blue-600">1-31</div>
                </div>
                <div>
                  <div class="font-semibold">{{ t('schedules.form.cron.format.month') }}</div>
                  <div class="text-blue-600">1-12</div>
                </div>
                <div>
                  <div class="font-semibold">{{ t('schedules.form.cron.format.weekday') }}</div>
                  <div class="text-blue-600">0-6</div>
                </div>
              </div>
            </div>
            <div class="text-xs text-blue-800 space-y-1">
              <div><span class="font-semibold">*</span> = {{ t('schedules.form.cron.format.anyValue') }}</div>
              <div><span class="font-semibold">,</span> = {{ t('schedules.form.cron.format.list') }}</div>
              <div><span class="font-semibold">-</span> = {{ t('schedules.form.cron.format.range') }}</div>
              <div><span class="font-semibold">/</span> = {{ t('schedules.form.cron.format.step') }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- Validation Message -->
      <div v-if="customCron && !isValidCronExpression" class="p-3 bg-red-50 border border-red-200 rounded-lg">
        <div class="flex items-start gap-2">
          <svg
            class="w-5 h-5 text-red-600 flex-shrink-0 mt-0.5"
            fill="currentColor"
            viewBox="0 0 20 20"
          >
            <path
              fill-rule="evenodd"
              d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z"
              clip-rule="evenodd"
            />
          </svg>
          <p class="text-sm text-red-800">
            {{ t('schedules.form.cron.invalidExpression') }}
          </p>
        </div>
      </div>

      <!-- Human-Readable Description (if valid) -->
      <div v-else-if="customCron && cronDescription" class="p-3 bg-green-50 border border-green-200 rounded-lg">
        <div class="flex items-start gap-2">
          <svg
            class="w-5 h-5 text-green-600 flex-shrink-0 mt-0.5"
            fill="currentColor"
            viewBox="0 0 20 20"
          >
            <path
              fill-rule="evenodd"
              d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z"
              clip-rule="evenodd"
            />
          </svg>
          <div class="flex-1">
            <p class="text-sm font-medium text-green-900">{{ t('schedules.form.cron.scheduleWillRun') }}</p>
            <p class="text-sm text-green-800 mt-1">{{ cronDescription }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Quick Presets Reference (always visible) -->
    <div class="pt-3 border-t border-gray-200">
      <details class="group">
        <summary class="text-sm text-gray-600 cursor-pointer hover:text-gray-800 transition-colors">
          <span class="inline-flex items-center gap-1">
            <svg
              class="w-4 h-4 transition-transform group-open:rotate-90"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
            </svg>
            {{ t('schedules.form.cron.format.examples') }}
          </span>
        </summary>
        <div class="mt-3 pl-5 space-y-1 text-xs text-gray-600">
          <div class="grid grid-cols-2 gap-2">
            <div>
              <code class="px-1.5 py-0.5 bg-gray-100 rounded font-mono">0 * * * *</code>
              <span class="ml-2">{{ t('schedules.form.cron.format.everyHour') }}</span>
            </div>
            <div>
              <code class="px-1.5 py-0.5 bg-gray-100 rounded font-mono">0 0 * * *</code>
              <span class="ml-2">{{ t('schedules.form.cron.format.dailyMidnight') }}</span>
            </div>
            <div>
              <code class="px-1.5 py-0.5 bg-gray-100 rounded font-mono">0 9 * * 1-5</code>
              <span class="ml-2">{{ t('schedules.form.cron.format.weekdaysAt9') }}</span>
            </div>
            <div>
              <code class="px-1.5 py-0.5 bg-gray-100 rounded font-mono">0 0 1 * *</code>
              <span class="ml-2">{{ t('schedules.form.cron.format.firstDayOfMonth') }}</span>
            </div>
            <div>
              <code class="px-1.5 py-0.5 bg-gray-100 rounded font-mono">*/15 * * * *</code>
              <span class="ml-2">{{ t('schedules.form.cron.format.every15Minutes') }}</span>
            </div>
            <div>
              <code class="px-1.5 py-0.5 bg-gray-100 rounded font-mono">0 0 * * 0</code>
              <span class="ml-2">{{ t('schedules.form.cron.format.everySunday') }}</span>
            </div>
          </div>
        </div>
      </details>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'

interface CronPreset {
  key: string
  value: string
}

interface Props {
  selectedPreset: string
  customCron: string
  useCustomCron: boolean
}

const props = withDefaults(defineProps<Props>(), {
  selectedPreset: '',
  customCron: '',
  useCustomCron: false,
})

const emit = defineEmits<{
  (e: 'select-preset', value: string): void
  (e: 'update-custom', value: string): void
  (e: 'toggle-mode'): void
}>()

// i18n
const { t } = useI18n()

// Cron presets with i18n keys (matching the ones in useScheduleForm composable)
const CRON_PRESETS = [
  { key: 'hourly', value: '0 * * * *' },
  { key: 'daily', value: '0 9 * * *' },
  { key: 'weekly', value: '0 9 * * 1' },
  { key: 'monthly', value: '0 9 1 * *' },
  { key: 'weekdays', value: '0 9 * * 1-5' },
  { key: 'every15min', value: '*/15 * * * *' },
]

// Computed
const selectedPresetObject = computed(() => {
  return CRON_PRESETS.find(p => p.value === props.selectedPreset)
})

const isValidCronExpression = computed(() => {
  if (!props.customCron) return true

  // Basic cron validation: should have 5 parts separated by spaces
  const parts = props.customCron.trim().split(/\s+/)
  if (parts.length !== 5) return false

  // Check each part has valid characters (numbers, *, /, -, ,)
  const cronRegex = /^[0-9*,\/-]+$/
  return parts.every(part => cronRegex.test(part))
})

const cronDescription = computed(() => {
  if (!props.customCron || !isValidCronExpression.value) return ''

  // Try to generate a human-readable description
  // This is a simplified version - in production, use a library like cronstrue
  const parts = props.customCron.trim().split(/\s+/)
  const [minute, hour, day, month, weekday] = parts

  let description = 'Runs '

  // Weekday pattern
  if (weekday !== '*') {
    const days = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
    if (weekday.includes('-')) {
      const [start, end] = weekday.split('-').map(Number)
      description += `every ${days[start]} through ${days[end]} `
    } else if (weekday.includes(',')) {
      const selectedDays = weekday.split(',').map(d => days[Number(d)])
      description += `on ${selectedDays.join(', ')} `
    } else {
      description += `every ${days[Number(weekday)]} `
    }
  }

  // Month pattern
  if (month !== '*') {
    const months = ['', 'January', 'February', 'March', 'April', 'May', 'June',
                    'July', 'August', 'September', 'October', 'November', 'December']
    if (month.includes(',')) {
      const selectedMonths = month.split(',').map(m => months[Number(m)])
      description += `in ${selectedMonths.join(', ')} `
    } else {
      description += `in ${months[Number(month)]} `
    }
  }

  // Day pattern
  if (day !== '*') {
    if (day.includes('/')) {
      const step = day.split('/')[1]
      description += `every ${step} days `
    } else {
      description += `on day ${day} `
    }
  }

  // Hour and minute pattern
  if (hour === '*' && minute.startsWith('*/')) {
    const interval = minute.split('/')[1]
    description += `every ${interval} minutes`
  } else if (hour.startsWith('*/')) {
    const interval = hour.split('/')[1]
    description += `every ${interval} hours`
  } else if (hour !== '*' && minute !== '*') {
    const h = hour.padStart(2, '0')
    const m = minute.padStart(2, '0')
    description += `at ${h}:${m}`
  } else if (hour !== '*') {
    description += `at hour ${hour}`
  }

  return description
})

// Methods
function handlePresetSelect(value: string) {
  emit('select-preset', value)
}

function handleCustomInput(event: Event) {
  const target = event.target as HTMLInputElement
  emit('update-custom', target.value)
}

function toggleMode() {
  emit('toggle-mode')
}
</script>
