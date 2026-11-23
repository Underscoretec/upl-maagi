<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTranslation } from 'i18next-vue'
import { schedulesApi } from '@/services/schedulesApi'
import type { TenantSchedule, ScheduleDefinition } from '@/types/schedule'
import { ArrowLeft, Edit, Play, Pause, Trash2, Clock, Calendar, CheckCircle, XCircle, Repeat, MapPin, FileText, CalendarDays, Settings, TrendingUp, AlertCircle } from 'lucide-vue-next'
import PageHeader from '@/components/ui/PageHeader.vue'
import Button from '@/components/ui/Button.vue'
import Card from '@/components/ui/card/Card.vue'
import CardContent from '@/components/ui/card/CardContent.vue'
import CardHeader from '@/components/ui/card/CardHeader.vue'
import CardTitle from '@/components/ui/card/CardTitle.vue'
import GoogleCalendarEventModal from '@/components/schedules/GoogleCalendarEventModal.vue'
import { toast } from '@/utils/toast'
import { customConfirm } from '@/utils/confirm'

const route = useRoute()
const router = useRouter()
const { t } = useTranslation()

const schedule = ref<TenantSchedule | null>(null)
const scheduleDefinition = ref<ScheduleDefinition | null>(null)
const isLoading = ref(true)
const isPausing = ref(false)
const isResuming = ref(false)
const showEditModal = ref(false)
const selectedDateForEvent = ref<Date>(new Date())
const selectedStartTime = ref<string>('09:00')
const selectedEndTime = ref<string>('10:00')

const scheduleId = computed(() => route.params.id as string)

const breadcrumbItems = computed(() => [
  { label: t('schedules.title', 'Schedules'), path: '/schedules' },
  { label: schedule.value?.name || t('schedules.detail', 'Schedule Detail') },
])

const loadSchedule = async () => {
  isLoading.value = true
  try {
    const response = await schedulesApi.getScheduleById(scheduleId.value)
    schedule.value = response.data

    // Load schedule definition to get its name/description
    if (schedule.value?.schedule_definition_id) {
      try {
        const definitionsResponse = await schedulesApi.getScheduleDefinitions({ active_only: true })
        const definition = definitionsResponse.data.definitions.find(
          (def: ScheduleDefinition) => def.id === schedule.value?.schedule_definition_id
        )
        if (definition) {
          scheduleDefinition.value = definition
        }
      } catch (error) {
        console.error('Failed to load schedule definition:', error)
        // Don't fail the whole page if definition can't be loaded
      }
    }
  } catch (error) {
    console.error('Failed to load schedule:', error)
    toast.error(t('schedules.errors.loadFailed', 'Failed to load schedule'))
    router.push('/schedules')
  } finally {
    isLoading.value = false
  }
}

const formatDate = (dateString: string | null | undefined) => {
  if (!dateString) return '-'
  return new Date(dateString).toLocaleString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const handlePause = async () => {
  if (!schedule.value) return

  // Prevent pausing one-time schedules
  if (schedule.value.occurrence_type === 'one_time') {
    toast.error(
      t(
        'schedules.errors.cannotPauseOneTime',
        'One-time schedules cannot be paused. Only recurring schedules can be paused and resumed.',
      ),
    )
    return
  }

  isPausing.value = true
  try {
    await schedulesApi.pauseSchedule(schedule.value.id)
    await loadSchedule()
  } catch (error) {
    console.error('Failed to pause schedule:', error)
  } finally {
    isPausing.value = false
  }
}

const canResumeSchedule = computed(() => {
  if (!schedule.value) return false

  // One-time events cannot be resumed
  if (schedule.value.occurrence_type === 'one_time') {
    return false
  }

  // Recurring schedules must have a valid cron expression
  if (!schedule.value.cron_expression || schedule.value.cron_expression.trim() === '') {
    return false
  }

  // Validate cron expression format (must have 5 parts)
  const cronParts = schedule.value.cron_expression.trim().split(/\s+/)
  if (cronParts.length !== 5) {
    return false
  }

  return true
})

const getResumeButtonTooltip = computed(() => {
  if (!schedule.value) return ''

  if (schedule.value.occurrence_type === 'one_time') {
    return t('schedules.actions.cannotResumeOneTime', 'One-time events cannot be resumed')
  }

  if (!schedule.value.cron_expression || schedule.value.cron_expression.trim() === '') {
    return t('schedules.actions.cannotResumeWithoutCron', 'This recurring schedule is missing a recurrence pattern and cannot be resumed. Please delete and recreate it with a proper recurrence pattern.')
  }

  const cronParts = schedule.value.cron_expression.trim().split(/\s+/)
  if (cronParts.length !== 5) {
    return t('schedules.actions.invalidCronFormat', 'This recurring schedule has an invalid recurrence pattern and cannot be resumed. Please delete and recreate it with a proper recurrence pattern.')
  }

  return t('schedules.actions.resume', 'Resume')
})

const handleResume = async () => {
  if (!schedule.value) return

  // Validate before attempting to resume
  if (!canResumeSchedule.value) {
    if (schedule.value.occurrence_type === 'one_time') {
      toast.error(
        t(
          'schedules.errors.cannotResumeOneTime',
          'Cannot resume one-time events. One-time events cannot be paused or resumed.',
        ),
      )
    } else if (!schedule.value.cron_expression || schedule.value.cron_expression.trim() === '') {
      toast.error(
        t(
          'schedules.errors.cannotResumeWithoutCron',
          'Cannot resume schedule: This recurring schedule is missing a recurrence pattern. This schedule was created without a valid recurrence pattern and cannot be resumed. Please delete this schedule and create a new one with a proper recurrence pattern.',
        ),
      )
    } else {
      toast.error(
        t(
          'schedules.errors.invalidCronFormat',
          'Cannot resume schedule: invalid cron expression format. This schedule has a malformed recurrence pattern and cannot be resumed.',
        ),
      )
    }
    return
  }

  isResuming.value = true
  try {
    await schedulesApi.resumeSchedule(schedule.value.id)
    await loadSchedule()
    toast.success(t('schedules.toasts.resumed', 'Schedule resumed successfully'))
  } catch (error) {
    console.error('Failed to resume schedule:', error)
    // Error toast is already shown by schedulesApi
  } finally {
    isResuming.value = false
  }
}

const handleDelete = async () => {
  if (!schedule.value) return
  const confirmed = await customConfirm(
    t('schedules.confirmDelete', 'Are you sure you want to delete this schedule?'),
    {
      title: t('schedules.deleteTitle', 'Delete Schedule'),
      type: 'danger',
      confirmText: t('common.buttons.delete', 'Delete'),
      cancelText: t('common.buttons.cancel', 'Cancel'),
    }
  )
  if (!confirmed) {
    return
  }

  try {
    await schedulesApi.deleteSchedule(schedule.value.id)
    router.push('/schedules')
  } catch (error) {
    console.error('Failed to delete schedule:', error)
  }
}

const handleViewHistory = () => {
  router.push(`/schedules/${scheduleId.value}/history`)
}

// Get human-readable description from cron expression
const getCronDescription = (cronExpression: string | null | undefined): string => {
  if (!cronExpression || cronExpression.trim() === '') {
    return ''
  }

  const parts = cronExpression.trim().split(/\s+/)
  if (parts.length !== 5) {
    return ''
  }

  const [minute, hour, day, month, weekday] = parts

  // Validate all parts exist
  if (!minute || !hour || !day || !month || !weekday) {
    return ''
  }

  // Convert 24-hour to 12-hour format
  const hour24 = parseInt(hour)
  if (isNaN(hour24)) return ''

  const hour12 = hour24 === 0 ? 12 : hour24 > 12 ? hour24 - 12 : hour24
  const amPm = hour24 >= 12 ? 'PM' : 'AM'
  const min = parseInt(minute) || 0
  const timeStr = `${hour12}:${min.toString().padStart(2, '0')} ${amPm}`

  const weekdayNames = [
    t('schedules.cron.days.sunday', 'Sunday'),
    t('schedules.cron.days.monday', 'Monday'),
    t('schedules.cron.days.tuesday', 'Tuesday'),
    t('schedules.cron.days.wednesday', 'Wednesday'),
    t('schedules.cron.days.thursday', 'Thursday'),
    t('schedules.cron.days.friday', 'Friday'),
    t('schedules.cron.days.saturday', 'Saturday'),
  ]
  const weekdayShortNames = [
    t('schedules.cron.daysShort.sun', 'Sun'),
    t('schedules.cron.daysShort.mon', 'Mon'),
    t('schedules.cron.daysShort.tue', 'Tue'),
    t('schedules.cron.daysShort.wed', 'Wed'),
    t('schedules.cron.daysShort.thu', 'Thu'),
    t('schedules.cron.daysShort.fri', 'Fri'),
    t('schedules.cron.daysShort.sat', 'Sat'),
  ]

  // Daily: * * * * *
  if (day === '*' && month === '*' && weekday === '*') {
    return t('schedules.cron.daily', { time: timeStr, defaultValue: `Daily at ${timeStr}` })
  }

  // Weekly: * * * * 1 (or comma-separated weekdays)
  if (day === '*' && month === '*' && weekday !== '*') {
    if (weekday.includes(',')) {
      const days = weekday.split(',').map(d => {
        const dayNum = parseInt(d.trim())
        return !isNaN(dayNum) && dayNum >= 0 && dayNum <= 6 ? weekdayShortNames[dayNum] : null
      }).filter(Boolean)
      return days.length > 0
        ? t('schedules.cron.weeklyOn', { days: days.join(', '), time: timeStr, defaultValue: `Weekly on ${days.join(', ')} at ${timeStr}` })
        : t('schedules.cron.weekly', { time: timeStr, defaultValue: `Weekly at ${timeStr}` })
    } else {
      const dayNum = parseInt(weekday)
      if (!isNaN(dayNum) && dayNum >= 0 && dayNum <= 6) {
        return t('schedules.cron.every', { day: weekdayNames[dayNum], time: timeStr, defaultValue: `Every ${weekdayNames[dayNum]} at ${timeStr}` })
      }
      return t('schedules.cron.weekly', { time: timeStr, defaultValue: `Weekly at ${timeStr}` })
    }
  }

  // Monthly: * * 1 * * (day of month)
  if (day !== '*' && month === '*' && weekday === '*') {
    const dayNum = parseInt(day)
    if (!isNaN(dayNum)) {
      return t('schedules.cron.monthly', { day: dayNum, time: timeStr, defaultValue: `Monthly on day ${dayNum} at ${timeStr}` })
    }
    return t('schedules.cron.monthlyAt', { time: timeStr, defaultValue: `Monthly at ${timeStr}` })
  }

  // Yearly: * * 1 1 * (day and month)
  if (day !== '*' && month !== '*' && weekday === '*') {
    const monthNames = [
      t('schedules.cron.months.jan', 'Jan'),
      t('schedules.cron.months.feb', 'Feb'),
      t('schedules.cron.months.mar', 'Mar'),
      t('schedules.cron.months.apr', 'Apr'),
      t('schedules.cron.months.may', 'May'),
      t('schedules.cron.months.jun', 'Jun'),
      t('schedules.cron.months.jul', 'Jul'),
      t('schedules.cron.months.aug', 'Aug'),
      t('schedules.cron.months.sep', 'Sep'),
      t('schedules.cron.months.oct', 'Oct'),
      t('schedules.cron.months.nov', 'Nov'),
      t('schedules.cron.months.dec', 'Dec'),
    ]
    const dayNum = parseInt(day)
    const monthNum = parseInt(month)
    if (!isNaN(dayNum) && !isNaN(monthNum) && monthNum >= 1 && monthNum <= 12) {
      return t('schedules.cron.yearly', { month: monthNames[monthNum - 1], day: dayNum, time: timeStr, defaultValue: `Yearly on ${monthNames[monthNum - 1]} ${dayNum} at ${timeStr}` })
    }
    return t('schedules.cron.yearlyAt', { time: timeStr, defaultValue: `Yearly at ${timeStr}` })
  }

  return t('schedules.cron.recurring', { time: timeStr, defaultValue: `Recurring at ${timeStr}` })
}

// Get schedule definition name/description
const scheduleDefinitionName = computed(() => {
  const schedType = scheduleDefinition.value?.schedule_type || schedule.value?.schedule_type
  const fallback = scheduleDefinition.value?.name || scheduleDefinition.value?.description || schedType || 'general'
  if (schedType) {
    return t(`schedules.types.${schedType}`, fallback)
  }
  return fallback
})

const handleEdit = () => {
  if (!schedule.value) return

  // Set initial date/time from schedule
  if (schedule.value.event_start_time) {
    const startDate = new Date(schedule.value.event_start_time)
    selectedDateForEvent.value = startDate
    selectedStartTime.value = `${startDate.getHours().toString().padStart(2, '0')}:${startDate.getMinutes().toString().padStart(2, '0')}`
  } else if (schedule.value.start_date) {
    selectedDateForEvent.value = new Date(schedule.value.start_date)
  }

  if (schedule.value.event_end_time) {
    const endDate = new Date(schedule.value.event_end_time)
    selectedEndTime.value = `${endDate.getHours().toString().padStart(2, '0')}:${endDate.getMinutes().toString().padStart(2, '0')}`
  }

  showEditModal.value = true
}

const handleEventSave = async (eventData: any) => {
  if (!schedule.value) return

  try {
    // Validate recurrence/cron expression
    const hasRecurrence = eventData.recurrence && eventData.recurrence.trim() !== ''

    // For recurring schedules, end_date should be when recurrence stops
    let endDate = eventData.end
    if (hasRecurrence) {
      const startDate = new Date(eventData.start)
      const oneYearLater = new Date(startDate)
      oneYearLater.setFullYear(oneYearLater.getFullYear() + 1)
      const eventEndDate = new Date(eventData.end)
      endDate = eventEndDate > oneYearLater ? eventData.end : oneYearLater.toISOString()
    }

    // Build config: start from existing config, then overlay new values.
    // Remove stale date fields from config — they belong at the top-level request.
    const config: Record<string, unknown> = {}
    if (schedule.value.config && typeof schedule.value.config === 'object') {
      Object.assign(config, schedule.value.config)
    }
    // Strip date fields from config so old values don't shadow the top-level ones
    delete config.start_date
    delete config.end_date
    // Overlay new recipients if provided
    if (eventData.recipients && eventData.recipients.length > 0) {
      config.recipients = eventData.recipients
    }

    // Backend cannot convert one-time to recurring (no cron job to unregister).
    const isOneTimeSchedule = schedule.value.occurrence_type === 'one_time' || !schedule.value.cron_expression || schedule.value.cron_expression.trim() === ''
    if (isOneTimeSchedule && hasRecurrence) {
      toast.error(t('schedules.errors.cannotConvertToRecurring', 'One-time schedules cannot be converted to recurring. Create a new schedule for a recurring version.'))
      return
    }

    // Ensure end_date is always after start_date
    const startDt = new Date(eventData.start)
    const endDt = new Date(endDate)
    if (endDt <= startDt) {
      const corrected = new Date(startDt)
      corrected.setHours(startDt.getHours() + 1)
      endDate = corrected.toISOString()
    }

    const updateRequest: Record<string, unknown> = {
      name: eventData.title,
      description: eventData.description,
      start_date: eventData.start,
      end_date: endDate,
      config: Object.keys(config).length > 0 ? config : undefined,
    }
    if (!isOneTimeSchedule) {
      updateRequest.cron_expression = hasRecurrence ? eventData.recurrence.trim() : undefined
      updateRequest.timezone = eventData.timezone
    }

    if (!isOneTimeSchedule && hasRecurrence && !updateRequest.cron_expression) {
      toast.error(t('schedules.errors.cronRequiredForRecurring', 'Recurring schedules must have a valid recurrence pattern. Please add a recurrence pattern or create as a one-time event.'))
      return
    }

    await schedulesApi.updateSchedule(schedule.value.id, updateRequest)
    toast.success(t('schedules.messages.updated', 'Schedule updated successfully'))
    showEditModal.value = false
    await loadSchedule()
  } catch (error: any) {
    console.error('Failed to update schedule:', error)
    const errorMessage = error?.response?.data?.message || error?.message || t('schedules.errors.updateFailed', 'Failed to update schedule')
    toast.error(errorMessage)
  }
}

onMounted(() => {
  loadSchedule()
})
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-7xl mx-auto">
    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-12 w-12 border-4 border-zinc-300 border-t-primary"></div>
    </div>

    <!-- Schedule Details -->
    <div v-else-if="schedule" class="space-y-6">
      <!-- Header -->
      <PageHeader
        :title="schedule.name"
        :description="schedule.description"
        :breadcrumbs="breadcrumbItems"
      >
        <template #actions>
          <div class="flex items-center gap-2 flex-wrap">
            <span
              :class="[
                'px-3 py-1 rounded-full text-sm font-medium',
                schedule.status === 'active' ? 'bg-green-100 text-green-800 border border-green-200' :
                schedule.status === 'paused' ? 'bg-yellow-100 text-yellow-800 border border-yellow-200' :
                schedule.status === 'completed' ? 'bg-primary-100 text-primary-700 border border-primary-200' :
                'bg-zinc-100 text-zinc-800 border border-zinc-200'
              ]"
            >
              {{ t(`schedules.status.${schedule.status}`, schedule.status) }}
            </span>
            <span
              class="px-3 py-1 rounded-full text-sm font-medium bg-zinc-100 text-zinc-500 border border-zinc-200"
            >
              {{ schedule.occurrence_type === 'recurring' ? t('schedules.recurring', 'Recurring') : t('schedules.oneTime', 'One-time') }}
            </span>
          <!-- Only show Pause button for active recurring schedules -->
          <Button
            v-if="schedule.status === 'active' && schedule.occurrence_type === 'recurring'"
            variant="outline"
            @click="handlePause"
            :disabled="isPausing"
          >
            <Pause class="w-4 h-4 mr-2" />
            {{ t('schedules.actions.pause', 'Pause') }}
          </Button>
          <!-- Only show Resume button for paused recurring schedules that can be resumed -->
          <Button
            v-if="schedule.status === 'paused' && schedule.occurrence_type === 'recurring' && canResumeSchedule"
            variant="outline"
            @click="handleResume"
            :disabled="isResuming"
          >
            <Play class="w-4 h-4 mr-2" />
            {{ t('schedules.actions.resume', 'Resume') }}
          </Button>
          <!-- Show info message for paused one-time schedules -->
          <div
            v-if="schedule.status === 'paused' && schedule.occurrence_type === 'one_time'"
            class="flex items-center gap-2 px-3 py-2 bg-yellow-50 border border-yellow-200 rounded-md text-sm text-yellow-800"
          >
            <AlertCircle class="w-4 h-4" />
            <span>{{ t('schedules.oneTimePausedInfo', 'One-time schedules cannot be resumed once paused.') }}</span>
          </div>
          <Button variant="outline" @click="handleEdit">
            <Edit class="w-4 h-4 mr-2" />
            {{ t('schedules.actions.edit', 'Edit') }}
          </Button>
          <Button variant="outline" @click="handleViewHistory">
            <Clock class="w-4 h-4 mr-2" />
            {{ t('schedules.actions.viewHistory', 'View History') }}
          </Button>
          <Button variant="destructive" @click="handleDelete">
            <Trash2 class="w-4 h-4 mr-2" />
            {{ t('common.delete', 'Delete') }}
          </Button>
          </div>
        </template>
      </PageHeader>

      <!-- Main Content -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Left Column -->
        <div class="lg:col-span-2 space-y-6">
          <!-- Description -->
          <Card v-if="schedule.description">
            <CardHeader>
              <CardTitle class="flex items-center gap-2">
                <FileText class="w-5 h-5" />
                {{ t('common.description', 'Description') }}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p class="text-zinc-500 whitespace-pre-wrap">{{ schedule.description }}</p>
            </CardContent>
          </Card>

          <!-- Schedule Information -->
          <Card>
            <CardHeader>
              <CardTitle class="flex items-center gap-2">
                <Settings class="w-5 h-5" />
                {{ t('schedules.scheduleInformation', 'Schedule Information') }}
              </CardTitle>
            </CardHeader>
            <CardContent class="space-y-4">
              <div class="flex items-start gap-3">
                <FileText class="w-5 h-5 text-zinc-500 mt-0.5" />
                <div>
                  <div class="text-sm font-medium text-zinc-900">
                    {{ t('schedules.type', 'Schedule Type') }}
                  </div>
                  <div class="text-xs text-zinc-500">{{ scheduleDefinitionName }}</div>
                </div>
              </div>
              <div v-if="schedule.cron_expression && schedule.occurrence_type === 'recurring'" class="flex items-start gap-3">
                <Repeat class="w-5 h-5 text-zinc-500 mt-0.5" />
                <div class="flex-1">
                  <div class="text-sm font-medium text-zinc-900">
                    {{ t('schedules.recurrencePattern', 'Recurrence Pattern') }}
                  </div>
                  <div class="text-xs text-primary-600 font-medium mt-1">{{ getCronDescription(schedule.cron_expression) }}</div>
                  <div class="text-xs text-zinc-500 font-mono mt-1">{{ schedule.cron_expression }}</div>
                </div>
              </div>
              <div class="flex items-center gap-3">
                <MapPin class="w-5 h-5 text-zinc-500" />
                <div>
                  <div class="text-sm font-medium text-zinc-900">
                    {{ t('schedules.timezone', 'Timezone') }}
                  </div>
                  <div class="text-xs text-zinc-500">{{ schedule.timezone }}</div>
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- Execution Statistics -->
          <Card>
            <CardHeader>
              <CardTitle class="flex items-center gap-2">
                <TrendingUp class="w-5 h-5" />
                {{ t('schedules.executionStats', 'Execution Statistics') }}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
                <div class="text-center p-4 bg-zinc-100/50 rounded-lg">
                  <div class="text-sm text-zinc-500 mb-1">{{ t('schedules.totalExecutions', 'Total') }}</div>
                  <div class="text-2xl font-bold text-zinc-900">{{ schedule.total_executions }}</div>
                </div>
                <div class="text-center p-4 bg-green-50 rounded-lg">
                  <div class="text-sm text-zinc-500 mb-1">{{ t('schedules.successfulExecutions', 'Successful') }}</div>
                  <div class="text-2xl font-bold text-green-600">{{ schedule.successful_executions }}</div>
                </div>
                <div class="text-center p-4 bg-red-50 rounded-lg">
                  <div class="text-sm text-zinc-500 mb-1">{{ t('schedules.failedExecutions', 'Failed') }}</div>
                  <div class="text-2xl font-bold text-red-600">{{ schedule.failed_executions }}</div>
                </div>
                <div class="text-center p-4 bg-primary-50 rounded-lg">
                  <div class="text-sm text-zinc-500 mb-1">{{ t('schedules.successRate', 'Success Rate') }}</div>
                  <div class="text-2xl font-bold text-primary">{{ Math.round(schedule.success_rate) }}%</div>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        <!-- Right Column -->
        <div class="space-y-6">
          <!-- Details Card -->
          <Card>
            <CardHeader>
              <CardTitle class="flex items-center gap-2">
                <Calendar class="w-5 h-5" />
                {{ t('common.details', 'Details') }}
              </CardTitle>
            </CardHeader>
            <CardContent class="space-y-4">
              <div v-if="schedule.next_run_at" class="flex items-start gap-3">
                <Clock class="w-5 h-5 text-zinc-500 mt-0.5" />
                <div>
                  <div class="text-sm font-medium text-zinc-900">
                    {{ t('schedules.nextRun', 'Next Run') }}
                  </div>
                  <div class="text-xs text-zinc-500">{{ formatDate(schedule.next_run_at) }}</div>
                </div>
              </div>
              <div v-if="schedule.last_run_at" class="flex items-start gap-3">
                <CheckCircle class="w-5 h-5 text-zinc-500 mt-0.5" />
                <div>
                  <div class="text-sm font-medium text-zinc-900">
                    {{ t('schedules.lastRun', 'Last Run') }}
                  </div>
                  <div class="text-xs text-zinc-500">{{ formatDate(schedule.last_run_at) }}</div>
                </div>
              </div>
              <div v-if="schedule.start_date" class="flex items-start gap-3">
                <CalendarDays class="w-5 h-5 text-zinc-500 mt-0.5" />
                <div>
                  <div class="text-sm font-medium text-zinc-900">
                    {{ t('schedules.startDate', 'Start Date') }}
                  </div>
                  <div class="text-xs text-zinc-500">{{ formatDate(schedule.start_date) }}</div>
                </div>
              </div>
              <div v-if="schedule.end_date" class="flex items-start gap-3">
                <CalendarDays class="w-5 h-5 text-zinc-500 mt-0.5" />
                <div>
                  <div class="text-sm font-medium text-zinc-900">
                    {{ t('schedules.endDate', 'End Date') }}
                  </div>
                  <div class="text-xs text-zinc-500">{{ formatDate(schedule.end_date) }}</div>
                </div>
              </div>
            </CardContent>
          </Card>

          <!-- Timeline Card -->
          <Card>
            <CardHeader>
              <CardTitle class="flex items-center gap-2">
                <Clock class="w-5 h-5" />
                {{ t('common.timeline', 'Timeline') }}
              </CardTitle>
            </CardHeader>
            <CardContent class="space-y-4">
              <div class="flex items-start gap-3">
                <Clock class="w-5 h-5 text-zinc-500 mt-0.5" />
                <div>
                  <div class="text-sm font-medium text-zinc-900">
                    {{ t('common.created', 'Created') }}
                  </div>
                  <div class="text-xs text-zinc-500">{{ formatDate(schedule.created_at) }}</div>
                </div>
              </div>
              <div class="flex items-start gap-3">
                <Clock class="w-5 h-5 text-zinc-500 mt-0.5" />
                <div>
                  <div class="text-sm font-medium text-zinc-900">
                    {{ t('common.updated', 'Last Updated') }}
                  </div>
                  <div class="text-xs text-zinc-500">{{ formatDate(schedule.updated_at) }}</div>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>

    <!-- Not Found -->
    <div v-else class="text-center py-12">
      <h2 class="text-xl font-semibold text-zinc-900 mb-2">
        {{ t('schedules.notFound', 'Schedule Not Found') }}
      </h2>
      <p class="text-zinc-500 mb-4">
        {{ t('schedules.notFoundMessage', 'The schedule you\'re looking for doesn\'t exist.') }}
      </p>
      <button
        @click="router.push('/schedules')"
        class="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium rounded-md bg-primary text-white hover:bg-primary/90 transition-colors"
      >
        <ArrowLeft class="w-4 h-4" />
        {{ t('common.back', 'Back to Schedules') }}
      </button>
    </div>

    <!-- Edit Modal -->
    <GoogleCalendarEventModal
      :is-open="showEditModal"
      :initial-date="selectedDateForEvent"
      :initial-start-time="selectedStartTime"
      :initial-end-time="selectedEndTime"
      :schedule="schedule"
      @close="showEditModal = false"
      @save="handleEventSave"
    />
    </div>
  </div>
</template>

