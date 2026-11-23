<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useForm, useField } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/yup'
import * as yup from 'yup'
import { Calendar, X } from 'lucide-vue-next'
import { toast } from '@/utils/toast'
import { prospectApi } from '@/services/prospectApi'
import { propertyApi } from '@/services/propertyApi'
import type { Prospect } from '@/services/prospectApi'
import type { Property } from '@/types/property'
import type { DateSelectArg } from '@fullcalendar/core'

interface Props {
  isOpen: boolean
  prospectId?: string
  activityType: 'visit' | 'interview' | 'delivery'
  propertyId?: string
  selectedDateInfo?: DateSelectArg | null
}

const props = withDefaults(defineProps<Props>(), {
  prospectId: '',
  propertyId: undefined,
  selectedDateInfo: null,
})

const emit = defineEmits<{
  close: []
  success: [data: { scheduled_at: string; duration: number; notes?: string; prospect_id?: string; property_id?: string }]
}>()

const { t } = useTranslation()

const prospects = ref<Prospect[]>([])
const properties = ref<Property[]>([])
const isLoadingProspects = ref(false)
const isLoadingProperties = ref(false)

const activitySchema = yup.object({
  prospect_id: yup.string().when([], {
    is: () => props.activityType === 'visit' || props.activityType === 'interview',
    then: (schema) => schema.required('Prospect is required'),
    otherwise: (schema) => schema.optional(),
  }),
  property_id: yup.string().when([], {
    is: () => props.activityType === 'visit',
    then: (schema) => schema.required('Property is required'),
    otherwise: (schema) => schema.optional(),
  }),
  scheduled_at: yup.string().required('Scheduled date and time is required'),
  duration: yup.number().min(15, 'Duration must be at least 15 minutes').max(480, 'Duration cannot exceed 8 hours').default(30),
  notes: yup.string().optional(),
})

const { handleSubmit, resetForm, setFieldValue } = useForm({
  validationSchema: toTypedSchema(activitySchema),
  initialValues: {
    prospect_id: props.prospectId || '',
    property_id: props.propertyId || '',
    scheduled_at: '',
    duration: 30,
    notes: '',
  },
})

const { value: formProspectId, errorMessage: prospectIdError } = useField<string>('prospect_id')
const { value: formPropertyId, errorMessage: propertyIdError } = useField<string>('property_id')
const { value: scheduledAt, errorMessage: scheduledAtError } = useField<string>('scheduled_at')
const { value: duration, errorMessage: durationError } = useField<number>('duration')
const { value: notes } = useField<string>('notes')

const isSubmitting = ref(false)

// Pre-fill date/time from calendar selection
watch(() => props.selectedDateInfo, (dateInfo) => {
  if (dateInfo && props.isOpen) {
    const date = new Date(dateInfo.startStr)
    // Format as datetime-local (YYYY-MM-DDTHH:mm)
    const year = date.getFullYear()
    const month = String(date.getMonth() + 1).padStart(2, '0')
    const day = String(date.getDate()).padStart(2, '0')
    const hours = String(date.getHours()).padStart(2, '0')
    const minutes = String(date.getMinutes()).padStart(2, '0')
    setFieldValue('scheduled_at', `${year}-${month}-${day}T${hours}:${minutes}`)
  }
}, { immediate: true })

// Pre-fill prospect if provided
watch(() => props.prospectId, (id) => {
  if (id && props.isOpen) {
    setFieldValue('prospect_id', id)
  }
}, { immediate: true })

// Pre-fill property if provided
watch(() => props.propertyId, (id) => {
  if (id && props.isOpen) {
    setFieldValue('property_id', id)
  }
}, { immediate: true })

const loadProspects = async () => {
  isLoadingProspects.value = true
  try {
    const response = await prospectApi.getProspects({ page_size: 100 })
    prospects.value = response.data.prospects || []
  } catch (error) {
    console.error('Failed to load prospects:', error)
  } finally {
    isLoadingProspects.value = false
  }
}

const loadProperties = async () => {
  isLoadingProperties.value = true
  try {
    properties.value = await propertyApi.getLeasableProperties()
  } catch (error) {
    console.error('Failed to load properties:', error)
  } finally {
    isLoadingProperties.value = false
  }
}

watch(() => props.isOpen, (isOpen) => {
  if (isOpen) {
    if (props.activityType === 'visit' || props.activityType === 'interview') {
      loadProspects()
    }
    if (props.activityType === 'visit') {
      loadProperties()
    }
  }
})

const activityTitle = computed(() => {
  switch (props.activityType) {
    case 'visit':
      return t('prospects.activities.scheduleVisit', 'Schedule Property Visit')
    case 'interview':
      return t('prospects.activities.scheduleInterview', 'Schedule Interview')
    case 'delivery':
      return t('prospects.activities.scheduleDelivery', 'Schedule Delivery')
    default:
      return t('prospects.activities.scheduleActivity', 'Schedule Activity')
  }
})

const onSubmit = handleSubmit(async (values) => {
  isSubmitting.value = true
  try {
    // Format the datetime for API
    const scheduledDateTime = new Date(values.scheduled_at).toISOString()

    emit('success', {
      scheduled_at: scheduledDateTime,
      duration: values.duration,
      notes: values.notes || undefined,
      prospect_id: values.prospect_id || undefined,
      property_id: values.property_id || undefined,
    })

    resetForm()
    emit('close')

    toast.success({
      key: 'toasts.prospect.activityScheduled',
      fallback: 'Activity scheduled successfully',
    }, { timeout: 3000 })
  } catch (error) {
    console.error('Failed to schedule activity:', error)
    toast.error({
      key: 'toasts.prospect.activityScheduleFailed',
      fallback: 'Failed to schedule activity',
    }, { timeout: 5000 })
  } finally {
    isSubmitting.value = false
  }
})

const handleClose = () => {
  resetForm()
  emit('close')
}

// Get minimum datetime (now)
const minDateTime = computed(() => {
  const now = new Date()
  now.setMinutes(now.getMinutes() - now.getTimezoneOffset())
  return now.toISOString().slice(0, 16)
})
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm"
    @click.self="handleClose"
  >
    <div class="bg-card border border-border rounded-2xl shadow-xl w-full max-w-md mx-4 max-h-[90vh] overflow-y-auto">
      <!-- Header -->
      <div class="flex items-center justify-between p-6 border-b border-border">
        <div class="flex items-center gap-3">
          <Calendar class="w-5 h-5 text-primary" />
          <h2 class="text-xl font-semibold text-foreground">{{ activityTitle }}</h2>
        </div>
        <button
          @click="handleClose"
          class="p-1 rounded-md hover:bg-accent transition-colors"
        >
          <X class="w-5 h-5 text-muted-foreground" />
        </button>
      </div>

      <!-- Form -->
      <form @submit.prevent="onSubmit" class="p-6 space-y-6">
        <!-- Prospect Selection (for visits and interviews) -->
        <div v-if="activityType === 'visit' || activityType === 'interview'">
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('prospects.activities.selectProspect', 'Select Prospect') }}
            <span class="text-red-500">*</span>
          </label>
          <select
            v-model="formProspectId"
            :disabled="isLoadingProspects || !!props.prospectId"
            class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
            :class="prospectIdError ? 'border-red-500 focus:ring-red-500' : 'border-zinc-200/60 focus:ring-primary'"
          >
            <option value="">{{ t('common.placeholders.select', 'Select a prospect...') }}</option>
            <option
              v-for="prospect in prospects"
              :key="prospect.id"
              :value="prospect.id"
            >
              {{ prospect.first_name }} {{ prospect.last_name }} ({{ prospect.email }})
            </option>
          </select>
          <p v-if="prospectIdError" class="text-sm text-red-500 mt-1">{{ prospectIdError }}</p>
        </div>

        <!-- Property Selection (for visits) -->
        <div v-if="activityType === 'visit'">
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('prospects.activities.selectProperty', 'Select Property') }}
            <span class="text-red-500">*</span>
          </label>
          <select
            v-model="formPropertyId"
            :disabled="isLoadingProperties || !!props.propertyId"
            class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
            :class="propertyIdError ? 'border-red-500 focus:ring-red-500' : 'border-zinc-200/60 focus:ring-primary'"
          >
            <option value="">{{ t('common.placeholders.select', 'Select a property...') }}</option>
            <option
              v-for="property in properties"
              :key="property.id"
              :value="property.id"
            >
              {{ property.title || property.address?.street }} - {{ property.address?.city }}
            </option>
          </select>
          <p v-if="propertyIdError" class="text-sm text-red-500 mt-1">{{ propertyIdError }}</p>
        </div>

        <!-- Scheduled Date/Time -->
        <div>
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('prospects.activities.scheduledDateTime', 'Scheduled Date & Time') }}
            <span class="text-red-500">*</span>
          </label>
          <input
            v-model="scheduledAt"
            type="datetime-local"
            :min="minDateTime"
            class="w-full px-3 py-2 border rounded-md focus:outline-none focus:ring-2 text-foreground bg-background transition-colors"
            :class="scheduledAtError ? 'border-red-500 focus:ring-red-500' : 'border-zinc-200/60 focus:ring-primary'"
          />
          <p v-if="scheduledAtError" class="text-sm text-red-500 mt-1">{{ scheduledAtError }}</p>
        </div>

        <!-- Duration -->
        <div>
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('prospects.activities.duration', 'Duration (minutes)') }}
          </label>
          <input
            v-model.number="duration"
            type="number"
            min="15"
            max="480"
            step="15"
            class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors"
            :class="durationError ? 'border-red-500 focus:ring-red-500' : ''"
          />
          <p v-if="durationError" class="text-sm text-red-500 mt-1">{{ durationError }}</p>
          <p class="text-xs text-muted-foreground mt-1">
            {{ t('prospects.activities.durationHint', 'Default: 30 minutes') }}
          </p>
        </div>

        <!-- Notes -->
        <div>
          <label class="block text-sm font-medium text-foreground mb-2">
            {{ t('prospects.activities.notes', 'Notes') }}
            {{ t('common.optional', '(Optional)') }}
          </label>
          <textarea
            v-model="notes"
            rows="3"
            :placeholder="t('prospects.activities.notesPlaceholder', 'Add any additional notes...')"
            class="w-full px-3 py-2 border border-zinc-200/60 rounded-md focus:outline-none focus:ring-2 focus:ring-primary text-foreground bg-background transition-colors resize-y"
          ></textarea>
        </div>

        <!-- Actions -->
        <div class="flex justify-end gap-3 pt-4 border-t border-border">
          <button
            type="button"
            @click="handleClose"
            class="px-4 py-2 rounded-md border border-zinc-200/60 hover:bg-accent transition-colors text-sm font-medium"
          >
            {{ t('common.buttons.cancel', 'Cancel') }}
          </button>
          <button
            type="submit"
            :disabled="isSubmitting"
            class="px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            <span v-if="isSubmitting">
              {{ t('prospects.activities.scheduling', 'Scheduling...') }}
            </span>
            <span v-else>
              {{ t('prospects.activities.schedule', 'Schedule') }}
            </span>
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

