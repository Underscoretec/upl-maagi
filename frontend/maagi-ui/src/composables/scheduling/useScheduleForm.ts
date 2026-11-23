/**
 * Schedule Form Composable
 * Provides form-specific logic for schedule creation and editing
 * Handles validation, cron expression building, and form state management
 */

import { ref, computed, watch } from 'vue'
import type {
  CreateScheduleRequest,
  UpdateScheduleRequest,
  ScheduleDefinition,
  ScheduleFormData,
  ScheduleValidationError,
} from '@/types/scheduling/schedule.types'

// Cron preset configurations
export interface CronPreset {
  label: string
  value: string
  description: string
}

export const CRON_PRESETS: CronPreset[] = [
  { label: 'Every Day at 9:00 AM', value: '0 9 * * *', description: 'Daily at 9:00 AM' },
  { label: 'Every Monday at 8:00 AM', value: '0 8 * * 1', description: 'Weekly on Monday' },
  { label: 'First Day of Month at 10:00 AM', value: '0 10 1 * *', description: 'Monthly on 1st' },
  { label: 'Every Hour', value: '0 * * * *', description: 'Every hour at :00' },
  { label: 'Every 30 Minutes', value: '*/30 * * * *', description: 'Twice per hour' },
  { label: 'Business Days at 9:00 AM', value: '0 9 * * 1-5', description: 'Mon-Fri at 9:00 AM' },
  { label: 'Custom', value: '', description: 'Enter custom cron expression' },
]

// Timezone options (common timezones)
export const TIMEZONE_OPTIONS = [
  'America/New_York',
  'America/Chicago',
  'America/Denver',
  'America/Los_Angeles',
  'America/Toronto',
  'Europe/London',
  'Europe/Paris',
  'Europe/Berlin',
  'Asia/Tokyo',
  'Asia/Shanghai',
  'Asia/Dubai',
  'Australia/Sydney',
  'Pacific/Auckland',
  'UTC',
]

export const useScheduleForm = (definition?: ScheduleDefinition) => {
  // ============================================================================
  // Form State
  // ============================================================================

  const formData = ref<ScheduleFormData>({
    definition_id: definition?.id || '',
    name: '',
    description: '',
    cron_expression: '',
    timezone: Intl.DateTimeFormat().resolvedOptions().timeZone || 'America/New_York',
    config: {},
    start_date: undefined,
    end_date: undefined,
    occurrence_type: 'recurring', // Default to recurring
  })

  const validationErrors = ref<ScheduleValidationError[]>([])
  const isValidating = ref(false)
  const isDirty = ref(false)

  // Cron expression builder state
  const selectedPreset = ref<string>('')
  const customCron = ref<string>('')
  const useCustomCron = ref<boolean>(false)

  // ============================================================================
  // Computed Properties
  // ============================================================================

  const isValid = computed(() => {
    return validationErrors.value.length === 0 && formData.value.name.trim() !== ''
  })

  const hasErrors = computed(() => validationErrors.value.length > 0)

  const availableChannels = computed(() => {
    return definition?.available_channels || []
  })

  const requiredFields = computed(() => {
    return definition?.required_fields || []
  })

  const optionalFields = computed(() => {
    return definition?.optional_fields || []
  })

  // ============================================================================
  // Validation Functions
  // ============================================================================

  /**
   * Validate cron expression format
   */
  const validateCronExpression = (expression: string): boolean => {
    if (!expression || expression.trim() === '') {
      return false
    }

    // Basic cron validation (5 or 6 fields)
    const parts = expression.trim().split(/\s+/)
    if (parts.length !== 5 && parts.length !== 6) {
      return false
    }

    // Check each part for valid characters
    const validPattern = /^[\d\*\/\-,]+$/
    return parts.every(part => validPattern.test(part))
  }

  /**
   * Validate entire form
   */
  const validateForm = (): boolean => {
    validationErrors.value = []

    // Validate name
    if (!formData.value.name || formData.value.name.trim() === '') {
      validationErrors.value.push({
        field: 'name',
        message: 'Schedule name is required',
      })
    }

    // Validate cron expression (only for recurring schedules)
    if (formData.value.occurrence_type === 'recurring' || !formData.value.occurrence_type) {
      if (!validateCronExpression(formData.value.cron_expression)) {
        validationErrors.value.push({
          field: 'cron_expression',
          message: 'Invalid cron expression format',
        })
      }
    }

    // Validate timezone
    if (!formData.value.timezone || formData.value.timezone.trim() === '') {
      validationErrors.value.push({
        field: 'timezone',
        message: 'Timezone is required',
      })
    }

    // Validate date range
    if (formData.value.start_date && formData.value.end_date) {
      if (formData.value.start_date > formData.value.end_date) {
        validationErrors.value.push({
          field: 'end_date',
          message: 'End date must be after start date',
        })
      }
    }

    // Validate required fields from definition
    if (definition) {
      requiredFields.value.forEach(field => {
        const value = formData.value.config[field.name]
        if (!value || (typeof value === 'string' && value.trim() === '')) {
          validationErrors.value.push({
            field: `config.${field.name}`,
            message: `${field.name} is required`,
          })
        }
      })
    }

    return validationErrors.value.length === 0
  }

  /**
   * Get error for a specific field
   */
  const getFieldError = (fieldName: string): string | null => {
    const error = validationErrors.value.find(e => e.field === fieldName)
    return error ? error.message : null
  }

  /**
   * Clear error for a specific field
   */
  const clearFieldError = (fieldName: string) => {
    validationErrors.value = validationErrors.value.filter(e => e.field !== fieldName)
  }

  // ============================================================================
  // Cron Expression Builder
  // ============================================================================

  /**
   * Set cron expression from preset
   */
  const selectPreset = (presetValue: string) => {
    selectedPreset.value = presetValue

    if (presetValue === '') {
      // Custom preset selected
      useCustomCron.value = true
      formData.value.cron_expression = customCron.value
    } else {
      // Predefined preset selected
      useCustomCron.value = false
      formData.value.cron_expression = presetValue
    }

    clearFieldError('cron_expression')
    markAsDirty()
  }

  /**
   * Update custom cron expression
   */
  const updateCustomCron = (expression: string) => {
    customCron.value = expression
    if (useCustomCron.value) {
      formData.value.cron_expression = expression
    }
    clearFieldError('cron_expression')
    markAsDirty()
  }

  /**
   * Toggle between preset and custom cron modes
   */
  const toggleMode = () => {
    useCustomCron.value = !useCustomCron.value

    if (useCustomCron.value) {
      // Switching to custom mode
      formData.value.cron_expression = customCron.value || ''
      selectedPreset.value = ''
    } else {
      // Switching to preset mode
      if (selectedPreset.value) {
        formData.value.cron_expression = selectedPreset.value
      } else {
        // Select the first preset by default
        const firstPreset = CRON_PRESETS[0]
        selectedPreset.value = firstPreset.value
        formData.value.cron_expression = firstPreset.value
      }
    }

    markAsDirty()
  }

  /**
   * Get human-readable description of cron expression
   */
  const getCronDescription = (expression: string): string => {
    const preset = CRON_PRESETS.find(p => p.value === expression)
    if (preset) {
      return preset.description
    }

    // Basic description for custom expressions
    const parts = expression.trim().split(/\s+/)
    if (parts.length === 5) {
      const [minute, hour, day, month, weekday] = parts

      if (minute === '0' && hour !== '*' && day === '*' && month === '*' && weekday === '*') {
        return `Daily at ${hour}:00`
      }

      if (minute === '0' && hour !== '*' && day !== '*' && month === '*' && weekday === '*') {
        return `Monthly on day ${day} at ${hour}:00`
      }

      if (minute === '0' && hour !== '*' && day === '*' && month === '*' && weekday !== '*') {
        return `Weekly on day ${weekday} at ${hour}:00`
      }
    }

    return 'Custom schedule'
  }

  // ============================================================================
  // Form Actions
  // ============================================================================

  /**
   * Mark form as dirty (modified)
   */
  const markAsDirty = () => {
    isDirty.value = true
  }

  /**
   * Reset form to initial state
   */
  const resetForm = () => {
    formData.value = {
      definition_id: definition?.id || '',
      name: '',
      description: '',
      cron_expression: '',
      timezone: Intl.DateTimeFormat().resolvedOptions().timeZone || 'America/New_York',
      config: {},
      start_date: undefined,
      end_date: undefined,
      occurrence_type: 'recurring', // Default to recurring
    }

    selectedPreset.value = ''
    customCron.value = ''
    useCustomCron.value = false
    validationErrors.value = []
    isDirty.value = false
  }

  /**
   * Load existing schedule data into form
   */
  const loadSchedule = (schedule: any) => {
    formData.value = {
      definition_id: schedule.schedule_definition_id || definition?.id || '',
      name: schedule.name || '',
      description: schedule.description || '',
      cron_expression: schedule.cron_expression || '',
      timezone: schedule.timezone || 'America/New_York',
      config: schedule.config || {},
      start_date: schedule.start_date ? new Date(schedule.start_date) : undefined,
      end_date: schedule.end_date ? new Date(schedule.end_date) : undefined,
      occurrence_type: schedule.occurrence_type || 'recurring',
    }

    // Set cron preset or custom
    const preset = CRON_PRESETS.find(p => p.value === schedule.cron_expression)
    if (preset && preset.value !== '') {
      selectedPreset.value = preset.value
      useCustomCron.value = false
    } else {
      selectedPreset.value = ''
      customCron.value = schedule.cron_expression || ''
      useCustomCron.value = true
    }

    isDirty.value = false
    validationErrors.value = []
  }

  /**
   * Convert form data to create request
   */
  const toCreateRequest = (): CreateScheduleRequest => {
    const request: CreateScheduleRequest = {
      definition_id: formData.value.definition_id,
      name: formData.value.name,
      description: formData.value.description || undefined,
      cron_expression: formData.value.cron_expression,
      timezone: formData.value.timezone || undefined,
      config: Object.keys(formData.value.config).length > 0 ? formData.value.config : undefined,
      start_date: formData.value.start_date?.toISOString(),
      end_date: formData.value.end_date?.toISOString(),
      occurrence_type: formData.value.occurrence_type,
    }

    // For one-time events, add event_start_time (required by backend)
    if (formData.value.occurrence_type === 'one_time' && formData.value.start_date) {
      request.event_start_time = formData.value.start_date.toISOString()
      if (formData.value.end_date) {
        request.event_end_time = formData.value.end_date.toISOString()
      }
    }

    return request
  }

  /**
   * Convert form data to update request
   */
  const toUpdateRequest = (): UpdateScheduleRequest => {
    return {
      name: formData.value.name,
      description: formData.value.description || undefined,
      cron_expression: formData.value.cron_expression,
      timezone: formData.value.timezone || undefined,
      config: Object.keys(formData.value.config).length > 0 ? formData.value.config : undefined,
      start_date: formData.value.start_date?.toISOString(),
      end_date: formData.value.end_date?.toISOString(),
    }
  }

  // ============================================================================
  // Configuration Field Helpers
  // ============================================================================

  /**
   * Set configuration field value
   */
  const setConfigValue = (fieldName: string, value: any) => {
    formData.value.config[fieldName] = value
    clearFieldError(`config.${fieldName}`)
    markAsDirty()
  }

  /**
   * Get configuration field value
   */
  const getConfigValue = (fieldName: string): any => {
    return formData.value.config[fieldName]
  }

  /**
   * Remove configuration field
   */
  const removeConfigField = (fieldName: string) => {
    delete formData.value.config[fieldName]
    markAsDirty()
  }

  // ============================================================================
  // Watchers
  // ============================================================================

  // Watch form changes to mark as dirty
  watch(
    formData,
    () => {
      markAsDirty()
    },
    { deep: true }
  )

  // ============================================================================
  // Return Composable API
  // ============================================================================

  return {
    // Form state
    formData,
    validationErrors,
    isValidating,
    isDirty,

    // Cron builder state
    selectedPreset,
    customCron,
    useCustomCron,

    // Computed
    isValid,
    hasErrors,
    availableChannels,
    requiredFields,
    optionalFields,

    // Validation
    validateForm,
    validateCronExpression,
    getFieldError,
    clearFieldError,

    // Cron builder
    selectPreset,
    updateCustomCron,
    toggleMode,
    getCronDescription,

    // Form actions
    resetForm,
    loadSchedule,
    toCreateRequest,
    toUpdateRequest,
    markAsDirty,

    // Config helpers
    setConfigValue,
    getConfigValue,
    removeConfigField,

    // Constants
    CRON_PRESETS,
    TIMEZONE_OPTIONS,
  }
}
