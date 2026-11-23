<template>
  <div class="space-y-4">
    <EngagementHeader :engagement="engagement" />

    <!-- Sub-tab navigation -->
    <div class="border-b border-gray-200">
      <nav class="-mb-px flex space-x-6" aria-label="Rental sub-tabs">
        <button
          v-for="sub in subTabs"
          :key="sub.id"
          @click="activeSubTab = sub.id"
          :class="[
            activeSubTab === sub.id
              ? 'border-primary-500 text-primary-600'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300',
            'whitespace-nowrap pb-3 px-1 border-b-2 text-sm font-medium transition-colors flex items-center gap-1.5'
          ]"
        >
          <component :is="sub.icon" class="h-4 w-4" />
          {{ t(sub.label) }}
        </button>
      </nav>
    </div>

    <!-- Sub-tab content -->
    <div>
      <PropertyUnitsTab v-if="activeSubTab === 'units'" :property="property" />
      <PropertyLeasesTab v-else-if="activeSubTab === 'leases'" :property="property" />
      <PropertyRentersTab v-else-if="activeSubTab === 'renters'" :property="property" />
      <PropertyFinancialsTab v-else-if="activeSubTab === 'financials'" :property="property" />
      <PropertyMaintenanceTab v-else-if="activeSubTab === 'maintenance'" :property="property" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  BuildingOfficeIcon,
  DocumentTextIcon,
  UserGroupIcon,
  CurrencyDollarIcon,
  WrenchScrewdriverIcon
} from '@heroicons/vue/24/outline'
import EngagementHeader from './EngagementHeader.vue'
import PropertyUnitsTab from './PropertyUnitsTab.vue'
import PropertyLeasesTab from './PropertyLeasesTab.vue'
import PropertyRentersTab from './PropertyRentersTab.vue'
import PropertyFinancialsTab from './PropertyFinancialsTab.vue'
import PropertyMaintenanceTab from './PropertyMaintenanceTab.vue'
import type { Property } from '@/types/property'
import type { Engagement } from '@/types/engagement'

defineProps<{
  property: Property
  engagement: Engagement
}>()

const { t } = useI18n()
const activeSubTab = ref('units')

const subTabs = [
  { id: 'units', label: 'properties.detail.tabs.units', icon: BuildingOfficeIcon },
  { id: 'leases', label: 'properties.detail.tabs.leases', icon: DocumentTextIcon },
  { id: 'renters', label: 'properties.detail.tabs.renters', icon: UserGroupIcon },
  { id: 'financials', label: 'properties.detail.tabs.financials', icon: CurrencyDollarIcon },
  { id: 'maintenance', label: 'properties.detail.tabs.maintenance', icon: WrenchScrewdriverIcon }
]
</script>
