<template>
  <div class="space-y-4">
    <EngagementHeader :engagement="engagement" />

    <!-- Sub-tab navigation -->
    <div class="border-b border-gray-200">
      <nav class="-mb-px flex space-x-6" aria-label="Tax sub-tabs">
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
      <!-- Tax Account — delegates to full CRUD section component -->
      <PropertyTaxAccountSection
        v-if="activeSubTab === 'account'"
        :owner-id="engagement.owner_id"
      />

      <!-- Assessed Value -->
      <div v-else-if="activeSubTab === 'value'">
        <div class="bg-gray-50 rounded-lg p-6">
          <p class="text-sm text-gray-500">{{ t('properties.detail.engagementTabs.tax.assessedValuePlaceholder') }}</p>
        </div>
      </div>

      <!-- Tax Payments -->
      <div v-else-if="activeSubTab === 'payments'">
        <div class="bg-gray-50 rounded-lg p-6">
          <p class="text-sm text-gray-500">{{ t('properties.detail.engagementTabs.tax.taxPaymentsPlaceholder') }}</p>
        </div>
      </div>

      <!-- Filing History -->
      <div v-else-if="activeSubTab === 'filings'">
        <div class="bg-gray-50 rounded-lg p-6">
          <p class="text-sm text-gray-500">{{ t('properties.detail.engagementTabs.tax.filingHistoryPlaceholder') }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  IdentificationIcon,
  CurrencyDollarIcon,
  BanknotesIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'
import EngagementHeader from './EngagementHeader.vue'
import PropertyTaxAccountSection from '@/components/tax/PropertyTaxAccountSection.vue'
import type { Property } from '@/types/property'
import type { Engagement } from '@/types/engagement'

defineProps<{
  property: Property
  engagement: Engagement
}>()

const { t } = useI18n()
const activeSubTab = ref('account')

const subTabs = [
  { id: 'account', label: 'properties.detail.engagementTabs.tax.taxAccount', icon: IdentificationIcon },
  { id: 'value', label: 'properties.detail.engagementTabs.tax.assessedValue', icon: CurrencyDollarIcon },
  { id: 'payments', label: 'properties.detail.engagementTabs.tax.taxPayments', icon: BanknotesIcon },
  { id: 'filings', label: 'properties.detail.engagementTabs.tax.filingHistory', icon: ClockIcon }
]
</script>
