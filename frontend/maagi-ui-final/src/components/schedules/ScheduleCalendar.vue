<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useTranslation } from 'i18next-vue'
import FullCalendar from '@fullcalendar/vue3'
import dayGridPlugin from '@fullcalendar/daygrid'
import timeGridPlugin from '@fullcalendar/timegrid'
import listPlugin from '@fullcalendar/list'
import interactionPlugin from '@fullcalendar/interaction'
import type { EventInput, EventClickArg, DateSelectArg } from '@fullcalendar/core'
import type { DateClickArg } from '@fullcalendar/interaction'
import type { TenantSchedule, ScheduleDefinition, CalendarEvent } from '@/types/schedule'
import { schedulesApi } from '@/services/schedulesApi'

// Import FullCalendar locale data
// FullCalendar v6 includes locale data in the core package
// We'll use locale codes and let FullCalendar load the data

interface Props {
  schedules?: TenantSchedule[]
  scheduleDefinitions?: ScheduleDefinition[]
  onEventClick?: (schedule: TenantSchedule) => void
  onDateSelect?: (selectInfo: DateSelectArg) => void
  onDateClick?: (clickInfo: DateClickArg) => void
  initialView?: 'dayGridMonth' | 'timeGridWeek' | 'timeGridDay'
  selectable?: boolean
  useApi?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  schedules: () => [],
  scheduleDefinitions: () => [],
  initialView: 'dayGridMonth',
  selectable: true,
  useApi: true, // Default to using API
})

const { t, i18next } = useTranslation()

const calendarRef = ref<InstanceType<typeof FullCalendar>>()
const apiEvents = ref<CalendarEvent[]>([])
const isLoadingEvents = ref(false)
const apiEventsAttempted = ref(false)
const currentView = ref(props.initialView)

const updateViewBasedOnWidth = () => {
  if (window.innerWidth < 768) {
    const calendarApi = calendarRef.value?.getApi()
    if (calendarApi && calendarApi.view.type !== 'listMonth') {
      calendarApi.changeView('listMonth')
    }
  } else {
    const calendarApi = calendarRef.value?.getApi()
    if (calendarApi && calendarApi.view.type === 'listMonth') {
      calendarApi.changeView(props.initialView)
    }
  }
}

onMounted(() => {
  window.addEventListener('resize', updateViewBasedOnWidth)
  // Initial check
  setTimeout(updateViewBasedOnWidth, 100)
})

onUnmounted(() => {
  window.removeEventListener('resize', updateViewBasedOnWidth)
})

// Map i18next locale to FullCalendar locale code
const getFullCalendarLocaleCode = (i18nLocale: string): string => {
  const langCode = i18nLocale.split('-')[0] || 'en'

  // Map language codes to FullCalendar locale codes
  // FullCalendar supports: en, fr, es, de, etc.
  const localeMap: Record<string, string> = {
    en: 'en',
    fr: 'fr',
  }

  return localeMap[langCode] || 'en'
}

// Get current locale code for FullCalendar
const currentLocaleCode = computed(() => {
  const i18nLang = i18next.language || 'en'
  return getFullCalendarLocaleCode(i18nLang)
})

const calendarOptions = computed(() => ({
  plugins: [dayGridPlugin, timeGridPlugin, interactionPlugin, listPlugin],
  initialView: props.initialView,
  headerToolbar: {
    left: 'prev,next today',
    center: 'title',
    right: 'dayGridMonth,timeGridWeek,timeGridDay,listMonth',
  },
  selectable: props.selectable,
  selectMirror: true,
  select: handleDateSelect,
  dateClick: handleDateClick,
  eventClick: handleEventClick,
  datesSet: handleDatesSet,
  events: calendarEvents.value,
  eventContent: renderEventContent, // Custom event rendering
  height: 'auto',
  locale: currentLocaleCode.value,
  firstDay: 1, // Monday
  slotMinTime: '00:00:00',
  slotMaxTime: '23:59:59',
  allDaySlot: true,
  weekends: true,
  editable: false,
  eventDisplay: 'block',
  selectConstraint: {
    start: new Date().toISOString().split('T')[0], // Can't select past dates
  },
  // Day cell content for Quick Add button
  dayCellContent: renderDayCellContent,
  // Google Calendar-like styling
  dayHeaderFormat: { weekday: 'short' } as any, // FullCalendar type issue - this is valid
  slotLabelFormat: {
    hour: 'numeric' as const,
    minute: '2-digit' as const,
    omitZeroMinute: false,
    meridiem: 'short' as const,
  },
  // Custom button text using translations
  buttonText: {
    today: t('common.today', 'today'),
    month: t('common.month', 'month'),
    week: t('common.week', 'week'),
    day: t('common.day', 'day'),
  },
}))

// Watch for language changes and update calendar locale
watch(
  () => i18next.language,
  () => {
    const calendarApi = calendarRef.value?.getApi()
    if (calendarApi) {
      calendarApi.setOption('locale', currentLocaleCode.value)
    }
  }
)

// Load calendar events from API
const loadCalendarEvents = async (startDate: Date, endDate: Date) => {
  if (!props.useApi) return

  isLoadingEvents.value = true
  apiEventsAttempted.value = true
  try {
    const response = await schedulesApi.getCalendarEvents(
      startDate.toISOString(),
      endDate.toISOString()
    )
    const events = response.data || []
    // Only set apiEvents if we actually got events, otherwise keep existing or let fallback handle it
    if (events.length > 0) {
      apiEvents.value = events
    } else {
      // If API returns empty, clear apiEvents so fallback to schedules is used
      apiEvents.value = []
    }
  } catch (error) {
    console.error('Failed to load calendar events from API:', error)
    // On error, clear apiEvents so fallback to schedules is used
    apiEvents.value = []
  } finally {
    isLoadingEvents.value = false
  }
}

  // Convert API calendar events to FullCalendar format
const convertApiEventToFullCalendar = (event: CalendarEvent, schedule?: TenantSchedule): EventInput => {
  // Find schedule definition for color
  let eventColor: string = '#2563EB' // default primary color
  let definition: ScheduleDefinition | undefined = undefined

  // Try to find definition from schedule first
  if (schedule && schedule.schedule_definition_id && props.scheduleDefinitions) {
    definition = props.scheduleDefinitions.find(
      (def: ScheduleDefinition) => def.id === schedule.schedule_definition_id
    )
  }

  // If not found, try to find by event_type (calendar event type)
  if (!definition && event.event_type && props.scheduleDefinitions) {
    // event_type might be like "calendar.interview.created" or "calendar_meeting"
    // Try to match by schedule_type
    const eventTypeParts = event.event_type.split('.')
    const scheduleType = eventTypeParts.length > 1
      ? `calendar_${eventTypeParts[1]}` // e.g., "calendar.interview.created" -> "calendar_interview"
      : event.event_type

    definition = props.scheduleDefinitions.find(
      (def: ScheduleDefinition) => def.schedule_type === scheduleType || def.event_type === event.event_type
    )
  }

  if (definition && definition.id) {
    // Use metadata.color if available (from API)
    if (definition.metadata && typeof definition.metadata === 'object') {
      const metadata = definition.metadata as Record<string, unknown>
      if (metadata.color && typeof metadata.color === 'string') {
        eventColor = metadata.color
      } else if (definition.id) {
        // Fallback: Generate color from ID hash
        const hash = definition.id.split('').reduce((acc, char) => {
          return char.charCodeAt(0) + ((acc << 5) - acc)
        }, 0)
      const colors: readonly string[] = [
        '#2563EB', '#3b82f6', '#8b5cf6', '#ec4899', '#10b981',
        '#ef4444', '#0a5a4a', '#6366f1', '#a855f7', '#f97316',
      ]
      const colorIndex = Math.abs(hash) % colors.length
      eventColor = (colors[colorIndex] ?? '#2563EB') as string
      }
    } else if (definition.id) {
      // Fallback: Generate color from ID hash
      const hash = definition.id.split('').reduce((acc, char) => {
        return char.charCodeAt(0) + ((acc << 5) - acc)
      }, 0)
      const colors: readonly string[] = [
        '#2563EB', '#3b82f6', '#8b5cf6', '#ec4899', '#10b981',
        '#ef4444', '#0a5a4a', '#6366f1', '#a855f7', '#f97316',
      ]
      const colorIndex = Math.abs(hash) % colors.length
      eventColor = (colors[colorIndex] ?? '#2563EB') as string
    }
  } else {
    // Debug: log when definition not found
    console.warn('Definition not found for event:', {
      eventId: event.id,
      scheduleId: event.schedule_id,
      schedule: schedule ? { id: schedule.id, definitionId: schedule.schedule_definition_id } : null,
      eventType: event.event_type,
      availableDefinitions: props.scheduleDefinitions.map((d: ScheduleDefinition) => ({ id: d.id, type: d.schedule_type, eventType: d.event_type })),
    })
  }

  // Get icon from metadata if available
  let eventIcon = undefined
  if (definition?.metadata && typeof definition.metadata === 'object') {
    const metadata = definition.metadata as Record<string, unknown>
    if (metadata.icon && typeof metadata.icon === 'string') {
      eventIcon = metadata.icon
    }
  }

  return {
    id: event.id,
    title: event.title,
    start: event.start_time,
    end: event.end_time,
    allDay: event.is_all_day || false,
    backgroundColor: 'transparent',
    borderColor: 'transparent',
    textColor: '#ffffff',
    classNames: ['custom-event-container'],
    extendedProps: {
      schedule: schedule,
      calendarEvent: event,
      icon: eventIcon,
      eventColor: eventColor,
      definitionName: schedule?.schedule_definition_id ?
        props.scheduleDefinitions.find((d: ScheduleDefinition) => d.id === schedule.schedule_definition_id)?.name : undefined,
    },
  }
}

const calendarEvents = computed<EventInput[]>(() => {
  const events: EventInput[] = []

  const schedulesWithDates = props.schedules.filter((schedule) => {
    return schedule.next_run_at || schedule.event_start_time || schedule.start_date || (schedule.config && typeof schedule.config === 'object' && (schedule.config as Record<string, unknown>).start_date)
  })

  schedulesWithDates.forEach((schedule) => {
    // Backend issue #394 fix: PUT /schedules/:id now syncs root-level
    // event_start_time / event_end_time from config dates on every update.
    // We can trust the root fields directly without consulting config as a
    // fallback for stale data. config.* is still read as a last-resort
    // fallback for legacy schedules created before the fix.
    const configObj =
      schedule.config && typeof schedule.config === 'object'
        ? (schedule.config as Record<string, unknown>)
        : null
    const configStart = typeof configObj?.start_date === 'string' ? configObj.start_date : undefined
    const configEnd = typeof configObj?.end_date === 'string' ? configObj.end_date : undefined

    const startDate = schedule.start_date ?? configStart
    const endDateVal = schedule.end_date ?? configEnd ?? null

    const startTime =
      schedule.event_start_time ||
      schedule.next_run_at ||
      (typeof startDate === 'string' ? startDate : undefined) ||
      configStart
    if (!startTime) return

    const endTime =
      schedule.event_end_time ||
      configEnd ||
      addDuration(startTime, 60)
    const title = schedule.event_title || schedule.name || 'Untitled Event'
    const eventColor = getScheduleTypeColor(schedule)

    const isRecurring = schedule.occurrence_type === 'recurring' && schedule.cron_expression && schedule.cron_expression.trim() !== ''
    if (isRecurring && startDate) {
      const recurringEvents = generateRecurringEvents(
        schedule,
        typeof startDate === 'string' ? startDate : startTime,
        endDateVal,
        startTime,
        endTime,
        100
      )
      events.push(...recurringEvents)
    } else {
      events.push({
        id: schedule.id,
        title,
        start: startTime,
        end: endTime,
        allDay: schedule.is_all_day ?? false,
        backgroundColor: 'transparent',
        borderColor: 'transparent',
        textColor: '#ffffff',
        classNames: ['custom-event-container'],
        extendedProps: {
          schedule,
          eventColor,
        },
      })
    }
  })

  return events
})

// Generate unique color based on schedule definition ID
function getScheduleTypeColor(schedule: TenantSchedule): string {
  // Always try to use definition-based colors first
  if (props.scheduleDefinitions && props.scheduleDefinitions.length > 0 && schedule.schedule_definition_id) {
    const definition = props.scheduleDefinitions.find((def: ScheduleDefinition) => def.id === schedule.schedule_definition_id)
    if (definition) {
      // Use metadata.color if available (from API)
      if (definition.metadata && typeof definition.metadata === 'object') {
        const metadata = definition.metadata as Record<string, unknown>
        if (metadata.color && typeof metadata.color === 'string') {
          return metadata.color
        }
      }

      // Fallback: Generate a consistent color based on definition ID
      if (definition.id) {
        const hash = definition.id.split('').reduce((acc, char) => {
          return char.charCodeAt(0) + ((acc << 5) - acc)
        }, 0)
        const colors = [
          '#2563EB', // primary dark green
          '#3b82f6', // blue-500
          '#8b5cf6', // violet-500
          '#ec4899', // pink-500
          '#10b981', // teal-500
          '#ef4444', // red-500
          '#0a5a4a', // primary lighter green
          '#6366f1', // indigo-500
          '#a855f7', // purple-500
          '#f97316', // orange-500
        ]
        return colors[Math.abs(hash) % colors.length] || '#2563EB'
      }
    }
  }

  // If no definition found, use a color based on schedule_type or name
  if (schedule.schedule_type) {
    const hash = schedule.schedule_type.split('').reduce((acc, char) => {
      return char.charCodeAt(0) + ((acc << 5) - acc)
    }, 0)
    const colors = [
      '#3B82F6', // teal-600
      '#3b82f6', // blue-500
      '#8b5cf6', // violet-500
      '#ec4899', // pink-500
      '#10b981', // teal-500
      '#ef4444', // red-500
      '#60A5FA', // teal-500
      '#6366f1', // indigo-500
      '#a855f7', // purple-500
      '#f97316', // orange-500
    ]
    return colors[Math.abs(hash) % colors.length] || '#3B82F6'
  }

  // Last resort: use status-based colors only for cancelled/completed
  if (schedule.status === 'cancelled' || schedule.status === 'completed') {
    return getScheduleColor(schedule.status)
  }

  // Default color for active/paused schedules without definition
  return '#2563EB' // primary dark green
}

function getScheduleColor(status: string): string {
  const colors = {
    active: '#2563EB', // primary dark green
    paused: '#f59e0b', // amber-500
    completed: '#10b981', // teal-500
    cancelled: '#6b7280', // gray-500
  }
  return colors[status as keyof typeof colors] || '#6b7280'
}

function getScheduleBorderColor(color: string): string {
  // Darken the color slightly for border
  return color
}

function addDuration(start: string, minutes: number): string {
  const date = new Date(start)
  date.setMinutes(date.getMinutes() + minutes)
  return date.toISOString()
}

// Get human-readable description from cron expression
function getCronDescription(cronExpression: string | null | undefined): string {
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

// Generate recurring event instances from cron expression
function generateRecurringEvents(
  schedule: TenantSchedule,
  startDate: string,
  endDate: string | null,
  eventStart: string,
  eventEnd: string,
  maxOccurrences: number = 100
): EventInput[] {
  const events: EventInput[] = []

  if (!schedule.cron_expression || schedule.occurrence_type !== 'recurring') {
    // One-time event
    return [{
      id: schedule.id,
      title: schedule.event_title || schedule.name,
      start: eventStart,
      end: eventEnd,
      allDay: schedule.is_all_day || false,
      backgroundColor: 'transparent',
      borderColor: 'transparent',
      textColor: '#ffffff',
      classNames: ['custom-event-container'],
      extendedProps: {
        schedule: schedule,
        eventColor: getScheduleTypeColor(schedule),
      },
    }]
  }

  const cronParts = schedule.cron_expression.trim().split(/\s+/)
  // Support both 5-field (minute hour day month weekday) and 6-field (second minute hour day month weekday)
  const parts = cronParts.length === 6 ? cronParts.slice(1) : cronParts
  if (parts.length !== 5) {
    const eventColor = getScheduleTypeColor(schedule)
    return [{
      id: schedule.id,
      title: schedule.event_title || schedule.name,
      start: eventStart,
      end: eventEnd,
      allDay: schedule.is_all_day || false,
      backgroundColor: 'transparent',
      borderColor: 'transparent',
      textColor: '#ffffff',
      classNames: ['custom-event-container'],
      extendedProps: {
        schedule: schedule,
        eventColor: eventColor,
      },
    }]
  }

  const [minute, hour, day, month, weekday] = parts

  // Validate all parts exist
  if (!minute || !hour || !day || !month || !weekday) {
    // Invalid cron, return single event
    const eventColor = getScheduleTypeColor(schedule)
    return [{
      id: schedule.id,
      title: schedule.event_title || schedule.name,
      start: eventStart,
      end: eventEnd,
      allDay: schedule.is_all_day || false,
      backgroundColor: 'transparent',
      borderColor: 'transparent',
      textColor: '#ffffff',
      classNames: ['custom-event-container'],
      extendedProps: {
        schedule: schedule,
        eventColor: eventColor,
      },
    }]
  }

  const start = new Date(startDate)
  const end = endDate ? new Date(endDate) : new Date(start.getTime() + 365 * 24 * 60 * 60 * 1000) // Default 1 year
  const now = new Date()
  const viewStart = new Date(now.getTime() - 30 * 24 * 60 * 60 * 1000) // Show past 30 days
  const viewEnd = new Date(now.getTime() + 180 * 24 * 60 * 60 * 1000) // Show next 180 days (6 months)

  // Parse the initial event time
  const initialStart = new Date(eventStart)
  const initialEnd = new Date(eventEnd)
  const duration = initialEnd.getTime() - initialStart.getTime()

  const currentDate = new Date(Math.max(start.getTime(), viewStart.getTime()))
  let occurrenceCount = 0

  // Generate occurrences
  while (currentDate <= viewEnd && currentDate <= end && occurrenceCount < maxOccurrences) {
    let shouldInclude = false
    const testDate = new Date(currentDate)

    // Check if this date matches the cron pattern
    if (day === '*' && month === '*' && weekday === '*') {
      // Daily
      shouldInclude = true
    } else if (day === '*' && month === '*' && weekday !== '*') {
      // Weekly - cron uses 0-6 where 0=Sunday, but some systems use 0-6 or 1-7
      // JavaScript getDay() returns 0=Sunday, 1=Monday, ..., 6=Saturday
      const jsDayOfWeek = testDate.getDay() // 0=Sunday, 1=Monday, ..., 6=Saturday
      const cronDays = weekday.includes(',')
        ? weekday.split(',').map(d => parseInt(d.trim()))
        : [parseInt(weekday)]
      // Cron can use 0-6 (0=Sunday) or 1-7 (7=Sunday), so check both
      shouldInclude = cronDays.some(cronDay => {
        // If cron uses 0-6 format
        if (cronDay === jsDayOfWeek) return true
        // If cron uses 1-7 format (7=Sunday)
        if (cronDay === 7 && jsDayOfWeek === 0) return true
        // If cron uses 0-6 but we're checking Sunday
        if (cronDay === 0 && jsDayOfWeek === 0) return true
        return false
      })
    } else if (day !== '*' && month === '*' && weekday === '*') {
      // Monthly on specific day
      shouldInclude = parseInt(day) === testDate.getDate()
    } else if (day !== '*' && month !== '*' && weekday === '*') {
      // Yearly
      shouldInclude = parseInt(day) === testDate.getDate() && parseInt(month) === (testDate.getMonth() + 1)
    }

    if (shouldInclude && testDate >= start) {
      // Set the time from the original event
      const eventStartTime = new Date(testDate)
      eventStartTime.setHours(initialStart.getHours(), initialStart.getMinutes(), initialStart.getSeconds(), 0)

      const eventEndTime = new Date(eventStartTime.getTime() + duration)

      // Use clean title without recurrence pattern for calendar display
      const title = schedule.event_title || schedule.name

      const eventColor = getScheduleTypeColor(schedule)

      events.push({
        id: `${schedule.id}-${occurrenceCount}`,
        title: title,
        start: eventStartTime.toISOString(),
        end: eventEndTime.toISOString(),
        allDay: schedule.is_all_day || false,
        backgroundColor: 'transparent',
        borderColor: 'transparent',
        textColor: '#ffffff',
        classNames: ['custom-event-container'],
        extendedProps: {
          schedule: schedule,
          eventColor: eventColor,
        },
      })
      occurrenceCount++
    }

    // Move to next day
    currentDate.setDate(currentDate.getDate() + 1)
  }

  return events
}

// Render custom event content (Vue component would be ideal but FullCalendar supports HTML/DOM nodes)
const renderEventContent = (arg: any) => {
  const event = arg.event
  const props = event.extendedProps
  // Use eventColor from extendedProps, fallback to a default if missing
  const color = props.eventColor || '#2563EB'

  // Create pill structure
  const el = document.createElement('div')
  el.className = 'custom-event-pill group relative w-full h-full flex flex-col justify-center overflow-hidden leading-tight'

  // Light background with 15% opacity
  el.style.backgroundColor = `${color}26` // 15% opacity (hex 26)
  el.style.borderLeft = `3px solid ${color}`
  el.style.borderRadius = '4px'
  el.style.padding = '2px 6px'

  // Title Row
  const titleRow = document.createElement('div')
  titleRow.className = 'flex items-center w-full mb-0.5'

  const title = document.createElement('span')
  title.className = 'text-xs font-semibold truncate'
  title.style.color = color
  title.innerText = event.title

  titleRow.appendChild(title)
  el.appendChild(titleRow)

  // Time / Info Row (only if not all day or if there is extra info)
  if (!event.allDay) {
    const timeRow = document.createElement('div')
    timeRow.className = 'flex items-center gap-1 text-[10px] truncate opacity-90'
    timeRow.style.color = color

    // Format time
    let timeText = ''
    if (event.start) {
      timeText = new Date(event.start).toLocaleTimeString([], {hour: '2-digit', minute:'2-digit'})
    }

    // Add type if available
    if (props.definitionName) {
      timeText += ` • ${props.definitionName}`
    } else if (props.schedule?.schedule_type) {
      timeText += ` • ${props.schedule.schedule_type}`
    }

    timeRow.innerText = timeText
    el.appendChild(timeRow)
  }

  // Mini-popover (Title)
  el.title = `${event.title}\n${props.schedule?.schedule_type || ''}\n${event.start ? new Date(event.start).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ' ') : ''}`

  return { domNodes: [el] }
}

// Render day cell content with Quick Add button
const renderDayCellContent = (arg: any) => {
  const date = arg.date
  const dayNumber = arg.dayNumberText

  const container = document.createElement('div')
  container.className = 'day-cell-content relative h-full w-full flex flex-col items-end p-1'

  const numberEl = document.createElement('span')
  numberEl.className = 'fc-daygrid-day-number'
  numberEl.innerText = dayNumber
  container.appendChild(numberEl)

  // Only show + button for future dates or today
  const today = new Date()
  today.setHours(0,0,0,0)
  if (date >= today) {
    const addBtn = document.createElement('button')
    addBtn.className = 'quick-add-btn absolute top-1 left-1 w-6 h-6 rounded-full bg-primary-50 text-primary hover:bg-primary-100 flex items-center justify-center opacity-0 transition-opacity'
    addBtn.innerHTML = '<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"></line><line x1="5" y1="12" x2="19" y2="12"></line></svg>'
    addBtn.onclick = (e) => {
      e.stopPropagation() // Prevent day click
      // Trigger date select for this specific day
      handleDateSelect({
        start: date,
        end: new Date(date.getTime() + 60*60*1000), // 1 hour
        allDay: false,
        startStr: date.toISOString(),
        endStr: new Date(date.getTime() + 60*60*1000).toISOString(),
        jsEvent: e as any,
        view: arg.view
      })
    }
    container.appendChild(addBtn)
  }

  return { domNodes: [container] }
}

function handleDatesSet(dateInfo: { start: Date; end: Date; startStr: string; endStr: string; timeZone: string; view: any }) {
  // Don't load API events - we're using schedules directly
  // This prevents events from disappearing when calendar view changes
  // if (props.useApi) {
  //   loadCalendarEvents(dateInfo.start, dateInfo.end)
  // }
}

function handleDateSelect(selectInfo: DateSelectArg) {
  if (props.onDateSelect) {
    props.onDateSelect(selectInfo)
  }
  // Unselect after handling
  const calendarApi = calendarRef.value?.getApi()
  if (calendarApi) {
    calendarApi.unselect()
  }
}

function handleDateClick(clickInfo: DateClickArg) {
  if (props.onDateClick) {
    props.onDateClick(clickInfo)
  } else if (props.onDateSelect) {
    // Convert dateClick to DateSelectArg format
    const selectedDate = new Date(clickInfo.date)
    if (clickInfo.allDay || (selectedDate.getHours() === 0 && selectedDate.getMinutes() === 0)) {
      selectedDate.setHours(9, 0, 0, 0) // Default to 9 AM
    }
    const endDate = new Date(selectedDate.getTime() + 60 * 60 * 1000) // Default 1 hour

    const selectInfo: DateSelectArg = {
      start: selectedDate,
      end: endDate,
      allDay: false,
      startStr: selectedDate.toISOString(),
      endStr: endDate.toISOString(),
      jsEvent: clickInfo.jsEvent,
      view: clickInfo.view,
    }
    props.onDateSelect(selectInfo)
  }
}

function handleEventClick(clickInfo: EventClickArg) {
  // Try to get schedule from extendedProps (could be from API or client-side)
  const schedule = clickInfo.event.extendedProps.schedule as TenantSchedule
  if (props.onEventClick && schedule) {
    props.onEventClick(schedule)
  } else if (props.onEventClick && clickInfo.event.extendedProps.calendarEvent) {
    // If we have calendar event but no schedule, try to find schedule by ID
    const calendarEvent = clickInfo.event.extendedProps.calendarEvent as CalendarEvent
    const foundSchedule = props.schedules.find((s) => s.id === calendarEvent.schedule_id)
    if (foundSchedule) {
      props.onEventClick(foundSchedule)
    }
  }
}

// Load initial events when component mounts
onMounted(() => {
  if (props.useApi && calendarRef.value) {
    const calendarApi = calendarRef.value.getApi()
    const view = calendarApi.view
    if (view) {
      const start = view.activeStart
      const end = view.activeEnd
      loadCalendarEvents(start, end)
    }
  }
})
</script>

<template>
  <div class="google-calendar-style">
    <FullCalendar ref="calendarRef" :options="calendarOptions" />
  </div>
</template>

<style scoped>
:deep(.fc-daygrid-day:hover .quick-add-btn) {
  opacity: 1;
}

:deep(.custom-event-pill) {
  transition: transform 0.15s ease;
}
:deep(.custom-event-pill:hover) {
  transform: scale(1.03);
}

:deep(.fc) {
  font-family: var(--font-sans);
  color: #18181b;
  background: #fff;
  border-radius: 1rem;
  overflow: hidden;
}

:deep(.fc-header-toolbar) {
  margin-bottom: 1.5rem;
  padding: 1rem 0.5rem;
  border-bottom: 1px solid #f4f4f5;
}

:deep(.fc-toolbar-title) {
  font-size: 1.25rem;
  font-weight: 600;
  color: #18181b;
  letter-spacing: -0.01em;
}

:deep(.fc-button) {
  background-color: #fff;
  border: 1px solid #e4e4e7;
  color: #71717a;
  font-size: 0.8125rem;
  font-weight: 500;
  padding: 0.5rem 1rem;
  border-radius: 0.75rem;
  transition: all 0.2s ease;
}

:deep(.fc-button:hover) {
  background-color: #fafafa;
  border-color: #d4d4d8;
  box-shadow: 0 1px 3px 0 rgb(0 0 0 / 0.06);
}

:deep(.fc-button-primary:not(:disabled):active),
:deep(.fc-button-primary:not(:disabled).fc-button-active) {
  background-color: #2563EB;
  border-color: #2563EB;
  color: #fff;
  box-shadow: 0 1px 3px 0 rgb(37 99 235 / 0.3);
}

:deep(.fc-daygrid-day) {
  border-color: #f4f4f5;
  min-height: 100px;
}

:deep(.fc-daygrid-day-number) {
  color: #71717a;
  font-size: 0.8125rem;
  padding: 0.5rem;
  font-weight: 500;
}

:deep(.fc-day-today) {
  background-color: #eff6ff;
}

:deep(.fc-day-today .fc-daygrid-day-number) {
  color: #2563EB;
  font-weight: 700;
  background: #2563EB;
  color: #fff;
  width: 1.75rem;
  height: 1.75rem;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  margin: 0.25rem;
}

:deep(.fc-event) {
  border-radius: 0.5rem;
  border: none;
  padding: 3px 6px;
  font-size: 0.75rem;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s ease;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.06);
}

:deep(.fc-event:hover) {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.12);
  transform: translateY(-1px);
  z-index: 10;
}

:deep(.fc-timegrid-slot) {
  height: 3rem;
  border-color: #f4f4f5;
}

:deep(.fc-timegrid-slot-label) {
  color: #a1a1aa;
  font-size: 0.6875rem;
  font-weight: 500;
  border-color: #f4f4f5;
}

:deep(.fc-timegrid-col) {
  border-color: #f4f4f5;
}

:deep(.fc-col-header-cell) {
  border-color: #f4f4f5;
  padding: 0.625rem 0;
}

:deep(.fc-col-header-cell-cushion) {
  color: #71717a;
  font-size: 0.75rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

:deep(.fc-daygrid-event) {
  margin: 2px 4px;
  border-radius: 0.5rem;
}

:deep(.fc-timegrid-event) {
  border-radius: 0.5rem;
  margin: 1px 2px;
}

:deep(.fc-highlight) {
  background-color: #eff6ff;
  border-color: #2563EB;
}

:deep(.fc-select-mirror) {
  background-color: #dbeafe;
  border-color: #2563EB;
}

:deep(.fc-scrollgrid) {
  border-color: #f4f4f5;
}

:deep(.fc th),
:deep(.fc td) {
  border-color: #f4f4f5;
}

:deep(.fc-list-event:hover td) {
  background-color: #fafafa;
}

:deep(.fc-list-day-cushion) {
  background-color: #fafafa;
}
</style>


