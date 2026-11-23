<template>
  <div class="h-full flex flex-col bg-white">
    <!-- Header -->
    <div class="px-6 py-4 border-b border-gray-200">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-lg font-medium text-gray-900">{{ t('communication.announcements.title') }}</h2>
          <p class="text-sm text-gray-500">{{ t('communication.announcements.subtitle') }}</p>
        </div>
        <button
          @click="showCreateModal = true"
          class="inline-flex items-center px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-md hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
        >
          <svg class="-ml-1 mr-2 h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5.882V19.24a1.76 1.76 0 01-3.417.592l-2.147-6.15M18 13a3 3 0 100-6M5.436 13.683A4.001 4.001 0 017 6h1.832c4.1 0 7.625-1.234 9.168-3v14c-1.543-1.766-5.067-3-9.168-3H7a3.988 3.988 0 01-1.564-.317z" />
          </svg>
          {{ t('communication.announcements.new') }}
        </button>
      </div>

      <!-- Filters -->
      <div class="mt-4 flex items-center space-x-4">
        <div class="flex space-x-2">
          <button
            v-for="status in statusFilters"
            :key="status.value"
            @click="selectedStatus = status.value"
            :class="[
              'px-3 py-1.5 text-sm font-medium rounded-md transition-colors',
              selectedStatus === status.value
                ? 'bg-blue-100 text-blue-700'
                : 'text-gray-500 hover:text-gray-700 hover:bg-gray-100'
            ]"
          >
            {{ status.label }}
            <span v-if="getStatusCount(status.value)" class="ml-1 text-xs">
              ({{ getStatusCount(status.value) }})
            </span>
          </button>
        </div>
        <select
          v-model="selectedPriority"
          class="rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
        >
          <option value="">{{ t('communication.announcements.priority.all') }}</option>
          <option value="normal">{{ t('communication.announcements.priority.normal') }}</option>
          <option value="important">{{ t('communication.announcements.priority.important') }}</option>
          <option value="urgent">{{ t('communication.announcements.priority.urgent') }}</option>
        </select>
      </div>
    </div>

    <!-- Announcements List -->
    <div class="flex-1 overflow-auto p-6">
      <div v-if="loading" class="flex items-center justify-center h-full">
        <svg class="animate-spin h-8 w-8 text-blue-600" fill="none" viewBox="0 0 24 24">
          <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
          <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
        </svg>
      </div>

      <div v-else-if="filteredAnnouncements.length === 0" class="text-center py-12">
        <svg class="mx-auto h-12 w-12 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5.882V19.24a1.76 1.76 0 01-3.417.592l-2.147-6.15M18 13a3 3 0 100-6M5.436 13.683A4.001 4.001 0 017 6h1.832c4.1 0 7.625-1.234 9.168-3v14c-1.543-1.766-5.067-3-9.168-3H7a3.988 3.988 0 01-1.564-.317z" />
        </svg>
        <h3 class="mt-2 text-sm font-medium text-gray-900">{{ t('communication.announcements.noAnnouncements') }}</h3>
        <p class="mt-1 text-sm text-gray-500">{{ t('communication.announcements.noAnnouncementsDescription') }}</p>
      </div>

      <div v-else class="space-y-4">
        <div
          v-for="announcement in filteredAnnouncements"
          :key="announcement.id"
          class="bg-white border border-gray-200 rounded-lg shadow-sm hover:shadow-md transition-shadow"
        >
          <div class="p-4">
            <div class="flex items-start justify-between">
              <div class="flex-1">
                <div class="flex items-center space-x-2">
                  <span :class="getPriorityBadgeClass(announcement.priority)">
                    {{ formatPriority(announcement.priority) }}
                  </span>
                  <span :class="getStatusBadgeClass(announcement.status)">
                    {{ formatStatus(announcement.status) }}
                  </span>
                </div>
                <h3 class="mt-2 text-lg font-medium text-gray-900">{{ announcement.title }}</h3>
                <p class="mt-1 text-sm text-gray-600 line-clamp-2">{{ announcement.content }}</p>
              </div>
            </div>

            <div class="mt-4 flex items-center justify-between text-sm text-gray-500">
              <div class="flex items-center space-x-4">
                <span class="flex items-center">
                  <svg class="mr-1 h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                  </svg>
                  {{ announcement.viewCount }} {{ t('communication.announcements.analytics.views') }}
                </span>
                <span v-if="announcement.requiresAcknowledgment" class="flex items-center">
                  <svg class="mr-1 h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                  {{ announcement.acknowledgmentCount }} {{ t('communication.announcements.analytics.acknowledged') }}
                </span>
                <!-- Show scheduled time prominently for scheduled announcements -->
                <span v-if="announcement.status === 'scheduled' && announcement.scheduledFor" class="flex items-center text-blue-600 font-medium">
                  <svg class="mr-1 h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                  {{ t('communication.announcements.analytics.publishesAt') }} {{ formatDate(announcement.scheduledFor) }}
                </span>
                <!-- Show created date for non-scheduled announcements -->
                <span v-else class="flex items-center">
                  <svg class="mr-1 h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                  </svg>
                  {{ formatDate(announcement.createdAt) }}
                </span>
              </div>

              <div class="flex items-center space-x-2">
                <span class="text-xs text-gray-400">
                  {{ t('communication.announcements.analytics.channels') }} {{ formatChannels(announcement.deliveryChannels) }}
                </span>
              </div>
            </div>
          </div>

          <div class="px-4 py-3 bg-gray-50 border-t border-gray-100 flex justify-between">
            <div class="flex space-x-2">
              <button
                v-if="announcement.status === 'draft'"
                @click="publishAnnouncement(announcement)"
                class="text-sm text-green-600 hover:text-green-800 font-medium"
              >
                {{ t('communication.announcements.actions.publish') }}
              </button>
              <button
                v-if="announcement.status === 'draft'"
                @click="scheduleAnnouncement(announcement)"
                class="text-sm text-blue-600 hover:text-blue-800"
              >
                {{ t('communication.announcements.actions.schedule') }}
              </button>
              <button
                v-if="announcement.status === 'scheduled'"
                @click="cancelAnnouncement(announcement)"
                class="text-sm text-red-600 hover:text-red-800"
              >
                {{ t('communication.announcements.actions.cancel') }}
              </button>
            </div>
            <div class="flex space-x-3">
              <button
                @click="viewAnalytics(announcement)"
                class="text-sm text-gray-600 hover:text-gray-800"
              >
                {{ t('communication.announcements.actions.viewAnalytics') }}
              </button>
              <button
                v-if="announcement.status === 'draft'"
                @click="editAnnouncement(announcement)"
                class="text-sm text-gray-600 hover:text-gray-800"
              >
                {{ t('communication.announcements.actions.edit') }}
              </button>
              <button
                v-if="announcement.status === 'draft'"
                @click="deleteAnnouncement(announcement)"
                class="text-sm text-red-600 hover:text-red-800"
              >
                {{ t('communication.announcements.actions.delete') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showCreateModal || showEditModal" class="fixed inset-0 z-50 overflow-y-auto">
        <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:p-0">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75" @click="closeModals"></div>

          <div class="relative bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:max-w-2xl sm:w-full">
            <form @submit.prevent="saveAnnouncement">
              <div class="bg-white px-6 pt-5 pb-4">
                <h3 class="text-lg font-medium text-gray-900 mb-4">
                  {{ showEditModal ? t('communication.announcements.edit') : t('communication.announcements.create') }}
                </h3>

                <div class="space-y-4">
                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.announcements.fields.title') }}</label>
                    <input
                      v-model="announcementForm.title"
                      type="text"
                      required
                      :placeholder="t('communication.announcements.fields.titlePlaceholder')"
                      class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    />
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.announcements.fields.content') }}</label>
                    <textarea
                      v-model="announcementForm.content"
                      rows="6"
                      required
                      :placeholder="t('communication.announcements.fields.contentPlaceholder')"
                      class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                    ></textarea>
                  </div>

                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.announcements.fields.priority') }}</label>
                      <select
                        v-model="announcementForm.priority"
                        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                      >
                        <option value="normal">{{ t('communication.announcements.priority.normal') }}</option>
                        <option value="important">{{ t('communication.announcements.priority.important') }}</option>
                        <option value="urgent">{{ t('communication.announcements.priority.urgent') }}</option>
                      </select>
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.announcements.fields.targetAudience') }}</label>
                      <select
                        v-model="announcementForm.targetAudienceType"
                        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                      >
                        <option value="all">{{ t('communication.announcements.targetAudience.all') }}</option>
                        <option value="all_renters">{{ t('communication.announcements.targetAudience.allRenters') }}</option>
                        <option value="all_owners">{{ t('communication.announcements.targetAudience.allOwners') }}</option>
                        <option value="specific_properties">{{ t('communication.announcements.targetAudience.specificProperties') }}</option>
                        <option value="custom">{{ t('communication.announcements.targetAudience.specificUsers') }}</option>
                      </select>
                    </div>
                  </div>

                  <!-- Specific Properties Selection -->
                  <div v-if="announcementForm.targetAudienceType === 'specific_properties'" class="space-y-2">
                    <div class="flex items-center justify-between">
                      <label class="block text-sm font-medium text-gray-700">{{ t('communication.announcements.targetAudience.selectProperties') }}</label>
                      <span v-if="announcementForm.selectedPropertyIds.length > 0" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                        {{ announcementForm.selectedPropertyIds.length }} {{ t('communication.common.selected') }}
                      </span>
                    </div>
                    <div class="text-sm text-gray-500 mb-2">
                      {{ t('communication.announcements.targetAudience.selectPropertiesDesc') }}
                    </div>
                    <div v-if="loadingProperties" class="flex items-center justify-center py-4 text-sm text-gray-500">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-blue-600" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      {{ t('communication.common.loading') }}
                    </div>
                    <div v-else class="max-h-48 overflow-y-auto border border-gray-300 rounded-md p-2 space-y-1">
                      <label
                        v-for="property in availableProperties"
                        :key="property.id"
                        :class="[
                          'flex items-center p-2 rounded cursor-pointer transition-colors border',
                          announcementForm.selectedPropertyIds.includes(property.id)
                            ? 'bg-blue-50 border-blue-300 ring-1 ring-blue-200'
                            : 'hover:bg-gray-50 border-transparent'
                        ]"
                      >
                        <input
                          type="checkbox"
                          :value="property.id"
                          v-model="announcementForm.selectedPropertyIds"
                          class="h-5 w-5 text-blue-600 focus:ring-blue-500 border-gray-300 rounded"
                        />
                        <span class="ml-3 text-sm" :class="announcementForm.selectedPropertyIds.includes(property.id) ? 'text-blue-900 font-medium' : 'text-gray-700'">
                          {{ property.title }}
                          <span v-if="property.address" class="text-gray-400"> - {{ property.address }}</span>
                        </span>
                        <svg v-if="announcementForm.selectedPropertyIds.includes(property.id)" class="ml-auto h-5 w-5 text-blue-600" fill="currentColor" viewBox="0 0 20 20">
                          <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                        </svg>
                      </label>
                      <p v-if="availableProperties.length === 0" class="text-sm text-gray-500 p-2 text-center">
                        {{ t('communication.announcements.targetAudience.noPropertiesAvailable') }}
                      </p>
                    </div>
                  </div>

                  <!-- Specific Users Selection -->
                  <div v-if="announcementForm.targetAudienceType === 'custom'" class="space-y-2">
                    <div class="flex items-center justify-between">
                      <label class="block text-sm font-medium text-gray-700">{{ t('communication.announcements.targetAudience.selectUsers') }}</label>
                      <span v-if="announcementForm.selectedUserIds.length > 0" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800">
                        {{ announcementForm.selectedUserIds.length }} {{ t('communication.common.selected') }}
                      </span>
                    </div>
                    <div class="text-sm text-gray-500 mb-2">
                      {{ t('communication.announcements.targetAudience.selectUsersDesc') }}
                    </div>
                    <div v-if="loadingUsers" class="flex items-center justify-center py-4 text-sm text-gray-500">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-blue-600" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      {{ t('communication.common.loading') }}
                    </div>
                    <div v-else class="max-h-48 overflow-y-auto border border-gray-300 rounded-md p-2 space-y-1">
                      <label
                        v-for="user in availableUsers"
                        :key="user.id"
                        :class="[
                          'flex items-center p-2 rounded cursor-pointer transition-colors border',
                          announcementForm.selectedUserIds.includes(user.id)
                            ? 'bg-blue-50 border-blue-300 ring-1 ring-blue-200'
                            : 'hover:bg-gray-50 border-transparent'
                        ]"
                      >
                        <input
                          type="checkbox"
                          :value="user.id"
                          v-model="announcementForm.selectedUserIds"
                          class="h-5 w-5 text-blue-600 focus:ring-blue-500 border-gray-300 rounded"
                        />
                        <span class="ml-3 text-sm" :class="announcementForm.selectedUserIds.includes(user.id) ? 'text-blue-900 font-medium' : 'text-gray-700'">
                          {{ user.firstName }} {{ user.lastName }}
                          <span class="text-gray-400"> ({{ user.email }})</span>
                        </span>
                        <svg v-if="announcementForm.selectedUserIds.includes(user.id)" class="ml-auto h-5 w-5 text-blue-600" fill="currentColor" viewBox="0 0 20 20">
                          <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
                        </svg>
                      </label>
                      <p v-if="availableUsers.length === 0" class="text-sm text-gray-500 p-2 text-center">
                        {{ t('communication.announcements.targetAudience.noUsersAvailable') }}
                      </p>
                    </div>
                  </div>

                  <div>
                    <label class="block text-sm font-medium text-gray-700 mb-2">{{ t('communication.announcements.fields.deliveryChannels') }}</label>
                    <div class="flex flex-wrap gap-2">
                      <label
                        :class="[
                          'inline-flex items-center px-4 py-2 rounded-lg cursor-pointer transition-all border-2',
                          announcementForm.deliveryChannels.includes('in_app')
                            ? 'bg-blue-50 border-blue-500 text-blue-700 ring-2 ring-blue-200'
                            : 'bg-white border-gray-200 text-gray-700 hover:border-gray-300 hover:bg-gray-50'
                        ]"
                      >
                        <input
                          type="checkbox"
                          v-model="announcementForm.deliveryChannels"
                          value="in_app"
                          class="sr-only"
                        />
                        <svg v-if="announcementForm.deliveryChannels.includes('in_app')" class="h-5 w-5 mr-2 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                        </svg>
                        <svg v-else class="h-5 w-5 mr-2 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
                        </svg>
                        <span class="text-sm font-medium">{{ t('communication.announcements.channels.inApp') }}</span>
                      </label>
                      <label
                        :class="[
                          'inline-flex items-center px-4 py-2 rounded-lg cursor-pointer transition-all border-2',
                          announcementForm.deliveryChannels.includes('email')
                            ? 'bg-blue-50 border-blue-500 text-blue-700 ring-2 ring-blue-200'
                            : 'bg-white border-gray-200 text-gray-700 hover:border-gray-300 hover:bg-gray-50'
                        ]"
                      >
                        <input
                          type="checkbox"
                          v-model="announcementForm.deliveryChannels"
                          value="email"
                          class="sr-only"
                        />
                        <svg v-if="announcementForm.deliveryChannels.includes('email')" class="h-5 w-5 mr-2 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                        </svg>
                        <svg v-else class="h-5 w-5 mr-2 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
                        </svg>
                        <span class="text-sm font-medium">{{ t('communication.announcements.channels.email') }}</span>
                      </label>
                      <label
                        :class="[
                          'inline-flex items-center px-4 py-2 rounded-lg cursor-pointer transition-all border-2',
                          announcementForm.deliveryChannels.includes('sms')
                            ? 'bg-blue-50 border-blue-500 text-blue-700 ring-2 ring-blue-200'
                            : 'bg-white border-gray-200 text-gray-700 hover:border-gray-300 hover:bg-gray-50'
                        ]"
                      >
                        <input
                          type="checkbox"
                          v-model="announcementForm.deliveryChannels"
                          value="sms"
                          class="sr-only"
                        />
                        <svg v-if="announcementForm.deliveryChannels.includes('sms')" class="h-5 w-5 mr-2 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                        </svg>
                        <svg v-else class="h-5 w-5 mr-2 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 18h.01M8 21h8a2 2 0 002-2V5a2 2 0 00-2-2H8a2 2 0 00-2 2v14a2 2 0 002 2z" />
                        </svg>
                        <span class="text-sm font-medium">{{ t('communication.announcements.channels.sms') }}</span>
                      </label>
                      <label
                        :class="[
                          'inline-flex items-center px-4 py-2 rounded-lg cursor-pointer transition-all border-2',
                          announcementForm.deliveryChannels.includes('push')
                            ? 'bg-blue-50 border-blue-500 text-blue-700 ring-2 ring-blue-200'
                            : 'bg-white border-gray-200 text-gray-700 hover:border-gray-300 hover:bg-gray-50'
                        ]"
                      >
                        <input
                          type="checkbox"
                          v-model="announcementForm.deliveryChannels"
                          value="push"
                          class="sr-only"
                        />
                        <svg v-if="announcementForm.deliveryChannels.includes('push')" class="h-5 w-5 mr-2 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                        </svg>
                        <svg v-else class="h-5 w-5 mr-2 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9" />
                        </svg>
                        <span class="text-sm font-medium">{{ t('communication.announcements.channels.push') }}</span>
                      </label>
                    </div>
                  </div>

                  <div class="flex items-center">
                    <input
                      v-model="announcementForm.requiresAcknowledgment"
                      type="checkbox"
                      class="h-4 w-4 text-blue-600 focus:ring-blue-500 border-gray-300 rounded"
                    />
                    <label class="ml-2 block text-sm text-gray-700">{{ t('communication.announcements.fields.requiresAcknowledgment') }}</label>
                  </div>

                  <div class="grid grid-cols-2 gap-4">
                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.announcements.fields.scheduledFor') }}</label>
                      <input
                        v-model="announcementForm.scheduledFor"
                        type="datetime-local"
                        :min="minScheduleDate"
                        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                      />
                      <p class="mt-1 text-xs text-gray-500">{{ t('communication.announcements.schedule.hint') }}</p>
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.announcements.fields.expiresAt') }}</label>
                      <input
                        v-model="announcementForm.expiresAt"
                        type="datetime-local"
                        class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                      />
                    </div>
                  </div>
                </div>
              </div>

              <div class="bg-gray-50 px-6 py-3 flex justify-between">
                <button
                  type="button"
                  @click="closeModals"
                  class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
                >
                  {{ t('communication.common.cancel') }}
                </button>
                <div class="flex space-x-3">
                  <button
                    type="submit"
                    :disabled="saving"
                    class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50"
                  >
                    {{ saving ? t('communication.common.saving') : t('communication.announcements.actions.saveAsDraft') }}
                  </button>
                  <button
                    type="button"
                    :disabled="saving || !announcementForm.scheduledFor"
                    @click="saveAndSchedule"
                    class="px-4 py-2 text-sm font-medium text-white bg-blue-600 border border-transparent rounded-md hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
                    :title="!announcementForm.scheduledFor ? t('communication.announcements.schedule.selectTime', { title: '' }) : ''"
                  >
                    {{ saving ? t('communication.common.saving') : t('communication.announcements.actions.schedule') }}
                  </button>
                  <button
                    type="button"
                    :disabled="saving"
                    @click="saveAndPublish"
                    class="px-4 py-2 text-sm font-medium text-white bg-green-600 border border-transparent rounded-md hover:bg-green-700 disabled:opacity-50"
                  >
                    {{ saving ? t('communication.common.saving') : t('communication.announcements.actions.publish') }}
                  </button>
                </div>
              </div>
            </form>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Analytics Modal -->
    <Teleport to="body">
      <div v-if="showAnalyticsModal && selectedAnnouncement" class="fixed inset-0 z-50 overflow-y-auto">
        <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:p-0">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75" @click="showAnalyticsModal = false"></div>

          <div class="relative bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:max-w-lg sm:w-full">
            <div class="bg-white px-6 pt-5 pb-4">
              <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('communication.announcements.analytics.title') }}: {{ selectedAnnouncement.title }}</h3>

              <div v-if="loadingAnalytics" class="text-center py-8">
                <svg class="animate-spin h-8 w-8 text-blue-600 mx-auto" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
              </div>

              <div v-else-if="analytics" class="space-y-4">
                <div class="grid grid-cols-2 gap-4">
                  <div class="bg-blue-50 rounded-lg p-4 text-center">
                    <p class="text-3xl font-bold text-blue-600">{{ analytics.totalRecipients || selectedAnnouncement.viewCount }}</p>
                    <p class="text-sm text-gray-500">{{ t('communication.announcements.analytics.totalRecipients') }}</p>
                  </div>
                  <div class="bg-green-50 rounded-lg p-4 text-center">
                    <p class="text-3xl font-bold text-green-600">{{ analytics.acknowledgmentCount || selectedAnnouncement.acknowledgmentCount }}</p>
                    <p class="text-sm text-gray-500">{{ t('communication.announcements.analytics.acknowledgments') }}</p>
                  </div>
                </div>

                <div v-if="selectedAnnouncement.requiresAcknowledgment" class="mt-4">
                  <p class="text-sm text-gray-500">
                    {{ t('communication.announcements.analytics.acknowledgmentRate') }}:
                    <span class="font-medium text-gray-900">
                      {{ calculateAckRate() }}%
                    </span>
                  </p>
                  <div class="mt-2 h-2 bg-gray-200 rounded-full">
                    <div
                      class="h-2 bg-green-500 rounded-full"
                      :style="{ width: calculateAckRate() + '%' }"
                    ></div>
                  </div>
                </div>
              </div>
            </div>

            <div class="bg-gray-50 px-6 py-3 flex justify-end">
              <button
                @click="showAnalyticsModal = false"
                class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
              >
                {{ t('communication.common.close') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Schedule Modal -->
    <Teleport to="body">
      <div v-if="showScheduleModal && selectedAnnouncement" class="fixed inset-0 z-50 overflow-y-auto">
        <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:p-0">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75" @click="showScheduleModal = false"></div>

          <div class="relative bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:max-w-md sm:w-full">
            <form @submit.prevent="confirmSchedule">
              <div class="bg-white px-6 pt-5 pb-4">
                <h3 class="text-lg font-medium text-gray-900 mb-4">{{ t('communication.announcements.schedule.title') }}</h3>
                <p class="text-sm text-gray-500 mb-4">{{ t('communication.announcements.schedule.selectTime', { title: selectedAnnouncement.title }) }}</p>

                <div>
                  <label class="block text-sm font-medium text-gray-700 mb-1">{{ t('communication.announcements.fields.scheduledFor') }}</label>
                  <input
                    v-model="scheduleDateTime"
                    type="datetime-local"
                    required
                    class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500 sm:text-sm"
                  />
                </div>
              </div>

              <div class="bg-gray-50 px-6 py-3 flex justify-end space-x-3">
                <button
                  type="button"
                  @click="showScheduleModal = false"
                  class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
                >
                  {{ t('communication.common.cancel') }}
                </button>
                <button
                  type="submit"
                  :disabled="saving"
                  class="px-4 py-2 text-sm font-medium text-white bg-blue-600 border border-transparent rounded-md hover:bg-blue-700 disabled:opacity-50"
                >
                  {{ saving ? t('communication.announcements.schedule.scheduling') : t('communication.announcements.actions.schedule') }}
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Confirmation Modal -->
    <Teleport to="body">
      <div v-if="showConfirmModal" class="fixed inset-0 z-50 overflow-y-auto">
        <div class="flex items-center justify-center min-h-screen px-4 pt-4 pb-20 text-center sm:p-0">
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75" @click="handleCancelConfirm"></div>

          <div class="relative bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:max-w-md sm:w-full">
            <div class="bg-white px-6 pt-5 pb-4">
              <div class="flex items-start">
                <div :class="[
                  'mx-auto flex-shrink-0 flex items-center justify-center h-12 w-12 rounded-full sm:mx-0 sm:h-10 sm:w-10',
                  confirmModalDestructive ? 'bg-red-100' : 'bg-blue-100'
                ]">
                  <svg
                    v-if="confirmModalDestructive"
                    class="h-6 w-6 text-red-600"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                  </svg>
                  <svg
                    v-else
                    class="h-6 w-6 text-blue-600"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                  >
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.228 9c.549-1.165 2.03-2 3.772-2 2.21 0 4 1.343 4 3 0 1.4-1.278 2.575-3.006 2.907-.542.104-.994.54-.994 1.093m0 3h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </div>
                <div class="mt-0 ml-4 text-left">
                  <h3 class="text-lg font-medium text-gray-900">{{ confirmModalTitle }}</h3>
                  <div class="mt-2">
                    <p class="text-sm text-gray-500">{{ confirmModalMessage }}</p>
                  </div>
                </div>
              </div>
            </div>
            <div class="bg-gray-50 px-6 py-3 flex justify-end space-x-3">
              <button
                type="button"
                @click="handleCancelConfirm"
                class="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              >
                {{ t('communication.common.cancel') }}
              </button>
              <button
                type="button"
                @click="handleConfirm"
                :class="[
                  'px-4 py-2 text-sm font-medium text-white border border-transparent rounded-md focus:outline-none focus:ring-2 focus:ring-offset-2',
                  confirmModalDestructive
                    ? 'bg-red-600 hover:bg-red-700 focus:ring-red-500'
                    : 'bg-blue-600 hover:bg-blue-700 focus:ring-blue-500'
                ]"
              >
                {{ t('communication.common.confirm') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatTimestamp } from '@/utils/date'
import { messagingApi, type Announcement, type AnnouncementPriority, type AnnouncementStatus, type AnnouncementAnalytics } from '@/services/messagingApi'
import { propertyApi } from '@/services/propertyApi'
import { userManagementApi } from '@/services/userManagementApi'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()

// State
const announcements = ref<Announcement[]>([])
const loading = ref(false)
const saving = ref(false)
const loadingAnalytics = ref(false)
const selectedStatus = ref<AnnouncementStatus | ''>('')
const selectedPriority = ref<AnnouncementPriority | ''>('')
const selectedAnnouncement = ref<Announcement | null>(null)
const analytics = ref<AnnouncementAnalytics | null>(null)
const scheduleDateTime = ref('')

// Properties and Users for selection
const availableProperties = ref<Array<{ id: string; title: string; address?: string }>>([])
const availableUsers = ref<Array<{ id: string; email: string; firstName: string; lastName: string }>>([])
const loadingProperties = ref(false)
const loadingUsers = ref(false)

// Modals
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showAnalyticsModal = ref(false)
const showScheduleModal = ref(false)

// Confirmation modal state
const showConfirmModal = ref(false)
const confirmModalTitle = ref('')
const confirmModalMessage = ref('')
const confirmModalAction = ref<(() => Promise<void>) | null>(null)
const confirmModalDestructive = ref(false)

// Form
const announcementForm = ref({
  title: '',
  content: '',
  priority: 'normal' as AnnouncementPriority,
  targetAudienceType: 'all',
  selectedPropertyIds: [] as string[],
  selectedUserIds: [] as string[],
  deliveryChannels: ['in_app'] as string[],
  requiresAcknowledgment: false,
  scheduledFor: '',
  expiresAt: ''
})

// Computed: Minimum date for scheduling (5 minutes from now)
const minScheduleDate = computed(() => {
  const now = new Date()
  now.setMinutes(now.getMinutes() + 5)
  return now.toISOString().slice(0, 16)
})

// Status filters (computed for i18n reactivity)
const statusFilters = computed(() => [
  { value: '', label: t('communication.announcements.status.all') },
  { value: 'draft', label: t('communication.announcements.status.draft') },
  { value: 'scheduled', label: t('communication.announcements.status.scheduled') },
  { value: 'published', label: t('communication.announcements.status.published') },
  { value: 'expired', label: t('communication.announcements.status.expired') }
])

// Computed
const filteredAnnouncements = computed(() => {
  let result = announcements.value

  if (selectedStatus.value) {
    result = result.filter(a => a.status === selectedStatus.value)
  }

  if (selectedPriority.value) {
    result = result.filter(a => a.priority === selectedPriority.value)
  }

  return result.sort((a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime())
})

// Methods
const loadAnnouncements = async () => {
  loading.value = true
  try {
    const response = await messagingApi.listAnnouncements({ limit: 100 })
    announcements.value = response.items
  } catch (error) {
    console.error('Failed to load announcements:', error)
  } finally {
    loading.value = false
  }
}

const loadProperties = async () => {
  loadingProperties.value = true
  try {
    const response = await propertyApi.getProperties({ limit: 100 })
    // API returns { properties: [...] }
    const properties = response.properties || response.items || []
    availableProperties.value = properties.map((p: any) => ({
      id: p.id,
      title: p.title || p.name || 'Unnamed Property',
      address: p.address?.street || p.address?.formatted || ''
    }))
  } catch (error) {
    console.error('Failed to load properties:', error)
  } finally {
    loadingProperties.value = false
  }
}

const loadUsers = async () => {
  loadingUsers.value = true
  try {
    const response = await userManagementApi.getUsers({}, {}, 1, 100)
    availableUsers.value = (response.users || response.items || []).map((u: any) => ({
      id: u.id,
      email: u.email,
      firstName: u.first_name || u.firstName || '',
      lastName: u.last_name || u.lastName || ''
    }))
  } catch (error) {
    console.error('Failed to load users:', error)
  } finally {
    loadingUsers.value = false
  }
}

const getStatusCount = (status: string): number => {
  if (!status) return announcements.value.length
  return announcements.value.filter(a => a.status === status).length
}

const showConfirmation = (
  title: string,
  message: string,
  action: () => Promise<void>,
  destructive = false
) => {
  confirmModalTitle.value = title
  confirmModalMessage.value = message
  confirmModalAction.value = action
  confirmModalDestructive.value = destructive
  showConfirmModal.value = true
}

const handleConfirm = async () => {
  if (confirmModalAction.value) {
    await confirmModalAction.value()
  }
  showConfirmModal.value = false
  confirmModalAction.value = null
}

const handleCancelConfirm = () => {
  showConfirmModal.value = false
  confirmModalAction.value = null
}

const publishAnnouncement = async (announcement: Announcement) => {
  showConfirmation(
    t('communication.announcements.confirmations.publishTitle'),
    t('communication.announcements.confirmations.publish'),
    async () => {
      try {
        const published = await messagingApi.publishAnnouncement(announcement.id)
        // Immediately update local state for faster UI feedback
        const index = announcements.value.findIndex(a => a.id === announcement.id)
        if (index !== -1) {
          announcements.value[index] = {
            ...announcements.value[index],
            status: 'published',
            publishedAt: published.publishedAt || new Date().toISOString()
          }
        }
        toast.success(t('communication.announcements.success.published'))
        // Also reload from server to ensure consistency
        await loadAnnouncements()
      } catch (error: any) {
        console.error('Failed to publish announcement:', error)
        toast.error(error.message || t('communication.announcements.errors.publishFailed'), 'Error')
      }
    }
  )
}

const scheduleAnnouncement = (announcement: Announcement) => {
  selectedAnnouncement.value = announcement
  scheduleDateTime.value = ''
  showScheduleModal.value = true
}

const confirmSchedule = async () => {
  if (!selectedAnnouncement.value || !scheduleDateTime.value) return

  saving.value = true
  try {
    await messagingApi.scheduleAnnouncement(
      selectedAnnouncement.value.id,
      new Date(scheduleDateTime.value).toISOString()
    )
    await loadAnnouncements()
    showScheduleModal.value = false
    toast.success(t('communication.announcements.success.scheduled'))
  } catch (error: any) {
    console.error('Failed to schedule announcement:', error)
    toast.error(error.message || t('communication.announcements.errors.scheduleFailed'), 'Error')
  } finally {
    saving.value = false
  }
}

const cancelAnnouncement = async (announcement: Announcement) => {
  showConfirmation(
    t('communication.announcements.confirmations.cancelTitle'),
    t('communication.announcements.confirmations.cancel'),
    async () => {
      try {
        await messagingApi.cancelAnnouncement(announcement.id)
        await loadAnnouncements()
        toast.success(t('communication.announcements.success.cancelled'))
      } catch (error: any) {
        console.error('Failed to cancel announcement:', error)
        toast.error(error.message || t('communication.announcements.errors.cancelFailed'), 'Error')
      }
    },
    true
  )
}

const editAnnouncement = (announcement: Announcement) => {
  selectedAnnouncement.value = announcement
  announcementForm.value = {
    title: announcement.title,
    content: announcement.content,
    priority: announcement.priority,
    targetAudienceType: announcement.targetAudience?.type || 'all',
    selectedPropertyIds: announcement.targetAudience?.propertyIds || [],
    selectedUserIds: announcement.targetAudience?.userIds || [],
    deliveryChannels: announcement.deliveryChannels || ['in_app'],
    requiresAcknowledgment: announcement.requiresAcknowledgment,
    scheduledFor: announcement.scheduledFor ? new Date(announcement.scheduledFor).toISOString().slice(0, 16) : '',
    expiresAt: announcement.expiresAt ? new Date(announcement.expiresAt).toISOString().slice(0, 16) : ''
  }
  // Load properties/users if needed for the target audience type
  if (announcement.targetAudience?.type === 'specific_properties') {
    loadProperties()
  } else if (announcement.targetAudience?.type === 'custom') {
    loadUsers()
  }
  showEditModal.value = true
}

const deleteAnnouncement = async (announcement: Announcement) => {
  showConfirmation(
    t('communication.announcements.confirmations.deleteTitle'),
    t('communication.announcements.confirmations.delete'),
    async () => {
      try {
        await messagingApi.deleteAnnouncement(announcement.id)
        await loadAnnouncements()
        toast.success(t('communication.announcements.success.deleted'))
      } catch (error: any) {
        console.error('Failed to delete announcement:', error)
        toast.error(error.message || t('communication.announcements.errors.deleteFailed'), 'Error')
      }
    },
    true
  )
}

const viewAnalytics = async (announcement: Announcement) => {
  selectedAnnouncement.value = announcement
  showAnalyticsModal.value = true
  loadingAnalytics.value = true

  try {
    analytics.value = await messagingApi.getAnnouncementAnalytics(announcement.id)
  } catch (error) {
    console.error('Failed to load analytics:', error)
    analytics.value = null
  } finally {
    loadingAnalytics.value = false
  }
}

const saveAnnouncement = async () => {
  saving.value = true
  try {
    // Get property IDs if specific properties is selected
    const propertyIds = announcementForm.value.targetAudienceType === 'specific_properties' && announcementForm.value.selectedPropertyIds.length > 0
      ? announcementForm.value.selectedPropertyIds
      : undefined

    // Get user IDs if custom targeting is selected
    const userIds = announcementForm.value.targetAudienceType === 'custom' && announcementForm.value.selectedUserIds.length > 0
      ? announcementForm.value.selectedUserIds
      : undefined

    // Use snake_case for API request to match backend expectations
    const data = {
      title: announcementForm.value.title,
      content: announcementForm.value.content,
      priority: announcementForm.value.priority,
      target_audience: {
        type: announcementForm.value.targetAudienceType as 'all' | 'all_renters' | 'all_owners' | 'specific_properties' | 'custom',
        property_ids: propertyIds,
        user_ids: userIds
      },
      delivery_channels: announcementForm.value.deliveryChannels as any[],
      requires_acknowledgment: announcementForm.value.requiresAcknowledgment,
      expires_at: announcementForm.value.expiresAt ? new Date(announcementForm.value.expiresAt).toISOString() : undefined
    }

    if (showEditModal.value && selectedAnnouncement.value) {
      await messagingApi.updateAnnouncement(selectedAnnouncement.value.id, data)
      toast.success(t('communication.announcements.success.updated'))
    } else {
      await messagingApi.createAnnouncement(data)
      toast.success(t('communication.announcements.success.created'))
    }

    await loadAnnouncements()
    closeModals()
  } catch (error: any) {
    console.error('Failed to save announcement:', error)
    toast.error(error.message || t('communication.announcements.errors.createFailed'), 'Error')
  } finally {
    saving.value = false
  }
}

const saveAndPublish = async () => {
  saving.value = true
  try {
    // Get property IDs if specific properties is selected
    const propertyIds = announcementForm.value.targetAudienceType === 'specific_properties' && announcementForm.value.selectedPropertyIds.length > 0
      ? announcementForm.value.selectedPropertyIds
      : undefined

    // Get user IDs if custom targeting is selected
    const userIds = announcementForm.value.targetAudienceType === 'custom' && announcementForm.value.selectedUserIds.length > 0
      ? announcementForm.value.selectedUserIds
      : undefined

    // Use snake_case for API request to match backend expectations
    const data = {
      title: announcementForm.value.title,
      content: announcementForm.value.content,
      priority: announcementForm.value.priority,
      target_audience: {
        type: announcementForm.value.targetAudienceType as 'all' | 'all_renters' | 'all_owners' | 'specific_properties' | 'custom',
        property_ids: propertyIds,
        user_ids: userIds
      },
      delivery_channels: announcementForm.value.deliveryChannels as any[],
      requires_acknowledgment: announcementForm.value.requiresAcknowledgment,
      expires_at: announcementForm.value.expiresAt ? new Date(announcementForm.value.expiresAt).toISOString() : undefined
    }

    // Create the announcement first
    const created = await messagingApi.createAnnouncement(data)

    // Immediately publish it to trigger email delivery
    await messagingApi.publishAnnouncement(created.id)

    toast.success(t('communication.announcements.success.published'))
    await loadAnnouncements()
    closeModals()
  } catch (error: any) {
    console.error('Failed to save and publish announcement:', error)
    toast.error(error.message || t('communication.announcements.errors.publishFailed'), 'Error')
  } finally {
    saving.value = false
  }
}

const saveAndSchedule = async () => {
  if (!announcementForm.value.scheduledFor) {
    toast.error(t('communication.announcements.schedule.selectTime', { title: announcementForm.value.title }), 'Error')
    return
  }

  saving.value = true
  try {
    // Get property IDs if specific properties is selected
    const propertyIds = announcementForm.value.targetAudienceType === 'specific_properties' && announcementForm.value.selectedPropertyIds.length > 0
      ? announcementForm.value.selectedPropertyIds
      : undefined

    // Get user IDs if custom targeting is selected
    const userIds = announcementForm.value.targetAudienceType === 'custom' && announcementForm.value.selectedUserIds.length > 0
      ? announcementForm.value.selectedUserIds
      : undefined

    // Use snake_case for API request to match backend expectations
    const data = {
      title: announcementForm.value.title,
      content: announcementForm.value.content,
      priority: announcementForm.value.priority,
      target_audience: {
        type: announcementForm.value.targetAudienceType as 'all' | 'all_renters' | 'all_owners' | 'specific_properties' | 'custom',
        property_ids: propertyIds,
        user_ids: userIds
      },
      delivery_channels: announcementForm.value.deliveryChannels as any[],
      requires_acknowledgment: announcementForm.value.requiresAcknowledgment,
      expires_at: announcementForm.value.expiresAt ? new Date(announcementForm.value.expiresAt).toISOString() : undefined
    }

    // Create the announcement first
    const created = await messagingApi.createAnnouncement(data)

    // Schedule it for the selected time
    await messagingApi.scheduleAnnouncement(
      created.id,
      new Date(announcementForm.value.scheduledFor).toISOString()
    )

    toast.success(t('communication.announcements.success.scheduled'))
    await loadAnnouncements()
    closeModals()
  } catch (error: any) {
    console.error('Failed to save and schedule announcement:', error)
    toast.error(error.message || t('communication.announcements.errors.scheduleFailed'), 'Error')
  } finally {
    saving.value = false
  }
}

const closeModals = () => {
  showCreateModal.value = false
  showEditModal.value = false
  selectedAnnouncement.value = null
  announcementForm.value = {
    title: '',
    content: '',
    priority: 'normal',
    targetAudienceType: 'all',
    selectedPropertyIds: [],
    selectedUserIds: [],
    deliveryChannels: ['in_app'],
    requiresAcknowledgment: false,
    scheduledFor: '',
    expiresAt: ''
  }
}

const calculateAckRate = (): number => {
  if (!selectedAnnouncement.value) return 0
  const total = selectedAnnouncement.value.viewCount || 1
  const acked = selectedAnnouncement.value.acknowledgmentCount || 0
  return Math.round((acked / total) * 100)
}

const formatDate = (dateString: string): string => {
  return formatTimestamp(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' } })
}

const formatChannels = (channels: string[] | undefined): string => {
  if (!channels || channels.length === 0) return t('communication.announcements.channels.inApp')
  return channels.map(channel => {
    const channelMap: Record<string, string> = {
      'in_app': t('communication.announcements.channels.inApp'),
      'email': t('communication.announcements.channels.email'),
      'sms': t('communication.announcements.channels.sms'),
      'push': t('communication.announcements.channels.push')
    }
    return channelMap[channel] || channel
  }).join(', ')
}

const formatPriority = (priority: string): string => {
  const priorityMap: Record<string, string> = {
    'normal': t('communication.announcements.priority.normal'),
    'important': t('communication.announcements.priority.important'),
    'urgent': t('communication.announcements.priority.urgent')
  }
  return priorityMap[priority] || priority
}

const formatStatus = (status: string): string => {
  const statusMap: Record<string, string> = {
    'draft': t('communication.announcements.status.draft'),
    'scheduled': t('communication.announcements.status.scheduled'),
    'published': t('communication.announcements.status.published'),
    'expired': t('communication.announcements.status.expired'),
    'cancelled': t('communication.announcements.status.cancelled')
  }
  return statusMap[status] || status
}

const getPriorityBadgeClass = (priority: string): string => {
  const classes: Record<string, string> = {
    normal: 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800',
    important: 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-yellow-100 text-yellow-800',
    urgent: 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800'
  }
  return classes[priority] || classes.normal
}

const getStatusBadgeClass = (status: string): string => {
  const classes: Record<string, string> = {
    draft: 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800',
    scheduled: 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800',
    published: 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800',
    expired: 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-500',
    cancelled: 'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800'
  }
  return classes[status] || classes.draft
}

// Watch for target audience type changes to load required data
watch(() => announcementForm.value.targetAudienceType, (newType) => {
  if (newType === 'specific_properties' && availableProperties.value.length === 0) {
    loadProperties()
  } else if (newType === 'custom' && availableUsers.value.length === 0) {
    loadUsers()
  }
})

// Load announcements on mount
onMounted(() => {
  loadAnnouncements()
})
</script>

<style scoped>
.line-clamp-2 {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
</style>
