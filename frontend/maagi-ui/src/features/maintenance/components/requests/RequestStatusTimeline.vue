<template>
  <div class="request-status-timeline">
    <div v-if="!events.length" class="text-center py-8 text-gray-500">
      <ClockIcon class="h-8 w-8 mx-auto text-gray-300" />
      <p class="mt-2 text-sm">{{ $t('common.noActivity') }}</p>
    </div>

    <div v-else class="flow-root">
      <ul class="-mb-8">
        <li v-for="(event, index) in events" :key="index">
          <div class="relative pb-8">
            <!-- Connector line -->
            <span
              v-if="index !== events.length - 1"
              class="absolute top-4 left-4 -ml-px h-full w-0.5"
              :class="lineColor"
            ></span>

            <div class="relative flex space-x-3">
              <!-- Icon -->
              <div>
                <span
                  class="h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-white"
                  :class="getIconClass(event.type)"
                >
                  <component :is="getIcon(event.type)" class="h-4 w-4" />
                </span>
              </div>

              <!-- Content -->
              <div class="flex min-w-0 flex-1 justify-between space-x-4 pt-1.5">
                <div>
                  <p class="text-sm font-medium text-gray-900">{{ event.title }}</p>
                  <p v-if="event.description" class="text-xs text-gray-500 mt-0.5">
                    {{ event.description }}
                  </p>
                  <p v-if="event.actor" class="text-xs text-gray-400 mt-1">
                    {{ $t('common.by') }} {{ event.actor }}
                  </p>
                </div>
                <div class="whitespace-nowrap text-right text-xs text-gray-500">
                  <time :datetime="event.date">{{ formatRelativeTime(event.date) }}</time>
                </div>
              </div>
            </div>
          </div>
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, type Component } from 'vue'
import { formatCalendarDate } from '@/utils/date'
import {
  DocumentTextIcon,
  CheckIcon,
  UserIcon,
  ClockIcon,
  CheckCircleIcon,
  XCircleIcon,
  WrenchIcon,
  ExclamationTriangleIcon,
  ArrowPathIcon,
  PauseIcon
} from '@heroicons/vue/24/outline'

export interface TimelineEvent {
  type: 'submitted' | 'acknowledged' | 'assigned' | 'in_progress' | 'completed' | 'cancelled' | 'on_hold' | 'reassigned' | 'waiting_parts' | 'waiting_approval' | 'note' | 'update'
  title: string
  description?: string
  actor?: string
  date: string
}

const props = withDefaults(
  defineProps<{
    events: TimelineEvent[]
    lineColor?: string
  }>(),
  {
    lineColor: 'bg-gray-200'
  }
)

function getIcon(type: string): Component {
  const icons: Record<string, Component> = {
    submitted: DocumentTextIcon,
    acknowledged: CheckIcon,
    assigned: UserIcon,
    in_progress: WrenchIcon,
    completed: CheckCircleIcon,
    cancelled: XCircleIcon,
    on_hold: PauseIcon,
    reassigned: ArrowPathIcon,
    waiting_parts: ClockIcon,
    waiting_approval: ExclamationTriangleIcon,
    note: DocumentTextIcon,
    update: ArrowPathIcon
  }
  return icons[type] || DocumentTextIcon
}

function getIconClass(type: string): string {
  const classes: Record<string, string> = {
    submitted: 'bg-blue-100 text-blue-600',
    acknowledged: 'bg-indigo-100 text-indigo-600',
    assigned: 'bg-purple-100 text-purple-600',
    in_progress: 'bg-yellow-100 text-yellow-600',
    completed: 'bg-green-100 text-green-600',
    cancelled: 'bg-red-100 text-red-600',
    on_hold: 'bg-gray-100 text-gray-600',
    reassigned: 'bg-purple-100 text-purple-600',
    waiting_parts: 'bg-orange-100 text-orange-600',
    waiting_approval: 'bg-pink-100 text-pink-600',
    note: 'bg-gray-100 text-gray-600',
    update: 'bg-blue-100 text-blue-600'
  }
  return classes[type] || 'bg-gray-100 text-gray-600'
}

function formatRelativeTime(dateString: string): string {
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  if (diffDays < 7) return `${diffDays}d ago`

  return formatCalendarDate(date, { format: { month: 'short', day: 'numeric', year: date.getFullYear() !== now.getFullYear() ? 'numeric' : undefined } })
}
</script>
