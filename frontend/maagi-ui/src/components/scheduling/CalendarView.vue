<template>
  <div class="calendar-view bg-white rounded-lg shadow-sm border border-gray-200">
    <!-- Calendar Header -->
    <div class="calendar-header px-6 py-4 border-b border-gray-200">
      <div class="flex items-center justify-between">
        <!-- Month/Year Display -->
        <div class="flex items-center gap-4">
          <h2 class="text-2xl font-bold text-gray-900">
            {{ monthName }} {{ yearDisplay }}
          </h2>
          <button
            @click="handleGoToToday"
            class="px-3 py-1.5 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500"
            aria-label="Go to today"
          >
            Today
          </button>
        </div>

        <!-- Navigation Controls -->
        <div class="flex items-center gap-2">
          <!-- Event Count Summary -->
          <div class="flex items-center gap-4 mr-4 text-sm text-gray-600">
            <div class="flex items-center gap-1.5">
              <span class="w-3 h-3 rounded-full bg-blue-500"></span>
              <span>{{ oneTimeEventCount }} One-time</span>
            </div>
            <div class="flex items-center gap-1.5">
              <span class="w-3 h-3 rounded-full bg-purple-500"></span>
              <span>{{ recurringEventCount }} Recurring</span>
            </div>
          </div>

          <!-- Previous Month Button -->
          <button
            @click="handlePreviousMonth"
            :disabled="loading"
            class="p-2 text-gray-600 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors disabled:opacity-50 disabled:cursor-not-allowed focus:outline-none focus:ring-2 focus:ring-blue-500"
            aria-label="Previous month"
          >
            <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
            </svg>
          </button>

          <!-- Next Month Button -->
          <button
            @click="handleNextMonth"
            :disabled="loading"
            class="p-2 text-gray-600 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors disabled:opacity-50 disabled:cursor-not-allowed focus:outline-none focus:ring-2 focus:ring-blue-500"
            aria-label="Next month"
          >
            <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
            </svg>
          </button>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="flex flex-col items-center gap-3">
        <div class="w-8 h-8 border-4 border-blue-500 border-t-transparent rounded-full animate-spin"></div>
        <p class="text-sm text-gray-600">Loading calendar events...</p>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="px-6 py-12">
      <div class="bg-red-50 border border-red-200 rounded-lg p-4">
        <div class="flex items-start gap-3">
          <svg class="w-5 h-5 text-red-600 mt-0.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <div>
            <h3 class="text-sm font-medium text-red-800">Failed to load calendar events</h3>
            <p class="mt-1 text-sm text-red-700">{{ error }}</p>
            <button
              @click="handleRetry"
              class="mt-2 px-3 py-1.5 text-sm font-medium text-red-700 bg-white border border-red-300 rounded-lg hover:bg-red-50 transition-colors"
            >
              Retry
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Calendar Grid -->
    <div v-else class="calendar-grid">
      <!-- Day of Week Headers -->
      <div class="grid grid-cols-7 border-b border-gray-200 bg-gray-50">
        <div
          v-for="day in dayNames"
          :key="day"
          class="px-2 py-3 text-center text-xs font-semibold text-gray-700 uppercase tracking-wide"
        >
          {{ day }}
        </div>
      </div>

      <!-- Calendar Weeks -->
      <div class="calendar-body">
        <div
          v-for="(week, weekIndex) in calendarWeeks"
          :key="`week-${weekIndex}`"
          class="grid grid-cols-7 border-b border-gray-200 last:border-b-0"
        >
          <!-- Calendar Day Cells -->
          <div
            v-for="(day, dayIndex) in week.days"
            :key="`day-${weekIndex}-${dayIndex}`"
            class="calendar-day min-h-[120px] border-r border-gray-200 last:border-r-0 p-2 hover:bg-gray-50 transition-colors"
            :class="{
              'bg-blue-50': day.isToday,
              'bg-gray-50': !day.isCurrentMonth,
            }"
            @click="handleDayClick(day)"
            role="button"
            :aria-label="`${day.date.toLocaleDateString('en-US', { month: 'long', day: 'numeric', year: 'numeric' })}`"
            tabindex="0"
            @keydown.enter="handleDayClick(day)"
            @keydown.space.prevent="handleDayClick(day)"
          >
            <!-- Day Number -->
            <div class="flex items-center justify-between mb-1">
              <span
                class="inline-flex items-center justify-center w-7 h-7 text-sm font-medium rounded-full"
                :class="{
                  'bg-blue-600 text-white': day.isToday,
                  'text-gray-900': day.isCurrentMonth && !day.isToday,
                  'text-gray-400': !day.isCurrentMonth,
                }"
              >
                {{ day.dayNumber }}
              </span>

              <!-- Event Count Badge (if more than 3 events) -->
              <span
                v-if="day.events.length > 3"
                class="inline-flex items-center justify-center px-2 py-0.5 text-xs font-medium text-gray-700 bg-gray-200 rounded-full"
                :aria-label="`${day.events.length} events`"
              >
                {{ day.events.length }}
              </span>
            </div>

            <!-- Event List -->
            <div class="space-y-1">
              <!-- Show max 3 events -->
              <div
                v-for="(event, eventIndex) in day.events.slice(0, maxVisibleEvents)"
                :key="event.id"
                class="event-badge px-2 py-1 text-xs font-medium rounded border cursor-pointer transition-all hover:shadow-sm"
                :class="getEventBadgeColor(event)"
                @click.stop="handleEventClick(event)"
                @keydown.enter.stop="handleEventClick(event)"
                @keydown.space.prevent.stop="handleEventClick(event)"
                :title="event.name"
                role="button"
                tabindex="0"
                :aria-label="`Event: ${event.name}`"
              >
                <div class="flex items-center gap-1">
                  <!-- Event Type Icon -->
                  <svg
                    v-if="event.occurrence_type === 'one_time'"
                    class="w-3 h-3 flex-shrink-0"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                  </svg>
                  <svg
                    v-else
                    class="w-3 h-3 flex-shrink-0"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                  </svg>

                  <!-- Event Name (truncated) -->
                  <span class="truncate">{{ event.name }}</span>
                </div>
              </div>

              <!-- "Show More" Button -->
              <button
                v-if="day.events.length > maxVisibleEvents"
                class="w-full px-2 py-1 text-xs font-medium text-gray-600 bg-gray-100 rounded hover:bg-gray-200 transition-colors"
                @click.stop="handleShowMoreEvents(day)"
                @keydown.enter.stop="handleShowMoreEvents(day)"
                @keydown.space.prevent.stop="handleShowMoreEvents(day)"
                :aria-label="`Show ${day.events.length - maxVisibleEvents} more events`"
              >
                +{{ day.events.length - maxVisibleEvents }} more
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Event Details Modal (Simple) -->
    <div
      v-if="showEventModal && selectedEvent"
      class="fixed inset-0 z-50 overflow-y-auto"
      @click.self="closeEventModal"
    >
      <!-- Overlay -->
      <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity"></div>

      <!-- Modal -->
      <div class="flex min-h-screen items-center justify-center p-4">
        <div
          class="relative w-full max-w-md bg-white rounded-lg shadow-xl transform transition-all"
          @click.stop
          role="dialog"
          aria-modal="true"
          :aria-labelledby="`event-modal-title-${selectedEvent.id}`"
        >
          <!-- Header -->
          <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200">
            <h3 :id="`event-modal-title-${selectedEvent.id}`" class="text-lg font-semibold text-gray-900">
              Event Details
            </h3>
            <button
              @click="closeEventModal"
              class="text-gray-400 hover:text-gray-600 transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500 rounded"
              aria-label="Close modal"
            >
              <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>

          <!-- Content -->
          <div class="px-6 py-4 space-y-4">
            <div>
              <h4 class="text-sm font-medium text-gray-700">Event Name</h4>
              <p class="mt-1 text-base text-gray-900">{{ selectedEvent.name }}</p>
            </div>

            <div v-if="selectedEvent.description">
              <h4 class="text-sm font-medium text-gray-700">Description</h4>
              <p class="mt-1 text-sm text-gray-600">{{ selectedEvent.description }}</p>
            </div>

            <div>
              <h4 class="text-sm font-medium text-gray-700">Type</h4>
              <div class="mt-1 flex items-center gap-2">
                <span
                  class="inline-flex items-center gap-1.5 px-2.5 py-0.5 text-xs font-medium rounded-full"
                  :class="getEventBadgeColor(selectedEvent)"
                >
                  <svg
                    v-if="selectedEvent.occurrence_type === 'one_time'"
                    class="w-3 h-3"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                  </svg>
                  <svg
                    v-else
                    class="w-3 h-3"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                  </svg>
                  {{ getEventTypeLabel(selectedEvent.occurrence_type) }}
                </span>
              </div>
            </div>

            <div>
              <h4 class="text-sm font-medium text-gray-700">Schedule Type</h4>
              <p class="mt-1 text-sm text-gray-600">{{ selectedEvent.schedule_type }}</p>
            </div>

            <div>
              <h4 class="text-sm font-medium text-gray-700">Time</h4>
              <p class="mt-1 text-sm text-gray-600">{{ formatEventTime(selectedEvent) }}</p>
            </div>

            <div>
              <h4 class="text-sm font-medium text-gray-700">Status</h4>
              <span
                class="mt-1 inline-flex items-center px-2.5 py-0.5 text-xs font-medium rounded-full"
                :class="{
                  'bg-green-100 text-green-700': selectedEvent.status === 'active',
                  'bg-yellow-100 text-yellow-700': selectedEvent.status === 'paused',
                  'bg-gray-100 text-gray-700': selectedEvent.status === 'completed',
                  'bg-red-100 text-red-700': selectedEvent.status === 'cancelled',
                }"
              >
                {{ selectedEvent.status.charAt(0).toUpperCase() + selectedEvent.status.slice(1) }}
              </span>
            </div>
          </div>

          <!-- Footer -->
          <div class="flex items-center justify-end gap-3 px-6 py-4 border-t border-gray-200">
            <button
              @click="closeEventModal"
              class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              Close
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Day Events Modal (Show all events for a day) -->
    <div
      v-if="showDayModal && selectedDay"
      class="fixed inset-0 z-50 overflow-y-auto"
      @click.self="closeDayModal"
    >
      <!-- Overlay -->
      <div class="fixed inset-0 bg-black bg-opacity-50 transition-opacity"></div>

      <!-- Modal -->
      <div class="flex min-h-screen items-center justify-center p-4">
        <div
          class="relative w-full max-w-2xl bg-white rounded-lg shadow-xl transform transition-all"
          @click.stop
          role="dialog"
          aria-modal="true"
          aria-labelledby="day-modal-title"
        >
          <!-- Header -->
          <div class="flex items-center justify-between px-6 py-4 border-b border-gray-200">
            <h3 id="day-modal-title" class="text-lg font-semibold text-gray-900">
              Events for {{ selectedDay.date.toLocaleDateString('en-US', { month: 'long', day: 'numeric', year: 'numeric' }) }}
            </h3>
            <button
              @click="closeDayModal"
              class="text-gray-400 hover:text-gray-600 transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500 rounded"
              aria-label="Close modal"
            >
              <svg class="w-6 h-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>

          <!-- Content -->
          <div class="px-6 py-4">
            <div v-if="selectedDay.events.length === 0" class="text-center py-8">
              <svg class="w-12 h-12 mx-auto text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
              </svg>
              <p class="mt-2 text-sm text-gray-600">No events scheduled for this day</p>
            </div>

            <div v-else class="space-y-3">
              <div
                v-for="event in selectedDay.events"
                :key="event.id"
                class="p-4 border rounded-lg hover:bg-gray-50 transition-colors cursor-pointer"
                :class="getEventBadgeColor(event)"
                @click="handleEventClick(event)"
                @keydown.enter="handleEventClick(event)"
                @keydown.space.prevent="handleEventClick(event)"
                role="button"
                tabindex="0"
                :aria-label="`View event: ${event.name}`"
              >
                <div class="flex items-start justify-between">
                  <div class="flex-1">
                    <div class="flex items-center gap-2">
                      <svg
                        v-if="event.occurrence_type === 'one_time'"
                        class="w-4 h-4 flex-shrink-0"
                        fill="none"
                        viewBox="0 0 24 24"
                        stroke="currentColor"
                      >
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                      </svg>
                      <svg
                        v-else
                        class="w-4 h-4 flex-shrink-0"
                        fill="none"
                        viewBox="0 0 24 24"
                        stroke="currentColor"
                      >
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                      </svg>
                      <h4 class="text-sm font-semibold">{{ event.name }}</h4>
                    </div>
                    <p v-if="event.description" class="mt-1 text-xs text-gray-600">{{ event.description }}</p>
                    <p class="mt-1 text-xs text-gray-500">{{ formatEventTime(event) }}</p>
                  </div>
                  <span
                    class="px-2 py-1 text-xs font-medium rounded"
                    :class="{
                      'bg-green-100 text-green-700': event.status === 'active',
                      'bg-yellow-100 text-yellow-700': event.status === 'paused',
                      'bg-gray-100 text-gray-700': event.status === 'completed',
                      'bg-red-100 text-red-700': event.status === 'cancelled',
                    }"
                  >
                    {{ event.status }}
                  </span>
                </div>
              </div>
            </div>
          </div>

          <!-- Footer -->
          <div class="flex items-center justify-end gap-3 px-6 py-4 border-t border-gray-200">
            <button
              @click="closeDayModal"
              class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              Close
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useCalendar } from '@/composables/scheduling/useCalendar'
import type { CalendarEvent, OccurrenceType } from '@/types/scheduling/schedule.types'
import type { CalendarDay } from '@/composables/scheduling/useCalendar'

// ============================================================================
// Props & Emits
// ============================================================================

const emit = defineEmits<{
  (e: 'event-click', event: CalendarEvent): void
  (e: 'day-click', day: CalendarDay): void
}>()

// ============================================================================
// Composable
// ============================================================================

const {
  loading,
  error,
  monthName,
  yearDisplay,
  calendarWeeks,
  oneTimeEventCount,
  recurringEventCount,
  fetchCalendarEvents,
  previousMonth,
  nextMonth,
  goToToday,
  getEventBadgeColor,
  formatEventTime,
  getEventTypeLabel,
} = useCalendar()

// ============================================================================
// Local State
// ============================================================================

const dayNames = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']
const maxVisibleEvents = 3
const showEventModal = ref(false)
const selectedEvent = ref<CalendarEvent | null>(null)
const showDayModal = ref(false)
const selectedDay = ref<CalendarDay | null>(null)

// ============================================================================
// Methods
// ============================================================================

const handlePreviousMonth = async () => {
  await previousMonth()
}

const handleNextMonth = async () => {
  await nextMonth()
}

const handleGoToToday = async () => {
  await goToToday()
}

const handleRetry = async () => {
  await fetchCalendarEvents()
}

const handleEventClick = (event: CalendarEvent) => {
  selectedEvent.value = event
  showEventModal.value = true
  showDayModal.value = false
  emit('event-click', event)
}

const handleDayClick = (day: CalendarDay) => {
  if (day.events.length > 0) {
    selectedDay.value = day
    showDayModal.value = true
  }
  emit('day-click', day)
}

const handleShowMoreEvents = (day: CalendarDay) => {
  selectedDay.value = day
  showDayModal.value = true
}

const closeEventModal = () => {
  showEventModal.value = false
  selectedEvent.value = null
}

const closeDayModal = () => {
  showDayModal.value = false
  selectedDay.value = null
}

// ============================================================================
// Lifecycle
// ============================================================================

onMounted(async () => {
  await fetchCalendarEvents()
})
</script>

<style scoped>
/* Additional responsive styles for mobile */
@media (max-width: 768px) {
  .calendar-day {
    min-height: 80px;
    padding: 0.5rem;
  }

  .event-badge {
    padding: 0.25rem 0.5rem;
    font-size: 0.65rem;
  }

  .calendar-header h2 {
    font-size: 1.25rem;
  }
}

/* Smooth transitions */
.calendar-day {
  transition: background-color 0.15s ease;
}

.event-badge {
  transition: all 0.15s ease;
}

.event-badge:hover {
  transform: translateY(-1px);
}

/* Focus styles for accessibility */
.calendar-day:focus,
.event-badge:focus {
  outline: 2px solid #3b82f6;
  outline-offset: 2px;
}

/* Loading spinner animation */
@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
