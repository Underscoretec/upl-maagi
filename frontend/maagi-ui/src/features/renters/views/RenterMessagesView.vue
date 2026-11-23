<template>
  <div class="renter-messages-view p-6">
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">
        {{ $t('renter.communication.messages') }}
      </h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('renter.communication.messagesDescription') }}
      </p>
    </div>

    <!-- New Message Button -->
    <div class="mb-6">
      <button
        @click="showNewMessage = true"
        class="bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 flex items-center"
      >
        <PlusIcon class="h-5 w-5 mr-2" />
        {{ $t('renter.communication.newMessage') }}
      </button>
    </div>

    <!-- Messages List -->
    <div class="card">
      <div class="px-6 py-4 border-b border-gray-200">
        <h2 class="text-lg font-medium text-gray-900">
          {{ $t('renter.communication.messageThreads') }}
        </h2>
      </div>

      <div class="divide-y divide-gray-200">
        <div 
          v-for="message in messages" 
          :key="message.id"
          @click="openMessage(message)"
          class="px-6 py-4 hover:bg-gray-50 cursor-pointer transition-colors"
          :class="{ 'bg-blue-50': !message.is_read }"
        >
          <div class="flex items-start space-x-3">
            <div class="flex-shrink-0">
              <div class="w-10 h-10 rounded-full bg-gray-300 flex items-center justify-center">
                <UserIcon class="w-5 h-5 text-gray-600" />
              </div>
            </div>
            
            <div class="flex-1 min-w-0">
              <div class="flex items-center justify-between">
                <h3 class="text-sm font-medium text-gray-900">
                  {{ message.sender_name || message.sender_type }}
                </h3>
                <span class="text-xs text-gray-500">
                  {{ formatTime(message.created_at) }}
                </span>
              </div>
              
              <p class="text-sm font-medium text-gray-900 mt-1">
                {{ message.subject }}
              </p>
              
              <p class="mt-1 text-sm text-gray-600 truncate">
                {{ message.message }}
              </p>
              
              <div class="mt-2 flex items-center space-x-4">
                <span 
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="getSenderTypeColor(message.sender_type)"
                >
                  {{ getSenderTypeLabel(message.sender_type) }}
                </span>
                
                <span v-if="!message.is_read" class="text-xs text-blue-600 font-medium">
                  {{ $t('common.unread') }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Empty State -->
        <div 
          v-if="messages.length === 0"
          class="px-6 py-12 text-center"
        >
          <InboxIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-medium text-gray-900">
            {{ $t('renter.communication.noMessages') }}
          </h3>
          <p class="mt-1 text-sm text-gray-500">
            {{ $t('renter.communication.noMessagesDescription') }}
          </p>
        </div>
      </div>
    </div>

    <!-- New Message Modal -->
    <div v-if="showNewMessage" class="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50">
      <div class="relative top-20 mx-auto p-5 border w-96 shadow-lg rounded-md bg-white">
        <div class="mt-3">
          <h3 class="text-lg font-medium text-gray-900 mb-4">
            {{ $t('renter.communication.newMessage') }}
          </h3>
          
          <form @submit.prevent="sendMessage">
            <div class="mb-4">
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('renter.communication.recipient') }}
              </label>
              <select v-model="newMessage.recipient_type" class="w-full border border-gray-300 rounded-md px-3 py-2">
                <option value="property_manager">{{ $t('renter.communication.propertyManager') }}</option>
                <option value="maintenance">{{ $t('renter.communication.maintenanceTeam') }}</option>
                <option value="system">{{ $t('renter.communication.support') }}</option>
              </select>
            </div>
            
            <div class="mb-4">
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('common.subject') }}
              </label>
              <input 
                v-model="newMessage.subject" 
                type="text" 
                required
                class="w-full border border-gray-300 rounded-md px-3 py-2"
              />
            </div>
            
            <div class="mb-4">
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('common.message') }}
              </label>
              <textarea 
                v-model="newMessage.message" 
                rows="4" 
                required
                class="w-full border border-gray-300 rounded-md px-3 py-2"
              ></textarea>
            </div>
            
            <div class="flex justify-end space-x-3">
              <button
                type="button"
                @click="showNewMessage = false"
                class="px-4 py-2 text-gray-600 hover:text-gray-800"
              >
                {{ $t('common.cancel') }}
              </button>
              <button
                type="submit"
                :disabled="sending"
                class="bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:opacity-50"
              >
                {{ sending ? $t('common.sending') : $t('common.send') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { InboxIcon, PlusIcon, UserIcon } from '@heroicons/vue/24/outline'
import { formatTimestamp } from '@/utils/date'
import { useCommunication } from '@/features/renters/composables/useCommunication'
import communicationApi from '@/features/renters/services/communicationApi'

// Composables
const router = useRouter()
const communication = useCommunication()

// Extract what we need from the composable
const messages = computed(() => communication.state.messages)
const loading = computed(() => communication.state.loading)
const error = computed(() => communication.state.error)

// Component state
const showNewMessage = ref(false)
const sending = ref(false)
const newMessage = ref({
  recipient_type: 'property_manager',
  subject: '',
  message: ''
})

// Methods
const openMessage = (message: any) => {
  // Mark as read
  if (!message.is_read) {
    communication.markMessageAsRead(message.id)
  }
  // TODO: Open message detail view or expand inline
}

const sendMessage = async () => {
  try {
    sending.value = true
    await communication.sendMessage(newMessage.value)
    
    // Reset form
    newMessage.value = {
      recipient_type: 'property_manager',
      subject: '',
      message: ''
    }
    showNewMessage.value = false
  } catch (error) {
    console.error('Failed to send message:', error)
  } finally {
    sending.value = false
  }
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

const getSenderTypeColor = (senderType: string) => {
  switch (senderType) {
    case 'property_manager': return 'bg-blue-100 text-blue-800'
    case 'maintenance': return 'bg-orange-100 text-orange-800'
    case 'system': return 'bg-purple-100 text-purple-800'
    case 'tenant': return 'bg-green-100 text-green-800'
    case 'renter': return 'bg-green-100 text-green-800'
    default: return 'bg-gray-100 text-gray-800'
  }
}

const getSenderTypeLabel = (senderType: string) => {
  switch (senderType) {
    case 'property_manager': return 'Property Manager'
    case 'maintenance': return 'Maintenance'
    case 'system': return 'System'
    case 'tenant': return 'You'
    case 'renter': return 'You'
    default: return senderType || 'Unknown'
  }
}

// SSE Connection for realtime messages
let messagingEventSource: EventSource | null = null
let pollingInterval: number | null = null

const connectToRealtimeMessaging = () => {
  messagingEventSource = communicationApi.connectToRealtimeMessaging((event) => {
    console.log('Renter portal - Realtime message received:', event)
    handleRealtimeMessage(event)
  })
}

const handleRealtimeMessage = (event: any) => {
  console.log('Renter portal - Processing realtime message event:', event)

  // Handle different event types - be permissive to catch all message-related events
  const eventType = event.event_type || event.type || ''

  // Reload messages for any message-related event, or if we can't determine the type
  // This ensures we don't miss any updates
  if (eventType === 'message' || eventType === 'new_message' || eventType === 'conversation' ||
      eventType === 'messaging_update' || eventType === '' || !eventType) {
    console.log('Renter portal - Reloading messages due to event:', eventType || 'unknown')
    communication.fetchMessages()
  }
}

const disconnectRealtimeMessaging = () => {
  if (messagingEventSource) {
    messagingEventSource.close()
    messagingEventSource = null
    console.log('Renter portal - SSE messaging connection closed')
  }
}

// Polling fallback - refresh messages periodically to catch any missed SSE events
const startPolling = () => {
  // Poll every 5 seconds as a fallback for real-time feel
  pollingInterval = window.setInterval(() => {
    communication.fetchMessages()
  }, 5000)
}

const stopPolling = () => {
  if (pollingInterval) {
    clearInterval(pollingInterval)
    pollingInterval = null
  }
}

// Visibility change handler - refresh when tab becomes visible
const handleVisibilityChange = () => {
  if (document.visibilityState === 'visible') {
    console.log('Renter portal - Tab became visible, refreshing messages')
    communication.fetchMessages()
  }
}

// Lifecycle
onMounted(() => {
  communication.fetchMessages()
  // Connect to realtime messaging SSE stream
  connectToRealtimeMessaging()
  // Start polling as a fallback for missed SSE events
  startPolling()
  // Listen for visibility changes to refresh when user returns to tab
  document.addEventListener('visibilitychange', handleVisibilityChange)
})

onUnmounted(() => {
  // Clean up SSE connection when component is unmounted
  disconnectRealtimeMessaging()
  // Stop polling
  stopPolling()
  // Remove visibility change listener
  document.removeEventListener('visibilitychange', handleVisibilityChange)
})
</script>