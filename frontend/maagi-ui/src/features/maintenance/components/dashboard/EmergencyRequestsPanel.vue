<template>
  <div class="emergency-requests-panel">
    <!-- Emergency Alert Banner -->
    <div
      v-if="emergencyRequests.length > 0"
      class="bg-red-50 border border-red-200 rounded-lg p-4 mb-4"
    >
      <div class="flex items-start">
        <div class="flex-shrink-0">
          <ExclamationTriangleIcon class="h-6 w-6 text-red-600" />
        </div>
        <div class="ml-3 flex-1">
          <h3 class="text-sm font-medium text-red-800">
            {{ $t('maintenance.agency.alerts.emergencyTitle') }}
          </h3>
          <p class="mt-1 text-sm text-red-700">
            {{ $t('maintenance.agency.alerts.emergencyMessage', { count: emergencyRequests.length }) }}
          </p>
          <div class="mt-3">
            <button
              @click="$emit('viewEmergencies')"
              class="text-sm font-medium text-red-800 hover:text-red-900 underline"
            >
              {{ $t('maintenance.agency.dashboard.quickActions.viewEmergencies') }} &rarr;
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Overdue Alert Banner -->
    <div
      v-if="overdueRequests.length > 0"
      class="bg-orange-50 border border-orange-200 rounded-lg p-4 mb-4"
    >
      <div class="flex items-start">
        <div class="flex-shrink-0">
          <ClockIcon class="h-6 w-6 text-orange-600" />
        </div>
        <div class="ml-3 flex-1">
          <h3 class="text-sm font-medium text-orange-800">
            {{ $t('maintenance.agency.alerts.overdueTitle') }}
          </h3>
          <p class="mt-1 text-sm text-orange-700">
            {{ $t('maintenance.agency.alerts.overdueMessage', { count: overdueRequests.length }) }}
          </p>
          <div class="mt-3">
            <button
              @click="$emit('viewOverdue')"
              class="text-sm font-medium text-orange-800 hover:text-orange-900 underline"
            >
              {{ $t('maintenance.agency.dashboard.quickActions.viewOverdue') }} &rarr;
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Emergency Requests List -->
    <div v-if="emergencyRequests.length > 0" class="bg-white rounded-lg shadow">
      <div class="px-5 py-4 border-b border-gray-200 bg-red-50">
        <div class="flex items-center">
          <ExclamationTriangleIcon class="h-5 w-5 text-red-600 mr-2" />
          <h3 class="text-sm font-medium text-red-900">
            {{ $t('maintenance.agency.alerts.emergencyTitle') }} ({{ emergencyRequests.length }})
          </h3>
        </div>
      </div>
      <div class="divide-y divide-gray-200">
        <div
          v-for="request in displayedEmergencies"
          :key="request.id"
          class="px-5 py-4 hover:bg-red-50 cursor-pointer transition-colors"
          @click="$emit('requestClick', request)"
        >
          <div class="flex items-center justify-between">
            <div class="flex-1 min-w-0">
              <div class="flex items-center">
                <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-bold bg-red-600 text-white mr-2">
                  {{ $t('maintenance.emergency') }}
                </span>
                <p class="text-sm font-medium text-gray-900 truncate">
                  {{ request.title }}
                </p>
              </div>
              <div class="mt-1 flex items-center space-x-2 text-xs text-gray-500">
                <span>{{ request.propertyName }}</span>
                <span>&bull;</span>
                <span>{{ $t(`maintenance.${request.category}`) }}</span>
                <span>&bull;</span>
                <span class="text-red-600 font-medium">
                  {{ formatTimeAgo(request.reportedDate) }}
                </span>
              </div>
            </div>
            <div class="ml-4 flex-shrink-0">
              <button
                @click.stop="$emit('quickAction', request, 'assign')"
                class="px-3 py-1 text-xs font-medium text-white bg-red-600 rounded hover:bg-red-700"
              >
                {{ $t('maintenance.agency.actions.assign') }}
              </button>
            </div>
          </div>
        </div>
      </div>
      <div v-if="emergencyRequests.length > maxDisplay" class="px-5 py-3 bg-gray-50 border-t">
        <button
          @click="$emit('viewEmergencies')"
          class="w-full text-center text-sm text-red-600 hover:text-red-800 font-medium"
        >
          {{ $t('common.viewAll') }} ({{ emergencyRequests.length }})
        </button>
      </div>
    </div>

    <!-- Overdue Requests List -->
    <div v-if="overdueRequests.length > 0" class="bg-white rounded-lg shadow mt-4">
      <div class="px-5 py-4 border-b border-gray-200 bg-orange-50">
        <div class="flex items-center">
          <ClockIcon class="h-5 w-5 text-orange-600 mr-2" />
          <h3 class="text-sm font-medium text-orange-900">
            {{ $t('maintenance.agency.alerts.overdueTitle') }} ({{ overdueRequests.length }})
          </h3>
        </div>
      </div>
      <div class="divide-y divide-gray-200">
        <div
          v-for="request in displayedOverdue"
          :key="request.id"
          class="px-5 py-4 hover:bg-orange-50 cursor-pointer transition-colors"
          @click="$emit('requestClick', request)"
        >
          <div class="flex items-center justify-between">
            <div class="flex-1 min-w-0">
              <div class="flex items-center">
                <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-bold bg-orange-600 text-white mr-2">
                  {{ $t('common.overdue') }}
                </span>
                <p class="text-sm font-medium text-gray-900 truncate">
                  {{ request.title }}
                </p>
              </div>
              <div class="mt-1 flex items-center space-x-2 text-xs text-gray-500">
                <span>{{ request.propertyName }}</span>
                <span>&bull;</span>
                <span>{{ $t(`maintenance.agency.status.${request.status}`) }}</span>
                <span>&bull;</span>
                <span class="text-orange-600 font-medium">
                  {{ formatDaysOverdue(request.dueDate) }}
                </span>
              </div>
            </div>
            <div class="ml-4 flex-shrink-0">
              <button
                @click.stop="$emit('quickAction', request, 'escalate')"
                class="px-3 py-1 text-xs font-medium text-orange-700 bg-orange-100 rounded hover:bg-orange-200"
              >
                {{ $t('common.escalate') }}
              </button>
            </div>
          </div>
        </div>
      </div>
      <div v-if="overdueRequests.length > maxDisplay" class="px-5 py-3 bg-gray-50 border-t">
        <button
          @click="$emit('viewOverdue')"
          class="w-full text-center text-sm text-orange-600 hover:text-orange-800 font-medium"
        >
          {{ $t('common.viewAll') }} ({{ overdueRequests.length }})
        </button>
      </div>
    </div>

    <!-- No Alerts -->
    <div
      v-if="emergencyRequests.length === 0 && overdueRequests.length === 0"
      class="bg-green-50 border border-green-200 rounded-lg p-4"
    >
      <div class="flex items-center">
        <CheckCircleIcon class="h-6 w-6 text-green-600" />
        <div class="ml-3">
          <p class="text-sm font-medium text-green-800">
            {{ $t('common.allClear') }}
          </p>
          <p class="text-sm text-green-700">
            {{ $t('maintenance.agency.alerts.noEmergencies') }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
  ExclamationTriangleIcon,
  ClockIcon,
  CheckCircleIcon
} from '@heroicons/vue/24/outline'
import type { AgencyMaintenanceRequest } from '../../types/maintenance'

const props = withDefaults(
  defineProps<{
    emergencyRequests: AgencyMaintenanceRequest[]
    overdueRequests: AgencyMaintenanceRequest[]
    maxDisplay?: number
  }>(),
  {
    maxDisplay: 3
  }
)

defineEmits<{
  viewEmergencies: []
  viewOverdue: []
  requestClick: [request: AgencyMaintenanceRequest]
  quickAction: [request: AgencyMaintenanceRequest, action: string]
}>()

const displayedEmergencies = computed(() => {
  return props.emergencyRequests.slice(0, props.maxDisplay)
})

const displayedOverdue = computed(() => {
  return props.overdueRequests.slice(0, props.maxDisplay)
})

function formatTimeAgo(dateString: string): string {
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffMins = Math.floor(diffMs / 60000)
  const diffHours = Math.floor(diffMs / 3600000)

  if (diffMins < 60) return `${diffMins}m ago`
  if (diffHours < 24) return `${diffHours}h ago`
  return `${Math.floor(diffHours / 24)}d ago`
}

function formatDaysOverdue(dueDate?: string): string {
  if (!dueDate) return 'Overdue'
  const due = new Date(dueDate)
  const now = new Date()
  const diffDays = Math.floor((now.getTime() - due.getTime()) / 86400000)
  if (diffDays === 1) return '1 day overdue'
  return `${diffDays} days overdue`
}
</script>
