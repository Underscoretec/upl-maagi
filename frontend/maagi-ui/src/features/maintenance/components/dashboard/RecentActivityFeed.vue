<template>
  <div class="recent-activity-feed bg-white rounded-lg shadow">
    <div class="px-5 py-4 border-b border-gray-200 flex items-center justify-between">
      <h3 class="text-sm font-medium text-gray-900">
        {{ $t('maintenance.agency.dashboard.recentActivity.title') }}
      </h3>
      <button
        v-if="activities.length > 0"
        @click="$emit('viewAll')"
        class="text-sm text-blue-600 hover:text-blue-800"
      >
        {{ $t('maintenance.agency.dashboard.recentActivity.viewAll') }}
      </button>
    </div>

    <div class="divide-y divide-gray-200">
      <!-- Loading state -->
      <div v-if="loading" class="p-5">
        <div class="animate-pulse space-y-4">
          <div v-for="i in 3" :key="i" class="flex space-x-4">
            <div class="rounded-full bg-gray-200 h-10 w-10"></div>
            <div class="flex-1 space-y-2">
              <div class="h-4 bg-gray-200 rounded w-3/4"></div>
              <div class="h-3 bg-gray-200 rounded w-1/2"></div>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty state -->
      <div v-else-if="!activities.length" class="p-8 text-center">
        <ClockIcon class="h-12 w-12 mx-auto text-gray-300" />
        <p class="mt-2 text-sm text-gray-500">{{ $t('common.noActivity') }}</p>
      </div>

      <!-- Activity list -->
      <template v-else>
        <div
          v-for="activity in displayedActivities"
          :key="activity.id"
          class="px-5 py-4 hover:bg-gray-50 cursor-pointer transition-colors"
          @click="$emit('activityClick', activity)"
        >
          <div class="flex space-x-3">
            <!-- Icon -->
            <div
              class="flex-shrink-0 h-10 w-10 rounded-full flex items-center justify-center"
              :class="getActivityIconClass(activity.type)"
            >
              <component :is="getActivityIcon(activity.type)" class="h-5 w-5" />
            </div>

            <!-- Content -->
            <div class="flex-1 min-w-0">
              <div class="flex items-center justify-between">
                <p class="text-sm font-medium text-gray-900 truncate">
                  {{ activity.title }}
                </p>
                <span class="text-xs text-gray-500 whitespace-nowrap ml-2">
                  {{ formatRelativeTime(activity.timestamp) }}
                </span>
              </div>
              <p class="text-sm text-gray-500 truncate">{{ activity.description }}</p>
              <div class="mt-1 flex items-center space-x-2">
                <span
                  v-if="activity.propertyName"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-700"
                >
                  <BuildingOfficeIcon class="h-3 w-3 mr-1" />
                  {{ activity.propertyName }}
                </span>
                <span
                  v-if="activity.category"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-700"
                >
                  {{ $t(`maintenance.${activity.category}`) }}
                </span>
                <span
                  v-if="activity.priority === 'urgent' || activity.isEmergency"
                  class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-red-100 text-red-700"
                >
                  <ExclamationTriangleIcon class="h-3 w-3 mr-1" />
                  {{ $t('maintenance.emergency') }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Show more button -->
        <div v-if="activities.length > maxDisplay" class="px-5 py-3 bg-gray-50">
          <button
            @click="$emit('viewAll')"
            class="w-full text-center text-sm text-gray-600 hover:text-gray-900"
          >
            {{ $t('common.showMore') }} ({{ activities.length - maxDisplay }} {{ $t('common.more') }})
          </button>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, type Component } from 'vue'
import { formatCalendarDate } from '@/utils/date'
import {
  ClockIcon,
  DocumentTextIcon,
  CheckIcon,
  UserPlusIcon,
  WrenchIcon,
  CheckCircleIcon,
  XCircleIcon,
  ChatBubbleLeftRightIcon,
  BuildingOfficeIcon,
  ExclamationTriangleIcon,
  PencilIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'
import type { MaintenanceActivityItem } from '../../types/maintenance'

const props = withDefaults(
  defineProps<{
    activities: MaintenanceActivityItem[]
    loading?: boolean
    maxDisplay?: number
  }>(),
  {
    loading: false,
    maxDisplay: 5
  }
)

defineEmits<{
  viewAll: []
  activityClick: [activity: MaintenanceActivityItem]
}>()

const displayedActivities = computed(() => {
  return props.activities.slice(0, props.maxDisplay)
})

function getActivityIcon(type: string): Component {
  const icons: Record<string, Component> = {
    created: DocumentTextIcon,
    submitted: DocumentTextIcon,
    acknowledged: CheckIcon,
    assigned: UserPlusIcon,
    started: WrenchIcon,
    in_progress: WrenchIcon,
    completed: CheckCircleIcon,
    cancelled: XCircleIcon,
    comment: ChatBubbleLeftRightIcon,
    updated: PencilIcon,
    reassigned: ArrowPathIcon,
    escalated: ExclamationTriangleIcon
  }
  return icons[type] || DocumentTextIcon
}

function getActivityIconClass(type: string): string {
  const classes: Record<string, string> = {
    created: 'bg-blue-100 text-blue-600',
    submitted: 'bg-blue-100 text-blue-600',
    acknowledged: 'bg-indigo-100 text-indigo-600',
    assigned: 'bg-purple-100 text-purple-600',
    started: 'bg-yellow-100 text-yellow-600',
    in_progress: 'bg-yellow-100 text-yellow-600',
    completed: 'bg-green-100 text-green-600',
    cancelled: 'bg-red-100 text-red-600',
    comment: 'bg-gray-100 text-gray-600',
    updated: 'bg-blue-100 text-blue-600',
    reassigned: 'bg-purple-100 text-purple-600',
    escalated: 'bg-red-100 text-red-600'
  }
  return classes[type] || 'bg-gray-100 text-gray-600'
}

function formatRelativeTime(timestamp: string): string {
  const date = new Date(timestamp)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)
  const diffDays = Math.floor(diffMs / 86400000)

  if (diffMins < 1) return 'Just now'
  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  if (diffDays < 7) return `${diffDays}d ago`

  return formatCalendarDate(date, { format: { month: 'short', day: 'numeric' } })
}
</script>
