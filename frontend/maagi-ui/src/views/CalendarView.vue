<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Page Header -->
    <div class="bg-white border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
        <div class="flex items-center justify-between">
          <div>
            <h1 class="text-2xl font-bold text-gray-900">
              {{ t('calendar.title', 'Calendar') }}
            </h1>
            <p class="mt-1 text-sm text-gray-500">
              {{ t('calendar.subtitle', 'View and manage all scheduled events') }}
            </p>
          </div>
          <button
            class="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
            @click="showCreateModal = true"
          >
            {{ t('calendar.createEvent', 'New Event') }}
          </button>
        </div>

        <!-- Filter toolbar -->
        <div class="mt-4 flex items-center gap-3 flex-wrap">
          <label class="sr-only" for="event-type-filter">
            {{ t('calendar.allTypes', 'All Event Types') }}
          </label>
          <select
            id="event-type-filter"
            v-model="filterEventType"
            class="text-sm border border-gray-300 rounded-md px-3 py-1.5 focus:outline-none focus:ring-2 focus:ring-blue-500"
            @change="refreshCalendar"
          >
            <option value="">{{ t('calendar.allTypes', 'All Event Types') }}</option>
            <option value="viewing">{{ t('calendar.types.viewing', 'Visits') }}</option>
            <option value="interview">{{ t('calendar.types.interview', 'Interviews') }}</option>
            <option value="inspection">{{ t('calendar.types.inspection', 'Inspections') }}</option>
            <option value="deadline">{{ t('calendar.types.deadline', 'Deadlines') }}</option>
            <option value="meeting">{{ t('calendar.types.meeting', 'Meetings') }}</option>
            <option value="contract_signing">
              {{ t('calendar.types.contract_signing', 'Contract Signing') }}
            </option>
          </select>
        </div>
      </div>
    </div>

    <!-- Calendar -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
      <!-- Leasing sub-nav — only when opened as the Leasing → Calendar tab. -->
      <LeasingTabs v-if="isLeasingCalendar" />
      <div :class="isLeasingCalendar ? 'grid grid-cols-1 lg:grid-cols-[1fr_22rem] gap-6 items-stretch' : ''">
        <div class="bg-white rounded-lg shadow p-4">
          <FullCalendar ref="calendarRef" :options="calendarOptions" />
        </div>

        <!-- Upcoming (Next 30 days) side rail — leasing calendar only. Lease-focused:
             expirations, renewals and lease starts in the window. -->
        <aside v-if="isLeasingCalendar" class="bg-white rounded-lg shadow p-4 flex flex-col max-h-[calc(100vh-12rem)]" data-testid="calendar-upcoming-rail">
          <h2 class="text-sm font-semibold text-gray-900 mb-3 shrink-0">
            {{ t('calendar.upcoming.title', 'Upcoming (Next 30 days)') }}
          </h2>

          <p v-if="loadingUpcoming" class="text-sm text-gray-400">{{ t('common.loading', 'Loading…') }}</p>

          <!-- All caught up — green checkmark (mirrors the old overview). -->
          <div v-else-if="upcomingItems.length === 0" class="flex-1 flex flex-col items-center justify-center text-center py-10">
            <CheckCircleIcon class="h-12 w-12 text-green-500 mb-3" />
            <p class="text-sm font-medium text-gray-900">{{ t('calendar.upcoming.allClearTitle', 'All caught up') }}</p>
            <p class="text-xs text-gray-500 mt-1">{{ t('calendar.upcoming.empty', 'Nothing due in the next 30 days.') }}</p>
          </div>

          <ul v-else class="space-y-3 overflow-y-auto flex-1 -mr-1 pr-1">
            <li v-for="item in upcomingItems" :key="item.id" class="flex gap-3">
              <div class="flex flex-col items-center justify-center rounded-md border w-12 shrink-0 py-1" :class="item.borderClass">
                <span class="text-[10px] font-semibold uppercase text-gray-400">{{ formatMonth(item.date) }}</span>
                <span class="text-base font-bold text-gray-900 tabular-nums leading-none">{{ formatDay(item.date) }}</span>
              </div>
              <div class="min-w-0">
                <div class="flex items-center gap-1.5">
                  <span class="h-2 w-2 rounded-full shrink-0" :class="item.dotClass" aria-hidden="true"></span>
                  <p class="text-sm font-medium text-gray-900 truncate" :title="item.title">{{ item.title }}</p>
                </div>
                <p class="text-xs text-gray-500 truncate" :title="item.subtitle">{{ item.kindLabel }}<span v-if="item.subtitle"> · {{ item.subtitle }}</span></p>
              </div>
            </li>
          </ul>
        </aside>
      </div>
    </div>

    <!-- Create Event Modal -->
    <CreateEventModal
      :is-open="showCreateModal"
      :initial-date="selectedDate"
      @close="showCreateModal = false"
      @created="handleEventCreated"
    />

    <!-- Event Detail Modal -->
    <div v-if="showEventDetail && selectedEvent" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50" @click.self="showEventDetail = false">
      <div class="bg-white rounded-lg shadow-xl max-w-md w-full mx-4 overflow-hidden">
        <!-- Header with color bar -->
        <div class="h-2" :style="{ backgroundColor: eventTypeColors[selectedEvent.eventType] || '#6B7280' }"></div>
        <div class="p-6">
          <div class="flex items-start justify-between mb-4">
            <div>
              <h3 class="text-lg font-semibold text-gray-900">{{ selectedEvent.title }}</h3>
              <span v-if="selectedEvent.eventType" class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium mt-1"
                :style="{ backgroundColor: (eventTypeColors[selectedEvent.eventType] || '#6B7280') + '20', color: eventTypeColors[selectedEvent.eventType] || '#6B7280' }">
                {{ t(`calendar.types.${selectedEvent.eventType}`, selectedEvent.eventType) }}
              </span>
            </div>
            <button @click="showEventDetail = false" class="text-gray-400 hover:text-gray-600 text-xl">&times;</button>
          </div>

          <div class="space-y-3 text-sm">
            <!-- Date/Time -->
            <div class="flex items-center gap-2 text-gray-600">
              <svg class="w-4 h-4 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
              </svg>
              <span>
                {{ selectedEvent.allDay ? formatDateOnly(selectedEvent.start) : formatDateTimeFull(selectedEvent.start) }}
                <template v-if="selectedEvent.end"> — {{ selectedEvent.allDay ? formatDateOnly(selectedEvent.end) : formatTimePart(selectedEvent.end) }}</template>
              </span>
            </div>

            <!-- Location -->
            <div v-if="selectedEvent.location" class="flex items-center gap-2 text-gray-600">
              <svg class="w-4 h-4 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
              </svg>
              <span>{{ selectedEvent.location }}</span>
            </div>

            <!-- Description -->
            <div v-if="selectedEvent.description" class="flex items-start gap-2 text-gray-600">
              <svg class="w-4 h-4 text-gray-400 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h7" />
              </svg>
              <span>{{ selectedEvent.description }}</span>
            </div>
          </div>

          <div class="mt-6 flex justify-end">
            <button @click="showEventDetail = false" class="px-4 py-2 text-sm font-medium text-gray-700 bg-gray-100 rounded-md hover:bg-gray-200">
              {{ t('common.close', 'Fermer') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import FullCalendar from '@fullcalendar/vue3'
import dayGridPlugin from '@fullcalendar/daygrid'
import timeGridPlugin from '@fullcalendar/timegrid'
import listPlugin from '@fullcalendar/list'
import interactionPlugin from '@fullcalendar/interaction'
import frLocale from '@fullcalendar/core/locales/fr'
import { useRoute } from 'vue-router'
import { CheckCircleIcon } from '@heroicons/vue/24/outline'
import { schedulesApi, type CalendarEvent } from '@/services/schedulesApi'
import { leaseApi } from '@/services/leaseApi'
import CreateEventModal from '@/features/calendar/components/CreateEventModal.vue'
import LeasingTabs from '@/features/leases/components/LeasingTabs.vue'
import { formatCalendarDate } from '@/utils/date'

// ─── Composables ───────────────────────────────────────────────────────────────

const { t, locale } = useI18n()
const route = useRoute()

// ── Upcoming (Next 30 days) side rail — only on the Leasing → Calendar tab ──
// Lease-focused: lease expirations + renewals + starts (plus any scheduled events)
// in the next 30 days, so the operator sees what's actually coming due.
const isLeasingCalendar = computed(() => route.name === 'leasing-calendar')
const loadingUpcoming = ref(false)

interface UpcomingItem {
  id: string
  date: string
  title: string
  subtitle: string
  kind: 'expiring' | 'renewal' | 'start' | 'event'
  kindLabel: string
  dotClass: string
  borderClass: string
}

const upcomingItems = ref<UpcomingItem[]>([])

const KIND_STYLE: Record<UpcomingItem['kind'], { dot: string; border: string; key: string }> = {
  expiring: { dot: 'bg-amber-500', border: 'border-amber-200', key: 'calendar.upcoming.kinds.expiring' },
  renewal: { dot: 'bg-blue-500', border: 'border-blue-200', key: 'calendar.upcoming.kinds.renewal' },
  start: { dot: 'bg-green-500', border: 'border-green-200', key: 'calendar.upcoming.kinds.start' },
  event: { dot: 'bg-gray-400', border: 'border-gray-200', key: 'calendar.upcoming.kinds.event' },
}

function classifyEvent(t?: string): UpcomingItem['kind'] {
  const v = (t || '').toLowerCase()
  if (v.includes('renew')) return 'renewal'
  if (v.includes('start') || v.includes('move_in') || v.includes('lease_start')) return 'start'
  if (v.includes('expir') || v.includes('end')) return 'expiring'
  return 'event'
}

function makeItem(id: string, date: string, title: string, subtitle: string, kind: UpcomingItem['kind']): UpcomingItem {
  const style = KIND_STYLE[kind]
  return { id, date, title, subtitle, kind, kindLabel: t(style.key), dotClass: style.dot, borderClass: style.border }
}

async function fetchUpcoming() {
  if (!isLeasingCalendar.value) return
  loadingUpcoming.value = true
  try {
    // Lower bound = start of TODAY (not the current instant) so items due today —
    // lease end-dates are midnight — are included, not skipped.
    const startOfToday = new Date()
    startOfToday.setHours(0, 0, 0, 0)
    const end = new Date(startOfToday.getTime() + 30 * 24 * 60 * 60 * 1000)
    const inWindow = (d: string) => {
      const t2 = new Date(d).getTime()
      return t2 >= startOfToday.getTime() && t2 <= end.getTime()
    }

    const [expiring, events] = await Promise.all([
      leaseApi.getExpiringLeases(30).catch(() => []),
      schedulesApi.getCalendarEvents(startOfToday.toISOString(), end.toISOString()).catch(() => [] as CalendarEvent[]),
    ])

    const items: UpcomingItem[] = []

    for (const l of expiring ?? []) {
      if (!l.endDate || !inWindow(l.endDate)) continue
      const who = titledName(l.renterName || l.tenantName, l.renterSalutation, t) || l.leaseNumber || ''
      const where = [l.propertyName, l.unitNumber].filter(Boolean).join(' · ')
      items.push(makeItem(`exp-${l.id}`, l.endDate, who || l.leaseNumber || 'Lease', where, 'expiring'))
    }

    for (const e of events ?? []) {
      if (!e.start_time || !inWindow(e.start_time)) continue
      items.push(makeItem(`ev-${e.id}`, e.start_time, e.title, e.location || e.description || '', classifyEvent(e.event_type || e.calendar_event_type)))
    }

    upcomingItems.value = items
      .sort((a, b) => new Date(a.date).getTime() - new Date(b.date).getTime())
      .slice(0, 12)
  } catch (err) {
    console.error('[CalendarView] Failed to fetch upcoming items:', err)
    upcomingItems.value = []
  } finally {
    loadingUpcoming.value = false
  }
}

// Reuse the shared date util (UTC calendar semantics + locale + invalid guard);
// undefined parts drop from the Intl output so we get just the month / just the day.
function formatMonth(dateStr: string): string {
  return formatCalendarDate(dateStr, { locale: locale.value, format: { month: 'short', year: undefined, day: undefined } })
}
function formatDay(dateStr: string): string {
  return formatCalendarDate(dateStr, { locale: locale.value, format: { day: 'numeric', year: undefined, month: undefined } })
}

onMounted(fetchUpcoming)

// ─── State ─────────────────────────────────────────────────────────────────────

const calendarRef = ref<InstanceType<typeof FullCalendar> | null>(null)
const showCreateModal = ref(false)
const showEventDetail = ref(false)
const selectedDate = ref<Date | null>(null)
const selectedEvent = ref<any>(null)
const filterEventType = ref('')

// ─── Constants ─────────────────────────────────────────────────────────────────

/** Background colour for each event type */
const eventTypeColors: Record<string, string> = {
  viewing: '#10B981',        // emerald-500
  interview: '#3B82F6',      // blue-500
  inspection: '#F59E0B',     // amber-500
  deadline: '#EF4444',       // red-500
  meeting: '#6366F1',        // indigo-500
  contract_signing: '#8B5CF6', // violet-500
  follow_up: '#F59E0B',      // amber-500
  delivery: '#14B8A6',       // teal-500
}

// ─── FullCalendar Options ───────────────────────────────────────────────────────

const calendarOptions = computed(() => ({
  plugins: [dayGridPlugin, timeGridPlugin, listPlugin, interactionPlugin],
  initialView: 'dayGridMonth',
  headerToolbar: {
    left: 'prev,next today',
    center: 'title',
    right: 'dayGridMonth,timeGridWeek,timeGridDay,listWeek',
  },
  locale: locale.value === 'fr' ? frLocale : undefined,
  selectable: true,
  editable: false,
  dayMaxEvents: 3,
  height: 'auto',

  /**
   * Fetch events from the schedules API.
   * FullCalendar calls this whenever the visible date range changes.
   */
  events: async (
    fetchInfo: { startStr: string; endStr: string },
    successCallback: (events: any[]) => void,
    failureCallback: (error: any) => void,
  ) => {
    try {
      const events = await schedulesApi.getCalendarEvents(fetchInfo.startStr, fetchInfo.endStr)

      // Apply client-side type filter when selected
      const filtered =
        filterEventType.value
          ? events.filter(
              (e) =>
                e.calendar_event_type === filterEventType.value ||
                e.event_type === filterEventType.value,
            )
          : events

      // Map to FullCalendar event format
      // API returns event_title, event_start_time, etc. (not title, start_time)
      const fcEvents = filtered.map((e: any) => {
        const type = e.calendar_event_type || e.event_type || ''
        const color = eventTypeColors[type] || '#6B7280'
        return {
          id: e.id,
          title: e.event_title || e.title || e.name || 'Untitled',
          start: e.event_start_time || e.start_time,
          end: e.event_end_time || e.end_time || undefined,
          allDay: e.is_all_day,
          backgroundColor: color,
          borderColor: color,
          textColor: '#ffffff',
          extendedProps: {
            description: e.event_description || e.description,
            location: e.event_location || e.location,
            eventType: type,
            status: e.status,
            metadata: e.metadata,
          },
        }
      })

      // On the Leasing → Calendar tab, also mark lease expirations on the grid
      // (the mockup shows "Lease Expiring …" blocks). Pull expirations up to the
      // visible range's end and keep those that fall inside [startStr, endStr].
      if (isLeasingCalendar.value && (!filterEventType.value || filterEventType.value === 'deadline')) {
        const startMs = new Date(fetchInfo.startStr).getTime()
        const endMs = new Date(fetchInfo.endStr).getTime()
        const startOfToday = new Date(); startOfToday.setHours(0, 0, 0, 0)
        const daysAhead = Math.ceil((endMs - startOfToday.getTime()) / (24 * 60 * 60 * 1000))
        if (daysAhead > 0) {
          const expiring = await leaseApi.getExpiringLeases(Math.min(daysAhead, 400)).catch(() => [])
          for (const l of expiring) {
            if (!l.endDate) continue
            const ms = new Date(l.endDate).getTime()
            if (ms < startMs || ms > endMs) continue
            const who = titledName(l.renterName || l.tenantName, l.renterSalutation, t) || l.leaseNumber || 'Lease'
            const where = [l.propertyName, l.unitNumber].filter(Boolean).join(' · ')
            fcEvents.push({
              id: `lease-exp-${l.id}`,
              title: `${t('calendar.upcoming.kinds.expiring', 'Lease expiring')}: ${who}`,
              start: l.endDate,
              end: undefined,
              allDay: true,
              backgroundColor: '#F59E0B',
              borderColor: '#F59E0B',
              textColor: '#ffffff',
              extendedProps: { description: where, location: where, eventType: 'lease_expiring', status: 'active', metadata: undefined },
            })
          }
        }
      }

      successCallback(fcEvents)
    } catch (err) {
      console.error('[CalendarView] Failed to fetch calendar events:', err)
      failureCallback(err)
    }
  },

  /** Open create-event modal pre-filled with the clicked date */
  dateClick: (info: { date: Date }) => {
    selectedDate.value = info.date
    showCreateModal.value = true
  },

  /** Show event detail in a modal */
  eventClick: (info: {
    event: {
      title: string
      startStr: string
      endStr: string
      allDay: boolean
      extendedProps: { location?: string; description?: string; eventType?: string; status?: string }
    }
  }) => {
    selectedEvent.value = {
      title: info.event.title,
      start: info.event.startStr,
      end: info.event.endStr,
      allDay: info.event.allDay,
      ...info.event.extendedProps,
    }
    showEventDetail.value = true
  },
}))

// ─── Watchers ──────────────────────────────────────────────────────────────────

/** Re-fetch events whenever the locale changes so day/month names update */
watch(locale, () => {
  refreshCalendar()
})

// ─── Helpers ───────────────────────────────────────────────────────────────────

function refreshCalendar() {
  const api = calendarRef.value?.getApi()
  if (api) {
    api.refetchEvents()
  }
  fetchUpcoming()
}

// ─── Event Handlers ────────────────────────────────────────────────────────────

function formatDateOnly(dateStr: string): string {
  return formatCalendarDate(dateStr, { format: { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' } })
}

function formatDateTimeFull(dateStr: string): string {
  return new Date(dateStr).toLocaleString(locale.value === 'fr' ? 'fr-FR' : 'en-US', {
    weekday: 'long', year: 'numeric', month: 'long', day: 'numeric', hour: '2-digit', minute: '2-digit'
  })
}

function formatTimePart(dateStr: string): string {
  return new Date(dateStr).toLocaleTimeString(locale.value === 'fr' ? 'fr-FR' : 'en-US', {
    hour: '2-digit', minute: '2-digit'
  })
}

function handleEventCreated() {
  showCreateModal.value = false
  refreshCalendar()
}
</script>

<style>
/* FullCalendar text visibility overrides */
.fc .fc-col-header-cell-cushion,
.fc .fc-daygrid-day-number {
  color: #374151 !important; /* gray-700 */
}
.fc .fc-col-header-cell-cushion {
  font-weight: 600;
  text-transform: capitalize;
}
.fc .fc-toolbar-title {
  font-size: 1.25rem !important;
  font-weight: 700;
  color: #111827 !important; /* gray-900 */
  text-transform: capitalize;
}
/* Navigation + view buttons — blue matching "New Event" button */
.fc .fc-button-primary {
  background-color: #2563eb !important; /* blue-600 */
  border-color: #2563eb !important;
  font-weight: 500;
  font-size: 0.875rem;
}
.fc .fc-button-primary:hover {
  background-color: #1d4ed8 !important; /* blue-700 */
  border-color: #1d4ed8 !important;
}
.fc .fc-button-primary:not(:disabled).fc-button-active,
.fc .fc-button-primary:not(:disabled):active {
  background-color: #1e40af !important; /* blue-800 */
  border-color: #1e40af !important;
}
.fc .fc-button-primary:focus {
  box-shadow: 0 0 0 2px rgba(37, 99, 235, 0.3) !important;
}
/* Today cell highlight */
.fc .fc-day-today {
  background-color: #eff6ff !important; /* blue-50 */
}
/* Events — ensure visible text */
.fc .fc-event {
  font-size: 0.75rem;
  padding: 2px 6px;
  border-radius: 4px;
  font-weight: 500;
  color: #ffffff !important;
}
.fc .fc-daygrid-event-dot {
  border-color: currentColor !important;
}
.fc .fc-daygrid-dot-event .fc-event-title {
  color: #111827 !important; /* dark text for dot events */
  font-weight: 500;
}
.fc .fc-daygrid-dot-event .fc-event-time {
  color: #6b7280 !important;
}
/* Day number padding */
.fc .fc-daygrid-day-top {
  padding: 4px 6px;
}
/* Other-month days */
.fc .fc-day-other .fc-daygrid-day-number {
  color: #d1d5db !important; /* gray-300 */
}
/* Grid borders */
.fc td, .fc th {
  border-color: #e5e7eb !important; /* gray-200 */
}
.fc .fc-scrollgrid {
  border-color: #e5e7eb !important;
}
</style>
