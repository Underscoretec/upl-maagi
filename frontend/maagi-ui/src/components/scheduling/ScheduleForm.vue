<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 overflow-y-auto"
    @click.self="handleClose"
  >
    <!-- Overlay -->
    <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity"></div>

    <!-- Modal -->
    <div class="flex min-h-screen items-center justify-center p-4">
      <div
        class="relative w-full max-w-2xl bg-white rounded-lg shadow-xl transform transition-all"
        @click.stop
      >
        <!-- Header -->
        <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200">
          <h3 class="text-lg font-semibold text-gray-900">
            {{ isEditMode ? t('schedules.form.editTitle') : t('schedules.form.createTitle') }}
          </h3>
          <button
            @click="handleClose"
            class="text-gray-400 hover:text-gray-600 transition-colors"
          >
            <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <!-- Form Content -->
        <form @submit.prevent="handleSubmit" class="px-6 py-4 space-y-6">
          <!-- Schedule Definition Selection (Create Mode Only) -->
          <div v-if="!isEditMode && definitions.length > 0" class="space-y-2">
            <label class="block text-sm font-medium text-gray-700">
              {{ t('schedules.form.fields.scheduleType') }} <span class="text-red-500">*</span>
            </label>
            <select
              v-model="selectedDefinitionId"
              @change="handleDefinitionChange"
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              required
            >
              <option value="">{{ t('schedules.form.fields.scheduleTypePlaceholder') }}</option>
              <option
                v-for="def in definitions"
                :key="def.id"
                :value="def.id"
              >
                {{ t(`schedules.types.${def.schedule_type}`, def.name) }}
              </option>
            </select>
            <p v-if="selectedDefinition" class="text-sm text-gray-600">
              {{ t(`schedules.descriptions.${selectedDefinition.schedule_type}`, selectedDefinition.description) }}
            </p>
          </div>

          <!-- Occurrence Type Selection -->
          <div v-if="!isEditMode" class="space-y-2">
            <label class="block text-sm font-medium text-gray-700">
              {{ t('schedules.form.fields.scheduleType') }} <span class="text-red-500">*</span>
            </label>
            <div class="grid grid-cols-2 gap-3">
              <button
                type="button"
                @click="formData.occurrence_type = 'recurring'"
                class="px-4 py-3 text-sm font-medium rounded-lg border-2 transition-all"
                :class="formData.occurrence_type === 'recurring'
                  ? 'border-blue-500 bg-blue-50 text-blue-700'
                  : 'border-gray-300 bg-white text-gray-700 hover:border-gray-400'"
              >
                <div class="flex flex-col items-center gap-1">
                  <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                  </svg>
                  <span>{{ t('schedules.form.occurrence.recurring') }}</span>
                  <span class="text-xs opacity-75">{{ t('schedules.form.occurrence.recurringHint') }}</span>
                </div>
              </button>
              <button
                type="button"
                @click="formData.occurrence_type = 'one_time'"
                class="px-4 py-3 text-sm font-medium rounded-lg border-2 transition-all"
                :class="formData.occurrence_type === 'one_time'
                  ? 'border-blue-500 bg-blue-50 text-blue-700'
                  : 'border-gray-300 bg-white text-gray-700 hover:border-gray-400'"
              >
                <div class="flex flex-col items-center gap-1">
                  <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                  </svg>
                  <span>{{ t('schedules.form.occurrence.oneTime') }}</span>
                  <span class="text-xs opacity-75">{{ t('schedules.form.occurrence.oneTimeHint') }}</span>
                </div>
              </button>
            </div>
            <p class="text-sm text-gray-600">
              {{ formData.occurrence_type === 'recurring' ? t('schedules.form.occurrence.recurringDescription') : t('schedules.form.occurrence.oneTimeDescription') }}
            </p>
          </div>

          <!-- Schedule Name -->
          <div class="space-y-2">
            <label class="block text-sm font-medium text-gray-700">
              {{ t('schedules.form.fields.name') }} <span class="text-red-500">*</span>
            </label>
            <input
              v-model="formData.name"
              type="text"
              :placeholder="t('schedules.form.fields.namePlaceholder')"
              class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              :class="{ 'border-red-500': getFieldError('name') }"
              required
            />
            <p v-if="getFieldError('name')" class="text-sm text-red-600">
              {{ getFieldError('name') }}
            </p>
          </div>

          <!-- Description -->
          <div class="space-y-2">
            <label class="block text-sm font-medium text-gray-700">
              {{ t('schedules.form.fields.description') }}
            </label>
            <textarea
              v-model="formData.description"
              rows="2"
              :placeholder="t('schedules.form.fields.descriptionPlaceholder')"
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
            ></textarea>
          </div>

          <!-- Cron Expression Builder (only for recurring schedules) -->
          <div v-if="formData.occurrence_type === 'recurring'">
            <CronExpressionBuilder
              :selected-preset="selectedPreset"
              :custom-cron="customCron"
              :use-custom-cron="useCustomCron"
              @select-preset="selectPreset"
              @update-custom="updateCustomCron"
              @toggle-mode="toggleMode"
            />
            <p v-if="getFieldError('cron_expression')" class="text-sm text-red-600">
              {{ getFieldError('cron_expression') }}
            </p>
          </div>

          <!-- One-Time Event Date/Time (only for one-time schedules) -->
          <div v-if="formData.occurrence_type === 'one_time'" class="space-y-4">
            <div class="space-y-2">
              <label class="block text-sm font-medium text-gray-700">
                {{ t('schedules.form.occurrence.eventStart') }} <span class="text-red-500">*</span>
              </label>
              <input
                v-model="startDateString"
                type="datetime-local"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                :class="{ 'border-red-500': hasAttemptedSubmit && !startDateString }"
              />
              <p v-if="hasAttemptedSubmit && !startDateString" class="text-sm text-red-600">
                {{ t('schedules.form.occurrence.eventStartRequired') }}
              </p>
              <p v-else class="text-sm text-gray-600">
                {{ t('schedules.form.occurrence.eventStartHelp') }}
              </p>
            </div>

            <div class="space-y-2">
              <label class="block text-sm font-medium text-gray-700">
                {{ t('schedules.form.occurrence.eventEnd') }}
              </label>
              <input
                v-model="endDateString"
                type="datetime-local"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              />
              <p class="text-sm text-gray-600">
                {{ t('schedules.form.occurrence.eventEndHelp') }}
              </p>
            </div>
          </div>

          <!-- Timezone -->
          <div class="space-y-2">
            <label class="block text-sm font-medium text-gray-700">
              {{ t('schedules.form.fields.timezone') }} <span class="text-red-500">*</span>
            </label>
            <select
              v-model="formData.timezone"
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
            >
              <option
                v-for="tz in TIMEZONE_OPTIONS"
                :key="tz"
                :value="tz"
              >
                {{ tz }}
              </option>
            </select>
          </div>

          <!-- Date Range (Optional) - Only for recurring schedules -->
          <div v-if="formData.occurrence_type === 'recurring'" class="grid grid-cols-2 gap-4">
            <div class="space-y-2">
              <label class="block text-sm font-medium text-gray-700">
                {{ t('schedules.form.fields.startDate') }}
              </label>
              <input
                v-model="startDateString"
                type="datetime-local"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              />
            </div>
            <div class="space-y-2">
              <label class="block text-sm font-medium text-gray-700">
                {{ t('schedules.form.fields.endDate') }}
              </label>
              <input
                v-model="endDateString"
                type="datetime-local"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                :class="{ 'border-red-500': getFieldError('end_date') }"
              />
              <p v-if="getFieldError('end_date')" class="text-sm text-red-600">
                {{ getFieldError('end_date') }}
              </p>
            </div>
          </div>

          <!-- Configuration Fields -->
          <div v-if="selectedDefinition && (requiredFields.length > 0 || optionalFields.length > 0)" class="space-y-4">
            <h4 class="text-sm font-semibold text-gray-900 border-t pt-4">
              {{ t('schedules.form.fields.configuration') }}
            </h4>

            <!-- Required Fields -->
            <div v-for="field in requiredFields" :key="field.name" class="space-y-2">
              <label class="block text-sm font-medium text-gray-700">
                {{ field.description || field.name }}
                <span class="text-red-500">*</span>
              </label>
              <input
                v-if="field.type === 'string'"
                :value="getConfigValue(field.name)"
                @input="setConfigValue(field.name, ($event.target as HTMLInputElement).value)"
                type="text"
                class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                :class="{ 'border-red-500': getFieldError(`config.${field.name}`) }"
                required
              />
              <input
                v-else-if="field.type === 'number'"
                :value="getConfigValue(field.name)"
                @input="setConfigValue(field.name, Number(($event.target as HTMLInputElement).value))"
                type="number"
                class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                :class="{ 'border-red-500': getFieldError(`config.${field.name}`) }"
                required
              />
              <select
                v-else-if="field.type === 'select' && field.options"
                :value="getConfigValue(field.name)"
                @change="setConfigValue(field.name, ($event.target as HTMLSelectElement).value)"
                class="w-full px-3 py-2 border rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
                required
              >
                <option value="">{{ t('schedules.form.fields.selectField', { field: field.name }) }}</option>
                <option
                  v-for="option in field.options"
                  :key="option"
                  :value="option"
                >
                  {{ option }}
                </option>
              </select>
              <p v-if="getFieldError(`config.${field.name}`)" class="text-sm text-red-600">
                {{ getFieldError(`config.${field.name}`) }}
              </p>
            </div>

            <!-- Optional Fields -->
            <div v-for="field in optionalFields" :key="field.name" class="space-y-2">
              <label class="block text-sm font-medium text-gray-700">
                {{ field.description || field.name }}
              </label>
              <input
                v-if="field.type === 'string'"
                :value="getConfigValue(field.name)"
                @input="setConfigValue(field.name, ($event.target as HTMLInputElement).value)"
                type="text"
                :placeholder="field.default_value"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              />
              <input
                v-else-if="field.type === 'number'"
                :value="getConfigValue(field.name)"
                @input="setConfigValue(field.name, Number(($event.target as HTMLInputElement).value))"
                type="number"
                :placeholder="field.default_value"
                class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500"
              />
            </div>
          </div>

          <!-- Validation Errors Summary -->
          <div v-if="hasErrors" class="p-4 bg-red-50 border border-red-200 rounded-lg">
            <p class="text-sm font-medium text-red-800">{{ t('schedules.form.validation.fixErrors') }}</p>
            <ul class="mt-2 text-sm text-red-700 list-disc list-inside">
              <li v-for="error in validationErrors" :key="error.field">
                {{ error.message }}
              </li>
            </ul>
          </div>

          <!-- Actions -->
          <div class="flex items-center justify-end gap-3 pt-4 border-t border-gray-200">
            <button
              type="button"
              @click="handleClose"
              class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors"
            >
              {{ t('schedules.form.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="isSubmitting"
              class="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-lg hover:bg-blue-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ isSubmitting ? t('schedules.form.saving') : (isEditMode ? t('schedules.form.update') : t('schedules.form.save')) }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useScheduleForm, TIMEZONE_OPTIONS } from '@/composables/scheduling/useScheduleForm'
import { useScheduleStore } from '@/stores/scheduling'
import CronExpressionBuilder from './CronExpressionBuilder.vue'
import type { ScheduleDefinition } from '@/types/scheduling/schedule.types'

interface Props {
  isOpen: boolean
  scheduleId?: string | null
}

const props = withDefaults(defineProps<Props>(), {
  scheduleId: null,
})

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'success'): void
}>()

// i18n
const { t } = useI18n()

// Store
const scheduleStore = useScheduleStore()

// Local state
const selectedDefinitionId = ref('')
const selectedDefinition = ref<ScheduleDefinition | null>(null)
const isSubmitting = ref(false)
const startDateString = ref('')
const endDateString = ref('')
const hasAttemptedSubmit = ref(false)

// Computed
const isEditMode = computed(() => !!props.scheduleId)
const definitions = computed(() => scheduleStore.definitions)

// Form composable
const {
  formData,
  validationErrors,
  isValid,
  hasErrors,
  selectedPreset,
  customCron,
  useCustomCron,
  requiredFields,
  optionalFields,
  validateForm,
  getFieldError,
  selectPreset,
  updateCustomCron,
  toggleMode,
  resetForm,
  loadSchedule,
  toCreateRequest,
  toUpdateRequest,
  setConfigValue,
  getConfigValue,
  CRON_PRESETS,
} = useScheduleForm(selectedDefinition.value || undefined)

// Methods
async function handleDefinitionChange() {
  if (selectedDefinitionId.value) {
    selectedDefinition.value = definitions.value.find(d => d.id === selectedDefinitionId.value) || null
    if (selectedDefinition.value) {
      formData.value.definition_id = selectedDefinition.value.id

      // Set default timezone if available
      if (selectedDefinition.value.default_timezone) {
        formData.value.timezone = selectedDefinition.value.default_timezone
      }

      // Set default cron expression if available
      if (selectedDefinition.value.default_cron_expression) {
        formData.value.cron_expression = selectedDefinition.value.default_cron_expression
        const preset = CRON_PRESETS.find(p => p.value === selectedDefinition.value!.default_cron_expression)
        if (preset) {
          selectPreset(preset.value)
        }
      }
    }
  }
}

async function handleSubmit() {
  // Mark that user has attempted to submit
  hasAttemptedSubmit.value = true

  // Validate one-time event requirements
  if (formData.value.occurrence_type === 'one_time') {
    if (!startDateString.value) {
      // Validation error is now shown via the UI feedback
      return
    }
    // Clear cron expression for one-time events (backend handles this now)
    formData.value.cron_expression = ''
  }

  // Convert date strings to Date objects BEFORE validation
  if (startDateString.value) {
    formData.value.start_date = new Date(startDateString.value)
  }
  if (endDateString.value) {
    formData.value.end_date = new Date(endDateString.value)
  }

  // Validate form
  if (!validateForm()) {
    return
  }

  isSubmitting.value = true

  try {
    if (isEditMode.value && props.scheduleId) {
      // Update existing schedule
      const updateRequest = toUpdateRequest()
      await scheduleStore.updateSchedule(props.scheduleId, updateRequest)
    } else {
      // Create new schedule
      const createRequest = toCreateRequest()
      console.log('Creating schedule with request:', createRequest) // Debug log
      await scheduleStore.createSchedule(createRequest)
    }

    // Success - reset submitting state before closing
    isSubmitting.value = false
    emit('success')
    handleClose()
  } catch (error) {
    console.error('Failed to save schedule:', error)
    isSubmitting.value = false
  }
}

function handleClose() {
  if (!isSubmitting.value) {
    resetForm()
    selectedDefinitionId.value = ''
    selectedDefinition.value = null
    startDateString.value = ''
    endDateString.value = ''
    hasAttemptedSubmit.value = false
    emit('close')
  }
}

// Load schedule data in edit mode
watch(() => props.scheduleId, async (newId) => {
  if (newId && props.isOpen) {
    const schedule = await scheduleStore.fetchSchedule(newId)
    if (schedule) {
      loadSchedule(schedule)

      // Load the definition for this schedule
      if (schedule.schedule_definition_id) {
        selectedDefinitionId.value = schedule.schedule_definition_id
        selectedDefinition.value = definitions.value.find(d => d.id === schedule.schedule_definition_id) || null
      }

      // Convert dates to strings for datetime-local inputs
      if (schedule.start_date) {
        startDateString.value = new Date(schedule.start_date).toISOString().slice(0, 16)
      }
      if (schedule.end_date) {
        endDateString.value = new Date(schedule.end_date).toISOString().slice(0, 16)
      }
    }
  }
}, { immediate: true })

// Load definitions when modal opens
watch(() => props.isOpen, async (isOpen) => {
  if (isOpen && definitions.value.length === 0) {
    await scheduleStore.fetchDefinitions()
  }
})

// Reset validation state when switching occurrence types
watch(() => formData.value.occurrence_type, () => {
  hasAttemptedSubmit.value = false
})

// Lifecycle
onMounted(async () => {
  if (definitions.value.length === 0) {
    await scheduleStore.fetchDefinitions()
  }
})
</script>
