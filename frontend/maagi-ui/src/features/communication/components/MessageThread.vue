<template>
  <div class="flex flex-col h-full bg-white">
    <!-- Header -->
    <div class="px-6 py-4 border-b border-gray-200">
      <div class="flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <!-- Back button (mobile) -->
          <button
            @click="$emit('back')"
            class="lg:hidden p-2 -ml-2 text-gray-500 hover:text-gray-700 hover:bg-gray-100 rounded-md"
          >
            <ArrowLeftIcon class="h-5 w-5" />
          </button>

          <div>
            <h1 class="text-lg font-medium text-gray-900">{{ conversation.subject }}</h1>
            <div class="mt-1 flex items-center space-x-3 text-sm text-gray-500">
              <span>{{ conversation.participantCount }} {{ $t('communication.conversations.participants.title').toLowerCase() }}</span>
              <span class="text-gray-300">|</span>
              <span>{{ conversation.messageCount }} {{ $t('communication.messages.title').toLowerCase() }}</span>
              <span class="text-gray-300">|</span>
              <span :class="getStatusBadgeClass(conversation.status)">
                {{ $t(`communication.conversations.status.${conversation.status}`) }}
              </span>
            </div>
          </div>
        </div>

        <!-- Actions -->
        <div class="flex items-center space-x-2">
          <button
            v-if="conversation.status === 'active'"
            @click="$emit('archive')"
            class="inline-flex items-center px-3 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
          >
            <ArchiveBoxIcon class="h-4 w-4 mr-1" />
            {{ $t('communication.conversations.actions.archive') }}
          </button>

          <button
            @click="showOptions = !showOptions"
            class="p-2 text-gray-400 hover:text-gray-500 hover:bg-gray-100 rounded-md"
          >
            <EllipsisVerticalIcon class="h-5 w-5" />
          </button>
        </div>
      </div>

      <!-- Participants -->
      <div class="mt-3 flex items-center space-x-2">
        <div class="flex -space-x-2">
          <div
            v-for="participant in conversation.participants.slice(0, 5)"
            :key="participant.id"
            class="w-8 h-8 rounded-full bg-gray-300 border-2 border-white flex items-center justify-center text-xs font-medium text-gray-600"
            :title="participant.userName"
          >
            {{ getInitials(participant.userName) }}
          </div>
          <div
            v-if="conversation.participants.length > 5"
            class="w-8 h-8 rounded-full bg-gray-200 border-2 border-white flex items-center justify-center text-xs font-medium text-gray-600"
          >
            +{{ conversation.participants.length - 5 }}
          </div>
        </div>
        <span class="text-sm text-gray-500">
          {{ conversation.participants.map(p => p.userName).slice(0, 3).join(', ') }}
          <span v-if="conversation.participants.length > 3">
            +{{ conversation.participants.length - 3 }} {{ $t('communication.common.showMore').toLowerCase() }}
          </span>
        </span>
      </div>
    </div>

    <!-- Messages -->
    <div ref="messagesContainer" class="flex-1 overflow-y-auto px-6 py-4 space-y-4">
      <!-- Loading State -->
      <div v-if="loading" class="flex justify-center py-8">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="messages.length === 0" class="flex flex-col items-center justify-center h-full text-center">
        <ChatBubbleLeftRightIcon class="h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('communication.messages.noMessages') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('communication.messages.noMessagesDescription') }}</p>
      </div>

      <!-- Messages List -->
      <template v-else>
        <div
          v-for="(message, index) in messages"
          :key="message.id"
          :class="[
            'flex',
            isCurrentUser(message.senderId) ? 'justify-end' : 'justify-start'
          ]"
        >
          <!-- Date Separator -->
          <div
            v-if="shouldShowDateSeparator(index)"
            class="w-full flex items-center justify-center my-4"
          >
            <div class="px-3 py-1 bg-gray-100 rounded-full text-xs text-gray-500">
              {{ formatDateSeparator(message.createdAt) }}
            </div>
          </div>

          <!-- Message Bubble -->
          <div
            :class="[
              'max-w-md lg:max-w-lg',
              isCurrentUser(message.senderId) ? 'order-2' : ''
            ]"
          >
            <!-- Sender name (for others) -->
            <div
              v-if="!isCurrentUser(message.senderId) && shouldShowSenderName(index)"
              class="text-xs font-medium text-gray-600 mb-1 ml-1"
            >
              {{ message.senderName }}
            </div>

            <div
              :class="[
                'px-4 py-2 rounded-2xl',
                isCurrentUser(message.senderId)
                  ? 'bg-blue-600 text-white rounded-br-md'
                  : 'bg-gray-100 text-gray-900 rounded-bl-md'
              ]"
            >
              <!-- System Message -->
              <div v-if="message.isSystemMessage" class="flex items-center space-x-2">
                <InformationCircleIcon class="h-4 w-4 flex-shrink-0" />
                <p class="text-sm italic">{{ message.content }}</p>
              </div>

              <!-- Regular Message -->
              <template v-else>
                <p class="text-sm whitespace-pre-wrap">{{ message.content }}</p>

                <!-- Attachments -->
                <div v-if="message.attachments.length > 0" class="mt-2 space-y-1">
                  <a
                    v-for="attachment in message.attachments"
                    :key="attachment.id"
                    :href="attachment.url"
                    target="_blank"
                    class="flex items-center space-x-2 text-xs hover:underline"
                    :class="isCurrentUser(message.senderId) ? 'text-blue-200' : 'text-blue-600'"
                  >
                    <PaperClipIcon class="h-3 w-3" />
                    <span>{{ attachment.filename }}</span>
                    <span class="text-gray-400">({{ formatFileSize(attachment.size) }})</span>
                  </a>
                </div>
              </template>
            </div>

            <!-- Message Meta -->
            <div
              :class="[
                'mt-1 flex items-center space-x-2 text-xs',
                isCurrentUser(message.senderId) ? 'justify-end' : ''
              ]"
            >
              <span class="text-gray-500">{{ formatTime(message.createdAt) }}</span>
              <span v-if="message.isEdited" class="text-gray-400 italic">
                ({{ $t('communication.messages.edited') }})
              </span>

              <!-- Read Status (for own messages) -->
              <template v-if="isCurrentUser(message.senderId)">
                <CheckIcon v-if="message.readBy.length === 0" class="h-3 w-3 text-gray-400" />
                <CheckIcon v-else class="h-3 w-3 text-blue-500" />
              </template>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Compose Area -->
    <div class="border-t border-gray-200 px-6 py-4">
      <form @submit.prevent="handleSend" class="flex items-end space-x-4">
        <div class="flex-1">
          <textarea
            ref="messageInput"
            v-model="newMessage"
            rows="2"
            :placeholder="$t('communication.messages.placeholder')"
            :disabled="sending"
            class="w-full resize-none border border-gray-300 rounded-lg px-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent disabled:bg-gray-50 disabled:text-gray-500"
            @keydown.enter.exact.prevent="handleSend"
            @keydown.shift.enter.exact="() => {}"
          ></textarea>
        </div>

        <div class="flex flex-col space-y-2">
          <button
            type="button"
            @click="$emit('attach')"
            class="p-2 text-gray-400 hover:text-gray-500 hover:bg-gray-100 rounded-md"
          >
            <PaperClipIcon class="h-5 w-5" />
          </button>

          <button
            type="submit"
            :disabled="!canSend"
            class="p-2 bg-blue-600 text-white rounded-md hover:bg-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <PaperAirplaneIcon v-if="!sending" class="h-5 w-5" />
            <div v-else class="animate-spin rounded-full h-5 w-5 border-b-2 border-white"></div>
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  ArrowLeftIcon,
  ArchiveBoxIcon,
  EllipsisVerticalIcon,
  ChatBubbleLeftRightIcon,
  InformationCircleIcon,
  PaperClipIcon,
  PaperAirplaneIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'
import type { Conversation, Message, ConversationStatus } from '@/services/messagingApi'

const { t } = useI18n()

// Props
const props = defineProps<{
  conversation: Conversation
  messages: Message[]
  currentUserId: string
  loading: boolean
  sending: boolean
}>()

// Emits
const emit = defineEmits<{
  (e: 'back'): void
  (e: 'archive'): void
  (e: 'send', content: string): void
  (e: 'attach'): void
}>()

// Refs
const messagesContainer = ref<HTMLElement>()
const messageInput = ref<HTMLTextAreaElement>()

// State
const newMessage = ref('')
const showOptions = ref(false)

// Computed
const canSend = computed(() => newMessage.value.trim().length > 0 && !props.sending)

// Watch for new messages and scroll to bottom
watch(() => props.messages.length, () => {
  nextTick(() => {
    scrollToBottom()
  })
})

// Methods
function scrollToBottom() {
  if (messagesContainer.value) {
    messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
  }
}

function handleSend() {
  if (!canSend.value) return

  emit('send', newMessage.value.trim())
  newMessage.value = ''

  nextTick(() => {
    messageInput.value?.focus()
  })
}

function isCurrentUser(senderId: string): boolean {
  return senderId === props.currentUserId
}

function shouldShowDateSeparator(index: number): boolean {
  if (index === 0) return true

  const current = new Date(props.messages[index].createdAt)
  const previous = new Date(props.messages[index - 1].createdAt)

  return current.toDateString() !== previous.toDateString()
}

function shouldShowSenderName(index: number): boolean {
  if (index === 0) return true

  const current = props.messages[index]
  const previous = props.messages[index - 1]

  return current.senderId !== previous.senderId
}

function getInitials(name: string): string {
  return name
    .split(' ')
    .map(n => n[0])
    .join('')
    .toUpperCase()
    .slice(0, 2)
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

function formatTime(dateString: string): string {
  return new Date(dateString).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}

function formatDateSeparator(dateString: string): string {
  const date = new Date(dateString)
  const today = new Date()
  const yesterday = new Date(today)
  yesterday.setDate(yesterday.getDate() - 1)

  if (date.toDateString() === today.toDateString()) {
    return t('communication.messages.today')
  } else if (date.toDateString() === yesterday.toDateString()) {
    return t('communication.messages.yesterday')
  } else {
    return formatTimestamp(date, { format: { weekday: 'long', month: 'short', day: 'numeric' } })
  }
}

function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}
</script>
