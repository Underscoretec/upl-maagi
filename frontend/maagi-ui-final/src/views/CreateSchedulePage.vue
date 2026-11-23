<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { useForm, useField } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/yup'
import * as yup from 'yup'
import { schedulesApi } from '@/services/schedulesApi'
import { getCurrentTenant, getTenantTimezone } from '@/services/tenantApi'
import type { ScheduleDefinition, CreateScheduleRequest } from '@/types/schedule'
import { ArrowLeft, Calendar, Clock } from 'lucide-vue-next'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import CronExpressionBuilder from '@/components/schedules/CronExpressionBuilder.vue'
import { toast } from '@/utils/toast'

const router = useRouter()
const { t } = useTranslation()

const definitions = ref<ScheduleDefinition[]>([])
const selectedDefinition = ref<ScheduleDefinition | null>(null)
const isSubmitting = ref(false)
const isLoading = ref(true)
const occurrenceType = ref<'recurring' | 'one_time'>('recurring')

const breadcrumbItems = [
  { label: t('schedules.title', 'Schedules'), path: '/schedules' },
  { label: t('schedules.createButton', 'Create Schedule') },
]

// Common IANA timezones
const commonTimezones = [
  { value: 'America/New_York', label: 'America/New_York (EST/EDT)' },
  { value: 'America/Chicago', label: 'America/Chicago (CST/CDT)' },
  { value: 'America/Denver', label: 'America/Denver (MST/MDT)' },
  { value: 'America/Los_Angeles', label: 'America/Los_Angeles (PST/PDT)' },
  { value: 'America/Toronto', label: 'America/Toronto' },
  { value: 'Europe/London', label: 'Europe/London (GMT/BST)' },
  { value: 'Europe/Paris', label: 'Europe/Paris (CET/CEST)' },
  { value: 'Europe/Berlin', label: 'Europe/Berlin (CET/CEST)' },
  { value: 'Asia/Tokyo', label: 'Asia/Tokyo (JST)' },
  { value: 'Asia/Shanghai', label: 'Asia/Shanghai (CST)' },
  { value: 'Asia/Dubai', label: 'Asia/Dubai (GST)' },
  { value: 'Africa/Lagos', label: 'Africa/Lagos (WAT)' },
  { value: 'Africa/Johannesburg', label: 'Africa/Johannesburg (SAST)' },
  { value: 'Africa/Cairo', label: 'Africa/Cairo (EET)' },
  { value: 'Africa/Dakar', label: 'Africa/Dakar (GMT)' },
  { value: 'UTC', label: 'UTC' },
]

// Validate timezone is a valid IANA timezone
const validateTimezone = (timezone: string | undefined): boolean => {
  if (!timezone || timezone.trim() === '') return true // Optional field
  try {
    // Try to create a date formatter with the timezone
    Intl.DateTimeFormat(undefined, { timeZone: timezone })
    return true
  } catch {
    return false
  }
}

// Validate cron expression format (basic validation)
const validateCronExpression = (cron: string | undefined, isComplete: boolean = true): boolean => {
  if (!cron || cron.trim() === '') return true // Will be validated by required check
  const trimmed = cron.trim()

  // Basic cron format: 5 fields separated by spaces
  // minute hour day month weekday
  // Example: "0 9 * * 1" (every Monday at 9 AM)
  const parts = trimmed.split(/\s+/).filter(p => p.length > 0)

  // If not complete, allow partial input (user might still be typing)
  if (!isComplete && parts.length < 5) {
    // Check if current parts are valid
    const validCronChar = /^[\d\*\-\,\/]+$/
    return parts.every(part => validCronChar.test(part))
  }

  // For complete validation, must have exactly 5 parts
  if (parts.length !== 5) return false

  // Each part should contain valid cron characters: * numbers - , /
  const validCronChar = /^[\d\*\-\,\/]+$/
  return parts.every(part => validCronChar.test(part))
}

// Form validation schema
const scheduleSchema = yup.object({
  definition_id: yup.string().required(t('schedules.validation.definitionRequired', 'Schedule definition is required')),
  name: yup.string().required(t('schedules.validation.nameRequired', 'Name is required')).min(1).max(200),
  description: yup.string().max(1000).optional(),
  occurrence_type: yup.string().oneOf(['recurring', 'one_time']).required(),
  cron_expression: yup.string()
    .when('occurrence_type', {
      is: (val: string) => val === 'recurring',
      then: (schema) => schema
        .required(t('schedules.validation.cronRequired', 'Cron expression is required for recurring schedules'))
        .test('valid-cron', t('schedules.validation.invalidCron', 'Invalid cron expression format. Expected format: minute hour day month weekday (e.g., "0 9 * * 1")'), function(value) {
          if (!value) return false
          // Validate complete cron expression
          return validateCronExpression(value, true)
        }),
      otherwise: (schema) => schema.optional(),
    }),
  timezone: yup.string()
    .optional()
    .test('valid-timezone', t('schedules.validation.invalidTimezone', 'Invalid timezone. Please select a valid timezone.'), (value) => {
      if (!value || value.trim() === '') return true // Optional
      return validateTimezone(value)
    }),
  start_date: yup.string().optional(),
  end_date: yup.string()
    .optional()
    .test('after-start', t('schedules.validation.endDateAfterStart', 'End date must be after start date'), function(value) {
      const startDate = this.parent.start_date
      if (!value || !startDate) return true
      try {
        const start = new Date(startDate)
        const end = new Date(value)
        return end > start
      } catch {
        return true // Let other validators handle invalid dates
      }
    }),
})

/**
 * Default timezone for new schedules.
 *
 * Resolution order (highest priority first):
 *   1. Agency/tenant timezone from GET /tenants/current
 *      (tenant.localization.timezone → tenant.settings.timezone)
 *   2. Browser IANA timezone via Intl
 *   3. Hardcoded fallback "UTC"
 *
 * We load the tenant on mount and patch the timezone field; initialValues
 * uses a synchronous best-guess (browser TZ) so the form is never empty
 * while the agency lookup is in flight.
 */
const browserTimezone = (() => {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
})()

const { handleSubmit, setFieldValue, validate } = useForm({
  validationSchema: toTypedSchema(scheduleSchema),
  initialValues: {
    definition_id: '',
    name: '',
    description: '',
    cron_expression: '',
    timezone: browserTimezone,
    occurrence_type: 'recurring',
    start_date: '',
    end_date: '',
  },
  // Validation options removed - not supported by form library
})

const { value: definitionId, errorMessage: definitionIdError } = useField<string>('definition_id')
const { value: name, errorMessage: nameError } = useField<string>('name')
const { value: description } = useField<string>('description')
const { value: cronExpression, errorMessage: cronExpressionError, handleBlur: cronBlur } = useField<string>('cron_expression')
const { value: timezone, errorMessage: timezoneError } = useField<string>('timezone')
const { value: occurrenceTypeField } = useField<string>('occurrence_type')
const { value: startDate } = useField<string>('start_date')
const { value: endDate } = useField<string>('end_date')

const loadDefinitions = async () => {
  isLoading.value = true
  try {
    const response = await schedulesApi.getScheduleDefinitions({ active_only: true })
    definitions.value = response.data.definitions
  } catch (error) {
    console.error('Failed to load schedule definitions:', error)
    toast.error(t('schedules.toasts.definitionsLoadFailed', 'Failed to load schedule definitions'))
  } finally {
    isLoading.value = false
  }
}

/**
 * Apply the agency timezone as the schedule default. Runs in parallel with
 * definition loading — we only overwrite the browser-TZ fallback, never a
 * value the user has already typed (rare on mount but safer to guard).
 */
const applyTenantTimezone = async () => {
  try {
    const tenant = await getCurrentTenant()
    const tenantTz = getTenantTimezone(tenant)
    if (tenantTz && (timezone.value === browserTimezone || !timezone.value)) {
      setFieldValue('timezone', tenantTz)
    }
  } catch (error) {
    // Non-fatal — form keeps the browser TZ fallback.
    console.warn('Could not load tenant timezone; using browser default.', error)
  }
}

watch(definitionId, (id) => {
  if (id) {
    selectedDefinition.value = definitions.value.find((d) => d.id === id) || null
    if (selectedDefinition.value) {
      // Set default values from definition
      if (!cronExpression.value && selectedDefinition.value.default_schedule) {
        setFieldValue('cron_expression', selectedDefinition.value.default_schedule)
      }
      if (!timezone.value && selectedDefinition.value.default_timezone) {
        setFieldValue('timezone', selectedDefinition.value.default_timezone)
      }
    }
  }
})

watch(occurrenceType, (type) => {
  setFieldValue('occurrence_type', type)
  occurrenceTypeField.value = type
})

// Helper function to convert datetime-local format to RFC3339 ISO string
const convertToRFC3339 = (dateTimeLocal: string, timezone?: string): string | undefined => {
  if (!dateTimeLocal) return undefined

  // datetime-local format is "YYYY-MM-DDTHH:mm" (no seconds, no timezone)
  // We need to convert it to RFC3339: "YYYY-MM-DDTHH:mm:ssZ" or "YYYY-MM-DDTHH:mm:ss+HH:mm"
  try {
    // Parse the datetime-local string (this interprets it as local time)
    const date = new Date(dateTimeLocal)

    // Check if date is valid
    if (isNaN(date.getTime())) {
      console.warn('Invalid date:', dateTimeLocal)
      return undefined
    }

    // Convert to ISO string (RFC3339 format with UTC timezone)
    // Format: "YYYY-MM-DDTHH:mm:ss.sssZ"
    // The backend expects RFC3339 format, which toISOString() provides
    return date.toISOString()
  } catch (error) {
    console.error('Error converting date:', error)
    return undefined
  }
}

// Additional validation before submission
const validateBeforeSubmit = (values: any): { isValid: boolean; errors: string[] } => {
  const errors: string[] = []

  // Validate timezone
  if (values.timezone && values.timezone.trim() && !validateTimezone(values.timezone.trim())) {
    errors.push(t('schedules.validation.invalidTimezone', 'Invalid timezone. Please select a valid timezone.'))
  }

  // Validate cron expression for recurring schedules
  if (values.occurrence_type === 'recurring' && values.cron_expression) {
    if (!validateCronExpression(values.cron_expression.trim())) {
      errors.push(t('schedules.validation.invalidCron', 'Invalid cron expression format'))
    }
  }

  // Validate date range
  if (values.start_date && values.end_date) {
    try {
      const start = new Date(values.start_date)
      const end = new Date(values.end_date)
      if (end <= start) {
        errors.push(t('schedules.validation.endDateAfterStart', 'End date must be after start date'))
      }
    } catch (e) {
      // Date parsing errors will be caught by other validators
    }
  }

  return {
    isValid: errors.length === 0,
    errors,
  }
}

const onSubmit = handleSubmit(
  async (values) => {

    // Run additional validation
    const validation = validateBeforeSubmit(values)
    if (!validation.isValid) {
      validation.errors.forEach((error) => {
        toast.error(error)
      })
      return
    }

    isSubmitting.value = true
    try {
      // Convert dates from datetime-local to RFC3339 format
      const startDate = values.start_date?.trim() ? convertToRFC3339(values.start_date.trim(), values.timezone) : undefined
      const endDate = values.end_date?.trim() ? convertToRFC3339(values.end_date.trim(), values.timezone) : undefined

      // Ensure timezone is valid before sending
      const timezoneValue = values.timezone?.trim() && validateTimezone(values.timezone.trim())
        ? values.timezone.trim()
        : undefined

      const request: CreateScheduleRequest = {
        definition_id: values.definition_id,
        name: values.name.trim(),
        description: values.description?.trim() || undefined,
        occurrence_type: values.occurrence_type as 'recurring' | 'one_time',
        cron_expression: values.cron_expression?.trim() || undefined,
        timezone: timezoneValue,
        start_date: startDate,
        end_date: endDate,
      }

      await schedulesApi.createSchedule(request)
      router.push('/schedules')
    } catch (error) {
      console.error('Failed to create schedule:', error)
    } finally {
      isSubmitting.value = false
    }
  },
  (result) => {
    // Handle validation errors

    // vee-validate error callback structure: { errors, values, evt, results }
    const errors = result?.errors

    if (errors && typeof errors === 'object') {
      const errorCount = Object.keys(errors).length

      // Extract error messages from the errors object
      Object.entries(errors).forEach(([field, errorMessage]) => {
        if (errorMessage) {
          // errorMessage can be a string or an array of strings
          if (Array.isArray(errorMessage)) {
            errorMessage.forEach((msg) => {
              if (typeof msg === 'string' && msg.trim()) {
                toast.error(`${field}: ${msg}`)
              }
            })
          } else if (typeof errorMessage === 'string' && errorMessage.trim()) {
            toast.error(`${field}: ${errorMessage}`)
          }
        }
      })

      // If no errors were displayed, show a generic message
      if (errorCount > 0 && Object.values(errors).every(e => !e || (Array.isArray(e) && e.length === 0))) {
        toast.error(t('common.validation.requiredFields', 'Please fill in all required fields'))
      }
    } else {
      console.warn('Unexpected error format:', result)
      toast.error(t('common.validation.formInvalid', 'Form validation failed. Please check all fields.'))
    }
  }
)

onMounted(() => {
  loadDefinitions()
  // Fire-and-forget: upgrade the default TZ from browser → agency TZ when available.
  void applyTenantTimezone()
})
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <div class="max-w-3xl mx-auto">
      <!-- Header -->
      <PageHeader
        :title="t('schedules.createButton', 'Create Schedule')"
        :description="t('schedules.createDescription', 'Create a new recurring or one-time schedule')"
        :breadcrumbs="breadcrumbItems"
      />

      <!-- Form -->
      <form @submit.prevent="onSubmit" class="bg-white border border-zinc-200 rounded-lg p-6 shadow-sm space-y-6">
        <!-- Schedule Definition -->
        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2">
            {{ t('schedules.form.definition', 'Schedule Type') }} *
          </label>
          <select
            v-model="definitionId"
            class="w-full px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-white text-zinc-900"
            :disabled="isLoading"
          >
            <option value="">{{ t('schedules.form.selectDefinition', 'Select a schedule type...') }}</option>
            <option v-for="def in definitions" :key="def.id" :value="def.id">
              {{ def.name }} - {{ def.description }}
            </option>
          </select>
          <p v-if="definitionIdError" class="mt-1 text-sm text-red-600">{{ definitionIdError }}</p>
          <p v-if="selectedDefinition" class="mt-2 text-sm text-zinc-600">
            {{ selectedDefinition.description }}
          </p>
        </div>

        <!-- Occurrence Type -->
        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2">
            {{ t('schedules.form.occurrenceType', 'Occurrence Type') }} *
          </label>
          <div class="flex gap-4">
            <label class="flex items-center">
              <input
                type="radio"
                :value="'recurring'"
                :checked="occurrenceType === 'recurring'"
                @change="occurrenceType = 'recurring'; setFieldValue('occurrence_type', 'recurring')"
                class="mr-2"
              />
              {{ t('schedules.recurring', 'Recurring') }}
            </label>
            <label class="flex items-center">
              <input
                type="radio"
                :value="'one_time'"
                :checked="occurrenceType === 'one_time'"
                @change="occurrenceType = 'one_time'; setFieldValue('occurrence_type', 'one_time')"
                class="mr-2"
              />
              {{ t('schedules.oneTime', 'One-time') }}
            </label>
          </div>
        </div>

        <!-- Name -->
        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2">
            {{ t('schedules.form.name', 'Schedule Name') }} *
          </label>
          <input
            v-model="name"
            type="text"
            class="w-full px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-white text-zinc-900"
            :placeholder="t('schedules.form.namePlaceholder', 'Enter schedule name')"
          />
          <p v-if="nameError" class="mt-1 text-sm text-red-600">{{ nameError }}</p>
        </div>

        <!-- Description -->
        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2">
            {{ t('schedules.form.description', 'Description') }}
          </label>
          <textarea
            v-model="description"
            rows="3"
            class="w-full px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-white text-zinc-900"
            :placeholder="t('schedules.form.descriptionPlaceholder', 'Enter description (optional)')"
          />
        </div>

        <!-- Cron Expression (for recurring) -->
        <div v-if="occurrenceType === 'recurring'">
          <label class="block text-sm font-medium text-zinc-700 mb-2">
            {{ t('schedules.form.cronExpression', 'Cron Expression') }} *
          </label>
          <CronExpressionBuilder
            :model-value="cronExpression"
            @update:model-value="(value) => { cronExpression = value; setFieldValue('cron_expression', value) }"
          />
          <p v-if="cronExpressionError" class="mt-2 text-sm text-red-600">{{ cronExpressionError }}</p>
        </div>

        <!-- Timezone -->
        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2">
            {{ t('schedules.form.timezone', 'Timezone') }}
          </label>
          <select
            v-model="timezone"
            class="w-full px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-white text-zinc-900"
          >
            <option value="">{{ t('schedules.form.selectTimezone', 'Select timezone (optional)') }}</option>
            <option v-for="tz in commonTimezones" :key="tz.value" :value="tz.value">
              {{ tz.label }}
            </option>
          </select>
          <p v-if="timezoneError" class="mt-1 text-sm text-red-600">{{ timezoneError }}</p>
          <p class="mt-1 text-xs text-zinc-500">
            {{ t('schedules.form.timezoneHelp', 'Timezone for schedule execution. Defaults to UTC if not specified.') }}
          </p>
        </div>

        <!-- Start Date -->
        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2">
            {{ t('schedules.form.startDate', 'Start Date') }}
          </label>
          <input
            v-model="startDate"
            type="datetime-local"
            class="w-full px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-white text-zinc-900"
          />
        </div>

        <!-- End Date -->
        <div>
          <label class="block text-sm font-medium text-zinc-700 mb-2">
            {{ t('schedules.form.endDate', 'End Date') }}
          </label>
          <input
            v-model="endDate"
            type="datetime-local"
            class="w-full px-3 py-2 border border-input rounded-lg focus:ring-2 focus:ring-ring focus:border-ring outline-none bg-white text-zinc-900"
          />
        </div>

        <!-- Actions -->
        <div class="flex justify-end gap-3 pt-4 border-t">
          <Button type="button" variant="outline" @click="router.back()">
            {{ t('common.cancel', 'Cancel') }}
          </Button>
          <Button type="submit" :disabled="isSubmitting">
            <Calendar class="w-4 h-4 mr-2" />
            {{ isSubmitting ? t('common.creating', 'Creating...') : t('common.create', 'Create') }}
          </Button>
        </div>
      </form>
    </div>
  </div>
</template>

