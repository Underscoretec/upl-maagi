<template>
  <div class="space-y-1">
    <!-- Financial Overview -->
    <router-link
      :to="{ name: 'financial-overview' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'financial-overview' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <ChartBarIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('navigation.financialOverview') }}
    </router-link>

    <!-- Payment Center -->
    <CollapsibleSection 
      :title="$t('navigation.paymentCenter')"
      :is-expanded="expandedSections.payments"
      @toggle="toggleSection('payments')"
    >
      <template #icon>
        <CurrencyDollarIcon class="mr-3 h-5 w-5 flex-shrink-0 text-green-600" />
      </template>

      <NavItem 
        :to="{ name: 'process-payments' }"
        route-name="process-payments"
        :label="$t('navigation.processPayments')"
        icon="CurrencyDollarIcon"
      />
      
      <NavItem 
        :to="{ name: 'batch-operations' }"
        route-name="batch-operations"
        :label="$t('navigation.batchOperations')"
        icon="QueueListIcon"
      />
      
      <NavItem 
        :to="{ name: 'transfer-management' }"
        route-name="transfer-management"
        :label="$t('navigation.transferManagement')"
        icon="BanknotesIcon"
      />
    </CollapsibleSection>

    <!-- By Owner Selector (similar to Agency Admin but financial-focused) -->
    <div class="space-y-1">
      <div class="flex items-center px-2 py-2">
        <BuildingOfficeIcon class="mr-3 h-5 w-5 flex-shrink-0 text-gray-400" />
        <span class="text-sm font-medium text-gray-700">{{ $t('navigation.byOwner') }}</span>
        <button
          @click="showOwnerSelector = !showOwnerSelector"
          class="ml-auto p-1 text-gray-400 hover:text-gray-600 rounded"
        >
          <ChevronDownIcon 
            :class="[
              'h-4 w-4 transition-transform',
              showOwnerSelector ? 'transform rotate-180' : ''
            ]" 
          />
        </button>
      </div>

      <!-- Selected Owner Financial View -->
      <div v-if="selectedOwner" class="ml-6 space-y-1">
        <div class="text-xs font-semibold text-gray-400 uppercase tracking-wider px-2 py-1">
          {{ selectedOwner.name }}
        </div>
        
        <NavItem 
          :to="{ name: 'owner-financial-summary', params: { ownerId: selectedOwner.id } }"
          route-name="owner-financial-summary"
          :label="`💰 ${$t('navigation.financialSummary')}`"
          emoji="💰"
        />
        
        <NavItem 
          :to="{ name: 'owner-statements', params: { ownerId: selectedOwner.id } }"
          route-name="owner-statements"
          :label="`📄 ${$t('navigation.statements')}`"
          emoji="📄"
        />
        
        <NavItem 
          :to="{ name: 'owner-tax-status', params: { ownerId: selectedOwner.id } }"
          route-name="owner-tax-status"
          :label="`🏛️ ${$t('navigation.taxStatus')}`"
          emoji="🏛️"
        />
        
        <NavItem 
          :to="{ name: 'owner-payment-history', params: { ownerId: selectedOwner.id } }"
          route-name="owner-payment-history"
          :label="`💳 ${$t('navigation.paymentHistory')}`"
          emoji="💳"
        />
      </div>
    </div>

    <!-- Financial Reports -->
    <router-link
      :to="{ name: 'financial-reports' }"
      class="group flex items-center px-2 py-2 text-sm font-medium rounded-md"
      :class="[currentRouteName === 'financial-reports' ? 'bg-primary-100 text-primary-900' : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900']"
    >
      <DocumentChartBarIcon class="mr-3 h-5 w-5 flex-shrink-0" />
      {{ $t('navigation.financialReports') }}
    </router-link>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  ChartBarIcon,
  CurrencyDollarIcon,
  BuildingOfficeIcon,
  ChevronDownIcon,
  DocumentChartBarIcon
} from '@heroicons/vue/24/outline'
import CollapsibleSection from '../CollapsibleSection.vue'
import NavItem from '../NavItem.vue'

const props = defineProps<{
  selectedOwner?: any
}>()

const emit = defineEmits<{
  ownerSelected: [owner: any]
}>()

const route = useRoute()
const { t } = useI18n()

const currentRouteName = computed(() => route.name as string)
const showOwnerSelector = ref(false)

const expandedSections = ref({
  payments: true
})

const toggleSection = (section: string) => {
  expandedSections.value[section] = !expandedSections.value[section]
}
</script>