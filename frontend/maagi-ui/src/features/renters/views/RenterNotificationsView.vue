<template>
  <div class="renter-notifications-view p-6">
    <!-- Header -->
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">
        {{ $t('renter.notifications.title') }}
      </h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('renter.notifications.subtitle') }}
      </p>
    </div>

      <!-- Notifications List -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <div class="flex items-center justify-between">
            <h2 class="text-lg font-medium text-gray-900">
              {{ $t('renter.notifications.recent') }}
            </h2>
            <button 
              v-if="unreadCount > 0"
              @click="markAllAsRead"
              class="text-sm text-blue-600 hover:text-blue-500"
            >
              {{ $t('renter.notifications.markAllRead') }}
            </button>
          </div>
        </div>

        <div class="divide-y divide-gray-200">
          <div 
            v-for="notification in notifications" 
            :key="notification.id"
            class="px-6 py-4 hover:bg-gray-50 transition-colors"
            :class="{ 'bg-blue-50': !notification.is_read }"
          >
            <div class="flex items-start space-x-3">
              <div class="flex-shrink-0">
                <div 
                  class="w-2 h-2 rounded-full mt-2"
                  :class="getPriorityColor(notification.priority)"
                ></div>
              </div>
              
              <div class="flex-1 min-w-0">
                <div class="flex items-center justify-between">
                  <h3 class="text-sm font-medium text-gray-900">
                    {{ notification.title }}
                  </h3>
                  <span class="text-xs text-gray-500">
                    {{ formatTime(notification.created_at) }}
                  </span>
                </div>
                
                <p class="mt-1 text-sm text-gray-600">
                  {{ notification.message }}
                </p>
                
                <div class="mt-2 flex items-center space-x-4">
                  <span 
                    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="getCategoryColor(notification.category)"
                  >
                    {{ getCategoryLabel(notification.category) }}
                  </span>
                  
                  <button
                    v-if="notification.action_url"
                    @click="navigateToAction(notification.action_url)"
                    class="text-xs text-blue-600 hover:text-blue-500"
                  >
                    {{ $t('common.actions.viewDetails') }}
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Empty State -->
          <div 
            v-if="notifications.length === 0"
            class="px-6 py-12 text-center"
          >
            <BellIcon class="mx-auto h-12 w-12 text-gray-400" />
            <h3 class="mt-2 text-sm font-medium text-gray-900">
              {{ $t('renter.notifications.empty.title') }}
            </h3>
            <p class="mt-1 text-sm text-gray-500">
              {{ $t('renter.notifications.empty.message') }}
            </p>
          </div>
        </div>
      </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { BellIcon } from '@heroicons/vue/24/outline'
import { formatTimestamp } from '@/utils/date'
import { useCommunication } from '@/features/renters/composables/useCommunication'

// Composables
const router = useRouter()
const communication = useCommunication()

// Extract what we need from the composable
const notifications = computed(() => communication.state.notifications)
const loading = computed(() => communication.state.loading)
const error = computed(() => communication.state.error)

// Computed
const unreadCount = computed(() => communication.totalUnreadCount.value)

// Methods
const markAllAsRead = async () => {
  await communication.markAllNotificationsAsRead()
}

const navigateToAction = (actionUrl: string) => {
  router.push(actionUrl)
}

const formatTime = (timestamp: string) => {
  const date = new Date(timestamp)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffHours = Math.floor(diffMs / (1000 * 60 * 60))
  const diffDays = Math.floor(diffHours / 24)
  
  if (diffHours < 1) {
    return 'Just now'
  } else if (diffHours < 24) {
    return `${diffHours}h ago`
  } else if (diffDays < 7) {
    return `${diffDays}d ago`
  } else {
    return formatTimestamp(date)
  }
}

const getPriorityColor = (priority: string) => {
  switch (priority) {
    case 'urgent': return 'bg-red-500'
    case 'high': return 'bg-orange-500'
    case 'medium': return 'bg-yellow-500'
    case 'low': 
    default: return 'bg-blue-500'
  }
}

const getCategoryColor = (category: string) => {
  switch (category) {
    case 'payment': return 'bg-green-100 text-green-800 '
    case 'maintenance': return 'bg-blue-100 text-blue-800 '
    case 'lease': return 'bg-purple-100 text-purple-800 '
    case 'emergency': return 'bg-red-100 text-red-800 '
    case 'general':
    default: return 'bg-gray-100 text-gray-800 '
  }
}

const getCategoryLabel = (category: string) => {
  switch (category) {
    case 'payment': return 'Payment'
    case 'maintenance': return 'Maintenance'
    case 'lease': return 'Lease'
    case 'emergency': return 'Emergency'
    case 'general':
    default: return 'General'
  }
}

// Lifecycle
onMounted(() => {
  communication.fetchNotifications()
})
</script>