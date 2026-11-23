<template>
  <div class="owner-messages-view p-6">
    <!-- Header Section -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h1 class="text-2xl font-bold text-gray-900">{{ $t('owner.portal.messagesTitle') }}</h1>
          <p class="mt-1 text-sm text-gray-500">
            {{ $t('owner.portal.overview') }}
          </p>
        </div>
        <div class="flex items-center space-x-3">
          <button
            @click="showComposeModal = true"
            class="btn-primary inline-flex items-center"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            {{ $t('owner.portal.sendMessageToAgency') }}
          </button>
          <router-link :to="{ name: 'owner-portal-home' }" class="btn-outline">
            {{ $t('owner.portal.backToDashboard') }}
          </router-link>
        </div>
      </div>
    </div>

    <!-- Stats Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-6">
      <div class="card p-6 bg-blue-50 border border-blue-200">
        <div class="flex items-center">
          <EnvelopeIcon class="h-10 w-10 text-blue-600 mr-4" />
          <div>
            <p class="text-sm font-medium text-gray-500">{{ $t('owner.portal.stats.totalMessages') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ messages.length }}</p>
          </div>
        </div>
      </div>

      <div class="card p-6 bg-yellow-50 border border-yellow-200">
        <div class="flex items-center">
          <BellAlertIcon class="h-10 w-10 text-yellow-600 mr-4" />
          <div>
            <p class="text-sm font-medium text-gray-500">{{ $t('owner.portal.stats.unread') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ unreadCount }}</p>
          </div>
        </div>
      </div>

      <div class="card p-6 bg-green-50 border border-green-200">
        <div class="flex items-center">
          <ChatBubbleLeftRightIcon class="h-10 w-10 text-green-600 mr-4" />
          <div>
            <p class="text-sm font-medium text-gray-500">{{ $t('owner.portal.stats.conversations') }}</p>
            <p class="text-2xl font-semibold text-gray-900">{{ uniqueThreadCount }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Filters -->
    <div class="card mb-6">
      <div class="p-4">
        <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
          <!-- Read/Unread Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.portal.filters.status') }}
            </label>
            <select
              v-model="filters.is_read"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option :value="undefined">{{ $t('owner.portal.filters.allMessages') }}</option>
              <option :value="false">{{ $t('owner.portal.filters.unreadOnly') }}</option>
              <option :value="true">{{ $t('owner.portal.filters.readOnly') }}</option>
            </select>
          </div>

          <!-- Property Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.portal.filters.property') }}
            </label>
            <select
              v-model="filters.related_property_id"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option value="">{{ $t('owner.portal.filters.allProperties') }}</option>
              <option v-for="property in activeProperties" :key="property.property_id" :value="property.property_id">
                {{ property.title || formatPropertyAddress(property.address) || `Property ${property.property_id.slice(0, 8)}` }}
              </option>
            </select>
          </div>

          <!-- Date Range Filter -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">
              {{ $t('owner.portal.filters.fromDate') }}
            </label>
            <input
              v-model="filters.createdAfter"
              type="date"
              @change="applyFilters"
              class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>

          <!-- Clear Filters -->
          <div class="flex items-end">
            <button
              @click="clearFilters"
              class="w-full btn-outline"
            >
              {{ $t('owner.portal.filters.clearFilters') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Messages List -->
    <div class="card">
      <!-- Loading State -->
      <div v-if="messagesLoading" class="text-center py-12">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600 mx-auto"></div>
        <p class="text-gray-500 mt-4">{{ $t('owner.portal.loading') }}</p>
      </div>

      <!-- Error State -->
      <div v-else-if="messagesError" class="text-center py-12">
        <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">{{ $t('owner.portal.error') }}</h3>
        <p class="text-sm text-gray-500 mb-4">{{ messagesError }}</p>
        <button @click="retryFetch" class="btn-primary">
          {{ $t('owner.portal.retry') }}
        </button>
      </div>

      <!-- Messages List -->
      <div v-else-if="messages.length > 0" class="divide-y divide-gray-200">
        <div
          v-for="message in messages"
          :key="message.id"
          :class="[
            'p-6 hover:bg-gray-50 transition-colors cursor-pointer',
            !message.is_read && getMessageType(message) !== 'sent' && 'bg-blue-50',
            getMessageType(message) === 'sent' && 'border-l-4 border-l-green-400'
          ]"
          @click="viewMessage(message)"
        >
          <div class="flex items-start justify-between">
            <!-- Message Info -->
            <div class="flex items-start flex-1">
              <!-- Direction/Unread Indicator -->
              <div class="flex-shrink-0 mr-4">
                <div
                  v-if="getMessageType(message) === 'sent'"
                  class="h-3 w-3 bg-green-500 rounded-full"
                  :title="$t('owner.portal.sent')"
                ></div>
                <div
                  v-else-if="!message.is_read"
                  class="h-3 w-3 bg-blue-600 rounded-full"
                  :title="$t('common.unread')"
                ></div>
                <div
                  v-else
                  class="h-3 w-3 bg-gray-300 rounded-full"
                  :title="$t('common.read')"
                ></div>
              </div>

              <!-- Message Content -->
              <div class="flex-1 min-w-0">
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-2">
                    <h3 :class="[
                      'text-base',
                      !message.is_read && getMessageType(message) !== 'sent' ? 'font-semibold text-gray-900' : 'font-medium text-gray-700'
                    ]">
                      {{ getMessageSubject(message) }}
                    </h3>
                    <!-- Sent/Received Badge -->
                    <span
                      v-if="getMessageType(message) === 'sent'"
                      class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-green-100 text-green-800"
                    >
                      {{ $t('owner.portal.sent') }}
                    </span>
                    <span
                      v-else
                      class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-blue-100 text-blue-800"
                    >
                      {{ $t('owner.portal.received') }}
                    </span>
                  </div>
                  <span class="text-sm text-gray-500 ml-4 flex-shrink-0">
                    {{ formatDate(message.created_at) }}
                  </span>
                </div>

                <p class="mt-1 text-sm text-gray-600 line-clamp-2">
                  {{ getMessageBody(message) || $t('owner.portal.noMessageContent') }}
                </p>

                <div class="mt-2 flex items-center text-sm text-gray-500 space-x-4">
                  <div v-if="getPropertyAddress(message)" class="flex items-center">
                    <BuildingOfficeIcon class="h-4 w-4 mr-1" />
                    {{ getPropertyAddress(message) }}
                  </div>
                  <div class="flex items-center">
                    <UserIcon class="h-4 w-4 mr-1" />
                    {{ getMessageType(message) === 'sent' ? $t('owner.portal.to') : $t('owner.portal.from') }}:
                    {{ getSenderDisplayName(message) }}
                  </div>
                  <div v-if="getReplyCount(message) > 0" class="flex items-center">
                    <ChatBubbleLeftIcon class="h-4 w-4 mr-1" />
                    {{ getReplyCount(message) }} {{ getReplyCount(message) === 1 ? $t('owner.portal.reply') : $t('owner.portal.replies') }}
                  </div>
                </div>
              </div>
            </div>

            <!-- Action Buttons -->
            <div class="ml-4 flex items-center space-x-2">
              <button
                v-if="!message.is_read && getMessageType(message) !== 'sent'"
                @click.stop="markAsRead(message)"
                class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
              >
                <EnvelopeOpenIcon class="h-4 w-4 mr-2" />
                {{ $t('owner.portal.markAsRead') }}
              </button>
              <button
                @click.stop="replyToMessage(message)"
                class="inline-flex items-center px-3 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
              >
                <ArrowUturnLeftIcon class="h-4 w-4 mr-2" />
                {{ $t('owner.portal.reply') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="text-center py-12">
        <ChatBubbleLeftRightIcon class="h-16 w-16 text-gray-400 mx-auto mb-4" />
        <h3 class="text-lg font-medium text-gray-900 mb-2">{{ $t('owner.portal.noMessages') }}</h3>
        <p class="text-sm text-gray-500 mb-4">{{ $t('owner.portal.noMessagesDesc') }}</p>
        <button @click="showComposeModal = true" class="btn-primary">
          {{ $t('owner.portal.sendMessageToAgency') }}
        </button>
      </div>

      <!-- Pagination -->
      <div v-if="messages.length > 0" class="px-6 py-4 border-t border-gray-200">
        <div class="flex items-center justify-between">
          <div class="text-sm text-gray-500">
            {{ $t('owner.portal.pagination.showing', { from: (currentPage - 1) * pageSize + 1, to: Math.min(currentPage * pageSize, totalRecords), total: totalRecords }) }}
          </div>
          <div class="flex space-x-2">
            <button
              @click="previousPage"
              :disabled="currentPage === 1"
              class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ $t('owner.portal.pagination.previous') }}
            </button>
            <button
              @click="nextPage"
              :disabled="currentPage >= totalPages"
              class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {{ $t('owner.portal.pagination.next') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Compose Message Modal -->
    <div v-if="showComposeModal" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
        <!-- Background overlay -->
        <div class="fixed inset-0 transition-opacity" @click="showComposeModal = false">
          <div class="absolute inset-0 bg-gray-500 opacity-75"></div>
        </div>

        <!-- Modal panel -->
        <div class="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-2xl sm:w-full">
          <div class="bg-white px-6 pt-6 pb-4">
            <div class="flex items-start justify-between mb-4">
              <h3 class="text-lg font-medium text-gray-900">
                {{ $t('owner.portal.messageCompose.title') }}
              </h3>
              <button @click="showComposeModal = false" class="text-gray-400 hover:text-gray-500">
                <XMarkIcon class="h-6 w-6" />
              </button>
            </div>

            <div class="space-y-4">
              <!-- Subject -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ $t('owner.portal.messageCompose.subject') }}
                </label>
                <input
                  v-model="composeForm.subject"
                  type="text"
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  placeholder="Enter message subject"
                />
              </div>

              <!-- Related Property -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ $t('owner.portal.messageCompose.relatedProperty') }}
                </label>
                <select
                  v-model="composeForm.property_id"
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                >
                  <option value="">{{ $t('owner.portal.messageCompose.selectProperty') }}</option>
                  <option v-for="property in activeProperties" :key="property.property_id" :value="property.property_id">
                    {{ property.title || formatPropertyAddress(property.address) || `Property ${property.property_id.slice(0, 8)}` }}
                  </option>
                </select>
              </div>

              <!-- Message Body -->
              <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">
                  {{ $t('owner.portal.messageCompose.message') }}
                </label>
                <textarea
                  v-model="composeForm.message"
                  rows="6"
                  class="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                  placeholder="Type your message here..."
                ></textarea>
              </div>
            </div>
          </div>

          <!-- Modal Footer -->
          <div class="bg-gray-50 px-6 py-4 flex justify-end space-x-3">
            <button
              @click="showComposeModal = false"
              class="btn-outline"
            >
              {{ $t('owner.portal.messageCompose.cancel') }}
            </button>
            <button
              @click="sendMessage"
              :disabled="sending || !composeForm.subject || !composeForm.message"
              class="btn-primary"
            >
              {{ sending ? $t('owner.portal.messageCompose.sending') : $t('owner.portal.messageCompose.send') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Message Detail Modal -->
    <div v-if="showMessageDetailModal && selectedMessage" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:block sm:p-0">
        <!-- Background overlay -->
        <div class="fixed inset-0 transition-opacity" @click="closeMessageDetail">
          <div class="absolute inset-0 bg-gray-500 opacity-75"></div>
        </div>

        <!-- Modal panel -->
        <div class="inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-2xl sm:w-full">
          <div class="bg-white px-6 pt-6 pb-4">
            <div class="flex items-start justify-between mb-4">
              <div>
                <h3 class="text-lg font-medium text-gray-900">
                  {{ getMessageSubject(selectedMessage) }}
                </h3>
                <p class="text-sm text-gray-500 mt-1">
                  {{ $t('owner.portal.from') }}: {{ getSenderDisplayName(selectedMessage) }} &bull; {{ formatDate(selectedMessage.created_at) }}
                </p>
              </div>
              <button @click="closeMessageDetail" class="text-gray-400 hover:text-gray-500">
                <XMarkIcon class="h-6 w-6" />
              </button>
            </div>

            <!-- Message Content -->
            <div class="border-t border-gray-200 pt-4">
              <div class="prose prose-sm max-w-none">
                <p class="text-gray-700 whitespace-pre-wrap">{{ getMessageBody(selectedMessage) }}</p>
              </div>

              <!-- Property Info -->
              <div v-if="getPropertyAddress(selectedMessage)" class="mt-4 flex items-center text-sm text-gray-500">
                <BuildingOfficeIcon class="h-4 w-4 mr-2" />
                {{ $t('owner.portal.relatedProperty') }}: {{ getPropertyAddress(selectedMessage) }}
              </div>
            </div>
          </div>

          <!-- Modal Footer -->
          <div class="bg-gray-50 px-6 py-4 flex justify-between">
            <div class="text-sm text-gray-500">
              <span v-if="getReplyCount(selectedMessage) > 0">
                {{ getReplyCount(selectedMessage) }} {{ getReplyCount(selectedMessage) === 1 ? $t('owner.portal.reply') : $t('owner.portal.replies') }}
              </span>
            </div>
            <div class="flex space-x-3">
              <button
                @click="closeMessageDetail"
                class="btn-outline"
              >
                {{ $t('owner.portal.close') }}
              </button>
              <button
                @click="replyToSelectedMessage"
                class="btn-primary inline-flex items-center"
              >
                <ArrowUturnLeftIcon class="h-4 w-4 mr-2" />
                {{ $t('owner.portal.reply') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  EnvelopeIcon,
  EnvelopeOpenIcon,
  BellAlertIcon,
  ChatBubbleLeftRightIcon,
  ChatBubbleLeftIcon,
  BuildingOfficeIcon,
  UserIcon,
  PlusIcon,
  XMarkIcon,
  ArrowUturnLeftIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { useOwnerPortal } from '@/composables/useOwnerPortal'
import communicationApi from '@/features/renters/services/communicationApi'
import type { OwnerMessage, MessageFilters } from '@/types/ownerPortal'
import { formatTimestamp, formatCalendarDate } from '@/utils/date'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

// Use the Owner Portal composable
const {
  messages,
  messagesLoading,
  messagesError,
  unreadCount,
  fetchMessages,
  fetchUnreadMessageCount,
  markMessageAsRead,
  sendMessageToAgency,
  properties,
  fetchProperties
} = useOwnerPortal()

// Compose Modal State
const showComposeModal = ref(false)
const sending = ref(false)
const composeForm = ref({
  subject: '',
  property_id: '',
  message: ''
})

// Message Detail Modal State
const showMessageDetailModal = ref(false)
const selectedMessage = ref<OwnerMessage | null>(null)

// Filters State
const filters = ref<MessageFilters>({
  is_read: (route.query.is_read as unknown as boolean) || undefined,
  related_property_id: (route.query.property_id as string) || undefined,
  createdAfter: (route.query.created_after as string) || undefined
})

// Pagination State
const currentPage = ref(1)
const pageSize = ref(20)
const totalRecords = ref(0)

// Computed Properties
const activeProperties = computed(() => {
  return (properties.value as any[]).filter((p: any) => p.status !== 'terminated')
})

const totalPages = computed(() => Math.ceil(totalRecords.value / pageSize.value))

const uniqueThreadCount = computed(() => {
  const threadIds = new Set(messages.value.map(m => (m as any).thread_id).filter(Boolean))
  return threadIds.size
})

// Helper functions to access message properties (supports both API formats)
const getMessageType = (message: OwnerMessage): string => {
  const m = message as any
  return m.message_type || 'received'
}

const getMessageSubject = (message: OwnerMessage): string => {
  const m = message as any
  return m.subject || m.topic || 'No Subject'
}

const getMessageBody = (message: OwnerMessage): string => {
  const m = message as any
  return m.message_body || m.message_text || ''
}

const getPropertyAddress = (message: OwnerMessage): string | undefined => {
  const m = message as any
  return m.property_address
}

const getReplyCount = (message: OwnerMessage): number => {
  const m = message as any
  return m.reply_count || 0
}

const getPropertyId = (message: OwnerMessage): string | undefined => {
  const m = message as any
  return m.property_id || m.related_property_id
}

// Date Formatting
const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))

  if (diffDays === 0) {
    return formatTimestamp(dateString, { format: { hour: 'numeric', minute: '2-digit' } })
  } else if (diffDays === 1) {
    return 'Yesterday'
  } else if (diffDays < 7) {
    return formatTimestamp(dateString, { format: { weekday: 'short' } })
  } else {
    return formatCalendarDate(dateString, { format: { month: 'short', day: 'numeric', year: 'numeric' } })
  }
}

// Format property address object to string
const formatPropertyAddress = (address: { street?: string; city?: string } | undefined): string => {
  if (!address) return ''
  const parts = [address.street, address.city].filter(Boolean)
  return parts.join(', ')
}

// Get display name for sender/recipient
const getSenderDisplayName = (message: OwnerMessage): string => {
  const m = message as any
  const senderName = m.sender_name || ''

  // Check if sender_name is a translation key
  if (senderName.startsWith('owner.portal.')) {
    return t(senderName)
  }

  // For sent messages, show "Property Manager" as recipient
  if (getMessageType(message) === 'sent') {
    return t('owner.portal.propertyManager')
  }

  // For received messages, show the actual sender name
  return senderName || t('owner.portal.propertyManager')
}

// Filter Methods
const applyFilters = async () => {
  currentPage.value = 1
  await loadMessages()

  // Update URL with current filters
  router.push({
    query: {
      ...route.query,
      is_read: filters.value.is_read !== undefined ? String(filters.value.is_read) : undefined,
      property_id: filters.value.related_property_id || undefined,
      created_after: filters.value.createdAfter || undefined
    }
  })
}

const clearFilters = async () => {
  filters.value = {
    is_read: undefined,
    related_property_id: undefined,
    createdAfter: undefined
  }
  currentPage.value = 1
  await loadMessages()

  // Clear URL query params
  router.push({ query: {} })
}

// Pagination Methods
const nextPage = async () => {
  if (currentPage.value < totalPages.value) {
    currentPage.value++
    await loadMessages()
  }
}

const previousPage = async () => {
  if (currentPage.value > 1) {
    currentPage.value--
    await loadMessages()
  }
}

// Data Loading
const loadMessages = async () => {
  const filterParams: MessageFilters = {
    ...filters.value,
    page: currentPage.value,
    limit: pageSize.value
  }

  // Remove empty filter values
  Object.keys(filterParams).forEach(key => {
    if (filterParams[key as keyof MessageFilters] === '') {
      delete filterParams[key as keyof MessageFilters]
    }
  })

  const response = await fetchMessages(filterParams)

  // Handle both old nested ({pagination: {total}}) and new flat ({total}) shapes
  totalRecords.value = response.total ?? response.pagination?.total ?? messages.value.length
}

const retryFetch = async () => {
  await loadMessages()
  await fetchUnreadMessageCount()
}

// Message Actions
const viewMessage = async (message: OwnerMessage) => {
  // Set selected message and show modal
  selectedMessage.value = message
  showMessageDetailModal.value = true

  // Mark as read if unread
  if (!message.is_read) {
    await markAsRead(message)
  }
}

const closeMessageDetail = () => {
  showMessageDetailModal.value = false
  selectedMessage.value = null
}

const markAsRead = async (message: OwnerMessage) => {
  await markMessageAsRead(message.id)
  await loadMessages()
  await fetchUnreadMessageCount()
}

const replyToMessage = (message: OwnerMessage) => {
  // Pre-fill compose form with reply details
  composeForm.value = {
    subject: `Re: ${getMessageSubject(message)}`,
    property_id: getPropertyId(message) || '',
    message: ''
  }
  showComposeModal.value = true
}

const replyToSelectedMessage = () => {
  if (selectedMessage.value) {
    replyToMessage(selectedMessage.value)
    closeMessageDetail()
  }
}

const sendMessage = async () => {
  if (!composeForm.value.subject || !composeForm.value.message) {
    return
  }

  sending.value = true
  try {
    await sendMessageToAgency({
      subject: composeForm.value.subject,
      message_body: composeForm.value.message,
      property_id: composeForm.value.property_id || undefined
    })

    // Reset form and close modal
    composeForm.value = {
      subject: '',
      property_id: '',
      message: ''
    }
    showComposeModal.value = false

    // Reload messages
    await loadMessages()
  } catch (error) {
    console.error('Failed to send message:', error)
  } finally {
    sending.value = false
  }
}

// SSE Connection for realtime messages
let messagingEventSource: EventSource | null = null
let pollingInterval: number | null = null

const connectToRealtimeMessaging = () => {
  messagingEventSource = communicationApi.connectToRealtimeMessaging((event) => {
    console.log('Owner portal - Realtime message received:', event)
    handleRealtimeMessage(event)
  })

  // If SSE connected successfully, stop polling fallback
  if (messagingEventSource) {
    messagingEventSource.onopen = () => {
      console.log('Owner portal - SSE messaging connected, stopping polling')
      stopPolling()
    }
    messagingEventSource.onerror = () => {
      // SSE failed — start polling as fallback if not already running
      if (!pollingInterval) {
        console.log('Owner portal - SSE messaging error, starting polling fallback')
        startPolling()
      }
    }
  }
}

const handleRealtimeMessage = (event: any) => {
  // Handle different event types - be permissive to catch all message-related events
  const eventType = event.event_type || event.type || ''

  if (eventType === 'message' || eventType === 'new_message' || eventType === 'conversation' ||
      eventType === 'messaging_update' || eventType === '' || !eventType) {
    // Reload messages and update unread count to get the new message
    console.log('Owner portal - New message event, reloading messages and unread count')
    loadMessages()
    fetchUnreadMessageCount()
  }
}

const disconnectRealtimeMessaging = () => {
  if (messagingEventSource) {
    messagingEventSource.close()
    messagingEventSource = null
    console.log('Owner portal - SSE messaging connection closed')
  }
}

// Polling fallback - only used when SSE connection fails
const startPolling = () => {
  if (pollingInterval) return // already polling
  pollingInterval = window.setInterval(() => {
    loadMessages()
    fetchUnreadMessageCount()
  }, 30000) // 30s fallback — SSE is the primary real-time channel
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
    console.log('Owner portal - Tab became visible, refreshing messages')
    loadMessages()
    fetchUnreadMessageCount()
  }
}

// Lifecycle Hooks
onMounted(async () => {
  await Promise.all([
    loadMessages(),
    fetchUnreadMessageCount(),
    fetchProperties()
  ])
  // Connect to realtime messaging SSE stream (polling starts only if SSE fails)
  connectToRealtimeMessaging()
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

// Watch for route query changes
watch(
  () => route.query,
  (newQuery) => {
    if (newQuery.is_read !== String(filters.value.is_read)) {
      filters.value.is_read = newQuery.is_read ? (newQuery.is_read === 'true') : undefined
      loadMessages()
    }
  },
  { immediate: false }
)
</script>

<style scoped>
.line-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
