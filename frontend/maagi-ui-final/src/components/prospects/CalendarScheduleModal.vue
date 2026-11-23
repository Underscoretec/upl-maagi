<script setup lang="ts">
import { ref, computed } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useForm, useField } from 'vee-validate'
import { toTypedSchema } from '@vee-validate/yup'
import * as yup from 'yup'
import ProspectCalendar from './ProspectCalendar.vue'
import type { DateSelectArg, EventClickArg } from '@fullcalendar/core'
import { Calendar, X, Clock } from 'lucide-vue-next'
import { toast } from '@/utils/toast'

interface ScheduledActivity {
  id: string
  title: string
  start: string
  end?: string
  type: 'visit' | 'interview' | 'delivery'
  prospectId: string
  propertyId?: string
  status?: 'scheduled' | 'completed' | 'cancelled'
}

interface Props {
  isOpen: boolean
  prospectId: string
  activityType: 'visit' | 'interview' | 'delivery'
  propertyId?: string
  existingActivities?: ScheduledActivity[]
}

const props = defineProps<Props>()

const emit = defineEmits<{
  close: []
  success: [data: { scheduled_at: string; duration: number; notes?: string }]
}>()

const { t } = useTranslation()

const selectedDate = ref<DateSelectArg | null>(null)
const showDetailsForm = ref(false)
const selectedTime = ref<string>('09:00') // Default to 9 AM

const activitySchema = yup.object({
  duration: yup.number().min(15, 'Duration must be at least 15 minutes').max(480, 'Duration cannot exceed 8 hours').default(30),
  notes: yup.string().optional(),
})

const { handleSubmit, resetForm } = useForm({
  validationSchema: toTypedSchema(activitySchema),
  initialValues: {
    duration: 30,
    notes: '',
  },
})

const { value: duration, errorMessage: durationError } = useField<number>('duration')
const { value: notes } = useField<string>('notes')

const isSubmitting = ref(false)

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

const selectedDateTime = computed(() => {
  if (!selectedDate.value) return null
  return {
    start: selectedDate.value.startStr,
    end: selectedDate.value.endStr,
    allDay: selectedDate.value.allDay,
  }
})

const handleDateSelect = (selectInfo: DateSelectArg) => {

  // Update selectedTime from the selected date
  const hours = selectInfo.start.getHours().toString().padStart(2, '0')
  const minutes = selectInfo.start.getMinutes().toString().padStart(2, '0')
  selectedTime.value = `${hours}:${minutes}`

  // If it's an all-day selection from month view, set default time
  if (selectInfo.allDay || (selectInfo.start.getHours() === 0 && selectInfo.start.getMinutes() === 0)) {
    const date = new Date(selectInfo.start)
    const timeStr = selectedTime.value || '09:00'
    const [defaultHours, defaultMinutes] = timeStr.split(':')
    date.setHours(parseInt(defaultHours || '9', 10), parseInt(defaultMinutes || '0', 10), 0, 0)
    selectInfo.start = date
    selectInfo.end = new Date(date.getTime() + 60 * 60 * 1000) // 1 hour default
    selectInfo.startStr = date.toISOString()
    selectInfo.endStr = selectInfo.end.toISOString()
    selectInfo.allDay = false
  }

  selectedDate.value = selectInfo
  showDetailsForm.value = true

  // Show feedback to user
  toast.info({
    key: 'toasts.prospect.dateSelected',
    fallback: `Date selected: ${formatSelectedTime.value || 'Please select a time'}`,
    params: { date: formatSelectedTime.value || '' },
  }, { timeout: 2000 })
}

const updateSelectedTime = () => {
  if (selectedDate.value && selectedTime.value) {
    const timeStr = selectedTime.value || '09:00'
    const [hours, minutes] = timeStr.split(':')
    const date = new Date(selectedDate.value.start)
    date.setHours(parseInt(hours || '9', 10), parseInt(minutes || '0', 10), 0, 0)

    selectedDate.value.start = date
    selectedDate.value.end = new Date(date.getTime() + duration.value * 60000)
    selectedDate.value.startStr = date.toISOString()
    selectedDate.value.endStr = selectedDate.value.end.toISOString()
  }
}

const handleEventClick = (clickInfo: EventClickArg) => {
  // Show event details or allow editing
  toast.info({
    key: 'toasts.prospect.eventClicked',
    fallback: `Event: ${clickInfo.event.title}`,
  }, { timeout: 3000 })
}

const onSubmit = handleSubmit(async (values) => {
  if (!selectedDate.value) {
    toast.error({
      key: 'toasts.prospect.noDateSelected',
      fallback: 'Please select a date and time',
    }, { timeout: 3000 })
    return
  }

  isSubmitting.value = true
  try {
    // Calculate end time based on duration
    const start = new Date(selectedDate.value.startStr)
    const end = new Date(start.getTime() + values.duration * 60000) // Add duration in milliseconds

    emit('success', {
      scheduled_at: start.toISOString(),
      duration: values.duration,
      notes: values.notes || undefined,
    })

    resetForm()
    selectedDate.value = null
    showDetailsForm.value = false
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
  selectedDate.value = null
  showDetailsForm.value = false
  emit('close')
}

const formatSelectedTime = computed(() => {
  if (!selectedDate.value) return ''
  const start = new Date(selectedDate.value.startStr)
  return start.toLocaleString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
})
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm p-4"
    @click.self="handleClose"
  >
    <div class="bg-white border border-zinc-200 rounded-2xl shadow-xl w-full max-w-4xl mx-auto max-h-[90vh] overflow-hidden flex flex-col">
      <!-- Header -->
      <div class="flex items-center justify-between p-6 border-b border-zinc-200 flex-shrink-0 bg-white">
        <div class="flex items-center gap-3">
          <Calendar class="w-5 h-5 text-primary-600" />
          <h2 class="text-xl font-semibold tracking-tight text-foreground">{{ activityTitle }}</h2>
        </div>
        <button
          @click="handleClose"
          class="p-1 rounded-2xl hover:bg-zinc-100 transition-colors"
        >
          <X class="w-5 h-5 text-zinc-600" />
        </button>
      </div>

      <!-- Content -->
      <div class="flex-1 overflow-y-auto p-6">
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <!-- Calendar -->
          <div class="space-y-4">
            <div class="flex items-center gap-2 mb-2">
              <Clock class="w-4 h-4 text-muted-foreground" />
              <p class="text-sm text-muted-foreground">
                {{ t('prospects.calendar.selectDateTime', 'Select a date and time from the calendar') }}
              </p>
            </div>
            <ProspectCalendar
              :prospect-id="prospectId"
              :activities="existingActivities || []"
              :on-date-select="handleDateSelect"
              :on-event-click="handleEventClick"
              initial-view="dayGridMonth"
              :selectable="true"
            />
          </div>

          <!-- Details Form -->
          <div class="space-y-4">
            <div v-if="selectedDateTime" class="bg-zinc-50 rounded-2xl p-4 border border-zinc-200">
              <p class="text-sm font-medium text-zinc-900 mb-2 font-sans">
                {{ t('prospects.calendar.selectedTime', 'Selected Date & Time') }}
              </p>
              <p class="text-sm text-zinc-600 font-sans">{{ formatSelectedTime }}</p>

              <!-- Time Picker (always show to allow time adjustment) -->
              <div class="mt-4">
                <label class="block text-sm font-medium text-zinc-900 mb-2 font-sans">
                  {{ t('prospects.activities.selectTime', 'Select Time') }}
                </label>
                <input
                  v-model="selectedTime"
                  type="time"
                  class="w-full px-3 py-2 border border-zinc-300 rounded-2xl focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary text-zinc-900 bg-white transition-colors font-sans"
                  @change="updateSelectedTime"
                />
              </div>
            </div>

            <form v-if="selectedDateTime" @submit.prevent="onSubmit" class="space-y-4">
              <!-- Duration -->
              <div>
                <label class="block text-sm font-medium text-zinc-900 mb-2 font-sans">
                  {{ t('prospects.activities.duration', 'Duration (minutes)') }}
                </label>
                <input
                  v-model.number="duration"
                  type="number"
                  min="15"
                  max="480"
                  step="15"
                  class="w-full px-3 py-2 border border-zinc-300 rounded-2xl focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary text-zinc-900 bg-white transition-colors font-sans"
                  :class="durationError ? 'border-red-500 focus:ring-red-500' : ''"
                />
                <p v-if="durationError" class="text-sm text-red-600 mt-1 font-sans">{{ durationError }}</p>
                <p class="text-xs text-zinc-500 mt-1 font-sans">
                  {{ t('prospects.activities.durationHint', 'Default: 30 minutes') }}
                </p>
              </div>

              <!-- Notes -->
              <div>
                <label class="block text-sm font-medium text-zinc-900 mb-2 font-sans">
                  {{ t('prospects.activities.notes', 'Notes') }}
                  <span class="text-zinc-500 font-normal">{{ t('common.optional', '(Optional)') }}</span>
                </label>
                <textarea
                  v-model="notes"
                  rows="4"
                  :placeholder="t('prospects.activities.notesPlaceholder', 'Add any additional notes...')"
                  class="w-full px-3 py-2 border border-zinc-300 rounded-2xl focus:outline-none focus:ring-2 focus:ring-primary focus:border-primary text-zinc-900 bg-white transition-colors resize-y font-sans"
                ></textarea>
              </div>

              <!-- Actions -->
              <div class="flex gap-3 pt-4 border-t border-zinc-200">
                <button
                  type="button"
                  @click="handleClose"
                  class="flex-1 px-4 py-2 rounded-2xl border border-zinc-300 bg-white text-zinc-900 hover:bg-zinc-50 transition-colors text-sm font-medium font-sans shadow-sm"
                >
                  {{ t('common.buttons.cancel', 'Cancel') }}
                </button>
                <button
                  type="submit"
                  :disabled="isSubmitting"
                  class="flex-1 px-4 py-2 rounded-2xl bg-primary-700 text-white hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed transition-colors text-sm font-medium font-sans shadow-md hover:shadow-lg"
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

            <div v-else class="text-center py-12 text-zinc-500">
              <Calendar class="w-12 h-12 mx-auto mb-4 opacity-50 text-zinc-400" />
              <p class="font-sans">{{ t('prospects.calendar.selectTimePrompt', 'Please select a date and time from the calendar') }}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

