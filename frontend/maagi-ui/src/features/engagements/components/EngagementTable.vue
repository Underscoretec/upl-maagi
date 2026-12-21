<template>
  <div>
    <table class="min-w-full divide-y divide-gray-200">
      <thead class="bg-gray-50">
        <tr>
          <th
            v-for="column in columns"
            :key="column.key"
            @click="column.sortable ? $emit('sort', column.key) : null"
            :class="[
              'px-3 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider',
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
          <th class="px-3 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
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
          <td class="px-3 py-3 whitespace-nowrap">
            <EngagementTypeBadge :type="engagement.engagement_type" />
          </td>
          <td class="px-3 py-3 whitespace-nowrap text-sm font-mono text-gray-700">
            {{ engagement.reference || '-' }}
          </td>
          <td class="px-3 py-3 whitespace-nowrap">
            <div class="text-sm font-medium text-gray-900 truncate max-w-[14rem]" :title="engagement.property_title || ''">
              {{ engagement.property_title || engagement.property_id.slice(-8) }}
            </div>
            <div
              v-if="engagement.property_neighborhood || engagement.property_district || engagement.property_city"
              class="text-sm text-gray-500 truncate max-w-[14rem]"
              :title="[engagement.property_neighborhood, engagement.property_district, engagement.property_city].filter(Boolean).join(', ')"
            >
              {{ [engagement.property_neighborhood, engagement.property_district, engagement.property_city].filter(Boolean).join(', ') }}
            </div>
          </td>
          <td class="px-3 py-3 text-sm text-gray-500 truncate max-w-[10rem]" :title="engagement.owner_name || ''">
            {{ titledName(engagement.owner_name, engagement.owner_salutation, t) || engagement.owner_id.slice(-8) }}
          </td>
          <td class="px-3 py-3 whitespace-nowrap">
            <EngagementStatusBadge :status="engagement.status" />
          </td>
          <td class="px-3 py-3 whitespace-nowrap text-sm text-gray-500">
            {{ formatDate(engagement.start_date) }}
          </td>
          <td class="px-3 py-3 text-sm text-gray-500 max-w-[15rem]">
            {{ commissionSummary(engagement) }}
          </td>
          <td class="px-2 py-3 whitespace-nowrap text-right" @click.stop>
            <RowActionsMenu
              :label="menuLabel(engagement)"
              :items="actionsFor(engagement)"
              @select="key => emit('action', key, engagement)"
            />
          </td>
        </tr>
        <tr v-if="engagements.length === 0">
          <td :colspan="columns.length + 1" class="px-3 py-12 text-center text-gray-500">
            {{ t('engagements.table.noData') }}
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { ChevronUpIcon, ChevronDownIcon } from '@heroicons/vue/24/outline'
import RowActionsMenu from './RowActionsMenu.vue'
import { useEngagementRowActions } from '../composables/useEngagementRowActions'
import EngagementStatusBadge from './EngagementStatusBadge.vue'
import EngagementTypeBadge from './EngagementTypeBadge.vue'
import { useEngagement } from '../composables/useEngagement'
import type { Engagement } from '@/types/engagement'

defineProps<{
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
const { formatDate, commissionSummary } = useEngagement()
const { actionsFor, menuLabel } = useEngagementRowActions({ withNavigation: true })

const columns = [
  { key: 'engagement_type', label: t('engagements.table.type'), sortable: true },
  { key: 'reference', label: t('engagements.table.reference'), sortable: false },
  { key: 'property_title', label: t('engagements.table.property'), sortable: false },
  { key: 'owner_name', label: t('engagements.table.owner'), sortable: false },
  { key: 'status', label: t('engagements.table.status'), sortable: true },
  { key: 'start_date', label: t('engagements.table.startDate'), sortable: true },
  { key: 'commission_rate', label: t('engagements.table.commission'), sortable: false }
]
</script>
