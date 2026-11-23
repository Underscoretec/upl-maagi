<template>
  <div class="overflow-x-auto">
    <table class="min-w-full divide-y divide-gray-200">
      <thead class="bg-gray-50">
        <tr>
          <th
            v-for="column in columns"
            :key="column.key"
            @click="column.sortable ? $emit('sort', column.key) : null"
            :class="[
              'px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider',
              column.sortable ? 'cursor-pointer hover:bg-gray-100' : ''
            ]"
          >
            <div class="flex items-center gap-1">
              {{ column.label }}
              <template v-if="column.sortable && sortBy === column.key">
                <ChevronUpIcon v-if="sortDirection === 'asc'" class="h-3 w-3" />
                <ChevronDownIcon v-else class="h-3 w-3" />
              </template>
            </div>
          </th>
          <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
            {{ t('engagements.table.actions') }}
          </th>
        </tr>
      </thead>
      <tbody class="bg-white divide-y divide-gray-200">
        <tr
          v-for="engagement in engagements"
          :key="engagement.id"
          @click="$emit('row-click', engagement)"
          class="hover:bg-gray-50 cursor-pointer"
        >
          <td class="px-6 py-4 whitespace-nowrap">
            <EngagementTypeBadge :type="engagement.engagement_type" />
          </td>
          <td class="px-6 py-4 whitespace-nowrap">
            <div class="text-sm font-medium text-gray-900">
              {{ engagement.property_title || engagement.property_id.slice(-8) }}
            </div>
            <div
              v-if="engagement.property_neighborhood || engagement.property_district || engagement.property_city"
              class="text-sm text-gray-500 truncate max-w-xs"
            >
              {{ [engagement.property_neighborhood, engagement.property_district, engagement.property_city].filter(Boolean).join(', ') }}
            </div>
          </td>
          <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
            {{ engagement.owner_name || engagement.owner_id.slice(-8) }}
          </td>
          <td class="px-6 py-4 whitespace-nowrap">
            <EngagementStatusBadge :status="engagement.status" />
          </td>
          <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
            {{ formatDate(engagement.start_date) }}
          </td>
          <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
            {{ formatCommission(engagement.commission_rate) }}
          </td>
          <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium" @click.stop>
            <div class="relative" ref="menuContainerRefs">
              <button
                @click="toggleMenu(engagement.id)"
                class="p-1 rounded hover:bg-gray-100"
              >
                <EllipsisVerticalIcon class="h-5 w-5 text-gray-400" />
              </button>
            </div>
          </td>
        </tr>
        <tr v-if="engagements.length === 0">
          <td :colspan="columns.length + 1" class="px-6 py-12 text-center text-gray-500">
            {{ t('engagements.table.noData') }}
          </td>
        </tr>
      </tbody>
    </table>

    <!-- Dropdown menu rendered at root level to avoid overflow clipping -->
    <Teleport to="body">
      <div
        v-if="openMenuId && menuPosition"
        class="fixed z-50"
        :style="{ top: menuPosition.top + 'px', left: menuPosition.left + 'px' }"
      >
        <div class="w-48 rounded-md shadow-lg bg-white ring-1 ring-black ring-opacity-5">
          <div class="py-1">
            <!-- View Details -->
            <button
              @click="handleAction('view', openEngagement!)"
              class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 flex items-center gap-2"
            >
              <EyeIcon class="h-4 w-4 text-gray-400" />
              {{ t('engagements.actions.view') }}
            </button>

            <!-- Edit (not closed) -->
            <button
              v-if="openEngagement && openEngagement.status !== 'closed'"
              @click="handleAction('edit', openEngagement)"
              class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 flex items-center gap-2"
            >
              <PencilSquareIcon class="h-4 w-4 text-gray-400" />
              {{ t('engagements.actions.edit') }}
            </button>

            <div class="border-t border-gray-100 my-1"></div>

            <!-- Activate (draft or paused) -->
            <button
              v-if="openEngagement && (openEngagement.status === 'draft' || openEngagement.status === 'paused')"
              @click="handleAction('activate', openEngagement)"
              class="w-full text-left px-4 py-2 text-sm text-green-600 hover:bg-green-50 flex items-center gap-2"
            >
              <PlayIcon class="h-4 w-4" />
              {{ t('engagements.actions.activate') }}
            </button>

            <!-- Pause (active) -->
            <button
              v-if="openEngagement && openEngagement.status === 'active'"
              @click="handleAction('pause', openEngagement)"
              class="w-full text-left px-4 py-2 text-sm text-yellow-600 hover:bg-yellow-50 flex items-center gap-2"
            >
              <PauseIcon class="h-4 w-4" />
              {{ t('engagements.actions.pause') }}
            </button>

            <!-- Close (not already closed) -->
            <button
              v-if="openEngagement && openEngagement.status !== 'closed'"
              @click="handleAction('close', openEngagement)"
              class="w-full text-left px-4 py-2 text-sm text-red-600 hover:bg-red-50 flex items-center gap-2"
            >
              <XCircleIcon class="h-4 w-4" />
              {{ t('engagements.actions.close') }}
            </button>

            <div class="border-t border-gray-100 my-1"></div>

            <!-- View Property -->
            <button
              @click="handleAction('viewProperty', openEngagement!)"
              class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 flex items-center gap-2"
            >
              <BuildingOfficeIcon class="h-4 w-4 text-gray-400" />
              {{ t('engagements.actions.viewProperty') }}
            </button>

            <!-- View Owner -->
            <button
              @click="handleAction('viewOwner', openEngagement!)"
              class="w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100 flex items-center gap-2"
            >
              <UserIcon class="h-4 w-4 text-gray-400" />
              {{ t('engagements.actions.viewOwner') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Backdrop to close menu on click outside -->
      <div
        v-if="openMenuId"
        class="fixed inset-0 z-40"
        @click="openMenuId = null"
      ></div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  EllipsisVerticalIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  EyeIcon,
  PencilSquareIcon,
  PlayIcon,
  PauseIcon,
  XCircleIcon,
  BuildingOfficeIcon,
  UserIcon
} from '@heroicons/vue/24/outline'
import EngagementStatusBadge from './EngagementStatusBadge.vue'
import EngagementTypeBadge from './EngagementTypeBadge.vue'
import { useEngagement } from '../composables/useEngagement'
import type { Engagement } from '@/types/engagement'

const props = defineProps<{
  engagements: Engagement[]
  sortBy?: string
  sortDirection?: 'asc' | 'desc'
}>()

const emit = defineEmits<{
  'row-click': [engagement: Engagement]
  'sort': [field: string]
  'action': [action: string, engagement: Engagement]
}>()

const { t } = useI18n()
const { formatDate, formatCommission } = useEngagement()

const openMenuId = ref<string | null>(null)
const menuPosition = ref<{ top: number; left: number } | null>(null)

const openEngagement = computed(() => {
  if (!openMenuId.value) return null
  return props.engagements.find(e => e.id === openMenuId.value) || null
})

const columns = [
  { key: 'engagement_type', label: t('engagements.table.type'), sortable: true },
  { key: 'property_title', label: t('engagements.table.property'), sortable: false },
  { key: 'owner_name', label: t('engagements.table.owner'), sortable: false },
  { key: 'status', label: t('engagements.table.status'), sortable: true },
  { key: 'start_date', label: t('engagements.table.startDate'), sortable: true },
  { key: 'commission_rate', label: t('engagements.table.commission'), sortable: true }
]

function toggleMenu(id: string) {
  if (openMenuId.value === id) {
    openMenuId.value = null
    menuPosition.value = null
    return
  }

  // Find the button that was clicked and position the menu relative to it
  const button = document.querySelector(`[data-engagement-id="${id}"]`) as HTMLElement
    || (event?.target as HTMLElement)?.closest('button')

  if (button) {
    const rect = button.getBoundingClientRect()
    const menuHeight = 320 // approximate max height of the dropdown
    const menuWidth = 192 // w-48
    const spaceBelow = window.innerHeight - rect.bottom
    const top = spaceBelow < menuHeight
      ? Math.max(8, rect.top - menuHeight - 4) // flip above if not enough room below
      : rect.bottom + 4
    const left = Math.max(8, rect.right - menuWidth)
    menuPosition.value = { top, left }
  }

  openMenuId.value = id
}

function handleAction(action: string, engagement: Engagement) {
  openMenuId.value = null
  menuPosition.value = null
  emit('action', action, engagement)
}
</script>
