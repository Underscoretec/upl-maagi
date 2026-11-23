<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import { Calendar } from 'lucide-vue-next'
import ScheduleCalendar from '@/components/schedules/ScheduleCalendar.vue'
import GoogleCalendarEventModal from '@/components/schedules/GoogleCalendarEventModal.vue'
import Breadcrumb from '@/components/ui/Breadcrumb.vue'
import PageTitle from '@/components/ui/PageTitle.vue'
import { toast } from '@/utils/toast'
import { schedulesApi } from '@/services/schedulesApi'
import type { TenantSchedule, ScheduleDefinition, CreateCalendarEventRequest, CreateScheduleRequest } from '@/types/schedule'
import { useRolePermissions } from '@/composables/useRolePermissions'
import { useEventBus } from '@/composables/useEventBus'

const { t } = useTranslation()
const { can } = useRolePermissions()
const { on, off } = useEventBus()
const canCreateSchedule = computed(() => can('schedules:*') || can('schedules:write'))

const schedules = ref<TenantSchedule[]>([])
const scheduleDefinitions = ref<ScheduleDefinition[]>([])
const isLoading = ref(true)

const showScheduleModal = ref(false)
const selectedSchedule = ref<TenantSchedule | null>(null)

const breadcrumbItems = computed(() => [
  {
    label: t('schedules.calendar.title', 'Schedules Calendar'),
    path: '/schedules',
  },
])

const loadSchedules = async () => {
  isLoading.value = true
  try {
    const response = await schedulesApi.getSchedules({ limit: 100 })
    schedules.value = response.data.schedules || []
  } catch (error) {
    console.error('Failed to load schedules:', error)
    toast.error({
      key: 'toasts.schedules.loadFailed',
      fallback: 'Failed to load schedules',
    }, { timeout: 5000 })
  } finally {
    isLoading.value = false
  }
}

const loadScheduleDefinitions = async () => {
  try {
    const response = await schedulesApi.getScheduleDefinitions({ active_only: true })
    scheduleDefinitions.value = response.data.definitions || []
  } catch (error) {
    console.error('Failed to load schedule definitions:', error)
  }
}

const handleCreateSchedule = () => {
  selectedSchedule.value = null
  showScheduleModal.value = true
}

const handleScheduleEventSave = async (eventData: {
  definition_id?: string
  selectedDefinitionId?: string
  title?: string
  name?: string
  description?: string
  showRecurrence?: boolean
  recurrencePattern?: string
  recurrence?: string
  timezone?: string
  config?: Record<string, unknown>
  startDate?: Date | string
  endDate?: Date | string
  start?: string
  end?: string
  eventStartTime?: string
  eventEndTime?: string
  allDay?: boolean
  isAllDay?: boolean
  location?: string
  recipients?: string[]
  reminderMinutes?: number
}) => {
  try {
    const recurrencePattern = eventData.recurrence || eventData.recurrencePattern
    const hasRecurrence = recurrencePattern && recurrencePattern.trim() !== '' && (eventData.showRecurrence !== false)
    const isOneTime = !hasRecurrence

    const eventStartTime = isOneTime
      ? (eventData.start || eventData.eventStartTime || (eventData.startDate ? new Date(eventData.startDate).toISOString() : undefined))
      : undefined

    const eventEndTime = isOneTime
      ? (eventData.end || eventData.eventEndTime || (eventData.endDate ? new Date(eventData.endDate).toISOString() : undefined))
      : undefined

    let endDate = eventData.end || (eventData.endDate ? new Date(eventData.endDate).toISOString() : undefined)
    if (hasRecurrence && endDate) {
      const startDate = new Date(eventData.start || eventData.startDate || new Date())
      const oneYearLater = new Date(startDate)
      oneYearLater.setFullYear(oneYearLater.getFullYear() + 1)
      const eventEndDate = new Date(endDate)
      if (eventEndDate <= oneYearLater) {
        endDate = oneYearLater.toISOString()
      }
    }

    // Backend cannot convert one-time to recurring (no cron job to unregister).
    const isOneTimeSchedule = selectedSchedule.value && (selectedSchedule.value.occurrence_type === 'one_time' || !selectedSchedule.value.cron_expression || selectedSchedule.value.cron_expression.trim() === '')
    if (selectedSchedule.value && isOneTimeSchedule && hasRecurrence) {
      toast.error(t('schedules.errors.cannotConvertToRecurring', 'One-time schedules cannot be converted to recurring. Create a new schedule for a recurring version.'))
      return
    }

    const startDateVal = eventData.start || (eventData.startDate ? new Date(eventData.startDate).toISOString() : undefined)
    const scheduleData: Record<string, unknown> = {
      definition_id: eventData.definition_id || eventData.selectedDefinitionId || '',
      name: eventData.title || eventData.name || '',
      description: eventData.description || '',
      config: {
        ...(eventData.config || {}),
        start_date: startDateVal,
        end_date: endDate,
        ...(((eventData as { schedule_type?: string }).schedule_type === 'invoice_generation') ? { invoice_config: {} } : {}),
      },
      start_date: startDateVal,
      end_date: endDate,
      calendar_event_type: 'meeting',
      event_title: eventData.title || eventData.name || '',
      event_description: eventData.description || '',
      event_location: eventData.location || '',
      event_start_time: eventStartTime,
      event_end_time: eventEndTime,
      is_all_day: eventData.isAllDay || eventData.allDay || false,
      event_attendees: eventData.recipients || [],
      event_reminder_minutes: eventData.reminderMinutes || undefined,
    }
    if (!isOneTimeSchedule) {
      scheduleData.occurrence_type = hasRecurrence ? 'recurring' : 'one_time'
      scheduleData.cron_expression = hasRecurrence ? recurrencePattern.trim() : undefined
      scheduleData.timezone = eventData.timezone || Intl.DateTimeFormat().resolvedOptions().timeZone
    }

    if (selectedSchedule.value) {
      await schedulesApi.updateSchedule(selectedSchedule.value.id, scheduleData)
      toast.success({
        key: 'toasts.schedule.updated',
        fallback: t('schedules.messages.updated', 'Schedule updated successfully'),
      }, { timeout: 3000 })
    } else {
      // Use /schedules/events endpoint for one-time calendar events
      if (isOneTime && eventStartTime && eventEndTime) {
        const definitionId = eventData.definition_id || eventData.selectedDefinitionId

        // Check if recipients are required for this definition
        let definition = scheduleDefinitions.value.find(
          (def: ScheduleDefinition) => def.id === definitionId
        )

        // If definition not found in cache, try to fetch it
        if (!definition && definitionId) {
          try {
            const defResponse = await schedulesApi.getScheduleDefinitions({ active_only: true })
            definition = defResponse.data.definitions.find(
              (def: ScheduleDefinition) => def.id === definitionId
            )
          } catch (error) {
            console.warn('Could not fetch definition:', error)
          }
        }

        const requiresRecipients = definition?.required_fields?.includes('recipients') || false

        // Validate that recipients are provided if required
        if (requiresRecipients && (!eventData.recipients || eventData.recipients.length === 0)) {
          toast.error(t('schedules.errors.recipientsRequired', 'Please select at least one recipient'))
          return
        }

        // Build config - backend validates config against definition's required_fields (e.g. start_date, invoice_config)
        const eventConfig: Record<string, unknown> = {
          start_date: eventStartTime,
          end_date: eventEndTime,
        }
        if (definition?.schedule_type === 'invoice_generation' || definition?.required_fields?.includes('invoice_config')) {
          eventConfig.invoice_config = eventConfig.invoice_config ?? {}
        }
        if (Array.isArray(eventData.recipients) && eventData.recipients.length > 0) {
          eventConfig.recipients = eventData.recipients
        } else if (requiresRecipients) {
          eventConfig.recipients = []
        }

        const calendarEventData: CreateCalendarEventRequest = {
          definition_id: definitionId || undefined,
          start_date: eventStartTime,
          end_date: eventEndTime,
          event_title: eventData.title || eventData.name || '',
          event_description: eventData.description || '',
          event_location: eventData.location || '',
          event_start_time: eventStartTime,
          event_end_time: eventEndTime,
          is_all_day: eventData.isAllDay || eventData.allDay || false,
          event_reminder_minutes: eventData.reminderMinutes || undefined,
          calendar_event_type: 'meeting',
          config: definitionId ? eventConfig : undefined,
        }
        await schedulesApi.createCalendarEvent(calendarEventData)
      } else {
        // Use regular createSchedule for recurring schedules
        await schedulesApi.createSchedule(scheduleData as unknown as CreateScheduleRequest)
      }
      toast.success({
        key: 'toasts.schedule.created',
        fallback: 'Schedule created successfully',
      }, { timeout: 3000 })
    }

    showScheduleModal.value = false
    selectedSchedule.value = null
    await loadSchedules()
  } catch (error: unknown) {
    const errorObj = error as { response?: { data?: { message?: string } }; message?: string }
    console.error('Failed to save schedule:', error)
    toast.error({
      key: 'toasts.schedule.saveFailed',
      fallback: errorObj?.response?.data?.message || errorObj?.message || t('schedules.errors.saveFailed', 'Failed to save schedule'),
    }, { timeout: 5000 })
  }
}

const handleScheduleClick = (schedule: TenantSchedule) => {
  // Handle schedule click - could show details or navigate
}

// Re-fetch when schedules change from detail page or elsewhere
const refreshSchedules = () => { loadSchedules() }

onMounted(() => {
  loadSchedules()
  loadScheduleDefinitions()

  on('schedule:updated', refreshSchedules)
  on('schedule:created', refreshSchedules)
  on('schedule:deleted', refreshSchedules)
  on('schedule:paused', refreshSchedules)
  on('schedule:resumed', refreshSchedules)
})

onUnmounted(() => {
  off('schedule:updated', refreshSchedules)
  off('schedule:created', refreshSchedules)
  off('schedule:deleted', refreshSchedules)
  off('schedule:paused', refreshSchedules)
  off('schedule:resumed', refreshSchedules)
})
</script>

<template>
  <div class="max-w-7xl mx-auto">
    <!-- Breadcrumb -->
    <Breadcrumb :items="breadcrumbItems" />

    <!-- Header -->
    <div class="mb-6">
      <PageTitle
        :title="t('schedules.calendar.title', 'Schedules Calendar')"
        :description="t('schedules.calendar.subtitle', 'View and manage all scheduled activities')"
        size="lg"
      >
        <template #actions>
          <button
            v-if="canCreateSchedule"
            @click="handleCreateSchedule"
            class="inline-flex items-center gap-2 px-4 py-2 rounded-md bg-primary text-white hover:bg-primary/90 transition-colors text-sm font-medium"
          >
            <Calendar class="w-4 h-4" />
            {{ t('schedules.createButton', 'Create Schedule') }}
          </button>
        </template>
      </PageTitle>
    </div>

    <!-- Calendar View -->
    <div class="bg-white border border-zinc-200 rounded-lg p-6 shadow-sm transition-shadow">
      <div v-if="isLoading" class="flex items-center justify-center min-h-[60vh]">
        <div class="animate-spin rounded-full h-12 w-12 border-4 border-zinc-200 border-t-primary"></div>
      </div>

      <div v-else>
        <ScheduleCalendar
          :schedules="schedules"
          :schedule-definitions="scheduleDefinitions"
          :use-api="true"
          @event-click="handleScheduleClick"
        />
      </div>
    </div>

    <!-- Schedule Creation Modal -->
    <GoogleCalendarEventModal
      :is-open="showScheduleModal"
      :schedule="selectedSchedule"
      @close="showScheduleModal = false; selectedSchedule = null"
      @save="handleScheduleEventSave"
    />
  </div>
</template>
