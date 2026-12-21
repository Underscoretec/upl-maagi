<template>
  <div class="bg-white shadow rounded-lg">
    <div class="px-4 py-5 sm:p-6">
      <!-- Header -->
      <div class="flex items-center justify-between mb-6">
        <div>
          <h3 class="text-lg font-medium leading-6 text-gray-900">Notifications</h3>
          <p class="mt-1 text-sm text-gray-500">
            {{ unreadNotifications }} unread notifications
          </p>
        </div>
        <div class="flex space-x-2">
          <button
            v-if="unreadNotifications > 0"
            @click="markAllAsRead"
            class="inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
          >
            Mark All Read
          </button>
          <button
            @click="showPreferencesModal = true"
            class="inline-flex items-center rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 ring-1 ring-inset ring-gray-300 hover:bg-gray-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
          >
            <svg class="-ml-0.5 mr-1.5 h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M7.84 1.804A1 1 0 018.82 1h2.36a1 1 0 01.98.804l.331 1.652a6.993 6.993 0 011.929 1.115l1.598-.54a1 1 0 011.186.447l1.18 2.044a1 1 0 01-.205 1.251l-1.267 1.113a7.047 7.047 0 010 2.228l1.267 1.113a1 1 0 01.206 1.25l-1.18 2.045a1 1 0 01-1.187.447l-1.598-.54a6.993 6.993 0 01-1.929 1.115l-.33 1.652a1 1 0 01-.98.804H8.82a1 1 0 01-.98-.804l-.331-1.652a6.993 6.993 0 01-1.929-1.115l-1.598.54a1 1 0 01-1.186-.447l-1.18-2.044a1 1 0 01.205-1.251l1.267-1.114a7.05 7.05 0 010-2.227L1.821 7.773a1 1 0 01-.206-1.25l1.18-2.045a1 1 0 011.187-.447l1.598.54A6.993 6.993 0 017.51 3.456l.33-1.652zM10 13a3 3 0 100-6 3 3 0 000 6z" clip-rule="evenodd" />
            </svg>
            Settings
          </button>
        </div>
      </div>

      <!-- Filter Tabs -->
      <div class="border-b border-gray-200 mb-6">
        <nav class="-mb-px flex space-x-8">
          <button
            v-for="tab in filterTabs"
            :key="tab.key"
            @click="activeFilter = tab.key"
            :class="[
              'py-2 px-1 border-b-2 font-medium text-sm transition-colors',
              activeFilter === tab.key
                ? 'border-blue-500 text-blue-600'
                : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
            ]"
          >
            {{ tab.label }}
            <span v-if="tab.count > 0" class="ml-2 bg-gray-100 text-gray-900 py-0.5 px-2.5 rounded-full text-xs font-medium">
              {{ tab.count }}
            </span>
          </button>
        </nav>
      </div>

      <!-- Quick Filters -->
      <div class="mb-6 flex flex-wrap gap-2">
        <button
          v-for="category in notificationCategories"
          :key="category"
          @click="toggleCategoryFilter(category)"
          :class="[
            'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
            selectedCategories.includes(category)
              ? 'bg-blue-100 text-blue-700 border border-blue-200'
              : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
          ]"
        >
          {{ getCategoryLabel(category) }}
        </button>
      </div>

      <div v-if="error" class="mb-4 rounded-md bg-red-50 p-4">
        <div class="flex">
          <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.28 7.22a.75.75 0 00-1.06 1.06L8.94 10l-1.72 1.72a.75.75 0 101.06 1.06L10 11.06l1.72 1.72a.75.75 0 101.06-1.06L11.06 10l1.72-1.72a.75.75 0 00-1.06-1.06L10 8.94 8.28 7.22z" clip-rule="evenodd" />
          </svg>
          <div class="ml-3">
            <h3 class="text-sm font-medium text-red-800">Error</h3>
            <p class="mt-1 text-sm text-red-700">{{ error }}</p>
          </div>
        </div>
      </div>

      <!-- Notifications List -->
      <div v-if="loading && notifications.length === 0" class="flex justify-center py-12">
        <div class="text-center">
          <svg class="animate-spin h-8 w-8 text-blue-600 mx-auto mb-2" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
          </svg>
          <p class="text-sm text-gray-500">Loading notifications...</p>
        </div>
      </div>

      <div v-else-if="filteredNotifications.length === 0" class="text-center py-12">
        <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M15 17h5l-5 5v-5zM4 7h1a3 3 0 013 3v8a1 1 0 001 1h10a1 1 0 001-1V6a1 1 0 00-1-1H9a3 3 0 01-3-3V1a1 1 0 00-1 1v5z" />
        </svg>
        <h3 class="mt-2 text-sm font-semibold text-gray-900">No notifications</h3>
        <p class="mt-1 text-sm text-gray-500">You're all caught up! No notifications to display.</p>
      </div>

      <div v-else class="space-y-2">
        <div
          v-for="notification in filteredNotifications"
          :key="notification.id"
          @click="handleNotificationClick(notification)"
          :class="[
            'group relative flex items-start space-x-4 p-4 rounded-lg border transition-all cursor-pointer',
            notification.readAt
              ? 'bg-white border-gray-200 hover:bg-gray-50'
              : 'bg-blue-50 border-blue-200 hover:bg-blue-100'
          ]"
        >
          <!-- Icon -->
          <div class="flex-shrink-0">
            <div :class="[
              'w-10 h-10 rounded-full flex items-center justify-center',
              getNotificationIconClass(notification.type, notification.priority)
            ]">
              <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path 
                  stroke-linecap="round" 
                  stroke-linejoin="round" 
                  stroke-width="2" 
                  :d="getNotificationIcon(notification.type)" 
                />
              </svg>
            </div>
          </div>

          <!-- Content -->
          <div class="flex-1 min-w-0">
            <div class="flex items-start justify-between">
              <div class="flex-1">
                <p :class="[
                  'text-sm font-medium',
                  notification.readAt ? 'text-gray-900' : 'text-blue-900'
                ]">
                  {{ notification.title }}
                </p>
                <p :class="[
                  'mt-1 text-sm',
                  notification.readAt ? 'text-gray-600' : 'text-blue-700'
                ]">
                  {{ notification.message }}
                </p>
                
                <div class="mt-2 flex items-center space-x-4 text-xs text-gray-500">
                  <span>{{ formatRelativeTime(notification.sentAt) }}</span>
                  <span>•</span>
                  <span :class="getCategoryBadgeClass(notification.category)">
                    {{ getCategoryLabel(notification.category) }}
                  </span>
                  <span v-if="notification.priority === 'URGENT'" class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800">
                    Urgent
                  </span>
                  <span v-else-if="notification.priority === 'HIGH'" class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-orange-100 text-orange-800">
                    High Priority
                  </span>
                </div>
              </div>
              
              <!-- Actions -->
              <div class="flex items-center space-x-2">
                <button
                  v-if="!notification.readAt"
                  @click.stop="markAsRead(notification.id)"
                  class="opacity-0 group-hover:opacity-100 transition-opacity rounded-md p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500"
                  title="Mark as read"
                >
                  <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                  </svg>
                </button>
                
                <button
                  @click.stop="deleteNotification(notification.id)"
                  class="opacity-0 group-hover:opacity-100 transition-opacity rounded-md p-1 text-gray-400 hover:bg-gray-100 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-red-500"
                  title="Delete"
                >
                  <svg class="h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
                    <path fill-rule="evenodd" d="M8.75 1A2.75 2.75 0 006 3.75v.443c-.795.077-1.584.176-2.365.298a.75.75 0 10.23 1.482l.149-.022.841 10.518A2.75 2.75 0 007.596 19h4.807a2.75 2.75 0 002.742-2.53l.841-10.52.149.023a.75.75 0 00.23-1.482A41.03 41.03 0 0014 4.193V3.75A2.75 2.75 0 0011.25 1h-2.5zM10 4c.84 0 1.673.025 2.5.075V3.75c0-.69-.56-1.25-1.25-1.25h-2.5c-.69 0-1.25.56-1.25 1.25v.325C8.327 4.025 9.16 4 10 4zM8.58 7.72a.75.75 0 00-1.5.06l.3 7.5a.75.75 0 101.5-.06l-.3-7.5zm4.34.06a.75.75 0 10-1.5-.06l-.3 7.5a.75.75 0 101.5.06l.3-7.5z" clip-rule="evenodd" />
                  </svg>
                </button>
              </div>
            </div>
          </div>

          <!-- Unread indicator -->
          <div v-if="!notification.readAt" class="absolute top-4 right-4">
            <div class="w-2 h-2 bg-blue-600 rounded-full"></div>
          </div>
        </div>
      </div>

      <!-- Load More -->
      <div v-if="filteredNotifications.length > 0" class="mt-6 text-center">
        <button
          @click="loadMoreNotifications"
          :disabled="loading"
          class="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
        >
          <svg v-if="loading" class="animate-spin -ml-1 mr-2 h-4 w-4 text-gray-500" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
          </svg>
          Load More
        </button>
      </div>
    </div>

    <!-- Notification Preferences Modal -->
    <NotificationPreferencesModal
      :show="showPreferencesModal"
      @close="showPreferencesModal = false"
      @save="onPreferencesUpdated"
    />
  </div>
</template>

<script setup lang="ts">
import { confirmDialog } from '@/composables/useConfirmDialog'
import { ref, computed, onMounted } from 'vue'
import { formatTimestamp } from '@/utils/date'
import { useCustomerExperienceStore } from '@/stores/customerExperience'
import { useI18n } from 'vue-i18n'
import NotificationPreferencesModal from './NotificationPreferencesModal.vue'
import type { Notification, NotificationCategory, NotificationType } from '@/types/customerExperience'

const { t } = useI18n()

const customerExperienceStore = useCustomerExperienceStore()

const showPreferencesModal = ref(false)
const activeFilter = ref<'all' | 'unread' | 'read'>('all')
const selectedCategories = ref<NotificationCategory[]>([])

// Computed properties
const notifications = computed(() => customerExperienceStore.notifications)
const unreadNotifications = computed(() => customerExperienceStore.unreadNotifications)
const loading = computed(() => customerExperienceStore.loading)
const error = computed(() => customerExperienceStore.error)

const notificationCategories = computed(() => {
  const categories = new Set(notifications.value.map(n => n.category))
  return Array.from(categories)
})

const filterTabs = computed(() => [
  {
    key: 'all' as const,
    label: 'All',
    count: notifications.value.length
  },
  {
    key: 'unread' as const,
    label: 'Unread',
    count: customerExperienceStore.unreadNotificationsList.length
  },
  {
    key: 'read' as const,
    label: 'Read',
    count: notifications.value.filter(n => n.readAt).length
  }
])

const filteredNotifications = computed(() => {
  let filtered = notifications.value

  // Apply read/unread filter
  switch (activeFilter.value) {
    case 'unread':
      filtered = filtered.filter(n => !n.readAt)
      break
    case 'read':
      filtered = filtered.filter(n => n.readAt)
      break
  }

  // Apply category filter
  if (selectedCategories.value.length > 0) {
    filtered = filtered.filter(n => selectedCategories.value.includes(n.category))
  }

  // Sort by priority and date
  return filtered.sort((a, b) => {
    // Priority order: URGENT > HIGH > NORMAL > LOW
    const priorityOrder = { URGENT: 4, HIGH: 3, NORMAL: 2, LOW: 1 }
    const priorityDiff = priorityOrder[b.priority] - priorityOrder[a.priority]
    if (priorityDiff !== 0) return priorityDiff

    // Then by date (newest first)
    return new Date(b.sentAt).getTime() - new Date(a.sentAt).getTime()
  })
})

// Lifecycle
onMounted(async () => {
  try {
    await customerExperienceStore.fetchNotificationCenter('current-user-id')
  } catch (error) {
    console.error('Failed to load notifications:', error)
  }
})

// Methods
const markAsRead = async (notificationId: string) => {
  try {
    await customerExperienceStore.markNotificationAsRead(notificationId)
  } catch (error) {
    console.error('Failed to mark notification as read:', error)
  }
}

const markAllAsRead = async () => {
  try {
    const unreadIds = customerExperienceStore.unreadNotificationsList.map(n => n.id)
    await Promise.all(unreadIds.map(id => customerExperienceStore.markNotificationAsRead(id)))
  } catch (error) {
    console.error('Failed to mark all notifications as read:', error)
  }
}

const deleteNotification = async (notificationId: string) => {
  if (await confirmDialog({ message: t('common.confirmDialog.deleteNotification'), tone: 'danger' })) {
    try {
      // Remove from state
      const index = notifications.value.findIndex(n => n.id === notificationId)
      if (index !== -1) {
        notifications.value.splice(index, 1)
      }
    } catch (error) {
      console.error('Failed to delete notification:', error)
    }
  }
}

const handleNotificationClick = async (notification: Notification) => {
  // Mark as read if not already read
  if (!notification.readAt) {
    await markAsRead(notification.id)
  }

  // Navigate to action URL if available
  if (notification.actionUrl) {
    window.location.href = notification.actionUrl
  }
}

const toggleCategoryFilter = (category: NotificationCategory) => {
  const index = selectedCategories.value.indexOf(category)
  if (index > -1) {
    selectedCategories.value.splice(index, 1)
  } else {
    selectedCategories.value.push(category)
  }
}

const loadMoreNotifications = async () => {
  // In a real implementation, this would load more notifications from the API
  console.log('Loading more notifications...')
}

const onPreferencesUpdated = () => {
  // Refresh notifications after preferences update
  customerExperienceStore.fetchNotificationCenter('current-user-id')
}

// Utility methods
const getCategoryLabel = (category: NotificationCategory) => {
  const labels: Record<NotificationCategory, string> = {
    FINANCIAL: 'Financial',
    MAINTENANCE: 'Maintenance',
    COMMUNICATION: 'Communication',
    SYSTEM: 'System',
    MARKETING: 'Marketing'
  }
  return labels[category] || category
}

const getCategoryBadgeClass = (category: NotificationCategory) => {
  const classes: Record<NotificationCategory, string> = {
    FINANCIAL: 'bg-green-100 text-green-800',
    MAINTENANCE: 'bg-orange-100 text-orange-800',
    COMMUNICATION: 'bg-blue-100 text-blue-800',
    SYSTEM: 'bg-gray-100 text-gray-800',
    MARKETING: 'bg-purple-100 text-purple-800'
  }
  return `inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium ${classes[category] || 'bg-gray-100 text-gray-800'}`
}

const getNotificationIcon = (type: NotificationType) => {
  const icons: Record<NotificationType, string> = {
    PAYMENT_DUE: 'M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1',
    PAYMENT_RECEIVED: 'M9 12l2 2 4-4M7.835 4.697a3.42 3.42 0 001.946-.806 3.42 3.42 0 014.438 0 3.42 3.42 0 001.946.806 3.42 3.42 0 013.138 3.138 3.42 3.42 0 00.806 1.946 3.42 3.42 0 010 4.438 3.42 3.42 0 00-.806 1.946 3.42 3.42 0 01-3.138 3.138 3.42 3.42 0 00-1.946.806 3.42 3.42 0 01-4.438 0 3.42 3.42 0 00-1.946-.806 3.42 3.42 0 01-3.138-3.138 3.42 3.42 0 00-.806-1.946 3.42 3.42 0 010-4.438 3.42 3.42 0 00.806-1.946 3.42 3.42 0 013.138-3.138z',
    MAINTENANCE_REQUEST: 'M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z',
    MAINTENANCE_UPDATE: 'M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15',
    PROPERTY_UPDATE: 'M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2H5a2 2 0 00-2-2z',
    DOCUMENT_REQUIRED: 'M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z',
    MESSAGE_RECEIVED: 'M8 10h.01M12 10h.01M16 10h.01M9 16H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-4l-4 4v-4z',
    SYSTEM_ALERT: 'M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z',
    REMINDER: 'M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z',
    ANNOUNCEMENT: 'M11.049 2.927c.3-.921 1.603-.921 1.902 0l1.519 4.674a1 1 0 00.95.69h4.915c.969 0 1.371 1.24.588 1.81l-3.976 2.888a1 1 0 00-.363 1.118l1.518 4.674c.3.922-.755 1.688-1.538 1.118l-3.976-2.888a1 1 0 00-1.176 0l-3.976 2.888c-.783.57-1.838-.197-1.538-1.118l1.518-4.674a1 1 0 00-.363-1.118l-3.976-2.888c-.784-.57-.38-1.81.588-1.81h4.914a1 1 0 00.951-.69l1.519-4.674z'
  }
  return icons[type] || 'M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z'
}

const getNotificationIconClass = (type: NotificationType, priority: string) => {
  const baseClass = 'text-white'
  
  if (priority === 'URGENT') return `bg-red-500 ${baseClass}`
  if (priority === 'HIGH') return `bg-orange-500 ${baseClass}`
  
  const typeClasses: Record<NotificationType, string> = {
    PAYMENT_DUE: `bg-red-500 ${baseClass}`,
    PAYMENT_RECEIVED: `bg-green-500 ${baseClass}`,
    MAINTENANCE_REQUEST: `bg-orange-500 ${baseClass}`,
    MAINTENANCE_UPDATE: `bg-blue-500 ${baseClass}`,
    PROPERTY_UPDATE: `bg-indigo-500 ${baseClass}`,
    DOCUMENT_REQUIRED: `bg-yellow-500 ${baseClass}`,
    MESSAGE_RECEIVED: `bg-blue-500 ${baseClass}`,
    SYSTEM_ALERT: `bg-red-500 ${baseClass}`,
    REMINDER: `bg-gray-500 ${baseClass}`,
    ANNOUNCEMENT: `bg-purple-500 ${baseClass}`
  }
  
  return typeClasses[type] || `bg-gray-500 ${baseClass}`
}

const formatRelativeTime = (dateString: string) => {
  const now = new Date()
  const date = new Date(dateString)
  const diffInMinutes = Math.floor((now.getTime() - date.getTime()) / (1000 * 60))
  
  if (diffInMinutes < 1) return 'Just now'
  if (diffInMinutes < 60) return `${diffInMinutes}m ago`
  
  const diffInHours = Math.floor(diffInMinutes / 60)
  if (diffInHours < 24) return `${diffInHours}h ago`
  
  const diffInDays = Math.floor(diffInHours / 24)
  if (diffInDays < 7) return `${diffInDays}d ago`

  return formatTimestamp(date)
}
</script>