<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useTranslation } from 'i18next-vue'
import FullCalendar from '@fullcalendar/vue3'
import dayGridPlugin from '@fullcalendar/daygrid'
import timeGridPlugin from '@fullcalendar/timegrid'
import interactionPlugin from '@fullcalendar/interaction'
import type { EventInput, DateSelectArg, EventClickArg } from '@fullcalendar/core'
import type { DateClickArg } from '@fullcalendar/interaction'
import frLocale from '@fullcalendar/core/locales/fr'
import { Calendar, Clock } from 'lucide-vue-next'
import i18next from 'i18next'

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
  prospectId?: string
  activities?: ScheduledActivity[]
  onDateSelect?: (dateInfo: DateSelectArg) => void
  onEventClick?: (event: EventClickArg) => void
  initialView?: 'dayGridMonth' | 'timeGridWeek' | 'timeGridDay'
  selectable?: boolean
  selectMirror?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  prospectId: '',
  activities: () => [],
  initialView: 'dayGridMonth',
  selectable: true,
  selectMirror: true,
})

const { t } = useTranslation()

const calendarRef = ref<InstanceType<typeof FullCalendar>>()

const calendarOptions = computed(() => ({
  plugins: [dayGridPlugin, timeGridPlugin, interactionPlugin],
  initialView: props.initialView,
  headerToolbar: {
    left: 'prev,next today',
    center: 'title',
    right: 'dayGridMonth,timeGridWeek,timeGridDay',
  },
  selectable: props.selectable,
  selectMirror: props.selectMirror,
  select: handleDateSelect,
  dateClick: handleDateClick, // Add dateClick handler for month/day grid views
  eventClick: handleEventClick,
  events: calendarEvents.value,
  height: 'auto',
  locale: i18next.language?.startsWith('fr') ? frLocale : 'en',
  firstDay: 1, // Monday
  slotMinTime: '08:00:00',
  slotMaxTime: '20:00:00',
  allDaySlot: true, // Enable all-day slot for better date selection
  weekends: true,
  editable: false,
  eventDisplay: 'block',
  eventColor: '#533afd',
  eventTextColor: '#ffffff',
  eventBorderColor: '#4434d4',
  selectConstraint: {
    start: new Date().toISOString().split('T')[0], // Can't select past dates
  },
  selectMinDistance: 0, // Allow single-day selection
  selectOverlap: true, // Allow selection even if events exist
}))

const calendarEvents = computed<EventInput[]>(() => {
  return props.activities.map((activity) => ({
    id: activity.id,
    title: getActivityTitle(activity),
    start: activity.start,
    end: activity.end || addDuration(activity.start, 30), // Default 30 minutes
    backgroundColor: getActivityColor(activity.type),
    borderColor: getActivityBorderColor(activity.type),
    textColor: '#ffffff',
    extendedProps: {
      type: activity.type,
      prospectId: activity.prospectId,
      propertyId: activity.propertyId,
      status: activity.status || 'scheduled',
    },
  }))
})

function getActivityTitle(activity: ScheduledActivity): string {
  const typeLabels = {
    visit: t('prospects.calendar.visit', 'Property Visit'),
    interview: t('prospects.calendar.interview', 'Interview'),
    delivery: t('prospects.calendar.delivery', 'Delivery'),
  }
  return typeLabels[activity.type] || activity.title
}

function getActivityColor(type: ScheduledActivity['type']): string {
  const colors = {
    visit: '#3B82F6', // teal-600
    interview: '#7c3aed', // purple-600
    delivery: '#10b981', // teal-500
  }
  return colors[type] || '#6b7280'
}

function getActivityBorderColor(type: ScheduledActivity['type']): string {
  const colors = {
    visit: '#1D4ED8', // teal-700
    interview: '#6d28d9', // purple-700
    delivery: '#2563EB', // teal-600
  }
  return colors[type] || '#4b5563'
}

function addDuration(start: string, minutes: number): string {
  const date = new Date(start)
  date.setMinutes(date.getMinutes() + minutes)
  return date.toISOString()
}

function handleDateSelect(selectInfo: DateSelectArg) {
  // For time grid views, use the selection directly
  if (props.onDateSelect) {
    props.onDateSelect(selectInfo)
  }
  // Clear selection after handling (for visual feedback)
  const calendarApi = calendarRef.value?.getApi()
  if (calendarApi) {
    calendarApi.unselect()
  }
}

function handleDateClick(clickInfo: DateClickArg) {
  // For month/day grid views, convert dateClick to DateSelectArg format
  if (props.onDateSelect) {
    // Set default time to 9 AM if no time is specified
    const selectedDate = new Date(clickInfo.date)
    if (clickInfo.allDay || selectedDate.getHours() === 0 && selectedDate.getMinutes() === 0) {
      selectedDate.setHours(9, 0, 0, 0) // Default to 9 AM
    }
    const endDate = new Date(selectedDate.getTime() + 60 * 60 * 1000) // Default 1 hour duration

    const selectInfo: DateSelectArg = {
      start: selectedDate,
      end: endDate,
      allDay: false, // Always allow time selection
      startStr: selectedDate.toISOString(),
      endStr: endDate.toISOString(),
      jsEvent: clickInfo.jsEvent,
      view: clickInfo.view,
    }
    props.onDateSelect(selectInfo)
  }
}

function handleEventClick(clickInfo: EventClickArg) {
  if (props.onEventClick) {
    props.onEventClick(clickInfo)
  }
}

// Expose methods for parent components
defineExpose({
  getApi: () => calendarRef.value?.getApi(),
})
</script>

<template>
  <div class="prospect-calendar">
    <div class="bg-card border border-border rounded-2xl p-6 shadow-md">
      <div class="flex items-center gap-2.5 mb-5">
        <div class="flex items-center justify-center w-8 h-8 rounded-lg bg-primary/10">
          <Calendar class="w-4 h-4 text-primary" />
        </div>
        <h3 class="font-semibold tracking-tight text-foreground text-lg">
          {{ t('prospects.calendar.scheduledActivities', 'Scheduled Activities') }}
        </h3>
      </div>

      <FullCalendar
        ref="calendarRef"
        :options="calendarOptions"
        class="prospect-calendar-container"
      />
    </div>
  </div>
</template>

<style scoped>
/* ─── Base ─── */
:deep(.fc) {
  font-family: var(--font-sans);
  color: var(--foreground);
}

/* ─── Toolbar ─── */
:deep(.fc-header-toolbar) {
  margin-bottom: 1.25rem !important;
  flex-wrap: wrap;
  gap: 0.5rem;
  padding: 0;
}

:deep(.fc-toolbar-title) {
  font-family: var(--font-sans);
  font-weight: 600;
  font-size: 1.125rem;
  letter-spacing: -0.01em;
  color: var(--foreground);
}

/* ─── Buttons (nav + view toggle) ─── */
:deep(.fc-button) {
  background-color: var(--card);
  border: 1px solid var(--border);
  color: var(--foreground);
  padding: 0.375rem 0.75rem;
  border-radius: 8px;
  font-weight: 500;
  font-size: 0.8125rem;
  font-family: var(--font-sans);
  transition: all 0.15s ease;
  box-shadow: 0 1px 2px 0 rgba(50, 50, 93, 0.06);
  text-transform: none;
}

:deep(.fc-button:hover) {
  background-color: var(--muted);
  border-color: var(--border);
  box-shadow: 0 2px 5px 0 rgba(50, 50, 93, 0.1), 0 1px 2px -1px rgba(0, 0, 0, 0.06);
}

:deep(.fc-button-active),
:deep(.fc-button-primary:not(:disabled):active),
:deep(.fc-button-primary:not(:disabled).fc-button-active) {
  background-color: var(--primary) !important;
  border-color: var(--primary) !important;
  color: #ffffff !important;
  box-shadow: 0 2px 8px -2px rgba(83, 58, 253, 0.4);
}

:deep(.fc-button:focus) {
  outline: none;
  box-shadow: 0 0 0 2px var(--card), 0 0 0 4px rgba(83, 58, 253, 0.25);
}

:deep(.fc-button-group) {
  border-radius: 8px;
  overflow: hidden;
}

:deep(.fc-button-group > .fc-button) {
  border-radius: 0;
}

:deep(.fc-button-group > .fc-button:first-child) {
  border-top-left-radius: 8px;
  border-bottom-left-radius: 8px;
}

:deep(.fc-button-group > .fc-button:last-child) {
  border-top-right-radius: 8px;
  border-bottom-right-radius: 8px;
}

/* ─── Today button ─── */
:deep(.fc-today-button) {
  background-color: var(--primary) !important;
  border-color: var(--primary) !important;
  color: #ffffff !important;
  font-weight: 600;
  box-shadow: 0 1px 3px 0 rgba(83, 58, 253, 0.2);
}

:deep(.fc-today-button:hover) {
  opacity: 0.9;
}

:deep(.fc-today-button:disabled) {
  opacity: 0.5;
}

/* ─── Column headers (MON, TUE...) ─── */
:deep(.fc-col-header-cell) {
  background-color: var(--muted);
  padding: 0.625rem 0.5rem;
  font-weight: 600;
  color: var(--muted-foreground);
  border-color: var(--border);
  font-family: var(--font-sans);
  text-transform: uppercase;
  font-size: 0.6875rem;
  letter-spacing: 0.06em;
}

/* ─── Day cells ─── */
:deep(.fc-daygrid-day) {
  background-color: var(--card);
  border-color: var(--border);
  transition: background-color 0.15s ease;
}

:deep(.fc-daygrid-day:hover) {
  background-color: rgba(83, 58, 253, 0.02);
}

:deep(.fc-daygrid-day.fc-day-today) {
  background-color: rgba(83, 58, 253, 0.04) !important;
}

:deep(.fc-daygrid-day-number) {
  color: var(--foreground);
  padding: 0.5rem;
  font-weight: 500;
  font-size: 0.8125rem;
}

:deep(.fc-day-today .fc-daygrid-day-number) {
  background-color: var(--primary);
  color: #ffffff;
  border-radius: 50%;
  width: 1.75rem;
  height: 1.75rem;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
  font-size: 0.75rem;
  margin: 0.25rem;
}

/* ─── Time grid ─── */
:deep(.fc-timegrid-slot-label) {
  color: var(--muted-foreground);
  font-size: 0.6875rem;
  font-weight: 500;
  padding: 0.25rem 0.5rem;
}

:deep(.fc-timegrid-slot) {
  height: 2.5rem;
  border-color: var(--border);
}

:deep(.fc-timegrid-slot-minor) {
  border-color: rgba(229, 237, 245, 0.5);
}

/* ─── Events ─── */
:deep(.fc-event) {
  cursor: pointer;
  border-radius: 6px;
  padding: 0.125rem 0.5rem;
  font-size: 0.75rem;
  font-weight: 500;
  font-family: var(--font-sans);
  box-shadow: 0 1px 3px 0 rgba(50, 50, 93, 0.1), 0 1px 2px -1px rgba(0, 0, 0, 0.06);
  border-width: 0;
  border-left: 3px solid;
  transition: transform 0.15s ease, box-shadow 0.15s ease;
}

:deep(.fc-event:hover) {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px -2px rgba(50, 50, 93, 0.2), 0 2px 4px -2px rgba(0, 0, 0, 0.08);
}

:deep(.fc-daygrid-event) {
  margin: 1px 4px;
}

:deep(.fc-timegrid-event) {
  margin: 1px;
  border-radius: 6px;
}

:deep(.fc-timegrid-col-events) {
  margin: 0 2px;
}

/* ─── Grid borders ─── */
:deep(.fc-scrollgrid) {
  border-color: var(--border);
  border-radius: 12px;
  overflow: hidden;
}

:deep(.fc-scrollgrid-section-header > td) {
  border-color: var(--border);
}

:deep(.fc-scrollgrid-section-body > td) {
  border-color: var(--border);
}

:deep(.fc-daygrid-day-frame) {
  min-height: 5.5rem;
}

/* ─── Now indicator ─── */
:deep(.fc-timegrid-now-indicator-line) {
  border-color: var(--primary);
  border-width: 2px;
}

:deep(.fc-timegrid-now-indicator-arrow) {
  border-color: var(--primary);
  border-width: 5px;
}

/* ─── Selection highlight ─── */
:deep(.fc-highlight) {
  background-color: rgba(83, 58, 253, 0.08) !important;
}

:deep(.fc-daygrid-day.fc-day-other) {
  background-color: rgba(246, 245, 244, 0.5);
}

:deep(.fc-daygrid-day.fc-day-other .fc-daygrid-day-number) {
  color: var(--muted-foreground);
  opacity: 0.5;
}
</style>

