<template>
  <div class="renter-announcements-view p-6">
    <!-- Header -->
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">
        {{ $t('renter.communication.announcements') }}
      </h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('renter.communication.announcementsDescription') }}
      </p>
    </div>

    <!-- Stats Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-6">
      <div class="card p-6 bg-blue-50 border border-blue-200">
        <div class="flex items-center">
          <MegaphoneIcon class="h-10 w-10 text-blue-600 mr-4" />
          <div>
            <p class="text-sm font-medium text-gray-500">{{ $t('renter.communication.totalAnnouncements') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ announcements.length }}</p>
          </div>
        </div>
      </div>

      <div class="card p-6 bg-yellow-50 border border-yellow-200">
        <div class="flex items-center">
          <ExclamationTriangleIcon class="h-10 w-10 text-yellow-600 mr-4" />
          <div>
            <p class="text-sm font-medium text-gray-500">{{ $t('renter.communication.importantAnnouncements') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ importantCount }}</p>
          </div>
        </div>
      </div>

      <div class="card p-6 bg-red-50 border border-red-200">
        <div class="flex items-center">
          <BellAlertIcon class="h-10 w-10 text-red-600 mr-4" />
          <div>
            <p class="text-sm font-medium text-gray-500">{{ $t('renter.communication.urgentAnnouncements') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ urgentCount }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Filter Tabs -->
    <div class="card mb-6">
      <div class="border-b border-gray-200">
        <nav class="-mb-px flex space-x-8 px-6" aria-label="Tabs">
          <button
            v-for="tab in filterTabs"
            :key="tab.value"
            @click="activeFilter = tab.value"
            :class="[
              activeFilter === tab.value
                ? 'border-blue-500 text-blue-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
              'whitespace-nowrap py-4 px-1 border-b-2 font-medium text-sm'
            ]"
          >
            {{ tab.label }}
            <span
              v-if="tab.count > 0"
              :class="[
                activeFilter === tab.value ? 'bg-blue-100 text-blue-600' : 'bg-gray-100 text-gray-900',
                'ml-2 py-0.5 px-2.5 rounded-full text-xs font-medium'
              ]"
            >
              {{ tab.count }}
            </span>
          </button>
        </nav>
      </div>
    </div>

    <!-- Main Content -->
    <div class="space-y-6">
      <!-- Loading State -->
      <div v-if="loading" class="card">
        <div class="text-center py-12">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto"></div>
          <p class="text-gray-500 mt-4">{{ $t('common.loading') }}</p>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="card">
        <div class="text-center py-12">
          <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
          <h3 class="text-lg font-medium text-gray-900 mb-2">{{ $t('common.error') }}</h3>
          <p class="text-sm text-gray-500 mb-4">{{ error }}</p>
          <button @click="fetchAnnouncements" class="btn-primary">
            {{ $t('common.retry') }}
          </button>
        </div>
      </div>

      <!-- Announcements List -->
      <div v-else-if="filteredAnnouncements.length > 0" class="card">
        <div class="divide-y divide-gray-200">
          <div
            v-for="announcement in filteredAnnouncements"
            :key="announcement.id"
            class="px-6 py-4 hover:bg-gray-50 transition-colors"
          >
            <div class="flex items-start space-x-4">
              <div class="flex-shrink-0">
                <div class="w-10 h-10 rounded-full flex items-center justify-center"
                     :class="getPriorityColor(announcement.priority)">
                  <component :is="getPriorityIcon(announcement.priority)" class="w-5 h-5" />
                </div>
              </div>

              <div class="flex-1 min-w-0">
                <div class="flex items-center justify-between">
                  <h3 class="text-base font-medium text-gray-900">
                    {{ announcement.title }}
                  </h3>
                  <div class="flex items-center space-x-2">
                    <span
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                      :class="getPriorityBadgeColor(announcement.priority)"
                    >
                      {{ formatPriority(announcement.priority) }}
                    </span>
                    <span class="text-sm text-gray-500">
                      {{ formatDate(announcement.publishedAt || announcement.createdAt) }}
                    </span>
                  </div>
                </div>

                <p class="mt-2 text-sm text-gray-600">
                  {{ announcement.content }}
                </p>

                <div class="mt-3 flex items-center space-x-4 text-sm">
                  <span v-if="announcement.requiresAcknowledgment && !announcement.acknowledged"
                        class="flex items-center text-yellow-600">
                    <ExclamationCircleIcon class="w-4 h-4 mr-1" />
                    {{ $t('renter.communication.acknowledgmentRequired') }}
                  </span>
                  <span v-else-if="announcement.acknowledged" class="flex items-center text-green-600">
                    <CheckCircleIcon class="w-4 h-4 mr-1" />
                    {{ $t('renter.communication.acknowledged') }}
                  </span>
                  <span v-if="announcement.expiresAt" class="flex items-center text-gray-500">
                    <ClockIcon class="w-4 h-4 mr-1" />
                    {{ $t('renter.communication.expiresOn') }}: {{ formatDate(announcement.expiresAt) }}
                  </span>
                </div>

                <!-- Acknowledge Button -->
                <div v-if="announcement.requiresAcknowledgment && !announcement.acknowledged" class="mt-4">
                  <button
                    @click="acknowledgeAnnouncement(announcement.id)"
                    class="btn-primary text-sm"
                  >
                    {{ $t('renter.communication.acknowledgeAnnouncement') }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="card">
        <div class="px-6 py-12 text-center">
          <MegaphoneIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-medium text-gray-900">
            {{ $t('renter.communication.noAnnouncements') }}
          </h3>
          <p class="mt-1 text-sm text-gray-500">
            {{ $t('renter.communication.noAnnouncementsDescription') }}
          </p>
        </div>
      </div>

      <!-- Announcement Categories -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div class="card p-6">
          <div class="flex items-center">
            <HomeIcon class="h-6 w-6 text-green-600 mr-3" />
            <h3 class="text-lg font-medium text-gray-900">
              {{ $t('renter.communication.buildingUpdates') }}
            </h3>
          </div>
          <p class="mt-2 text-sm text-gray-600">
            {{ $t('renter.communication.buildingUpdatesDescription') }}
          </p>
          <div class="mt-3">
            <span class="text-sm text-green-600 font-medium">
              {{ normalCount }} {{ $t('common.announcements') }}
            </span>
          </div>
        </div>

        <div class="card p-6">
          <div class="flex items-center">
            <WrenchScrewdriverIcon class="h-6 w-6 text-orange-600 mr-3" />
            <h3 class="text-lg font-medium text-gray-900">
              {{ $t('renter.communication.maintenanceAlerts') }}
            </h3>
          </div>
          <p class="mt-2 text-sm text-gray-600">
            {{ $t('renter.communication.maintenanceAlertsDescription') }}
          </p>
          <div class="mt-3">
            <span class="text-sm text-orange-600 font-medium">
              {{ importantCount }} {{ $t('common.announcements') }}
            </span>
          </div>
        </div>

        <div class="card p-6">
          <div class="flex items-center">
            <CurrencyDollarIcon class="h-6 w-6 text-blue-600 mr-3" />
            <h3 class="text-lg font-medium text-gray-900">
              {{ $t('renter.communication.paymentReminders') }}
            </h3>
          </div>
          <p class="mt-2 text-sm text-gray-600">
            {{ $t('renter.communication.paymentRemindersDescription') }}
          </p>
          <div class="mt-3">
            <span class="text-sm text-blue-600 font-medium">
              {{ urgentCount }} {{ $t('common.announcements') }}
            </span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  MegaphoneIcon,
  ClockIcon,
  HomeIcon,
  WrenchScrewdriverIcon,
  CurrencyDollarIcon,
  ExclamationTriangleIcon,
  ExclamationCircleIcon,
  InformationCircleIcon,
  CheckCircleIcon,
  BellAlertIcon
} from '@heroicons/vue/24/outline'
import { messagingApi, type Announcement, type AnnouncementPriority } from '@/services/messagingApi'
import communicationApi from '../services/communicationApi'

const { t } = useI18n()

// State
const announcements = ref<Announcement[]>([])
const loading = ref(true)
const error = ref<string | null>(null)
const activeFilter = ref<string>('all')

// Filter tabs
const filterTabs = computed(() => [
  { value: 'all', label: t('renter.communication.allAnnouncements'), count: announcements.value.length },
  { value: 'urgent', label: t('renter.communication.urgent'), count: urgentCount.value },
  { value: 'important', label: t('renter.communication.important'), count: importantCount.value },
  { value: 'normal', label: t('renter.communication.general'), count: normalCount.value }
])

// Computed counts
const urgentCount = computed(() =>
  announcements.value.filter(a => a.priority === 'urgent').length
)

const importantCount = computed(() =>
  announcements.value.filter(a => a.priority === 'important').length
)

const normalCount = computed(() =>
  announcements.value.filter(a => a.priority === 'normal').length
)

// Filtered announcements
const filteredAnnouncements = computed(() => {
  if (activeFilter.value === 'all') {
    return announcements.value
  }
  return announcements.value.filter(a => a.priority === activeFilter.value)
})

// Methods
const fetchAnnouncements = async () => {
  loading.value = true
  error.value = null

  try {
    const response = await messagingApi.listAnnouncements({ status: 'published' })
    announcements.value = response.items
  } catch (err: any) {
    error.value = err.message || t('common.errorFetchingData')
    console.error('Failed to fetch announcements:', err)
  } finally {
    loading.value = false
  }
}

const acknowledgeAnnouncement = async (announcementId: string) => {
  try {
    await messagingApi.acknowledgeAnnouncement(announcementId)
    // Update local state
    const announcement = announcements.value.find(a => a.id === announcementId)
    if (announcement) {
      (announcement as any).acknowledged = true
    }
  } catch (err: any) {
    console.error('Failed to acknowledge announcement:', err)
  }
}

const formatDate = (dateString: string) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffHours = Math.floor(diffMs / (1000 * 60 * 60))
  const diffDays = Math.floor(diffHours / 24)

  if (diffHours < 1) {
    return t('common.justNow')
  } else if (diffHours < 24) {
    return `${diffHours}h ago`
  } else if (diffDays < 7) {
    return `${diffDays}d ago`
  } else {
    return formatTimestamp(date)
  }
}

const formatPriority = (priority: AnnouncementPriority) => {
  switch (priority) {
    case 'urgent': return t('renter.communication.urgent')
    case 'important': return t('renter.communication.important')
    default: return t('renter.communication.general')
  }
}

const getPriorityIcon = (priority: AnnouncementPriority) => {
  switch (priority) {
    case 'urgent': return BellAlertIcon
    case 'important': return ExclamationTriangleIcon
    default: return InformationCircleIcon
  }
}

const getPriorityColor = (priority: AnnouncementPriority) => {
  switch (priority) {
    case 'urgent': return 'bg-red-100 text-red-600'
    case 'important': return 'bg-yellow-100 text-yellow-600'
    default: return 'bg-blue-100 text-blue-600'
  }
}

const getPriorityBadgeColor = (priority: AnnouncementPriority) => {
  switch (priority) {
    case 'urgent': return 'bg-red-100 text-red-800'
    case 'important': return 'bg-yellow-100 text-yellow-800'
    default: return 'bg-blue-100 text-blue-800'
  }
}

// SSE Connection
let announcementEventSource: EventSource | null = null

const connectToRealtimeAnnouncements = () => {
  announcementEventSource = communicationApi.connectToRealtimeAnnouncements((event) => {
    console.log('Realtime announcement received:', event)
    handleRealtimeAnnouncement(event)
  })
}

const handleRealtimeAnnouncement = (event: any) => {
  console.log('Renter portal - Processing realtime announcement event:', event)

  // The SSE event may not contain full announcement data
  // Instead of constructing incomplete data, refresh from the API to get complete info
  // This ensures title, priority, acknowledgment requirements etc. are all correct
  fetchAnnouncements()
}

const disconnectRealtimeAnnouncements = () => {
  if (announcementEventSource) {
    announcementEventSource.close()
    announcementEventSource = null
    console.log('SSE announcements connection closed')
  }
}

// Lifecycle
onMounted(() => {
  fetchAnnouncements()
  // Connect to realtime announcements SSE stream
  connectToRealtimeAnnouncements()
})

onUnmounted(() => {
  // Clean up SSE connection when component is unmounted
  disconnectRealtimeAnnouncements()
})
</script>
