<template>
  <div>
    <!-- Empty State -->
    <div v-if="events.length === 0" class="text-center py-8">
      <UserGroupIcon class="h-10 w-10 text-gray-300 mx-auto mb-3" />
      <p class="text-sm text-gray-500">{{ t('leases.partyHistory.noEvents') }}</p>
    </div>

    <!-- Timeline -->
    <div v-else class="flow-root">
      <ul class="-mb-8">
        <li v-for="(event, index) in events" :key="index">
          <div class="relative pb-8">
            <!-- Connector line -->
            <span
              v-if="index !== events.length - 1"
              class="absolute top-4 left-4 -ml-px h-full w-0.5 bg-gray-200"
            ></span>

            <div class="relative flex space-x-3">
              <!-- Icon -->
              <div>
                <span
                  class="h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-white"
                  :class="eventIconClass(event.type)"
                >
                  <component :is="eventIcon(event.type)" class="h-4 w-4" />
                </span>
              </div>

              <!-- Content -->
              <div class="flex min-w-0 flex-1 justify-between space-x-4 pt-1.5">
                <div>
                  <p class="text-sm font-medium text-gray-900">{{ event.title }}</p>
                  <p v-if="event.description" class="text-xs text-gray-500 mt-0.5">{{ event.description }}</p>
                </div>
                <div class="whitespace-nowrap text-right text-xs text-gray-500">
                  <time :datetime="event.date">{{ formatDate(event.date) }}</time>
                </div>
              </div>
            </div>
          </div>
        </li>
      </ul>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { formatCalendarDate } from '@/utils/date'
import {
  UserGroupIcon,
  UserPlusIcon,
  UserMinusIcon,
  ArrowsRightLeftIcon
} from '@heroicons/vue/24/outline'
import type { Component } from 'vue'

const { t } = useI18n()

export interface PartyEvent {
  type: 'added' | 'removed' | 'role_changed'
  title: string
  description?: string
  date: string
}

defineProps<{
  events: PartyEvent[]
}>()

function eventIcon(type: string): Component {
  switch (type) {
    case 'added': return UserPlusIcon
    case 'removed': return UserMinusIcon
    case 'role_changed': return ArrowsRightLeftIcon
    default: return UserGroupIcon
  }
}

function eventIconClass(type: string): string {
  switch (type) {
    case 'added': return 'bg-green-100 text-green-600'
    case 'removed': return 'bg-red-100 text-red-600'
    case 'role_changed': return 'bg-blue-100 text-blue-600'
    default: return 'bg-gray-100 text-gray-600'
  }
}

function formatDate(dateString: string): string {
  return formatCalendarDate(dateString, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
}
</script>
