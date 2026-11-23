<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import { useRouter } from 'vue-router'
import { useToast } from '@/composables/useToast'
import {
  Calendar,
  Plus,
  Play,
  Pause,
  Trash2,
  Eye,
  Clock,
  CheckCircle,
  XCircle,
  AlertCircle,
  Filter,
  Search,
  Table,
  CalendarDays,
  Edit,
  PlayCircle,
} from 'lucide-vue-next'
import SearchInput from '@/components/ui/SearchInput.vue'
import Button from '@/components/ui/Button.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import ActionsMenu from '@/components/ui/ActionsMenu.vue'
import type { ActionItem } from '@/components/ui/ActionsMenu.vue'
import ScheduleCalendar from '@/components/schedules/ScheduleCalendar.vue'
import ScheduleSidebar from '@/components/schedules/ScheduleSidebar.vue'
import GoogleCalendarEventModal from '@/components/schedules/GoogleCalendarEventModal.vue'
import ScheduleEventDetailsModal from '@/components/schedules/ScheduleEventDetailsModal.vue'
import { schedulesApi } from '@/services/schedulesApi'
import type { TenantSchedule, ScheduleFilters, CreateScheduleRequest, UpdateScheduleRequest, ScheduleDefinition, CreateCalendarEventRequest } from '@/types/schedule'
import { useEventBus } from '@/composables/useEventBus'
import type { DateSelectArg } from '@fullcalendar/core'
import { customConfirm } from '@/utils/confirm'
import { useRolePermissions } from '@/composables/useRolePermissions'

const { t } = useTranslation()
const router = useRouter()
const toast = useToast()
const { on } = useEventBus()
const { record403Permission, isDenied } = useRolePermissions()
const canCreateSchedule = computed(() => !isDenied('schedules:write'))

const schedules = ref<TenantSchedule[]>([])
const scheduleDefinitions = ref<ScheduleDefinition[]>([])
const totalSchedules = ref(0)
const currentPage = ref(1)
const pageSize = ref(20)
const isLoading = ref(true)

const filters = ref<ScheduleFilters>({
  status: undefined,
  limit: 20,
  offset: 0,
})

const selectedStatus = ref<string>('all')
const selectedScheduleTypes = ref<string[]>([])
const occurrenceFilter = ref<'all' | 'recurring' | 'one_time'>('all')
const showTypeFilterDropdown = ref(false)
const typeFilterContainerRef = ref<HTMLElement | null>(null)
const searchQuery = ref('')
const viewMode = ref<'table' | 'calendar'>('calendar')
const showEventModal = ref(false)
const showEventDetailsModal = ref(false)
const selectedScheduleForDetails = ref<TenantSchedule | null>(null)
const selectedDateForEvent = ref<Date | null>(null)
const selectedStartTime = ref<string>('09:00')
const selectedEndTime = ref<string>('10:00')
const editingSchedule = ref<TenantSchedule | null>(null)

const statusOptions = computed(() => [
  { value: 'all', label: t('schedules.status.all', 'All Status') },
  { value: 'active', label: t('schedules.status.active', 'Active') },
  { value: 'paused', label: t('schedules.status.paused', 'Paused') },
  { value: 'completed', label: t('schedules.status.completed', 'Completed') },
  { value: 'cancelled', label: t('schedules.status.cancelled', 'Cancelled') },
])

const statusIcons = {
  active: Play,
  paused: Pause,
  completed: CheckCircle,
  cancelled: XCircle,
}

const statusColors = {
  active: 'bg-green-100 text-green-800 border-green-200',
  paused: 'bg-yellow-100 text-yellow-800 border-yellow-200',
  completed: 'bg-primary-100 text-primary-700 border-primary-200',
  cancelled: 'bg-zinc-100 text-zinc-800 border-zinc-200',
}

const getStatusIcon = (status: string) => statusIcons[status as keyof typeof statusIcons] || Clock
const getStatusColor = (status: string) =>
  statusColors[status as keyof typeof statusColors] || 'bg-zinc-100 text-zinc-800 border-zinc-200'

// Check if a schedule can be resumed
const canResumeSchedule = (schedule: TenantSchedule): boolean => {
  // One-time events cannot be resumed
  if (schedule.occurrence_type === 'one_time') {
    return false
  }

  // Recurring schedules must have a valid cron expression
  if (!schedule.cron_expression || schedule.cron_expression.trim() === '') {
    return false
  }

  const cronParts = schedule.cron_expression.trim().split(/\s+/)
  if (cronParts.length !== 5 && cronParts.length !== 6) {
    return false
  }

  return true
}

// Get human-readable description from cron expression
const getCronDescription = (cronExpression: string | null | undefined): string => {
  if (!cronExpression || cronExpression.trim() === '') {
    return ''
  }

  const rawParts = cronExpression.trim().split(/\s+/)
  const parts = rawParts.length === 6 ? rawParts.slice(1) : rawParts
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

  const weekdayNames = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
  const weekdayShortNames = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']

  // Daily: * * * * *
  if (day === '*' && month === '*' && weekday === '*') {
    return `Daily at ${timeStr}`
  }

  // Weekly: * * * * 1 (or comma-separated weekdays)
  if (day === '*' && month === '*' && weekday !== '*') {
    if (weekday.includes(',')) {
      const days = weekday.split(',').map(d => {
        const dayNum = parseInt(d.trim())
        return !isNaN(dayNum) && dayNum >= 0 && dayNum <= 6 ? weekdayShortNames[dayNum] : null
      }).filter(Boolean)
      return days.length > 0 ? `Weekly on ${days.join(', ')} at ${timeStr}` : `Weekly at ${timeStr}`
    } else {
      const dayNum = parseInt(weekday)
      if (!isNaN(dayNum) && dayNum >= 0 && dayNum <= 6) {
        return `Every ${weekdayNames[dayNum]} at ${timeStr}`
      }
      return `Weekly at ${timeStr}`
    }
  }

  // Monthly: * * 1 * * (day of month)
  if (day !== '*' && month === '*' && weekday === '*') {
    const dayNum = parseInt(day)
    if (!isNaN(dayNum)) {
      const suffix = dayNum >= 11 && dayNum <= 13 ? 'th' :
                     dayNum % 10 === 1 ? 'st' :
                     dayNum % 10 === 2 ? 'nd' :
                     dayNum % 10 === 3 ? 'rd' : 'th'
      return `Monthly on ${dayNum}${suffix} at ${timeStr}`
    }
    return `Monthly at ${timeStr}`
  }

  // Yearly: * * 1 1 * (day and month)
  if (day !== '*' && month !== '*' && weekday === '*') {
    const monthNames = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
    const dayNum = parseInt(day)
    const monthNum = parseInt(month)
    if (!isNaN(dayNum) && !isNaN(monthNum) && monthNum >= 1 && monthNum <= 12) {
      const suffix = dayNum >= 11 && dayNum <= 13 ? 'th' :
                     dayNum % 10 === 1 ? 'st' :
                     dayNum % 10 === 2 ? 'nd' :
                     dayNum % 10 === 3 ? 'rd' : 'th'
      return `Yearly on ${monthNames[monthNum - 1]} ${dayNum}${suffix} at ${timeStr}`
    }
    return `Yearly at ${timeStr}`
  }

  return `Recurring at ${timeStr}`
}

// Get tooltip text for resume button
const getResumeButtonTooltip = (schedule: TenantSchedule): string => {
  if (schedule.occurrence_type === 'one_time') {
    return t('schedules.actions.cannotResumeOneTime', 'One-time events cannot be resumed')
  }

  if (!schedule.cron_expression || schedule.cron_expression.trim() === '') {
    return t('schedules.actions.cannotResumeMissingCron', 'Cannot resume: This recurring schedule is missing a recurrence pattern. Please delete and recreate it with a proper recurrence pattern.')
  }

  const cronParts = schedule.cron_expression.trim().split(/\s+/)
  if (cronParts.length !== 5) {
    return t('schedules.actions.cannotResumeInvalidCron', 'Cannot resume: This schedule has an invalid recurrence pattern. Please delete and recreate it.')
  }

  return t('schedules.actions.resume', 'Resume')
}

const loadScheduleDefinitions = async () => {
  try {
    const response = await schedulesApi.getScheduleDefinitions({ active_only: true })
    scheduleDefinitions.value = response.data.definitions || []
  } catch (error) {
    console.error('Failed to load schedule definitions:', error)
  }
}

const toggleScheduleType = (definitionId: string) => {
  if (selectedScheduleTypes.value.includes(definitionId)) {
    selectedScheduleTypes.value = selectedScheduleTypes.value.filter((id) => id !== definitionId)
  } else {
    selectedScheduleTypes.value = [...selectedScheduleTypes.value, definitionId]
  }
}

const getScheduleDefinitionName = (schedule: TenantSchedule): string => {
  const schedType = schedule.schedule_type || 'general'
  const definition = schedule.schedule_definition_id
    ? scheduleDefinitions.value.find((def: ScheduleDefinition) => def.id === schedule.schedule_definition_id)
    : null
  const fallback = definition?.name || schedType
  return t(`schedules.types.${schedType}`, fallback)
}

/** Next N run times for display (recurring: from next_run_at + interval; one-time: single date). */
function getNextRunTimes(schedule: TenantSchedule, n: number): string[] {
  if (schedule.occurrence_type !== 'recurring') {
    const one = schedule.event_start_time || schedule.next_run_at || schedule.start_date
    return one ? [one] : []
  }
  const start = schedule.next_run_at || schedule.start_date
  if (!start) return []

  const parts = schedule.cron_expression?.trim().split(/\s+/) ?? []
  const p = parts.length === 6 ? parts.slice(1) : parts
  let daysToAdd = 7
  if (p.length === 5) {
    const day = p[2]
    const month = p[3]
    const weekday = p[4]
    if (day === '*' && month === '*' && weekday === '*') daysToAdd = 1
    else if (day !== '*' && month === '*' && weekday === '*') daysToAdd = 30
    else if (day !== '*' && month !== '*' && weekday === '*') daysToAdd = 365
  }

  const out: string[] = []
  let d = new Date(start)
  const endDate = schedule.end_date ? new Date(schedule.end_date) : new Date(d.getTime() + 365 * 24 * 60 * 60 * 1000)
  for (let i = 0; i < n && d <= endDate; i++) {
    if (d >= new Date()) out.push(d.toISOString())
    d = new Date(d.getTime() + daysToAdd * 24 * 60 * 60 * 1000)
  }
  return out.slice(0, n)
}

const loadSchedules = async () => {
  isLoading.value = true
  try {
    const response = await schedulesApi.getSchedules({
      ...filters.value,
      limit: pageSize.value,
      offset: (currentPage.value - 1) * pageSize.value,
    })


    schedules.value = response.data.schedules || []
    totalSchedules.value = response.data.total || 0

  } catch (error: unknown) {
    const err = error as { response?: { status?: number } }
    if (err?.response?.status === 403) record403Permission('schedules:read')
    else {
      console.error('Failed to load schedules:', error)
      toast.error(t('schedules.toasts.loadFailed', 'Failed to load schedules'))
    }
    schedules.value = []
    totalSchedules.value = 0
  } finally {
    isLoading.value = false
  }
}

const filteredSchedules = computed(() => {
  const query = searchQuery.value.toLowerCase().trim()
  let filtered = schedules.value

  if (query) {
    filtered = filtered.filter(
      (schedule) =>
        schedule.name.toLowerCase().includes(query) ||
        (schedule.schedule_type || '').toLowerCase().includes(query) ||
        (schedule.event_title || '').toLowerCase().includes(query) ||
        schedule.description?.toLowerCase().includes(query),
    )
  }

  if (selectedScheduleTypes.value.length > 0 && scheduleDefinitions.value.length > 0) {
    filtered = filtered.filter((s) =>
      s.schedule_definition_id ? selectedScheduleTypes.value.includes(s.schedule_definition_id) : false,
    )
  }

  if (occurrenceFilter.value === 'recurring') {
    filtered = filtered.filter((s) => s.occurrence_type === 'recurring')
  } else if (occurrenceFilter.value === 'one_time') {
    filtered = filtered.filter((s) => s.occurrence_type === 'one_time')
  }

  return filtered
})

const totalPages = computed(() => Math.ceil(totalSchedules.value / pageSize.value))

const formatDate = (dateString: string | null | undefined) => {
  if (!dateString) return '-'
  return new Date(dateString).toLocaleDateString('en-GB', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const formatRelativeTime = (dateString: string | null | undefined) => {
  if (!dateString) return '-'
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = date.getTime() - now.getTime()
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)

  if (diffMins < 0) return 'Past'
  if (diffMins < 60) return `in ${diffMins} min`
  if (diffHours < 24) return `in ${diffHours} hours`
  return `in ${diffDays} days`
}

const handleScheduleClick = (schedule: TenantSchedule) => {
  // Show event details modal instead of navigating directly
  selectedScheduleForDetails.value = schedule
  showEventDetailsModal.value = true
}

const handleEventDetailsEdit = async (schedule: TenantSchedule) => {
  try {
    // Load full schedule details
    const response = await schedulesApi.getScheduleById(schedule.id)
    editingSchedule.value = response.data
    showEventDetailsModal.value = false
    showEventModal.value = true
  } catch (error) {
    console.error('Failed to load schedule for editing:', error)
    toast.error(t('schedules.errors.loadFailed', 'Failed to load schedule'))
  }
}

const getScheduleActions = (schedule: TenantSchedule): ActionItem[] => {
  const actions: ActionItem[] = []

  // View/Edit action
  actions.push({
    id: 'edit',
    label: t('schedules.actions.edit', 'Edit'),
    icon: Edit,
    onClick: () => handleEditSchedule(schedule, new Event('click')),
  })

  // View History
  actions.push({
    id: 'view-history',
    label: t('schedules.actions.viewHistory', 'View History'),
    icon: Eye,
    onClick: () => handleViewHistory(schedule.id, new Event('click')),
  })

  // Run now - for recurring schedules (e.g. invoice generation testing)
  if (schedule.occurrence_type === 'recurring' && schedule.status === 'active') {
    actions.push({
      id: 'run-now',
      label: t('schedules.actions.runNow', 'Run now'),
      icon: PlayCircle,
      onClick: () => handleRunScheduleNow(schedule.id, new Event('click')),
    })
  }

  // Pause/Resume action - only for recurring schedules
  if (schedule.status === 'active' && schedule.occurrence_type === 'recurring') {
    actions.push({
      id: 'pause',
      label: t('schedules.actions.pause', 'Pause'),
      icon: Pause,
      onClick: () => handlePauseSchedule(schedule.id, new Event('click')),
    })
  } else if (schedule.status === 'paused' && schedule.occurrence_type === 'recurring') {
    actions.push({
      id: 'resume',
      label: t('schedules.actions.resume', 'Resume'),
      icon: Play,
      onClick: () => handleResumeSchedule(schedule.id, new Event('click')),
      disabled: !canResumeSchedule(schedule),
    })
  }

  // Delete action
  actions.push({
    id: 'delete',
    label: t('common.delete', 'Delete'),
    icon: Trash2,
    variant: 'destructive',
    onClick: () => handleDeleteSchedule(schedule.id, new Event('click')),
  })

  return actions
}

const handleCreateSchedule = () => {
  editingSchedule.value = null
  selectedDateForEvent.value = new Date()
  selectedStartTime.value = '09:00'
  selectedEndTime.value = '10:00'
  showEventModal.value = true
}

const handleEditSchedule = async (schedule: TenantSchedule, event: Event) => {
  event.stopPropagation()
  try {
    // Load full schedule details
    const response = await schedulesApi.getScheduleById(schedule.id)
    editingSchedule.value = response.data
    showEventModal.value = true
  } catch (error) {
    console.error('Failed to load schedule for editing:', error)
    toast.error(t('schedules.errors.loadFailed', 'Failed to load schedule'))
  }
}

const handleDateSelect = (selectInfo: DateSelectArg) => {
  selectedDateForEvent.value = new Date(selectInfo.start)
  const startHour = selectInfo.start.getHours().toString().padStart(2, '0')
  const startMin = selectInfo.start.getMinutes().toString().padStart(2, '0')
  const endHour = selectInfo.end.getHours().toString().padStart(2, '0')
  const endMin = selectInfo.end.getMinutes().toString().padStart(2, '0')
  selectedStartTime.value = `${startHour}:${startMin}`
  selectedEndTime.value = `${endHour}:${endMin}`
  showEventModal.value = true
}

const handleEventSave = async (eventData: any) => {
  try {
    // If editing, use update endpoint
    if (editingSchedule.value) {
      await handleUpdateSchedule(eventData)
      return
    }

    // Use the definition_id from the event data (selected by user in modal)
    if (!eventData.definition_id) {
      toast.error(t('schedules.errors.definitionRequired', 'Please select a schedule type'))
      return
    }

    // Note: Backend handles duplicate checking and returns 409 Conflict if duplicate exists
    // We'll let the backend handle this and show appropriate error messages

    // Validate recurrence/cron expression
    const hasRecurrence = eventData.recurrence && eventData.recurrence.trim() !== ''
    const isOneTime = !hasRecurrence

    // If recurrence is provided but empty/invalid, treat as one-time
    if (eventData.recurrence && eventData.recurrence.trim() === '') {
      console.warn('Empty recurrence pattern provided, creating as one-time event')
    }

    // For recurring schedules, end_date should be when recurrence stops, not the event end time
    // If not provided, set it to a year from start date
    let endDate = eventData.end
    if (hasRecurrence) {
      // For recurring schedules, use the event end time as the recurrence end date
      // Or set a default end date (1 year from start) if not specified
      const startDate = new Date(eventData.start)
      const oneYearLater = new Date(startDate)
      oneYearLater.setFullYear(oneYearLater.getFullYear() + 1)
      // Use the event end date if it's significantly later than start, otherwise use 1 year later
      const eventEndDate = new Date(eventData.end)
      endDate = eventEndDate > oneYearLater ? eventData.end : oneYearLater.toISOString()
    }

    // Build config: backend validates config against definition required_fields (start_date, end_date, invoice_config)
    const config: Record<string, unknown> = {
      start_date: eventData.start,
      end_date: hasRecurrence ? endDate : eventData.end,
    }
    if (eventData.schedule_type === 'invoice_generation') {
      config.invoice_config = {}
      config.document_type = 'invoice'
      config.title = eventData.title || 'Invoice Document'
      config.language = 'en'
      config.data = {
        invoiceNumber: `SCH-${Date.now()}`,
        invoiceDate: new Date().toISOString().split('T')[0],
        dueDate: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
        status: 'unpaid',
        currency: 'XOF',
        items: [{ name: 'Rent', quantity: 1, unitPrice: 0, taxAmount: 0, totalAmount: 0 }],
        subtotal: 0,
        taxAmount: 0,
        total: 0,
        amountPaid: 0,
        balanceDue: 0,
      }
    } else if (eventData.recipients && eventData.recipients.length > 0) {
      config.recipients = eventData.recipients
    }

    const scheduleRequest: CreateScheduleRequest = {
      definition_id: eventData.definition_id,
      name: eventData.title,
      description: eventData.description,
      occurrence_type: hasRecurrence ? 'recurring' : 'one_time',
      cron_expression: hasRecurrence ? eventData.recurrence.trim() : undefined,
      timezone: eventData.timezone,
      start_date: eventData.start,
      end_date: endDate,
      config: Object.keys(config).length > 0 ? config : undefined,
      // For one-time events, event_start_time is required
      event_start_time: isOneTime ? eventData.start : undefined,
      event_end_time: isOneTime ? eventData.end : undefined,
      event_title: eventData.title,
      event_description: eventData.description,
      event_location: eventData.location,
      is_all_day: eventData.allDay || false,
    }

    // Additional validation: recurring schedules MUST have a valid cron expression
    if (scheduleRequest.occurrence_type === 'recurring' && (!scheduleRequest.cron_expression || scheduleRequest.cron_expression.trim() === '')) {
      toast.error(t('schedules.errors.cronRequiredForRecurring', 'Recurring schedules must have a valid recurrence pattern. Please add a recurrence pattern or create as a one-time event.'))
      return
    }

    // Use /schedules/events endpoint for one-time calendar events
    if (isOneTime && eventData.start && eventData.end) {

      // Check if recipients are required for this definition
      let definition = scheduleDefinitions.value.find(
        (def: ScheduleDefinition) => def.id === eventData.definition_id
      )

      // If definition not found in cache, try to fetch it
      if (!definition && eventData.definition_id) {
        try {
          const defResponse = await schedulesApi.getScheduleDefinitions({ active_only: true })
          definition = defResponse.data.definitions.find(
            (def: ScheduleDefinition) => def.id === eventData.definition_id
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

      // Build config object - backend validates config against definition's required_fields (e.g. start_date, invoice_config)
      const eventConfig: Record<string, unknown> = {
        start_date: eventData.start,
        end_date: eventData.end,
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
        definition_id: eventData.definition_id,
        start_date: eventData.start,
        end_date: eventData.end,
        event_title: eventData.title,
        event_description: eventData.description,
        event_location: eventData.location,
        event_start_time: eventData.start,
        event_end_time: eventData.end,
        is_all_day: eventData.allDay || false,
        event_reminder_minutes: eventData.reminderMinutes,
        calendar_event_type: 'meeting',
        config: eventData.definition_id ? eventConfig : undefined,
      }

      await schedulesApi.createCalendarEvent(calendarEventData)
    } else {
      // Use regular createSchedule for recurring schedules
      await schedulesApi.createSchedule(scheduleRequest)
    }
    toast.success(t('schedules.toasts.created', 'Schedule created successfully'))
    showEventModal.value = false
    editingSchedule.value = null
    loadSchedules()
  } catch (error: any) {
    console.error('Failed to create schedule:', error)
    const errorResponse = error?.response?.data
    const statusCode = error?.response?.status
    if (statusCode === 403) record403Permission('schedules:write')

    // Handle 409 Conflict (duplicate schedule)
    if (statusCode === 409 || errorResponse?.details?.includes('already exists') || errorResponse?.message?.includes('already exists')) {
      toast.error(
        t(
          'schedules.errors.duplicateSchedule',
          'A schedule already exists for this definition. Please delete the existing schedule or use a different definition.',
        ),
      )
    } else {
      const errorMessage = errorResponse?.message || error?.message || t('schedules.toasts.createFailed', 'Failed to create schedule')
      const errorDetails = errorResponse?.details ? `: ${errorResponse.details}` : ''
      toast.error(`${errorMessage}${errorDetails}`)
    }
  }
}

const handleUpdateSchedule = async (eventData: any) => {
  if (!editingSchedule.value) return

  try {
    // Validate recurrence/cron expression
    const hasRecurrence = eventData.recurrence && eventData.recurrence.trim() !== ''

    // For recurring schedules, end_date should be when recurrence stops, not the event end time
    let endDate = eventData.end
    if (hasRecurrence) {
      const startDate = new Date(eventData.start)
      const oneYearLater = new Date(startDate)
      oneYearLater.setFullYear(oneYearLater.getFullYear() + 1)
      const eventEndDate = new Date(eventData.end)
      endDate = eventEndDate > oneYearLater ? eventData.end : oneYearLater.toISOString()
    }

    // Build config object with recipients if provided
    const config: Record<string, unknown> = {}
    if (eventData.recipients && eventData.recipients.length > 0) {
      config.recipients = eventData.recipients
    }
    // Preserve existing config fields
    if (editingSchedule.value.config) {
      Object.assign(config, editingSchedule.value.config)
    }

    // Backend cannot convert one-time to recurring (no cron job to unregister). Only allow updating other fields.
    const isOneTimeSchedule = editingSchedule.value.occurrence_type === 'one_time' || !editingSchedule.value.cron_expression || editingSchedule.value.cron_expression.trim() === ''
    if (isOneTimeSchedule && hasRecurrence) {
      toast.error(t('schedules.errors.cannotConvertToRecurring', 'One-time schedules cannot be converted to recurring. Create a new schedule for a recurring version.'))
      return
    }

    const updateRequest: UpdateScheduleRequest = {
      name: eventData.title,
      description: eventData.description,
      start_date: eventData.start,
      end_date: endDate,
      config: Object.keys(config).length > 0 ? config : undefined,
    }
    // Only send cron/timezone for recurring schedules; backend cannot convert one-time to recurring
    if (!isOneTimeSchedule) {
      updateRequest.cron_expression = hasRecurrence ? eventData.recurrence.trim() : undefined
      updateRequest.timezone = eventData.timezone
    }

    // Additional validation: recurring schedules MUST have a valid cron expression
    if (!isOneTimeSchedule && hasRecurrence && (!updateRequest.cron_expression || updateRequest.cron_expression.trim() === '')) {
      toast.error(t('schedules.errors.cronRequiredForRecurring', 'Recurring schedules must have a valid recurrence pattern. Please add a recurrence pattern or create as a one-time event.'))
      return
    }

    await schedulesApi.updateSchedule(editingSchedule.value.id, updateRequest)
    toast.success(t('schedules.messages.updated', 'Schedule updated successfully'))
    showEventModal.value = false
    editingSchedule.value = null
    loadSchedules()
  } catch (error: any) {
    console.error('Failed to create schedule:', error)

    // Handle specific error cases
    const errorResponse = error?.response?.data
    if (errorResponse?.details === 'duplicate_schedule' || errorResponse?.message?.includes('already exists')) {
      toast.error(
        t(
          'schedules.errors.duplicateSchedule',
          'A schedule already exists for this definition. Please delete the existing schedule first or contact an administrator.',
        ),
      )
    } else {
      const errorMessage = errorResponse?.message || error?.message || t('schedules.toasts.createFailed', 'Failed to create schedule')
      toast.error(errorMessage)
    }
  }
}

const handlePauseSchedule = async (scheduleId: string, event: Event) => {
  event.stopPropagation()
  try {
    // Find the schedule to check if it's one-time
    const schedule = schedules.value.find((s) => s.id === scheduleId)

    if (schedule && schedule.occurrence_type === 'one_time') {
      toast.error(
        t(
          'schedules.errors.cannotPauseOneTime',
          'One-time schedules cannot be paused. Only recurring schedules can be paused and resumed.',
        ),
      )
      return
    }

    await schedulesApi.pauseSchedule(scheduleId)
    await loadSchedules()
  } catch (error) {
    console.error('Failed to pause schedule:', error)
  }
}

const handleResumeSchedule = async (scheduleId: string, event: Event) => {
  event.stopPropagation()
  try {
    // Find the schedule to check if it has a cron expression
    const schedule = schedules.value.find((s) => s.id === scheduleId)

    if (!schedule) {
      toast.error(t('schedules.errors.scheduleNotFound', 'Schedule not found'))
      return
    }

    // One-time events without cron expressions cannot be resumed
    if (schedule.occurrence_type === 'one_time') {
      toast.error(
        t(
          'schedules.errors.cannotResumeOneTime',
          'Cannot resume one-time events. One-time events cannot be paused or resumed.',
        ),
      )
      return
    }

    // Recurring schedules MUST have a valid cron expression to be resumed
    if (!schedule.cron_expression || schedule.cron_expression.trim() === '') {
      toast.error(
        t(
          'schedules.errors.cannotResumeWithoutCron',
          'Cannot resume schedule: This recurring schedule is missing a recurrence pattern. This schedule was created without a valid recurrence pattern and cannot be resumed. Please delete this schedule and create a new one with a proper recurrence pattern.',
        ),
      )
      return
    }

    // Validate cron expression format (basic check)
    const cronParts = schedule.cron_expression.trim().split(/\s+/)
    if (cronParts.length !== 5) {
      toast.error(
        t(
          'schedules.errors.invalidCronFormat',
          'Cannot resume schedule: invalid cron expression format. This schedule has a malformed recurrence pattern and cannot be resumed.',
        ),
      )
      return
    }

    await schedulesApi.resumeSchedule(scheduleId)
    await loadSchedules()
    toast.success(t('schedules.toasts.resumed', 'Schedule resumed successfully'))
  } catch (error: any) {
    console.error('Failed to resume schedule:', error)
    const errorMessage =
      error?.response?.data?.message ||
      error?.message ||
      t('schedules.errors.resumeFailed', 'Failed to resume schedule')
    toast.error(errorMessage)
  }
}

const handleDeleteSchedule = async (scheduleId: string, event: Event) => {
  event.stopPropagation()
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
    await schedulesApi.deleteSchedule(scheduleId)
    await loadSchedules()
  } catch (error) {
    console.error('Failed to delete schedule:', error)
  }
}

const runNowLoading = ref<string | null>(null)
const handleRunScheduleNow = async (scheduleId: string, event: Event) => {
  event.stopPropagation()
  runNowLoading.value = scheduleId
  try {
    await schedulesApi.runScheduleNow(scheduleId, true)
    await loadSchedules()
  } catch {
    // Toast already shown by API
  } finally {
    runNowLoading.value = null
  }
}

const handleViewHistory = (scheduleId: string, event: Event) => {
  event.stopPropagation()
  router.push(`/schedules/${scheduleId}/history`)
}

const breadcrumbItems = computed(() => [
  {
    label: t('schedules.title', 'Schedules'),
    path: '/schedules',
  },
])

watch(selectedStatus, (status) => {
  filters.value.status =
    status === 'all' ? undefined : (status as 'active' | 'paused' | 'completed' | 'cancelled')
  currentPage.value = 1
  loadSchedules()
})

function onDocumentClick(e: MouseEvent) {
  if (typeFilterContainerRef.value && !typeFilterContainerRef.value.contains(e.target as Node)) {
    showTypeFilterDropdown.value = false
  }
}

onMounted(async () => {
  await loadScheduleDefinitions()
  selectedScheduleTypes.value = scheduleDefinitions.value.map((d) => d.id)
  await loadSchedules()
  document.addEventListener('click', onDocumentClick)
})

onUnmounted(() => {
  document.removeEventListener('click', onDocumentClick)
})

// Listen for schedule events
on('schedule:created', () => {
  loadSchedules()
})
on('schedule:updated', () => {
  loadSchedules()
})
on('schedule:deleted', () => {
  loadSchedules()
})
on('schedule:paused', () => {
  loadSchedules()
})
on('schedule:resumed', () => {
  loadSchedules()
})
on('schedule:run-now', () => {
  loadSchedules()
})
on('data:refresh:schedules', () => {
  loadSchedules()
})
</script>

<template>
  <div class="bg-zinc-50">
    <div class="max-w-[1920px] mx-auto space-y-6">
      <!-- Header -->
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 class="text-2xl font-semibold tracking-tight text-zinc-900">{{ t('schedules.title', 'Schedules') }}</h1>
          <p class="text-sm text-zinc-500 mt-0.5">{{ t('schedules.subtitle', 'Manage recurring and one-time scheduled events') }}</p>
        </div>
        <div class="flex items-center gap-3">
          <!-- View Mode Toggle -->
          <div class="flex items-center bg-zinc-100/80 p-1 rounded-xl border border-zinc-100">
            <button
              @click="viewMode = 'table'"
              :class="[
                'flex items-center gap-2 px-4 py-2 rounded-xl text-sm font-medium transition-all',
                viewMode === 'table'
                  ? 'bg-white text-primary shadow-sm'
                  : 'text-zinc-400 hover:text-zinc-600'
              ]"
            >
              <Table class="w-4 h-4" />
              <span class="hidden sm:inline">{{ t('schedules.view.table', 'Table') }}</span>
            </button>
            <button
              @click="viewMode = 'calendar'"
              :class="[
                'flex items-center gap-2 px-4 py-2 rounded-xl text-sm font-medium transition-all',
                viewMode === 'calendar'
                  ? 'bg-white text-primary shadow-sm'
                  : 'text-zinc-400 hover:text-zinc-600'
              ]"
            >
              <CalendarDays class="w-4 h-4" />
              <span class="hidden sm:inline">{{ t('schedules.view.calendar', 'Calendar') }}</span>
            </button>
          </div>
          <Button v-if="canCreateSchedule" variant="default" @click="handleCreateSchedule" class="rounded-2xl">
            <Plus class="w-4 h-4" />
            <span class="hidden sm:inline">{{ t('schedules.createButton', 'Create Schedule') }}</span>
            <span class="sm:hidden">{{ t('common.create', 'Create') }}</span>
          </Button>
        </div>
      </div>

      <!-- Filter Bar: occurrence pills + search + status + type — single clean row -->
      <div class="bg-white rounded-3xl border border-zinc-100 shadow-sm p-4">
        <div class="flex flex-col lg:flex-row items-start lg:items-center gap-3">
          <!-- Occurrence pills -->
          <div class="flex items-center gap-1 bg-zinc-50 p-1 rounded-xl border border-zinc-100 shrink-0">
            <button
              v-for="opt in [
                { value: 'all', label: t('schedules.occurrence.all', 'All') },
                { value: 'recurring', label: t('schedules.occurrence.recurring', 'Recurring') },
                { value: 'one_time', label: t('schedules.occurrence.oneTime', 'One-time') },
              ]"
              :key="opt.value"
              @click="occurrenceFilter = (opt.value as 'all' | 'recurring' | 'one_time')"
              :class="[
                'px-3.5 py-1.5 rounded-lg text-xs font-medium transition-all',
                occurrenceFilter === opt.value
                  ? 'bg-white text-primary shadow-sm'
                  : 'text-zinc-400 hover:text-zinc-600',
              ]"
            >
              {{ opt.label }}
            </button>
          </div>

          <!-- Search + filters -->
          <div class="flex flex-1 flex-col sm:flex-row gap-3 w-full lg:w-auto">
            <div class="flex-1 min-w-[180px]">
              <SearchInput
                v-model="searchQuery"
                :placeholder="t('schedules.searchPlaceholder', 'Search schedules...')"
                @search="() => {}"
                @clear="() => {}"
              />
            </div>
            <div class="w-full sm:w-[160px]">
              <select
                v-model="selectedStatus"
                class="w-full h-11 px-3 border border-zinc-200 rounded-2xl focus:ring-2 focus:ring-primary/20/20 focus:border-primary outline-none bg-white text-zinc-900 text-sm"
              >
                <option v-for="option in statusOptions" :key="option.value" :value="option.value">
                  {{ option.label }}
                </option>
              </select>
            </div>
            <div class="relative w-full sm:w-[200px]" ref="typeFilterContainerRef">
              <button
                type="button"
                @click="showTypeFilterDropdown = !showTypeFilterDropdown"
                class="w-full h-11 px-3 border border-zinc-200 rounded-2xl focus:ring-2 focus:ring-primary/20/20 focus:border-primary outline-none bg-white text-zinc-900 flex items-center justify-between gap-2 text-left text-sm"
              >
                <span class="truncate">
                  {{ selectedScheduleTypes.length === 0 || selectedScheduleTypes.length === scheduleDefinitions.length
                    ? t('schedules.filter.typesAll', 'All types')
                    : t('schedules.filter.typesSelected', { count: selectedScheduleTypes.length }) }}
                </span>
                <span class="shrink-0 text-zinc-400 text-xs">▼</span>
              </button>
              <div
                v-if="showTypeFilterDropdown"
                class="absolute z-20 mt-1 w-full rounded-2xl border border-zinc-200 bg-white shadow-lg py-1 max-h-60 overflow-y-auto"
              >
                <button
                  type="button"
                  @click="selectedScheduleTypes = scheduleDefinitions.length ? scheduleDefinitions.map(d => d.id) : []; showTypeFilterDropdown = false"
                  class="w-full px-3 py-2 text-left text-sm hover:bg-zinc-50 flex items-center gap-2 text-zinc-700"
                >
                  {{ t('common.selectAll', 'Select All') }}
                </button>
                <button
                  type="button"
                  @click="selectedScheduleTypes = []; showTypeFilterDropdown = false"
                  class="w-full px-3 py-2 text-left text-sm hover:bg-zinc-50 flex items-center gap-2 text-zinc-700"
                >
                  {{ t('common.unselectAll', 'Unselect All') }}
                </button>
                <div class="border-t border-zinc-100 my-1" />
                <label
                  v-for="def in scheduleDefinitions"
                  :key="def.id"
                  class="flex items-center gap-3 px-3 py-2 hover:bg-zinc-50 cursor-pointer"
                >
                  <input
                    type="checkbox"
                    :checked="selectedScheduleTypes.includes(def.id)"
                    @change="toggleScheduleType(def.id)"
                    class="rounded border-zinc-300 text-primary focus:ring-primary/20"
                  />
                  <span class="text-sm truncate text-zinc-700">{{ t(`schedules.types.${def.schedule_type}`, def.name) }}</span>
                </label>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Main Content Card -->
      <div class="bg-white rounded-3xl border border-zinc-100 shadow-sm overflow-hidden">
        <!-- Loading -->
        <div v-if="isLoading" class="flex items-center justify-center min-h-[400px]">
          <div class="animate-spin rounded-full h-10 w-10 border-3 border-zinc-200 border-t-primary"></div>
        </div>

        <!-- Empty State -->
        <div v-else-if="filteredSchedules.length === 0" class="p-16 text-center">
          <div class="w-16 h-16 bg-primary-50 rounded-2xl flex items-center justify-center mx-auto mb-5">
            <Calendar class="w-8 h-8 text-primary-500" />
          </div>
          <h3 class="text-lg font-semibold text-zinc-900 mb-2">
            {{ t('schedules.empty.title', 'No schedules found') }}
          </h3>
          <p class="text-sm text-zinc-500 mb-6 max-w-sm mx-auto">
            {{ t('schedules.empty.description', 'Get started by creating your first schedule') }}
          </p>
          <Button v-if="canCreateSchedule" @click="handleCreateSchedule" class="rounded-2xl">
            <Plus class="w-4 h-4" />
            {{ t('schedules.createButton', 'Create Schedule') }}
          </Button>
        </div>

        <!-- Table View -->
        <div v-else-if="viewMode === 'table'">
          <div class="overflow-x-auto">
            <table class="w-full">
              <thead class="bg-zinc-50/80">
                <tr>
                  <th class="px-6 py-3.5 text-left text-[10px] font-medium text-zinc-500 uppercase tracking-wider">
                    {{ t('schedules.table.name', 'Name') }}
                  </th>
                  <th class="px-6 py-3.5 text-left text-[10px] font-medium text-zinc-500 uppercase tracking-wider hidden sm:table-cell">
                    {{ t('schedules.table.type', 'Type') }}
                  </th>
                  <th class="px-6 py-3.5 text-left text-[10px] font-medium text-zinc-500 uppercase tracking-wider">
                    {{ t('schedules.table.status', 'Status') }}
                  </th>
                  <th class="px-6 py-3.5 text-left text-[10px] font-medium text-zinc-500 uppercase tracking-wider hidden md:table-cell">
                    {{ t('schedules.table.nextRun', 'Next Run') }}
                  </th>
                  <th class="px-6 py-3.5 text-left text-[10px] font-medium text-zinc-500 uppercase tracking-wider hidden xl:table-cell">
                    {{ t('schedules.table.nextRuns', 'Next 3 runs') }}
                  </th>
                  <th class="px-6 py-3.5 text-left text-[10px] font-medium text-zinc-500 uppercase tracking-wider hidden lg:table-cell">
                    {{ t('schedules.table.lastRun', 'Last Run') }}
                  </th>
                  <th class="px-6 py-3.5 text-left text-[10px] font-medium text-zinc-500 uppercase tracking-wider hidden md:table-cell">
                    {{ t('schedules.table.successRate', 'Success Rate') }}
                  </th>
                  <th class="px-6 py-3.5 text-right text-[10px] font-medium text-zinc-500 uppercase tracking-wider">
                    {{ t('common.actions', 'Actions') }}
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-zinc-100">
                <tr
                  v-for="schedule in filteredSchedules"
                  :key="schedule.id"
                  class="hover:bg-zinc-50/50 transition-colors cursor-pointer"
                  @click="() => handleScheduleClick(schedule)"
                >
                  <td class="px-6 py-4">
                    <div class="flex items-center gap-3">
                      <div class="w-9 h-9 rounded-xl bg-primary-50 text-primary flex items-center justify-center shrink-0">
                        <Calendar class="w-4 h-4" />
                      </div>
                      <div class="min-w-0">
                        <div class="text-sm font-medium text-zinc-900 truncate">{{ schedule.name }}</div>
                        <div v-if="schedule.description" class="text-xs text-zinc-400 truncate max-w-xs">
                          {{ schedule.description }}
                        </div>
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 hidden sm:table-cell">
                    <div class="text-sm text-zinc-900">{{ getScheduleDefinitionName(schedule) }}</div>
                    <div class="text-xs text-zinc-400">
                      {{ schedule.occurrence_type === 'recurring' ? t('schedules.recurring', 'Recurring') : t('schedules.oneTime', 'One-time') }}
                    </div>
                    <div
                      v-if="schedule.occurrence_type === 'recurring' && schedule.cron_expression"
                      class="text-xs text-primary mt-0.5 font-medium"
                    >
                      {{ getCronDescription(schedule.cron_expression) }}
                    </div>
                    <div
                      v-if="schedule.status === 'paused' && schedule.occurrence_type === 'recurring' && !canResumeSchedule(schedule)"
                      class="text-xs text-red-600 mt-0.5 flex items-center gap-1"
                    >
                      <AlertCircle class="w-3 h-3" />
                      {{ t('schedules.invalidRecurrence', 'Invalid recurrence') }}
                    </div>
                  </td>
                  <td class="px-6 py-4">
                    <span
                      :class="[
                        'inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-medium',
                        getStatusColor(schedule.status),
                      ]"
                    >
                      <component :is="getStatusIcon(schedule.status)" class="w-3 h-3" />
                      {{ t(`schedules.status.${schedule.status}`, schedule.status) }}
                    </span>
                  </td>
                  <td class="px-6 py-4 hidden md:table-cell">
                    <div class="text-sm text-zinc-900">{{ formatDate(schedule.next_run_at) }}</div>
                    <div class="text-xs text-zinc-400">{{ formatRelativeTime(schedule.next_run_at) }}</div>
                  </td>
                  <td class="px-6 py-4 hidden xl:table-cell" :title="getNextRunTimes(schedule, 5).map(d => formatDate(d)).join(', ')">
                    <div class="text-xs text-zinc-400">
                      {{ getNextRunTimes(schedule, 3).map(d => formatDate(d)).join(' · ') || '-' }}
                    </div>
                  </td>
                  <td class="px-6 py-4 hidden lg:table-cell">
                    <div class="text-sm text-zinc-400">{{ formatDate(schedule.last_run_at) }}</div>
                  </td>
                  <td class="px-6 py-4 hidden md:table-cell">
                    <div class="flex items-center gap-2.5">
                      <span class="text-sm font-medium text-zinc-900 tabular-nums">{{ Math.round(schedule.success_rate) }}%</span>
                      <div class="flex-1 w-20 bg-zinc-100 rounded-full h-1.5">
                        <div
                          class="h-1.5 rounded-full transition-all"
                          :class="schedule.success_rate >= 80 ? 'bg-primary-500' : schedule.success_rate >= 50 ? 'bg-amber-500' : 'bg-rose-500'"
                          :style="{ width: `${schedule.success_rate}%` }"
                        ></div>
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4">
                    <div class="flex items-center justify-end gap-2" @click.stop>
                      <Button
                        v-if="schedule.occurrence_type === 'recurring' && schedule.status === 'active'"
                        variant="outline"
                        size="sm"
                        @click="handleRunScheduleNow(schedule.id, $event)"
                        :title="t('schedules.actions.runNow', 'Run now')"
                        class="rounded-xl"
                      >
                        <PlayCircle class="w-4 h-4" />
                        <span class="sr-only">{{ t('schedules.actions.runNow', 'Run now') }}</span>
                      </Button>
                      <ActionsMenu
                        :actions="getScheduleActions(schedule)"
                        align="right"
                      />
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- Pagination -->
          <div
            v-if="totalPages > 1"
            class="px-6 py-4 border-t border-zinc-100 flex items-center justify-between"
          >
            <div class="text-sm text-zinc-500">
              <span class="hidden sm:inline">
                {{ t('common.pagination.showing', 'Showing') }}
                <span class="font-medium text-zinc-900">{{ (currentPage - 1) * pageSize + 1 }}</span>
                {{ t('common.pagination.to', 'to') }}
                <span class="font-medium text-zinc-900">{{ Math.min(currentPage * pageSize, totalSchedules) }}</span>
                {{ t('common.pagination.of', 'of') }}
                <span class="font-medium text-zinc-900">{{ totalSchedules }}</span>
              </span>
              <span class="sm:hidden font-medium text-zinc-900">{{ currentPage }} / {{ totalPages }}</span>
            </div>
            <div class="flex gap-2">
              <Button variant="outline" size="sm" @click="currentPage--" :disabled="currentPage === 1" class="rounded-xl">
                {{ t('common.pagination.previous', 'Previous') }}
              </Button>
              <Button variant="outline" size="sm" @click="currentPage++" :disabled="currentPage >= totalPages" class="rounded-xl">
                {{ t('common.pagination.next', 'Next') }}
              </Button>
            </div>
          </div>
        </div>

        <!-- Calendar View -->
        <div v-else-if="viewMode === 'calendar'" class="p-5">
          <div class="grid grid-cols-1 lg:grid-cols-12 gap-5 min-h-[600px]">
            <!-- Main Calendar -->
            <div class="lg:col-span-9">
              <ScheduleCalendar
                :schedules="filteredSchedules"
                :schedule-definitions="scheduleDefinitions"
                :on-event-click="handleScheduleClick"
                :on-date-select="handleDateSelect"
                initial-view="dayGridMonth"
                :selectable="true"
              />
            </div>
            <!-- Sidebar -->
            <div class="lg:col-span-3">
              <ScheduleSidebar
                :schedule-definitions="scheduleDefinitions"
                v-model:selected-types="selectedScheduleTypes"
              />
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Event Details Modal -->
    <ScheduleEventDetailsModal
      :is-open="showEventDetailsModal"
      :schedule="selectedScheduleForDetails"
      :schedule-definition="selectedScheduleForDetails?.schedule_definition_id ? scheduleDefinitions.find(d => d.id === selectedScheduleForDetails!.schedule_definition_id) : null"
      @close="() => { showEventDetailsModal = false; selectedScheduleForDetails = null }"
      @edit="handleEventDetailsEdit"
    />

    <!-- Google Calendar Event Modal -->
    <GoogleCalendarEventModal
      :is-open="showEventModal"
      :initial-date="selectedDateForEvent || new Date()"
      :initial-start-time="selectedStartTime"
      :initial-end-time="selectedEndTime"
      :schedule="editingSchedule"
      @close="() => { showEventModal = false; editingSchedule = null }"
      @save="handleEventSave"
    />
  </div>
</template>

