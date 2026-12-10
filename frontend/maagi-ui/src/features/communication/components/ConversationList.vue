<template>
  <div class="flex flex-col h-full bg-white">
    <!-- Header -->
    <div class="px-4 py-4 border-b border-gray-200">
      <div class="flex items-center justify-between mb-3">
        <h2 class="text-lg font-semibold text-gray-900">{{ $t('communication.conversations.title') }}</h2>
        <button
          @click="$emit('new-conversation')"
          class="inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-medium text-white hover:bg-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
        >
          <PlusIcon class="h-4 w-4 mr-1" />
          {{ $t('communication.conversations.new') }}
        </button>
      </div>

      <!-- Search -->
      <div class="relative">
        <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
        <input
          v-model="searchQuery"
          type="text"
          :placeholder="$t('communication.conversations.search')"
          class="w-full pl-10 pr-4 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
          @input="onSearch"
        />
      </div>
    </div>

    <!-- Filter Tabs -->
    <div class="px-4 py-2 border-b border-gray-200">
      <div class="flex space-x-1">
        <button
          v-for="filter in filterOptions"
          :key="filter.value"
          @click="activeFilter = filter.value"
          :class="[
            'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
            activeFilter === filter.value
              ? 'bg-blue-100 text-blue-700'
              : 'text-gray-500 hover:text-gray-700 hover:bg-gray-100'
          ]"
        >
          {{ filter.label }}
          <span
            v-if="filter.count > 0"
            class="ml-1.5 inline-flex items-center justify-center px-2 py-0.5 rounded-full text-xs font-medium"
            :class="filter.value === 'unread' ? 'bg-red-100 text-red-800' : 'bg-gray-100 text-gray-600'"
          >
            {{ filter.count }}
          </span>
        </button>
      </div>
    </div>

    <!-- Conversations List -->
    <div class="flex-1 overflow-y-auto">
      <!-- Loading State -->
      <div v-if="loading && conversations.length === 0" class="flex justify-center py-8">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="filteredConversations.length === 0" class="px-4 py-12 text-center">
        <ChatBubbleLeftRightIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('communication.conversations.noConversations') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('communication.conversations.noConversationsDescription') }}</p>
        <button
          @click="$emit('new-conversation')"
          class="mt-4 inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-medium text-white hover:bg-blue-500"
        >
          <PlusIcon class="h-4 w-4 mr-1" />
          {{ $t('communication.conversations.new') }}
        </button>
      </div>

      <!-- Conversation Items -->
      <div v-else class="divide-y divide-gray-100">
        <div
          v-for="conversation in filteredConversations"
          :key="conversation.id"
          @click="$emit('select', conversation)"
          :class="[
            'px-4 py-4 hover:bg-gray-50 cursor-pointer transition-colors',
            selectedId === conversation.id ? 'bg-blue-50 border-l-2 border-blue-600' : ''
          ]"
        >
          <div class="flex items-start space-x-3">
            <!-- Avatar -->
            <div class="flex-shrink-0">
              <div
                :class="[
                  'w-10 h-10 rounded-full flex items-center justify-center',
                  getConversationTypeColor(conversation.type)
                ]"
              >
                <component :is="getConversationIcon(conversation.type)" class="h-5 w-5" />
              </div>
            </div>

            <!-- Content -->
            <div class="flex-1 min-w-0">
              <div class="flex items-center justify-between">
                <p class="text-sm font-medium text-gray-900 truncate">
                  {{ conversation.subject }}
                </p>
                <span class="text-xs text-gray-500 whitespace-nowrap ml-2">
                  {{ formatRelativeTime(conversation.lastMessageAt || conversation.createdAt) }}
                </span>
              </div>

              <div class="mt-1 flex items-center space-x-2">
                <span :class="getStatusBadgeClass(conversation.status)">
                  {{ $t(`communication.conversations.status.${conversation.status}`) }}
                </span>
                <span class="text-xs text-gray-500">
                  {{ conversation.participantCount }} {{ $t('communication.conversations.participants.title').toLowerCase() }}
                </span>
              </div>

              <div class="mt-1 flex items-center justify-between">
                <span class="text-xs text-gray-500">
                  {{ conversation.messageCount }} {{ $t('communication.messages.title').toLowerCase() }}
                </span>
                <span
                  v-if="getUnreadCount(conversation.id) > 0"
                  class="inline-flex items-center justify-center px-2 py-0.5 rounded-full text-xs font-medium bg-blue-600 text-white"
                >
                  {{ getUnreadCount(conversation.id) }}
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="totalPages > 1" class="px-4 py-3 border-t border-gray-200 flex items-center justify-between">
      <button
        :disabled="currentPage === 1"
        @click="$emit('page-change', currentPage - 1)"
        class="px-3 py-1 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        {{ $t('communication.common.previous') }}
      </button>
      <span class="text-sm text-gray-500">
        {{ currentPage }} / {{ totalPages }}
      </span>
      <button
        :disabled="currentPage === totalPages"
        @click="$emit('page-change', currentPage + 1)"
        class="px-3 py-1 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        {{ $t('communication.common.next') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { matchesSearch } from '@/utils/searchKey'
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  PlusIcon,
  MagnifyingGlassIcon,
  ChatBubbleLeftRightIcon,
  ChatBubbleLeftIcon,
  UserGroupIcon,
  LifebuoyIcon,
  CogIcon
} from '@heroicons/vue/24/outline'
import type { Conversation, ConversationStatus, ConversationType, UnreadCounts } from '@/services/messagingApi'

const { t } = useI18n()

// Props
const props = defineProps<{
  conversations: Conversation[]
  selectedId?: string
  unreadCounts: UnreadCounts
  loading: boolean
  currentPage: number
  totalPages: number
}>()

// Emits
defineEmits<{
  (e: 'select', conversation: Conversation): void
  (e: 'new-conversation'): void
  (e: 'search', query: string): void
  (e: 'page-change', page: number): void
}>()

// State
const searchQuery = ref('')
const activeFilter = ref<'all' | 'active' | 'archived' | 'unread'>('all')

// Computed
const filterOptions = computed(() => [
  { value: 'all' as const, label: t('communication.conversations.filters.all'), count: props.conversations.length },
  { value: 'active' as const, label: t('communication.conversations.filters.active'), count: props.conversations.filter(c => c.status === 'active').length },
  { value: 'archived' as const, label: t('communication.conversations.filters.archived'), count: props.conversations.filter(c => c.status === 'archived').length },
  { value: 'unread' as const, label: t('communication.conversations.filters.unread'), count: props.unreadCounts.total }
])

const filteredConversations = computed(() => {
  let filtered = props.conversations

  // Apply status filter
  if (activeFilter.value === 'active') {
    filtered = filtered.filter(c => c.status === 'active')
  } else if (activeFilter.value === 'archived') {
    filtered = filtered.filter(c => c.status === 'archived')
  } else if (activeFilter.value === 'unread') {
    filtered = filtered.filter(c => getUnreadCount(c.id) > 0)
  }

  // Apply search filter
  if (searchQuery.value.trim()) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(c =>
      matchesSearch(c.subject, query)
    )
  }

  return filtered
})

// Methods
const emit = defineEmits<{
  (e: 'select', conversation: Conversation): void
  (e: 'new-conversation'): void
  (e: 'search', query: string): void
  (e: 'page-change', page: number): void
}>()

function onSearch() {
  emit('search', searchQuery.value)
}

function getUnreadCount(conversationId: string): number {
  return props.unreadCounts.byConversation[conversationId] || 0
}

function getConversationIcon(type: ConversationType) {
  switch (type) {
    case 'direct': return ChatBubbleLeftIcon
    case 'group': return UserGroupIcon
    case 'support': return LifebuoyIcon
    case 'system': return CogIcon
    default: return ChatBubbleLeftRightIcon
  }
}

function getConversationTypeColor(type: ConversationType): string {
  switch (type) {
    case 'direct': return 'bg-blue-100 text-blue-600'
    case 'group': return 'bg-purple-100 text-purple-600'
    case 'support': return 'bg-orange-100 text-orange-600'
    case 'system': return 'bg-gray-100 text-gray-600'
    default: return 'bg-gray-100 text-gray-600'
  }
}

function getStatusBadgeClass(status: ConversationStatus): string {
  const base = 'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium'
  switch (status) {
    case 'active': return `${base} bg-green-100 text-green-800`
    case 'archived': return `${base} bg-gray-100 text-gray-800`
    case 'closed': return `${base} bg-red-100 text-red-800`
    default: return `${base} bg-gray-100 text-gray-800`
  }
}

function formatRelativeTime(dateString: string): string {
  const now = new Date()
  const date = new Date(dateString)
  const diffInMinutes = Math.floor((now.getTime() - date.getTime()) / (1000 * 60))

  if (diffInMinutes < 1) return t('communication.common.justNow')
  if (diffInMinutes < 60) return t('communication.common.minutesAgo', { count: diffInMinutes })

  const diffInHours = Math.floor(diffInMinutes / 60)
  if (diffInHours < 24) return t('communication.common.hoursAgo', { count: diffInHours })

  const diffInDays = Math.floor(diffInHours / 24)
  if (diffInDays < 7) return t('communication.common.daysAgo', { count: diffInDays })

  return formatTimestamp(date)
}
</script>
