/**
 * Calendar Composable
 * Provides calendar-specific logic for displaying and managing schedule events
 * Handles month navigation, date calculations, and event fetching
 */

import { ref, computed, watch } from 'vue'
import { tenantScheduleService } from '@/services/scheduling/tenantSchedule.service'
import type { CalendarEvent, OccurrenceType } from '@/types/scheduling/schedule.types'
import { formatCalendarDate } from '@/utils/date'

export interface CalendarDay {
  date: Date
  dayNumber: number
  isCurrentMonth: boolean
  isToday: boolean
  events: CalendarEvent[]
}

export interface CalendarWeek {
  days: CalendarDay[]
}

export const useCalendar = () => {
  // ============================================================================
  // State
  // ============================================================================

  const currentDate = ref(new Date())
  const events = ref<CalendarEvent[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  // ============================================================================
  // Computed Properties
  // ============================================================================

  const currentYear = computed(() => currentDate.value.getFullYear())
  const currentMonth = computed(() => currentDate.value.getMonth())

  const monthName = computed(() => {
    return formatCalendarDate(new Date(Date.UTC(currentDate.value.getFullYear(), currentDate.value.getMonth(), 1)), { format: { month: 'long' } })
  })

  const yearDisplay = computed(() => currentYear.value.toString())

  /**
   * Get the first day of the current month
   */
  const firstDayOfMonth = computed(() => {
    return new Date(currentYear.value, currentMonth.value, 1)
  })

  /**
   * Get the last day of the current month
   */
  const lastDayOfMonth = computed(() => {
    return new Date(currentYear.value, currentMonth.value + 1, 0)
  })

  /**
   * Get the start date for calendar display (includes days from previous month)
   */
  const calendarStartDate = computed(() => {
    const firstDay = firstDayOfMonth.value
    const dayOfWeek = firstDay.getDay() // 0 = Sunday
    const daysToSubtract = dayOfWeek
    return new Date(firstDay.getTime() - daysToSubtract * 24 * 60 * 60 * 1000)
  })

  /**
   * Get the end date for calendar display (includes days from next month)
   */
  const calendarEndDate = computed(() => {
    const lastDay = lastDayOfMonth.value
    const dayOfWeek = lastDay.getDay() // 0 = Sunday
    const daysToAdd = 6 - dayOfWeek
    return new Date(lastDay.getTime() + daysToAdd * 24 * 60 * 60 * 1000)
  })

  /**
   * Generate calendar weeks with days and events
   */
  const calendarWeeks = computed<CalendarWeek[]>(() => {
    const weeks: CalendarWeek[] = []
    const today = new Date()
    today.setHours(0, 0, 0, 0)

    const currentDay = new Date(calendarStartDate.value)
    const endDate = calendarEndDate.value

    while (currentDay <= endDate) {
      const week: CalendarWeek = { days: [] }

      // Generate 7 days for the week
      for (let i = 0; i < 7; i++) {
        const dayDate = new Date(currentDay)
        const dayEvents = getEventsForDate(dayDate)

        week.days.push({
          date: dayDate,
          dayNumber: dayDate.getDate(),
          isCurrentMonth: dayDate.getMonth() === currentMonth.value,
          isToday: dayDate.getTime() === today.getTime(),
          events: dayEvents,
        })

        currentDay.setDate(currentDay.getDate() + 1)
      }

      weeks.push(week)
    }

    return weeks
  })

  /**
   * Count total events in current view
   */
  const totalEvents = computed(() => events.value.length)

  /**
   * Count events by occurrence type
   */
  const oneTimeEventCount = computed(() => {
    return events.value.filter((e) => e.occurrence_type === 'one_time').length
  })

  const recurringEventCount = computed(() => {
    return events.value.filter((e) => e.occurrence_type === 'recurring').length
  })

  // ============================================================================
  // Methods
  // ============================================================================

  /**
   * Get events for a specific date
   */
  const getEventsForDate = (date: Date): CalendarEvent[] => {
    const targetDate = new Date(date)
    targetDate.setHours(0, 0, 0, 0)

    return events.value.filter((event) => {
      const eventStart = new Date(event.event_start_time)
      eventStart.setHours(0, 0, 0, 0)

      // For one-time events, check if the event starts on this date
      if (event.occurrence_type === 'one_time') {
        return eventStart.getTime() === targetDate.getTime()
      }

      // For recurring events, check if the event would occur on this date
      // This is a simplified check - in a real implementation, you'd parse the cron expression
      // For now, we'll show recurring events on their start date if within the month
      return eventStart.getTime() === targetDate.getTime()
    })
  }

  /**
   * Get color for event based on type
   */
  const getEventColor = (event: CalendarEvent): string => {
    if (event.color) {
      return event.color
    }

    // Default color scheme based on occurrence type
    if (event.occurrence_type === 'one_time') {
      return 'bg-blue-500'
    } else {
      return 'bg-purple-500'
    }
  }

  /**
   * Get background color for event badge
   */
  const getEventBadgeColor = (event: CalendarEvent): string => {
    if (event.occurrence_type === 'one_time') {
      return 'bg-blue-100 text-blue-700 border-blue-200'
    } else {
      return 'bg-purple-100 text-purple-700 border-purple-200'
    }
  }

  /**
   * Fetch calendar events for the current month view
   */
  const fetchCalendarEvents = async () => {
    loading.value = true
    error.value = null

    try {
      const startDate = calendarStartDate.value
      const endDate = calendarEndDate.value

      const fetchedEvents = await tenantScheduleService.getCalendarEvents(startDate, endDate)
      events.value = fetchedEvents
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch calendar events'
      console.error('Error fetching calendar events:', err)
      events.value = []
    } finally {
      loading.value = false
    }
  }

  /**
   * Navigate to the previous month
   */
  const previousMonth = async () => {
    currentDate.value = new Date(currentYear.value, currentMonth.value - 1, 1)
    await fetchCalendarEvents()
  }

  /**
   * Navigate to the next month
   */
  const nextMonth = async () => {
    currentDate.value = new Date(currentYear.value, currentMonth.value + 1, 1)
    await fetchCalendarEvents()
  }

  /**
   * Go to today's date
   */
  const goToToday = async () => {
    currentDate.value = new Date()
    await fetchCalendarEvents()
  }

  /**
   * Go to a specific month/year
   */
  const goToDate = async (year: number, month: number) => {
    currentDate.value = new Date(year, month, 1)
    await fetchCalendarEvents()
  }

  /**
   * Format event time for display
   */
  const formatEventTime = (event: CalendarEvent): string => {
    const startTime = new Date(event.event_start_time)
    const timeString = startTime.toLocaleTimeString('en-US', {
      hour: 'numeric',
      minute: '2-digit',
      hour12: true,
    })

    if (event.event_end_time) {
      const endTime = new Date(event.event_end_time)
      const endTimeString = endTime.toLocaleTimeString('en-US', {
        hour: 'numeric',
        minute: '2-digit',
        hour12: true,
      })
      return `${timeString} - ${endTimeString}`
    }

    return timeString
  }

  /**
   * Get event type label
   */
  const getEventTypeLabel = (occurrenceType: OccurrenceType): string => {
    return occurrenceType === 'one_time' ? 'One-time' : 'Recurring'
  }

  /**
   * Check if a date has events
   */
  const hasEvents = (date: Date): boolean => {
    return getEventsForDate(date).length > 0
  }

  /**
   * Get event count for a date
   */
  const getEventCount = (date: Date): number => {
    return getEventsForDate(date).length
  }

  // ============================================================================
  // Watchers
  // ============================================================================

  // Watch for month/year changes and fetch events
  watch([currentYear, currentMonth], async () => {
    await fetchCalendarEvents()
  })

  // ============================================================================
  // Return Composable API
  // ============================================================================

  return {
    // State
    currentDate,
    events,
    loading,
    error,

    // Computed
    currentYear,
    currentMonth,
    monthName,
    yearDisplay,
    firstDayOfMonth,
    lastDayOfMonth,
    calendarStartDate,
    calendarEndDate,
    calendarWeeks,
    totalEvents,
    oneTimeEventCount,
    recurringEventCount,

    // Methods
    fetchCalendarEvents,
    previousMonth,
    nextMonth,
    goToToday,
    goToDate,
    getEventsForDate,
    getEventColor,
    getEventBadgeColor,
    formatEventTime,
    getEventTypeLabel,
    hasEvents,
    getEventCount,
  }
}
