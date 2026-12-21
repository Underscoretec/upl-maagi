<template>
  <div class="bg-white rounded-lg border overflow-hidden" data-testid="by-property-list">
    <!-- Column headings (desktop) -->
    <div class="hidden md:grid grid-cols-[2rem_minmax(0,2fr)_minmax(0,1.3fr)_minmax(0,1.6fr)_auto] gap-4 px-4 py-3 bg-gray-50 text-xs font-medium uppercase tracking-wider text-gray-500">
      <span></span>
      <span>{{ t('engagements.table.property') }}</span>
      <span>{{ t('engagements.table.owner') }}</span>
      <span>{{ t('engagements.byProperty.engagementsColumn') }}</span>
      <span class="text-right">{{ t('engagements.table.actions') }}</span>
    </div>

    <ul class="divide-y divide-gray-200">
      <li v-for="row in rows" :key="row.property_id" :data-testid="`property-row-${row.property_id}`">
        <div class="grid grid-cols-[2rem_minmax(0,1fr)] md:grid-cols-[2rem_minmax(0,2fr)_minmax(0,1.3fr)_minmax(0,1.6fr)_auto] gap-x-4 gap-y-2 px-4 py-3 items-center">
          <button
            type="button"
            class="p-1 rounded text-gray-500 hover:bg-gray-100 focus:outline-none focus:ring-2 focus:ring-primary-500"
            :aria-expanded="isOpen(row.property_id)"
            :aria-controls="`eng-sub-${row.property_id}`"
            :aria-label="t(isOpen(row.property_id) ? 'engagements.byProperty.collapse' : 'engagements.byProperty.expand', { property: row.property_title || '' })"
            @click="toggle(row.property_id)"
          >
            <ChevronDownIcon v-if="isOpen(row.property_id)" class="h-5 w-5" aria-hidden="true" />
            <ChevronRightIcon v-else class="h-5 w-5" aria-hidden="true" />
          </button>

          <div class="min-w-0 max-w-sm">
            <router-link
              :to="{ name: 'properties-detail', params: { id: row.property_id } }"
              class="font-semibold text-gray-900 hover:text-primary-700 truncate block"
              :title="row.property_title || ''"
            >
              {{ row.property_title || t('engagements.unnamedProperty') }}
            </router-link>
            <p class="text-sm text-gray-500 truncate" :title="location(row)">{{ location(row) }}</p>
          </div>

          <p class="col-start-2 md:col-start-auto text-sm text-gray-700 truncate" :title="titledName(row.owner_name, row.owner_salutation, t)">{{ titledName(row.owner_name, row.owner_salutation, t) || '—' }}</p>

          <!-- Collapsed: which services the property has; statuses are in the expanded rows -->
          <div class="col-start-2 md:col-start-auto flex flex-wrap items-center gap-1.5" data-testid="row-summary">
            <EngagementTypeBadge v-for="chip in serviceChips(row.engagements)" :key="chip.service" :type="chip.service" :data-testid="`service-chip-${chip.service}`" />
          </div>

          <div class="col-start-2 md:col-start-auto md:justify-self-end">
            <IconAction :label="t('engagements.byProperty.addEngagement')" tone="primary" data-testid="add-engagement" @click="$emit('add', row.property_id)">
              <PlusIcon class="h-5 w-5" aria-hidden="true" />
            </IconAction>
          </div>
        </div>

        <!-- Expanded sub-table -->
        <div v-if="isOpen(row.property_id)" :id="`eng-sub-${row.property_id}`" class="px-4 pb-4 md:pl-14">
          <div class="overflow-x-auto rounded-lg border border-gray-200">
            <table class="min-w-full text-sm">
              <caption class="sr-only">{{ t('engagements.byProperty.subTableCaption', { property: row.property_title || '' }) }}</caption>
              <thead class="bg-gray-50 text-xs uppercase text-gray-500">
                <tr>
                  <th scope="col" class="px-3 py-2 text-left font-medium">{{ t('engagements.engagement') }}</th>
                  <th scope="col" class="px-3 py-2 text-left font-medium">{{ t('engagements.table.status') }}</th>
                  <th scope="col" class="px-3 py-2 text-left font-medium">{{ t('engagements.byProperty.period') }}</th>
                  <th scope="col" class="px-3 py-2 text-left font-medium">{{ t('engagements.table.commission') }}</th>
                  <th scope="col" class="px-3 py-2 text-right font-medium"><span class="sr-only">{{ t('engagements.table.actions') }}</span></th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100">
                <tr v-for="e in split(row).current" :key="e.id" class="hover:bg-gray-50">
                  <td class="px-3 py-2 whitespace-nowrap">
                    <router-link :to="{ name: 'engagements-detail', params: { id: e.id } }" class="inline-flex items-center gap-2 hover:underline">
                      <EngagementTypeBadge :type="e.engagement_type" />
                      <span class="font-mono text-gray-700">{{ e.reference || '' }}</span>
                    </router-link>
                  </td>
                  <td class="px-3 py-2 whitespace-nowrap"><EngagementStatusBadge :status="e.status" /></td>
                  <td class="px-3 py-2 whitespace-nowrap text-gray-700">{{ period(e) }}</td>
                  <td class="px-3 py-2 text-gray-700">{{ commissionSummary(e) }}</td>
                  <td class="px-2 py-2 whitespace-nowrap text-right">
                    <RowActionsMenu :label="menuLabel(e)" :items="actionsFor(e)" @select="key => onAction(key, e)" />
                  </td>
                </tr>
                <tr v-if="split(row).history.length > 0" class="bg-gray-100">
                  <th scope="rowgroup" colspan="5" class="px-3 py-1.5 text-left text-xs font-semibold text-gray-600">
                    {{ t('engagements.byProperty.history') }}
                  </th>
                </tr>
                <tr v-for="e in split(row).history" :key="e.id" class="hover:bg-gray-50 text-gray-600">
                  <td class="px-3 py-2 whitespace-nowrap">
                    <router-link :to="{ name: 'engagements-detail', params: { id: e.id } }" class="inline-flex items-center gap-2 hover:underline">
                      <EngagementTypeBadge :type="e.engagement_type" />
                      <span class="font-mono">{{ e.reference || '' }}</span>
                    </router-link>
                  </td>
                  <td class="px-3 py-2 whitespace-nowrap"><EngagementStatusBadge :status="e.status" /></td>
                  <td class="px-3 py-2 whitespace-nowrap">{{ period(e) }}</td>
                  <td class="px-3 py-2">{{ commissionSummary(e) }}</td>
                  <td class="px-2 py-2 whitespace-nowrap text-right">
                    <RowActionsMenu :label="menuLabel(e)" :items="actionsFor(e)" @select="key => onAction(key, e)" />
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import { ChevronDownIcon, ChevronRightIcon, PlusIcon } from '@heroicons/vue/24/outline'
import IconAction from './IconAction.vue'
import RowActionsMenu from './RowActionsMenu.vue'
import { useEngagementRowActions } from '../composables/useEngagementRowActions'
import { serviceChips } from '../engagementRows'
import EngagementStatusBadge from './EngagementStatusBadge.vue'
import EngagementTypeBadge from './EngagementTypeBadge.vue'
import { useEngagement } from '../composables/useEngagement'
import { formatCalendarDate } from '@/utils/date'
import type { Engagement, PropertyEngagements } from '@/types/engagement'

defineProps<{ rows: PropertyEngagements[] }>()
const emit = defineEmits<{
  (e: 'add', propertyId: string): void
  (e: 'action', action: string, engagement: Engagement): void
}>()

const { t } = useI18n()
const { commissionSummary } = useEngagement()
const { actionsFor, menuLabel } = useEngagementRowActions()

function onAction(key: string, e: Engagement) {
  emit('action', key, e)
}

const open = ref(new Set<string>())
const isOpen = (id: string) => open.value.has(id)
function toggle(id: string) {
  const next = new Set(open.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  open.value = next
}

function location(row: PropertyEngagements): string {
  return [row.property_neighborhood, row.property_district || row.property_city].filter(Boolean).join(' · ')
}

/** Current engagements (anything not closed) first, then the closed history. */
function split(row: PropertyEngagements) {
  return {
    current: row.engagements.filter(e => e.status !== 'closed'),
    history: row.engagements.filter(e => e.status === 'closed')
  }
}


function period(e: Engagement): string {
  const fmt = (v?: string) => formatCalendarDate(v, { format: { year: 'numeric', month: 'short', day: 'numeric' } })
  const start = e.start_date ? fmt(e.start_date) : t('engagements.noStartDate')
  return `${start} – ${e.end_date ? fmt(e.end_date) : t('engagements.openEnded')}`
}
</script>
