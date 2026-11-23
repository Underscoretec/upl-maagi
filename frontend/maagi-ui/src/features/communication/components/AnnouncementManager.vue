<template>
  <div class="bg-white rounded-lg shadow">
    <!-- Header -->
    <div class="px-6 py-4 border-b border-gray-200">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-lg font-semibold text-gray-900">{{ $t('communication.announcements.title') }}</h2>
          <p class="mt-1 text-sm text-gray-500">{{ $t('communication.description') }}</p>
        </div>
        <button
          @click="showCreateModal = true"
          class="inline-flex items-center rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2"
        >
          <PlusIcon class="h-4 w-4 mr-2" />
          {{ $t('communication.announcements.create') }}
        </button>
      </div>

      <!-- Filter Tabs -->
      <div class="mt-4 flex space-x-1">
        <button
          v-for="tab in statusTabs"
          :key="tab.value"
          @click="activeTab = tab.value"
          :class="[
            'px-4 py-2 text-sm font-medium rounded-md transition-colors',
            activeTab === tab.value
              ? 'bg-blue-100 text-blue-700'
              : 'text-gray-500 hover:text-gray-700 hover:bg-gray-100'
          ]"
        >
          {{ tab.label }}
          <span
            v-if="tab.count > 0"
            class="ml-2 inline-flex items-center justify-center px-2 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-600"
          >
            {{ tab.count }}
          </span>
        </button>
      </div>
    </div>

    <!-- Announcements List -->
    <div class="divide-y divide-gray-200">
      <!-- Loading State -->
      <div v-if="loading" class="flex justify-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
      </div>

      <!-- Empty State -->
      <div v-else-if="filteredAnnouncements.length === 0" class="px-6 py-12 text-center">
        <MegaphoneIcon class="mx-auto h-12 w-12 text-gray-400" />
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ $t('communication.announcements.noAnnouncements') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ $t('communication.announcements.noAnnouncementsDescription') }}</p>
        <button
          @click="showCreateModal = true"
          class="mt-4 inline-flex items-center rounded-md bg-blue-600 px-3 py-2 text-sm font-medium text-white hover:bg-blue-500"
        >
          <PlusIcon class="h-4 w-4 mr-1" />
          {{ $t('communication.announcements.create') }}
        </button>
      </div>

      <!-- Announcement Items -->
      <div
        v-else
        v-for="announcement in filteredAnnouncements"
        :key="announcement.id"
        class="px-6 py-4 hover:bg-gray-50"
      >
        <div class="flex items-start justify-between">
          <div class="flex-1 min-w-0">
            <div class="flex items-center space-x-3">
              <h3 class="text-sm font-medium text-gray-900">{{ announcement.title }}</h3>
              <span :class="getPriorityBadgeClass(announcement.priority)">
                {{ $t(`communication.announcements.priority.${announcement.priority}`) }}
              </span>
              <span :class="getStatusBadgeClass(announcement.status)">
                {{ $t(`communication.announcements.status.${announcement.status}`) }}
              </span>
            </div>

            <p class="mt-1 text-sm text-gray-600 line-clamp-2">{{ announcement.content }}</p>

            <div class="mt-2 flex items-center space-x-4 text-xs text-gray-500">
              <span class="flex items-center">
                <UsersIcon class="h-4 w-4 mr-1" />
                {{ $t(`communication.announcements.targetAudience.${announcement.targetAudience.type}`) }}
              </span>
              <span class="flex items-center">
                <EyeIcon class="h-4 w-4 mr-1" />
                {{ announcement.viewCount }} {{ $t('communication.announcements.analytics.views').toLowerCase() }}
              </span>
              <span v-if="announcement.requiresAcknowledgment" class="flex items-center">
                <CheckCircleIcon class="h-4 w-4 mr-1" />
                {{ announcement.acknowledgmentCount }} {{ $t('communication.announcements.analytics.acknowledgments').toLowerCase() }}
              </span>
              <span v-if="announcement.scheduledFor" class="flex items-center">
                <ClockIcon class="h-4 w-4 mr-1" />
                {{ formatDate(announcement.scheduledFor) }}
              </span>
            </div>

            <!-- Delivery Channels -->
            <div class="mt-2 flex items-center space-x-2">
              <span
                v-for="channel in announcement.deliveryChannels"
                :key="channel"
                class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-600"
              >
                <component :is="getChannelIcon(channel)" class="h-3 w-3 mr-1" />
                {{ $t(`communication.announcements.channels.${formatChannelKey(channel)}`) }}
              </span>
            </div>
          </div>

          <!-- Actions -->
          <div class="ml-4 flex items-center space-x-2">
            <button
              v-if="announcement.status === 'draft'"
              @click="$emit('publish', announcement.id)"
              class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-green-700 bg-green-100 rounded-md hover:bg-green-200"
            >
              {{ $t('communication.announcements.actions.publish') }}
            </button>
            <button
              v-if="announcement.status === 'draft'"
              @click="$emit('schedule', announcement)"
              class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-blue-700 bg-blue-100 rounded-md hover:bg-blue-200"
            >
              {{ $t('communication.announcements.actions.schedule') }}
            </button>
            <button
              v-if="announcement.status === 'scheduled'"
              @click="$emit('cancel', announcement.id)"
              class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-orange-700 bg-orange-100 rounded-md hover:bg-orange-200"
            >
              {{ $t('communication.announcements.actions.cancel') }}
            </button>
            <button
              @click="$emit('view-analytics', announcement.id)"
              class="p-2 text-gray-400 hover:text-gray-500 hover:bg-gray-100 rounded-md"
              :title="$t('communication.announcements.actions.viewAnalytics')"
            >
              <ChartBarIcon class="h-5 w-5" />
            </button>
            <button
              @click="$emit('edit', announcement)"
              :disabled="announcement.status === 'published'"
              class="p-2 text-gray-400 hover:text-gray-500 hover:bg-gray-100 rounded-md disabled:opacity-50 disabled:cursor-not-allowed"
              :title="$t('communication.common.edit')"
            >
              <PencilIcon class="h-5 w-5" />
            </button>
            <button
              @click="$emit('delete', announcement.id)"
              :disabled="announcement.status === 'published'"
              class="p-2 text-red-400 hover:text-red-500 hover:bg-red-50 rounded-md disabled:opacity-50 disabled:cursor-not-allowed"
              :title="$t('communication.common.delete')"
            >
              <TrashIcon class="h-5 w-5" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div
        v-if="showCreateModal || editingAnnouncement"
        class="fixed inset-0 z-50 overflow-y-auto"
      >
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" @click="closeModal"></div>

          <div class="relative transform overflow-hidden rounded-lg bg-white text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl">
            <form @submit.prevent="handleSubmit">
              <div class="bg-white px-6 py-4">
                <h3 class="text-lg font-medium text-gray-900">
                  {{ editingAnnouncement ? $t('communication.announcements.edit') : $t('communication.announcements.create') }}
                </h3>

                <div class="mt-4 space-y-4">
                  <!-- Title -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700">
                      {{ $t('communication.announcements.fields.title') }} *
                    </label>
                    <input
                      v-model="formData.title"
                      type="text"
                      required
                      :placeholder="$t('communication.announcements.fields.titlePlaceholder')"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    />
                  </div>

                  <!-- Content -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700">
                      {{ $t('communication.announcements.fields.content') }} *
                    </label>
                    <textarea
                      v-model="formData.content"
                      rows="4"
                      required
                      :placeholder="$t('communication.announcements.fields.contentPlaceholder')"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    ></textarea>
                  </div>

                  <!-- Priority -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700">
                      {{ $t('communication.announcements.fields.priority') }}
                    </label>
                    <select
                      v-model="formData.priority"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    >
                      <option value="normal">{{ $t('communication.announcements.priority.normal') }}</option>
                      <option value="important">{{ $t('communication.announcements.priority.important') }}</option>
                      <option value="urgent">{{ $t('communication.announcements.priority.urgent') }}</option>
                    </select>
                  </div>

                  <!-- Target Audience -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700">
                      {{ $t('communication.announcements.fields.targetAudience') }}
                    </label>
                    <select
                      v-model="formData.targetAudience.type"
                      class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    >
                      <option value="all">{{ $t('communication.announcements.targetAudience.all') }}</option>
                      <option value="specific_users">{{ $t('communication.announcements.targetAudience.specificUsers') }}</option>
                      <option value="specific_properties">{{ $t('communication.announcements.targetAudience.specificProperties') }}</option>
                      <option value="by_role">{{ $t('communication.announcements.targetAudience.byRole') }}</option>
                    </select>
                  </div>

                  <!-- Delivery Channels -->
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-2">
                      {{ $t('communication.announcements.fields.deliveryChannels') }}
                    </label>
                    <div class="flex flex-wrap gap-2">
                      <label
                        v-for="channel in availableChannels"
                        :key="channel.value"
                        class="inline-flex items-center"
                      >
                        <input
                          type="checkbox"
                          :value="channel.value"
                          v-model="formData.deliveryChannels"
                          class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                        />
                        <span class="ml-2 text-sm text-gray-700">{{ channel.label }}</span>
                      </label>
                    </div>
                  </div>

                  <!-- Requires Acknowledgment -->
                  <div class="flex items-center">
                    <input
                      type="checkbox"
                      v-model="formData.requiresAcknowledgment"
                      class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                    />
                    <label class="ml-2 text-sm text-gray-700">
                      Requires acknowledgment from recipients
                    </label>
                  </div>
                </div>
              </div>

              <div class="bg-gray-50 px-6 py-4 flex justify-end space-x-3">
                <button
                  type="button"
                  @click="closeModal"
                  class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
                >
                  {{ $t('communication.common.cancel') }}
                </button>
                <button
                  type="submit"
                  :disabled="submitting"
                  class="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-500 disabled:opacity-50"
                >
                  {{ submitting ? $t('communication.common.saving') : $t('communication.common.save') }}
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import {
  PlusIcon,
  MegaphoneIcon,
  UsersIcon,
  EyeIcon,
  CheckCircleIcon,
  ClockIcon,
  ChartBarIcon,
  PencilIcon,
  TrashIcon,
  EnvelopeIcon,
  DevicePhoneMobileIcon,
  BellIcon,
  ComputerDesktopIcon
} from '@heroicons/vue/24/outline'
import type {
  Announcement,
  AnnouncementPriority,
  AnnouncementStatus,
  DeliveryChannel,
  CreateAnnouncementRequest,
  TargetAudienceType
} from '@/services/messagingApi'

const { t } = useI18n()

// Props
const props = defineProps<{
  announcements: Announcement[]
  loading: boolean
}>()

// Emits
const emit = defineEmits<{
  (e: 'create', data: CreateAnnouncementRequest): void
  (e: 'update', id: string, data: Partial<CreateAnnouncementRequest>): void
  (e: 'delete', id: string): void
  (e: 'publish', id: string): void
  (e: 'schedule', announcement: Announcement): void
  (e: 'cancel', id: string): void
  (e: 'edit', announcement: Announcement): void
  (e: 'view-analytics', id: string): void
}>()

// State
const activeTab = ref<AnnouncementStatus | 'all'>('all')
const showCreateModal = ref(false)
const editingAnnouncement = ref<Announcement | null>(null)
const submitting = ref(false)

const formData = ref<{
  title: string
  content: string
  priority: AnnouncementPriority
  targetAudience: { type: TargetAudienceType }
  deliveryChannels: DeliveryChannel[]
  requiresAcknowledgment: boolean
}>({
  title: '',
  content: '',
  priority: 'normal',
  targetAudience: { type: 'all' },
  deliveryChannels: ['in_app'],
  requiresAcknowledgment: false
})

// Computed
const statusTabs = computed(() => [
  { value: 'all' as const, label: t('communication.conversations.filters.all'), count: props.announcements.length },
  { value: 'draft' as const, label: t('communication.announcements.status.draft'), count: props.announcements.filter(a => a.status === 'draft').length },
  { value: 'scheduled' as const, label: t('communication.announcements.status.scheduled'), count: props.announcements.filter(a => a.status === 'scheduled').length },
  { value: 'published' as const, label: t('communication.announcements.status.published'), count: props.announcements.filter(a => a.status === 'published').length }
])

const filteredAnnouncements = computed(() => {
  if (activeTab.value === 'all') return props.announcements
  return props.announcements.filter(a => a.status === activeTab.value)
})

const availableChannels = computed(() => [
  { value: 'in_app' as const, label: t('communication.announcements.channels.inApp') },
  { value: 'email' as const, label: t('communication.announcements.channels.email') },
  { value: 'sms' as const, label: t('communication.announcements.channels.sms') },
  { value: 'push' as const, label: t('communication.announcements.channels.push') }
])

// Methods
function closeModal() {
  showCreateModal.value = false
  editingAnnouncement.value = null
  resetForm()
}

function resetForm() {
  formData.value = {
    title: '',
    content: '',
    priority: 'normal',
    targetAudience: { type: 'all' },
    deliveryChannels: ['in_app'],
    requiresAcknowledgment: false
  }
}

async function handleSubmit() {
  submitting.value = true

  try {
    const data: CreateAnnouncementRequest = {
      title: formData.value.title,
      content: formData.value.content,
      priority: formData.value.priority,
      targetAudience: formData.value.targetAudience,
      deliveryChannels: formData.value.deliveryChannels,
      requiresAcknowledgment: formData.value.requiresAcknowledgment
    }

    if (editingAnnouncement.value) {
      emit('update', editingAnnouncement.value.id, data)
    } else {
      emit('create', data)
    }

    closeModal()
  } finally {
    submitting.value = false
  }
}

function getPriorityBadgeClass(priority: AnnouncementPriority): string {
  const base = 'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium'
  switch (priority) {
    case 'urgent': return `${base} bg-red-100 text-red-800`
    case 'important': return `${base} bg-orange-100 text-orange-800`
    default: return `${base} bg-gray-100 text-gray-800`
  }
}

function getStatusBadgeClass(status: AnnouncementStatus): string {
  const base = 'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium'
  switch (status) {
    case 'draft': return `${base} bg-gray-100 text-gray-800`
    case 'scheduled': return `${base} bg-blue-100 text-blue-800`
    case 'published': return `${base} bg-green-100 text-green-800`
    case 'expired': return `${base} bg-yellow-100 text-yellow-800`
    case 'cancelled': return `${base} bg-red-100 text-red-800`
    default: return `${base} bg-gray-100 text-gray-800`
  }
}

function getChannelIcon(channel: DeliveryChannel) {
  switch (channel) {
    case 'email': return EnvelopeIcon
    case 'sms': return DevicePhoneMobileIcon
    case 'push': return BellIcon
    default: return ComputerDesktopIcon
  }
}

function formatChannelKey(channel: DeliveryChannel): string {
  switch (channel) {
    case 'in_app': return 'inApp'
    default: return channel
  }
}

function formatDate(dateString: string): string {
  return formatTimestamp(dateString, { format: { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

// Watch for edit prop
watch(() => props, () => {
  // Handle when parent wants to edit
}, { deep: true })
</script>
