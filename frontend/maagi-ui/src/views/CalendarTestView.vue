<template>
  <div class="calendar-test-view min-h-screen bg-gray-50 p-6">
    <div class="max-w-7xl mx-auto">
      <!-- Header -->
      <div class="mb-6">
        <h1 class="text-3xl font-bold text-gray-900">Schedule Calendar</h1>
        <p class="mt-2 text-sm text-gray-600">
          View and manage your scheduled events in calendar format
        </p>
      </div>

      <!-- Calendar Component -->
      <CalendarView
        @event-click="handleEventClick"
        @day-click="handleDayClick"
      />

      <!-- Debug Info (for testing) -->
      <div v-if="showDebugInfo" class="mt-6 p-4 bg-white rounded-lg shadow-sm border border-gray-200">
        <h3 class="text-sm font-semibold text-gray-900 mb-2">Debug Info</h3>
        <div class="space-y-1 text-xs text-gray-600">
          <p>Last Event Clicked: {{ lastEventClicked?.name || 'None' }}</p>
          <p>Last Day Clicked: {{ lastDayClicked?.date.toLocaleDateString() || 'None' }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import CalendarView from '@/components/scheduling/CalendarView.vue'
import type { CalendarEvent } from '@/types/scheduling/schedule.types'
import type { CalendarDay } from '@/composables/scheduling/useCalendar'

// ============================================================================
// State
// ============================================================================

const showDebugInfo = ref(false) // Set to true to see debug info
const lastEventClicked = ref<CalendarEvent | null>(null)
const lastDayClicked = ref<CalendarDay | null>(null)

// ============================================================================
// Event Handlers
// ============================================================================

const handleEventClick = (event: CalendarEvent) => {
  console.log('Event clicked:', event)
  lastEventClicked.value = event
  // You can add custom handling here, like opening a detail page or editing
}

const handleDayClick = (day: CalendarDay) => {
  console.log('Day clicked:', day)
  lastDayClicked.value = day
  // You can add custom handling here, like creating a new event on this day
}
</script>
