<template>
  <div class="p-6">
    <!-- Header -->
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">Security Dashboard</h1>
      <p class="mt-1 text-sm text-gray-500">
        Monitor security events, active sessions, and system audit logs
      </p>
    </div>

    <!-- Security Metrics -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center">
          <div class="w-8 h-8 bg-green-100 rounded-lg flex items-center justify-center">
            <ShieldCheckIcon class="h-5 w-5 text-green-600" />
          </div>
          <div class="ml-4">
            <div class="text-2xl font-bold text-gray-900">{{ securityMetrics.activeUsers }}</div>
            <div class="text-sm text-gray-500">Active Users</div>
          </div>
        </div>
      </div>

      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center">
          <div class="w-8 h-8 bg-blue-100 rounded-lg flex items-center justify-center">
            <ComputerDesktopIcon class="h-5 w-5 text-blue-600" />
          </div>
          <div class="ml-4">
            <div class="text-2xl font-bold text-gray-900">{{ securityMetrics.activeSessions }}</div>
            <div class="text-sm text-gray-500">Active Sessions</div>
          </div>
        </div>
      </div>

      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center">
          <div class="w-8 h-8 bg-yellow-100 rounded-lg flex items-center justify-center">
            <ExclamationTriangleIcon class="h-5 w-5 text-yellow-600" />
          </div>
          <div class="ml-4">
            <div class="text-2xl font-bold text-gray-900">{{ securityMetrics.failedLogins }}</div>
            <div class="text-sm text-gray-500">Failed Logins (24h)</div>
          </div>
        </div>
      </div>

      <div class="bg-white rounded-lg shadow p-6">
        <div class="flex items-center">
          <div class="w-8 h-8 bg-red-100 rounded-lg flex items-center justify-center">
            <ShieldExclamationIcon class="h-5 w-5 text-red-600" />
          </div>
          <div class="ml-4">
            <div class="text-2xl font-bold text-gray-900">{{ securityMetrics.securityAlerts }}</div>
            <div class="text-sm text-gray-500">Security Alerts</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Active Sessions -->
    <div class="bg-white rounded-lg shadow mb-8">
      <div class="px-6 py-4 border-b border-gray-200">
        <div class="flex items-center justify-between">
          <h2 class="text-lg font-medium text-gray-900">Active Sessions</h2>
          <button
            @click="refreshSessions"
            :disabled="loadingSessions"
            class="inline-flex items-center px-3 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
          >
            <ArrowPathIcon class="h-4 w-4 mr-2" :class="{ 'animate-spin': loadingSessions }" />
            Refresh
          </button>
        </div>
      </div>
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                User
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                IP Address
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Device
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Started
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Last Activity
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="session in activeSessions" :key="session.id">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <div class="w-8 h-8 bg-primary-600 rounded-full flex items-center justify-center text-white text-sm font-medium">
                    {{ session.user.initials }}
                  </div>
                  <div class="ml-4">
                    <div class="text-sm font-medium text-gray-900">{{ session.user.name }}</div>
                    <div class="text-sm text-gray-500">{{ session.user.email }}</div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ session.ipAddress }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <component 
                    :is="getDeviceIcon(session.device.type)" 
                    class="h-4 w-4 text-gray-400 mr-2" 
                  />
                  <div>
                    <div class="text-sm text-gray-900">{{ session.device.browser }}</div>
                    <div class="text-sm text-gray-500">{{ session.device.os }}</div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ formatDateTime(session.startedAt) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ formatDateTime(session.lastActivity) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium">
                <button
                  @click="terminateSession(session.id)"
                  class="text-red-600 hover:text-red-900"
                  :class="{ 'opacity-50 cursor-not-allowed': session.isCurrent }"
                  :disabled="session.isCurrent"
                >
                  {{ session.isCurrent ? 'Current' : 'Terminate' }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Security Events -->
    <div class="bg-white rounded-lg shadow">
      <div class="px-6 py-4 border-b border-gray-200">
        <div class="flex items-center justify-between">
          <h2 class="text-lg font-medium text-gray-900">Recent Security Events</h2>
          <div class="flex items-center space-x-4">
            <select
              v-model="eventFilter"
              class="rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm"
            >
              <option value="all">All Events</option>
              <option value="login">Login Events</option>
              <option value="failed_login">Failed Logins</option>
              <option value="permission_change">Permission Changes</option>
              <option value="password_change">Password Changes</option>
            </select>
            <button
              @click="exportSecurityLog"
              class="inline-flex items-center px-3 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
            >
              <ArrowDownTrayIcon class="h-4 w-4 mr-2" />
              Export
            </button>
          </div>
        </div>
      </div>
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Event
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                User
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                IP Address
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Timestamp
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Status
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="event in filteredSecurityEvents" :key="event.id">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <component 
                    :is="getEventIcon(event.type)" 
                    class="h-4 w-4 mr-3"
                    :class="getEventIconColor(event.type)"
                  />
                  <div>
                    <div class="text-sm font-medium text-gray-900">{{ event.action }}</div>
                    <div class="text-sm text-gray-500">{{ event.description }}</div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ event.user }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ event.ipAddress }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                {{ formatDateTime(event.timestamp) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="inline-flex px-2 py-1 text-xs font-semibold rounded-full"
                  :class="getStatusClass(event.status)"
                >
                  {{ event.status }}
                </span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  ShieldCheckIcon,
  ShieldExclamationIcon,
  ComputerDesktopIcon,
  ExclamationTriangleIcon,
  ArrowPathIcon,
  ArrowDownTrayIcon,
  DevicePhoneMobileIcon,
  DeviceTabletIcon
} from '@heroicons/vue/24/outline'
import { SecurityService } from '@/features/security/services/securityService'
import { formatDateTime as _formatDateTime } from '@/utils/date'
import type { SecurityMetrics, UserSession, SecurityEvent } from '@/features/security/types/security'

// Data
const securityMetrics = ref<SecurityMetrics>({
  activeUsers: 0,
  activeSessions: 0,
  failedLogins: 0,
  securityAlerts: 0
})

const activeSessions = ref<UserSession[]>([])
const securityEvents = ref<SecurityEvent[]>([])
const loadingSessions = ref(false)
const eventFilter = ref('all')

// Computed
const filteredSecurityEvents = computed(() => {
  if (eventFilter.value === 'all') return securityEvents.value
  return securityEvents.value.filter(event => event.type === eventFilter.value)
})

// Methods
const loadSecurityMetrics = async () => {
  try {
    securityMetrics.value = await SecurityService.getSecurityMetrics()
  } catch (error) {
    console.error('Failed to load security metrics:', error)
  }
}

const loadActiveSessions = async () => {
  try {
    activeSessions.value = await SecurityService.getActiveSessions()
  } catch (error) {
    console.error('Failed to load active sessions:', error)
  }
}

const loadSecurityEvents = async () => {
  try {
    securityEvents.value = await SecurityService.getSecurityEvents()
  } catch (error) {
    console.error('Failed to load security events:', error)
  }
}

const refreshSessions = async () => {
  loadingSessions.value = true
  try {
    await loadActiveSessions()
  } finally {
    loadingSessions.value = false
  }
}

const terminateSession = async (sessionId: string) => {
  try {
    await SecurityService.terminateSession(sessionId)
    await loadActiveSessions()
    await loadSecurityMetrics()
  } catch (error) {
    console.error('Failed to terminate session:', error)
  }
}

const exportSecurityLog = async () => {
  try {
    const data = await SecurityService.exportSecurityLog(eventFilter.value)
    // Create and download file
    const blob = new Blob([data], { type: 'text/csv' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `security-log-${Date.now()}.csv`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  } catch (error) {
    console.error('Failed to export security log:', error)
  }
}

const getDeviceIcon = (deviceType: string) => {
  switch (deviceType) {
    case 'mobile': return DevicePhoneMobileIcon
    case 'tablet': return DeviceTabletIcon
    default: return ComputerDesktopIcon
  }
}

const getEventIcon = (eventType: string) => {
  switch (eventType) {
    case 'login': return ShieldCheckIcon
    case 'failed_login': return ShieldExclamationIcon
    case 'permission_change': return ExclamationTriangleIcon
    default: return ShieldCheckIcon
  }
}

const getEventIconColor = (eventType: string) => {
  switch (eventType) {
    case 'login': return 'text-green-500'
    case 'failed_login': return 'text-red-500'
    case 'permission_change': return 'text-yellow-500'
    default: return 'text-gray-500'
  }
}

const getStatusClass = (status: string) => {
  switch (status) {
    case 'success': return 'bg-green-100 text-green-800'
    case 'failed': return 'bg-red-100 text-red-800'
    case 'warning': return 'bg-yellow-100 text-yellow-800'
    default: return 'bg-gray-100 text-gray-800'
  }
}

// resolveLocale inside formatDateTime picks up the app i18n locale from the
// setup context automatically — no useI18n wiring needed here.
const formatDateTime = (dateString: string) => _formatDateTime(dateString)

// Lifecycle
onMounted(() => {
  loadSecurityMetrics()
  loadActiveSessions()
  loadSecurityEvents()
})
</script>