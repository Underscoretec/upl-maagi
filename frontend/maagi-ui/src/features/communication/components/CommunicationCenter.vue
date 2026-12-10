<template>
  <div class="flex flex-col h-screen bg-gray-50">
    <!-- Page title -->
    <div class="bg-white px-4 pt-5 pb-3">
      <h1 class="text-2xl font-bold text-gray-900">{{ t('navigation.communicationCenter') }}</h1>
    </div>
    <!-- Top Navigation Tabs -->
    <div class="bg-white border-b border-gray-200 px-4">
      <nav class="flex space-x-8" aria-label="Communication tabs">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          @click="activeTab = tab.id"
          :class="[
            'py-4 px-1 border-b-2 font-medium text-sm whitespace-nowrap',
            activeTab === tab.id
              ? 'border-blue-500 text-blue-600'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
          ]"
        >
          <component :is="tab.icon" class="inline-block w-5 h-5 mr-2 -mt-0.5" />
          {{ tab.name }}
          <span
            v-if="tab.id === 'messages' && totalUnreadCount > 0"
            class="ml-2 inline-flex items-center justify-center px-2 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800"
          >
            {{ totalUnreadCount }}
          </span>
        </button>
      </nav>

      <!-- Real-time connection status -->
      <div v-if="activeTab === 'messages'" class="absolute right-4 top-3">
        <span
          :class="[
            'inline-flex items-center px-2 py-1 rounded-full text-xs font-medium',
            isRealtimeConnected ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-600'
          ]"
        >
          <span
            :class="[
              'w-2 h-2 rounded-full mr-1.5',
              isRealtimeConnected ? 'bg-green-500' : 'bg-gray-400'
            ]"
          ></span>
          {{ isRealtimeConnected ? t('communication.messages.status.live') : t('communication.messages.status.offline') }}
        </span>
      </div>
    </div>

    <!-- Tab Content -->
    <div class="flex-1 overflow-hidden">
      <!-- Messages Tab -->
      <div v-if="activeTab === 'messages'" class="flex h-full">
        <!-- Sidebar - Conversations List -->
        <div class="w-80 bg-white border-r border-gray-200 flex flex-col">
          <!-- Header -->
          <div class="px-4 py-5 border-b border-gray-200">
            <div class="flex items-center justify-between">
              <h2 class="text-lg font-medium text-gray-900">{{ t('communication.messages.title') }}</h2>
              <button
                @click="showNewMessageModal = true"
                class="inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-semibold text-white hover:bg-blue-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
              >
                <svg class="-ml-0.5 mr-1.5 h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
                  <path d="M10.75 4.75a.75.75 0 00-1.5 0v4.5h-4.5a.75.75 0 000 1.5h4.5v4.5a.75.75 0 001.5 0v-4.5h4.5a.75.75 0 000-1.5h-4.5v-4.5z" />
                </svg>
                {{ t('communication.conversations.new') }}
              </button>
            </div>
          </div>

          <!-- Search -->
          <div class="px-4 pb-3">
            <div class="relative">
              <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                <svg class="h-4 w-4 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
                </svg>
              </div>
              <input
                v-model="searchQuery"
                type="text"
                :placeholder="t('communication.conversations.search')"
                class="block w-full pl-10 pr-3 py-2 border border-gray-300 rounded-md leading-5 bg-white placeholder-gray-500 focus:outline-none focus:placeholder-gray-400 focus:ring-1 focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
              />
            </div>
          </div>

          <!-- Channels Filter -->
          <div class="px-4 py-3 border-b border-gray-200">
            <div class="flex space-x-1">
              <button
                v-for="channel in communicationCenter?.channels"
            :key="channel.id"
            @click="selectedChannelId = selectedChannelId === channel.id ? null : channel.id"
            :class="[
              'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
              selectedChannelId === channel.id
                ? 'bg-blue-100 text-blue-700'
                : 'text-gray-500 hover:text-gray-700 hover:bg-gray-100'
            ]"
          >
            {{ channel.name }}
            <span v-if="getChannelUnreadCount(channel.id)" class="ml-2 inline-flex items-center justify-center px-2 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800">
              {{ getChannelUnreadCount(channel.id) }}
            </span>
          </button>
        </div>
      </div>

      <!-- Conversations List -->
      <div class="flex-1 overflow-y-auto">
        <div v-if="loading && conversations.length === 0" class="flex justify-center py-8">
          <svg class="animate-spin h-6 w-6 text-blue-600" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
            <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
          </svg>
        </div>

        <div v-else-if="filteredConversations.length === 0" class="px-4 py-8 text-center">
          <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M8 10h.01M12 10h.01M16 10h.01M9 16H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-4l-4 4v-4z" />
          </svg>
          <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('communication.conversations.noConversations') }}</h3>
          <p class="mt-1 text-sm text-gray-500">{{ t('communication.conversations.noConversationsDescription') }}</p>
        </div>

        <div v-else class="divide-y divide-gray-200">
          <div
            v-for="conversation in filteredConversations"
            :key="conversation.id"
            @click="selectConversation(conversation)"
            :class="[
              'px-4 py-4 hover:bg-gray-50 cursor-pointer transition-colors',
              currentConversation?.id === conversation.id ? 'bg-blue-50 border-r-2 border-blue-600' : ''
            ]"
          >
            <div class="flex items-start space-x-3">
              <!-- Avatar -->
              <div class="flex-shrink-0">
                <div class="w-10 h-10 bg-gray-300 rounded-full flex items-center justify-center">
                  <svg class="w-6 h-6 text-gray-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
                  </svg>
                </div>
              </div>

              <!-- Conversation Info -->
              <div class="flex-1 min-w-0">
                <div class="flex items-center justify-between">
                  <p class="text-sm font-medium text-gray-900 truncate">
                    {{ conversation.subject }}
                  </p>
                  <div class="flex items-center space-x-1">
                    <span v-if="conversation.priority === 'URGENT'" class="w-2 h-2 bg-red-500 rounded-full"></span>
                    <span v-else-if="conversation.priority === 'HIGH'" class="w-2 h-2 bg-orange-500 rounded-full"></span>
                    <span class="text-xs text-gray-500">
                      {{ formatRelativeTime(conversation.lastMessageAt) }}
                    </span>
                  </div>
                </div>
                
                <div class="mt-1">
                  <p class="text-sm text-gray-600 truncate">
                    {{ getLastMessagePreview(conversation) }}
                  </p>
                </div>
                
                <div class="mt-2 flex items-center justify-between">
                  <div class="flex items-center space-x-2">
                    <span :class="getStatusBadgeClass(conversation.status)">
                      {{ getStatusLabel(conversation.status) }}
                    </span>
                    
                    <span class="text-xs text-gray-500">
                      {{ t('communication.conversations.meta.messages', { count: conversation.messageCount }) }}
                    </span>
                  </div>
                  
                  <div v-if="getConversationUnreadCount(conversation)" class="flex-shrink-0">
                    <span class="inline-flex items-center justify-center px-2 py-0.5 rounded-full text-xs font-medium bg-blue-600 text-white">
                      {{ getConversationUnreadCount(conversation) }}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content - Messages -->
    <div class="flex-1 flex flex-col">
      <div v-if="!currentConversation" class="flex-1 flex items-center justify-center bg-white">
        <div class="text-center">
          <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M8 10h.01M12 10h.01M16 10h.01M9 16H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-4l-4 4v-4z" />
          </svg>
          <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('communication.conversations.selectConversation') }}</h3>
          <p class="mt-1 text-sm text-gray-500">{{ t('communication.messages.noMessagesDescription') }}</p>
        </div>
      </div>

      <div v-else class="flex-1 flex flex-col bg-white">
        <!-- Conversation Header -->
        <div class="px-6 py-4 border-b border-gray-200">
          <div class="flex items-center justify-between">
            <div>
              <h1 class="text-lg font-medium text-gray-900">{{ currentConversation.subject }}</h1>
              <div class="mt-1 flex items-center space-x-4 text-sm text-gray-500">
                <span>{{ t('communication.conversations.participants.count', { count: getParticipantCount(currentConversation) }) }}</span>
                <span>•</span>
                <span>{{ t('communication.conversations.meta.messages', { count: currentConversation.messageCount }) }}</span>
                <span>•</span>
                <span :class="getStatusBadgeClass(currentConversation.status)">
                  {{ getStatusLabel(currentConversation.status) }}
                </span>
              </div>
            </div>

            <div class="flex items-center space-x-2">
              <button
                v-if="currentConversation.status === 'OPEN'"
                @click="markAsResolved"
                class="inline-flex items-center rounded-md bg-green-600 px-3 py-2 text-sm font-semibold text-white hover:bg-green-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-green-600"
              >
                <svg class="-ml-0.5 mr-1.5 h-4 w-4" viewBox="0 0 20 20" fill="currentColor">
                  <path fill-rule="evenodd" d="M16.704 4.153a.75.75 0 01.143 1.052l-8 10.5a.75.75 0 01-1.127.075l-4.5-4.5a.75.75 0 011.06-1.06l3.894 3.893 7.48-9.817a.75.75 0 011.05-.143z" clip-rule="evenodd" />
                </svg>
                {{ t('communication.conversations.actions.markResolved') }}
              </button>
              
              <button
                @click="showConversationOptions = !showConversationOptions"
                class="rounded-md p-2 text-gray-400 hover:bg-gray-100 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500"
              >
                <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                  <path d="M10 6a2 2 0 110-4 2 2 0 010 4zM10 12a2 2 0 110-4 2 2 0 010 4zM10 18a2 2 0 110-4 2 2 0 010 4z" />
                </svg>
              </button>
            </div>
          </div>
        </div>

        <!-- Messages -->
        <div ref="messagesContainer" class="flex-1 overflow-y-auto px-6 py-4 space-y-4">
          <div
            v-for="message in currentConversation.messages"
            :key="message.id"
            :class="[
              'flex',
              message.senderType === 'TENANT' ? 'justify-end' : 'justify-start'
            ]"
          >
            <div
              :class="[
                'max-w-xs lg:max-w-md px-4 py-2 rounded-lg',
                message.senderType === 'TENANT'
                  ? 'bg-blue-600 text-white'
                  : 'bg-gray-100 text-gray-900'
              ]"
            >
              <div v-if="message.senderType !== 'TENANT'" class="text-xs font-medium text-gray-600 mb-1">
                {{ getSenderName(message.senderId, message.senderType) }}
              </div>
              
              <p class="text-sm">{{ message.content }}</p>
              
              <div class="mt-1 flex items-center justify-between">
                <span :class="[
                  'text-xs',
                  message.senderType === 'TENANT' ? 'text-blue-200' : 'text-gray-500'
                ]">
                  {{ formatTime(message.createdAt) }}
                </span>
                
                <div v-if="message.senderType === 'TENANT'" class="ml-2">
                  <svg v-if="message.status === 'READ'" class="h-3 w-3 text-blue-200" viewBox="0 0 20 20" fill="currentColor">
                    <path fill-rule="evenodd" d="M16.704 4.153a.75.75 0 01.143 1.052l-8 10.5a.75.75 0 01-1.127.075l-4.5-4.5a.75.75 0 011.06-1.06l3.894 3.893 7.48-9.817a.75.75 0 011.05-.143z" clip-rule="evenodd" />
                  </svg>
                  <svg v-else-if="message.status === 'delivered'" class="h-3 w-3 text-blue-300" viewBox="0 0 20 20" fill="currentColor">
                    <path fill-rule="evenodd" d="M16.704 4.153a.75.75 0 01.143 1.052l-8 10.5a.75.75 0 01-1.127.075l-4.5-4.5a.75.75 0 011.06-1.06l3.894 3.893 7.48-9.817a.75.75 0 011.05-.143z" clip-rule="evenodd" />
                  </svg>
                  <svg v-else class="h-3 w-3 text-blue-400" viewBox="0 0 20 20" fill="currentColor">
                    <path d="M10 12a2 2 0 100-4 2 2 0 000 4z" />
                  </svg>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Message Compose -->
        <div class="border-t border-gray-200 px-6 py-4">
          <form @submit.prevent="sendMessage" class="flex space-x-4">
            <div class="flex-1">
              <textarea
                v-model="newMessage"
                rows="2"
                :placeholder="t('communication.messages.placeholder')"
                :disabled="sendingMessage"
                class="block w-full resize-none border-0 py-3 text-gray-900 placeholder:text-gray-400 focus:ring-0 sm:text-sm sm:leading-6"
              ></textarea>
            </div>
            
            <div class="flex flex-col justify-end space-y-2">
              <button
                type="button"
                @click="showAttachmentOptions = !showAttachmentOptions"
                class="rounded-md p-2 text-gray-400 hover:bg-gray-100 hover:text-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500"
              >
                <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                  <path fill-rule="evenodd" d="M15.621 4.379a3 3 0 00-4.242 0l-7 7a3 3 0 004.241 4.243h.001l.497-.5a.75.75 0 011.064 1.057l-.498.501-.002.002a4.5 4.5 0 01-6.364-6.364l7-7a4.5 4.5 0 016.368 6.36l-3.455 3.553A2.625 2.625 0 119.52 9.52l3.45-3.451a.75.75 0 111.061 1.06l-3.45 3.451a1.125 1.125 0 001.587 1.595l3.454-3.553a3 3 0 000-4.242z" clip-rule="evenodd" />
                </svg>
              </button>
              
              <button
                type="submit"
                :disabled="!newMessage.trim() || sendingMessage"
                class="rounded-md bg-blue-600 p-2 text-white hover:bg-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <svg v-if="sendingMessage" class="animate-spin h-5 w-5" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="m15.84 3.13a.5.5 0 0 1 .69-.13l2.83 2.46a.5.5 0 0 1-.13.82l-6.19 3.31a1 1 0 0 1-1.06-.1L9 7.34a.5.5 0 0 1 .1-.8l6.74-3.4z"></path>
                </svg>
                <svg v-else class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                  <path d="M3.105 2.289a.75.75 0 00-.826.95l1.414 4.925A1.5 1.5 0 005.135 9.25h6.115a.75.75 0 010 1.5H5.135a1.5 1.5 0 00-1.442 1.086L2.279 16.761a.75.75 0 00.826.95 28.896 28.896 0 0015.293-7.155.75.75 0 000-1.112A28.896 28.896 0 003.105 2.289z" />
                </svg>
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>

  <!-- Templates Tab -->
  <div v-else-if="activeTab === 'templates'" class="h-full">
    <MessageTemplates @use-template="handleUseTemplate" />
  </div>

  <!-- Announcements Tab -->
  <div v-else-if="activeTab === 'announcements'" class="h-full">
    <AnnouncementsManager />
  </div>
</div>

    <!-- New Message Modal -->
    <NewMessageModal
      :show="showNewMessageModal"
      @close="showNewMessageModal = false"
      @created="handleConversationCreated"
    />
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed, onMounted, onUnmounted, nextTick, h, markRaw, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import { useCustomerExperienceStore } from '@/stores/customerExperience'
import { messagingApi, type MessageTemplate } from '@/services/messagingApi'
import NewMessageModal from './NewMessageModal.vue'
import MessageTemplates from './MessageTemplates.vue'
import AnnouncementsManager from './AnnouncementsManager.vue'
import { useMessagingRealtime } from '../composables/useMessagingRealtime'
import { useUserContext } from '@/composables/useUserContext'
import type { Conversation, ConversationStatus } from '@/types/customerExperience'

const { t } = useI18n()
const customerExperienceStore = useCustomerExperienceStore()
const { primaryRole } = useUserContext()

// Check if user is staff (property manager, admin, agency, etc.)
const isStaffUser = computed(() => {
  // primaryRole is an object with name, slug, category properties
  const roleSlug = primaryRole.value?.slug?.toLowerCase() || ''
  const roleName = primaryRole.value?.name?.toLowerCase() || ''
  const roleCategory = primaryRole.value?.category?.toLowerCase() || ''

  return roleSlug.includes('admin') || roleSlug.includes('manager') || roleSlug.includes('staff') ||
         roleName.includes('admin') || roleName.includes('manager') || roleName.includes('staff') ||
         roleCategory === 'agency' || roleCategory === 'system'
})

// Tab icons as inline SVG components
const MessagesIcon = markRaw({
  render: () => h('svg', { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor' }, [
    h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', 'stroke-width': '2', d: 'M8 10h.01M12 10h.01M16 10h.01M9 16H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-5l-5 5v-5z' })
  ])
})

const TemplatesIcon = markRaw({
  render: () => h('svg', { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor' }, [
    h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', 'stroke-width': '2', d: 'M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z' })
  ])
})

const AnnouncementsIcon = markRaw({
  render: () => h('svg', { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor' }, [
    h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', 'stroke-width': '2', d: 'M11 5.882V19.24a1.76 1.76 0 01-3.417.592l-2.147-6.15M18 13a3 3 0 100-6M5.436 13.683A4.001 4.001 0 017 6h1.832c4.1 0 7.625-1.234 9.168-3v14c-1.543-1.766-5.067-3-9.168-3H7a3.988 3.988 0 01-1.564-.317z' })
  ])
})

// Tabs configuration (computed for i18n reactivity)
const tabs = computed(() => [
  { id: 'messages', name: t('communication.messages.title'), icon: MessagesIcon },
  { id: 'templates', name: t('communication.templates.title'), icon: TemplatesIcon },
  { id: 'announcements', name: t('communication.announcements.title'), icon: AnnouncementsIcon }
])

// Preserve active tab in sessionStorage to survive component remounts
const getInitialTab = (): string => {
  if (typeof window !== 'undefined') {
    return sessionStorage.getItem('communication-active-tab') || 'messages'
  }
  return 'messages'
}

const activeTab = ref(getInitialTab())

// Watch for tab changes and persist to sessionStorage
watch(activeTab, (newTab) => {
  if (typeof window !== 'undefined') {
    sessionStorage.setItem('communication-active-tab', newTab)
  }
})

// Real-time messaging
const {
  isConnected: isRealtimeConnected,
  connect: connectRealtime,
  disconnect: disconnectRealtime,
  sendTypingIndicator,
  markAsRead,
  getTypingUsers,
  onNewMessage,
  onConversationUpdate
} = useMessagingRealtime()

// Total unread count for badge
const totalUnreadCount = ref(0)

// Reactive state
const searchQuery = ref('')
const selectedChannelId = ref<string | null>(null)
const newMessage = ref('')
const sendingMessage = ref(false)
const showNewMessageModal = ref(false)
const showConversationOptions = ref(false)
const showAttachmentOptions = ref(false)
const messagesContainer = ref<HTMLElement>()

// Local conversations state (loaded from real API)
const localConversations = ref<Conversation[]>([])
const localCurrentConversation = ref<Conversation | null>(null)
const localLoading = ref(false)

// Computed properties - use local state for real API data
const communicationCenter = computed(() => customerExperienceStore.communicationCenter)
const conversations = computed(() => localConversations.value)
const currentConversation = computed(() => localCurrentConversation.value)
const loading = computed(() => localLoading.value)

const filteredConversations = computed(() => {
  let filtered = conversations.value

  // Filter by channel
  if (selectedChannelId.value) {
    filtered = filtered.filter(c => c.channelId === selectedChannelId.value)
  }

  // Filter by search query
  if (searchQuery.value.trim()) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(c =>
      matchesSearch(c.subject, query) ||
      c.messages.some(m => matchesSearch(m.content, query))
    )
  }

  return filtered.sort((a, b) => new Date(b.lastMessageAt).getTime() - new Date(a.lastMessageAt).getTime())
})

// Lifecycle
onMounted(async () => {
  await loadConversationsFromAPI()

  // Initialize real-time messaging
  try {
    await connectRealtime()

    // Set up real-time message handler
    onNewMessage.value = (message) => {
      console.log('Real-time: New message received', message)
      // Add message to the appropriate conversation
      const convIndex = localConversations.value.findIndex(c => c.id === message.conversation_id)
      if (convIndex !== -1) {
        const newMsg = {
          id: message.id,
          conversationId: message.conversation_id,
          senderId: message.sender_id,
          senderType: 'TENANT' as const,
          content: message.content,
          messageType: 'TEXT' as const,
          priority: 'NORMAL' as const,
          attachments: [],
          createdAt: message.created_at,
          updatedAt: message.created_at
        }
        localConversations.value[convIndex].messages.push(newMsg)
        localConversations.value[convIndex].lastMessageAt = message.created_at
        localConversations.value[convIndex].messageCount++

        // Update unread count
        if (localCurrentConversation.value?.id !== message.conversation_id) {
          totalUnreadCount.value++
        }

        // Scroll to bottom if viewing this conversation
        if (localCurrentConversation.value?.id === message.conversation_id) {
          nextTick(() => scrollToBottom())
        }
      }
    }

    // Set up conversation update handler
    onConversationUpdate.value = (update) => {
      console.log('Real-time: Conversation update', update)
      // Reload conversations on significant updates
      if (update.type === 'status_changed' || update.type === 'participant_joined') {
        loadConversationsFromAPI()
      }
    }
  } catch (error) {
    console.warn('Failed to initialize real-time messaging:', error)
  }
})

// Cleanup on unmount
onUnmounted(() => {
  disconnectRealtime()
})

// Handle using a template
const handleUseTemplate = (template: MessageTemplate, renderedContent: string) => {
  // Switch to messages tab
  activeTab.value = 'messages'
  // Open new message modal with the template content
  showNewMessageModal.value = true
  // The modal would need to accept initial content, or we could use a store
  console.log('Using template:', template.name, renderedContent)
}

// Methods
const loadConversationsFromAPI = async () => {
  localLoading.value = true
  try {
    console.log('Loading conversations from API...')
    // Staff users see unclaimed support conversations so they can claim and respond to them
    const filters = {
      limit: 50,
      includeUnclaimedSupport: isStaffUser.value
    }
    const response = await messagingApi.listConversations(filters)
    console.log('API response:', response)

    // Convert API conversations to local format
    localConversations.value = response.items.map(apiConv => convertApiConversation(apiConv))
    console.log('Loaded conversations:', localConversations.value)
  } catch (error) {
    console.error('Failed to load conversations from API:', error)
  } finally {
    localLoading.value = false
  }
}

// Convert API conversation format to local Conversation type
const convertApiConversation = (apiConv: any): Conversation => {
  const now = new Date().toISOString()

  // Map participants from API response
  const participants = (apiConv.participants || []).map((p: any) => ({
    id: p.id || p.user_id,
    userId: p.userId || p.user_id,
    displayName: p.userName || p.user_name || p.display_name || 'Participant',
    type: (p.role || p.participant_type || 'member').toUpperCase(),
    isActive: p.left_at === null || p.left_at === undefined
  }))

  // Backend list API doesn't include participants for performance
  // Use participant_count if available, otherwise estimate based on conversation type
  const participantCount = apiConv.participant_count ||
                          apiConv.participantCount ||
                          participants.length ||
                          (apiConv.type === 'direct' ? 2 : 2) // Direct = 2, Group = at least 2

  return {
    id: apiConv.id,
    channelId: 'channel_support',
    subject: apiConv.subject || 'No subject',
    messages: [],
    messageCount: apiConv.messageCount || apiConv.message_count || 0,
    participants: participants,
    participantCount: participantCount, // Store the count for display
    status: (apiConv.status?.toUpperCase() || 'OPEN') as ConversationStatus,
    priority: 'NORMAL',
    isThread: false,
    lastMessageAt: apiConv.lastMessageAt || apiConv.last_message_at || now,
    createdAt: apiConv.createdAt || apiConv.created_at || now,
    updatedAt: apiConv.updatedAt || apiConv.updated_at || now
  }
}

const selectConversation = async (conversation: Conversation) => {
  try {
    // Set as current conversation temporarily while loading
    localCurrentConversation.value = conversation

    // Fetch full conversation details (including participants) and messages in parallel
    const [fullConversation, messagesResponse] = await Promise.all([
      messagingApi.getConversation(conversation.id),
      messagingApi.getMessages(conversation.id)
    ])

    // Update conversation with full details including participants
    const convIndex = localConversations.value.findIndex(c => c.id === conversation.id)
    if (convIndex !== -1) {
      // Update participants from the full conversation response
      const participants = (fullConversation.participants || []).map((p: any) => ({
        id: p.id || p.user_id,
        userId: p.userId || p.user_id,
        displayName: p.userName || p.user_name || p.display_name || 'Participant',
        type: (p.role || p.participant_type || 'member').toUpperCase(),
        isActive: p.left_at === null || p.left_at === undefined
      }))

      // Update messages
      const messages = messagesResponse.items.map((msg: any) => ({
        id: msg.id,
        conversationId: msg.conversationId || msg.conversation_id,
        senderId: msg.senderId || msg.sender_id,
        senderType: (msg.senderName || msg.sender_name || '').includes('Manager') ? 'MANAGER' : 'TENANT',
        content: msg.content,
        messageType: 'TEXT',
        priority: 'NORMAL',
        attachments: msg.attachments || [],
        readAt: msg.readBy?.length > 0 ? new Date().toISOString() : undefined,
        createdAt: msg.createdAt || msg.created_at,
        updatedAt: msg.updatedAt || msg.updated_at
      }))

      // Update the conversation in the list
      localConversations.value[convIndex] = {
        ...localConversations.value[convIndex],
        participants: participants,
        participantCount: participants.length || 2,
        messages: messages
      } as Conversation

      localCurrentConversation.value = localConversations.value[convIndex]
    }

    scrollToBottom()
  } catch (error) {
    console.error('Failed to select conversation:', error)
  }
}

const sendMessage = async () => {
  if (!newMessage.value.trim() || !currentConversation.value || sendingMessage.value) return

  try {
    sendingMessage.value = true

    // Send message via real API
    const sentMessage = await messagingApi.sendMessage(currentConversation.value.id, {
      content: newMessage.value,
      contentType: 'text'
    })

    // Add the message to the current conversation
    const newMsg = {
      id: sentMessage.id,
      conversationId: currentConversation.value.id,
      senderId: sentMessage.senderId || sentMessage.sender_id || 'current-user',
      senderType: 'MANAGER' as const,
      content: sentMessage.content,
      messageType: 'TEXT' as const,
      priority: 'NORMAL' as const,
      attachments: [],
      createdAt: sentMessage.createdAt || sentMessage.created_at || new Date().toISOString(),
      updatedAt: sentMessage.updatedAt || sentMessage.updated_at || new Date().toISOString()
    }

    // Update local state
    if (localCurrentConversation.value) {
      localCurrentConversation.value.messages.push(newMsg)
      localCurrentConversation.value.messageCount++
      localCurrentConversation.value.lastMessageAt = newMsg.createdAt
    }

    newMessage.value = ''
    scrollToBottom()
  } catch (error) {
    console.error('Failed to send message:', error)
  } finally {
    sendingMessage.value = false
  }
}

const markAsResolved = async () => {
  if (!currentConversation.value) return
  
  try {
    // Update conversation status
    currentConversation.value.status = 'RESOLVED'
    // In a real implementation, this would call an API
    console.log('Marking conversation as resolved:', currentConversation.value.id)
  } catch (error) {
    console.error('Failed to mark as resolved:', error)
  }
}

const scrollToBottom = () => {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
    }
  })
}

const onMessageSent = (conversationId: string) => {
  // Refresh conversations list or specific conversation
  if (currentConversation.value?.id === conversationId) {
    customerExperienceStore.fetchConversation(conversationId)
  }
}

const handleConversationCreated = async (conversationId: string) => {
  console.log('Conversation created with ID:', conversationId)
  // Close the modal
  showNewMessageModal.value = false

  // Fetch the new conversation from the API and add to local list
  try {
    const apiConversation = await messagingApi.getConversation(conversationId)
    console.log('Fetched conversation from API:', apiConversation)

    // Convert and add to local conversations
    const newConversation = convertApiConversation(apiConversation)
    console.log('Adding new conversation:', newConversation)

    // Add to the beginning of the list
    localConversations.value.unshift(newConversation)

    // Select the new conversation
    selectConversation(newConversation)
  } catch (error) {
    console.error('Failed to fetch new conversation:', error)
    // Reload conversations from API
    await loadConversationsFromAPI()
  }
}

// Utility methods
const getChannelUnreadCount = (channelId: string) => {
  return conversations.value
    .filter(c => c.channelId === channelId)
    .reduce((total, c) => total + getConversationUnreadCount(c), 0)
}

const getConversationUnreadCount = (conversation: Conversation) => {
  return conversation.messages.filter(m => 
    !m.readAt && m.senderType !== 'TENANT'
  ).length
}

const getLastMessagePreview = (conversation: Conversation) => {
  if (conversation.messages.length === 0) return 'No messages'
  const lastMessage = conversation.messages[conversation.messages.length - 1]
  return lastMessage.content.length > 50 
    ? lastMessage.content.substring(0, 50) + '...'
    : lastMessage.content
}

const getSenderName = (senderId: string, senderType: string) => {
  switch (senderType) {
    case 'MANAGER':
      return 'Property Manager'
    case 'OWNER':
      return 'Owner'
    case 'SYSTEM':
      return 'System'
    default:
      return 'User'
  }
}

// Get participant count - use stored count or array length, with minimum of 2
const getParticipantCount = (conversation: Conversation) => {
  // First try the stored participantCount (from API or calculated)
  if ((conversation as any).participantCount && (conversation as any).participantCount > 0) {
    return (conversation as any).participantCount
  }
  // Fall back to participants array length
  if (conversation.participants && conversation.participants.length > 0) {
    return conversation.participants.length
  }
  // Minimum of 2 for any conversation (creator + at least one recipient)
  return 2
}

const getStatusLabel = (status: ConversationStatus) => {
  const statusKey = status.toLowerCase()
  return t(`communication.conversations.status.${statusKey}`)
}

const getStatusBadgeClass = (status: ConversationStatus) => {
  const baseClasses = 'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium'
  
  const statusClasses: Record<ConversationStatus, string> = {
    OPEN: 'bg-green-100 text-green-800',
    RESOLVED: 'bg-blue-100 text-blue-800',
    CLOSED: 'bg-gray-100 text-gray-800',
    PENDING: 'bg-yellow-100 text-yellow-800',
    ESCALATED: 'bg-red-100 text-red-800'
  }
  
  return `${baseClasses} ${statusClasses[status]}`
}

const formatTime = (dateString: string) => {
  return new Date(dateString).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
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