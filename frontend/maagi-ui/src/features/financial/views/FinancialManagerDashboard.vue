<template>
  <div class="p-6">
    <!-- Welcome Header -->
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">{{ $t('navigation.financialOverview') }}</h1>
      <p class="mt-1 text-sm text-gray-500">
        {{ $t('dashboard.financialWelcome', { name: userFullName }) }}
      </p>
    </div>

    <!-- Key Financial Metrics -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Total Revenue -->
      <div class="card p-6 bg-gradient-to-br from-green-50 to-green-100 border-green-200">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CurrencyDollarIcon class="h-10 w-10 text-green-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-green-900">Monthly Revenue</p>
            <p class="text-2xl font-bold text-green-900">875,000 CFA</p>
            <p class="text-xs text-green-700 mt-1">+12% from last month</p>
          </div>
        </div>
      </div>

      <!-- Pending Payments -->
      <div class="card p-6 bg-gradient-to-br from-orange-50 to-orange-100 border-orange-200">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <ClockIcon class="h-10 w-10 text-orange-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-orange-900">Pending Payments</p>
            <p class="text-2xl font-bold text-orange-900">12</p>
            <p class="text-xs text-orange-700 mt-1">245,000 CFA total</p>
          </div>
        </div>
      </div>

      <!-- Processed Today -->
      <div class="card p-6 bg-gradient-to-br from-blue-50 to-blue-100 border-blue-200">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CheckCircleIcon class="h-10 w-10 text-blue-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-blue-900">Processed Today</p>
            <p class="text-2xl font-bold text-blue-900">8</p>
            <p class="text-xs text-blue-700 mt-1">125,000 CFA</p>
          </div>
        </div>
      </div>

      <!-- Commission Due -->
      <div class="card p-6 bg-gradient-to-br from-purple-50 to-purple-100 border-purple-200">
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <CalculatorIcon class="h-10 w-10 text-purple-600" />
          </div>
          <div class="ml-4">
            <p class="text-sm font-medium text-purple-900">Commission Due</p>
            <p class="text-2xl font-bold text-purple-900">87,500 CFA</p>
            <p class="text-xs text-purple-700 mt-1">5 agents</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Quick Actions for Financial Manager -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
      <!-- Process Payments -->
      <router-link
        :to="{ name: 'process-payments' }"
        class="card p-6 hover:shadow-lg transition-shadow duration-200 border-2 border-green-200 hover:border-green-300"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <BanknotesIcon class="h-8 w-8 text-green-600" />
          </div>
          <div class="ml-4">
            <p class="text-lg font-semibold text-gray-900">{{ $t('navigation.processPayments') }}</p>
            <p class="text-sm text-gray-500">Handle owner payments</p>
          </div>
        </div>
      </router-link>

      <!-- Batch Operations -->
      <router-link
        :to="{ name: 'batch-operations' }"
        class="card p-6 hover:shadow-lg transition-shadow duration-200"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <QueueListIcon class="h-8 w-8 text-blue-600" />
          </div>
          <div class="ml-4">
            <p class="text-lg font-semibold text-gray-900">{{ $t('navigation.batchOperations') }}</p>
            <p class="text-sm text-gray-500">Bulk processing</p>
          </div>
        </div>
      </router-link>

      <!-- Generate Reports -->
      <router-link
        :to="{ name: 'financial-reports' }"
        class="card p-6 hover:shadow-lg transition-shadow duration-200"
      >
        <div class="flex items-center">
          <div class="flex-shrink-0">
            <DocumentChartBarIcon class="h-8 w-8 text-purple-600" />
          </div>
          <div class="ml-4">
            <p class="text-lg font-semibold text-gray-900">{{ $t('navigation.financialReports') }}</p>
            <p class="text-sm text-gray-500">View analytics</p>
          </div>
        </div>
      </router-link>
    </div>

    <!-- Main Content Grid -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Recent Transactions -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <div class="flex items-center justify-between">
            <h3 class="text-lg font-medium text-gray-900">Recent Transactions</h3>
            <span class="text-sm text-gray-500">Last 24 hours</span>
          </div>
        </div>
        <div class="p-6">
          <div class="space-y-4">
            <div v-for="transaction in recentTransactions" :key="transaction.id" 
                 class="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
              <div class="flex items-center">
                <div :class="[
                  'h-10 w-10 rounded-full flex items-center justify-center',
                  transaction.type === 'payment' ? 'bg-green-100' : 'bg-blue-100'
                ]">
                  <component :is="transaction.icon" 
                    :class="[
                      'h-5 w-5',
                      transaction.type === 'payment' ? 'text-green-600' : 'text-blue-600'
                    ]" 
                  />
                </div>
                <div class="ml-3">
                  <p class="text-sm font-medium text-gray-900">{{ transaction.description }}</p>
                  <p class="text-xs text-gray-500">{{ transaction.time }}</p>
                </div>
              </div>
              <div class="text-right">
                <p class="text-sm font-semibold" 
                   :class="transaction.type === 'payment' ? 'text-green-600' : 'text-gray-900'">
                  {{ transaction.amount }} CFA
                </p>
                <p class="text-xs text-gray-500">{{ transaction.status }}</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Payment Queue -->
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <div class="flex items-center justify-between">
            <h3 class="text-lg font-medium text-gray-900">Payment Queue</h3>
            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-orange-100 text-orange-800">
              {{ pendingPayments.length }} pending
            </span>
          </div>
        </div>
        <div class="p-6">
          <div class="space-y-3">
            <div v-for="payment in pendingPayments" :key="payment.id"
                 class="border-l-4 border-orange-400 pl-4 py-2">
              <div class="flex items-center justify-between">
                <div>
                  <p class="text-sm font-medium text-gray-900">{{ payment.owner }}</p>
                  <p class="text-xs text-gray-500">{{ payment.property }}</p>
                </div>
                <div class="text-right">
                  <p class="text-sm font-semibold text-gray-900">{{ payment.amount }} CFA</p>
                  <button class="text-xs text-blue-600 hover:text-blue-800">Process →</button>
                </div>
              </div>
            </div>
          </div>
          <div class="mt-4 pt-4 border-t border-gray-200">
            <router-link 
              :to="{ name: 'process-payments' }"
              class="block w-full btn-primary text-center text-sm"
            >
              View All Pending Payments
            </router-link>
          </div>
        </div>
      </div>
    </div>

    <!-- By Owner Section -->
    <div class="mt-8">
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <h3 class="text-lg font-medium text-gray-900">By Owner</h3>
          <p class="text-sm text-gray-600">Select an owner to view their financial details and manage payments</p>
        </div>
        <div class="p-0">
          <OwnerSelector
            :auto-load="true"
            @select="handleOwnerSelect"
            @toggle-favorite="handleToggleFavorite"
            @loading="handleOwnerLoading"
            @error="handleOwnerError"
          />
        </div>
      </div>
    </div>

    <!-- Financial Summary by Owner -->
    <div class="mt-8">
      <div class="card">
        <div class="px-6 py-4 border-b border-gray-200">
          <h3 class="text-lg font-medium text-gray-900">Top Owners by Revenue</h3>
        </div>
        <div class="p-6">
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200">
              <thead>
                <tr>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Owner
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Properties
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Monthly Revenue
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Status
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Actions
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white divide-y divide-gray-200">
                <tr v-for="owner in topOwners" :key="owner.id">
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-medium text-gray-900">{{ titledPartyName(owner, t) }}</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm text-gray-900">{{ owner.properties }}</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="text-sm font-semibold text-gray-900">{{ owner.revenue }} CFA</div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                          :class="owner.status === 'paid' ? 'bg-green-100 text-green-800' : 'bg-yellow-100 text-yellow-800'">
                      {{ owner.status }}
                    </span>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    <button class="text-blue-600 hover:text-blue-900">View Details</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { titledPartyName } from '@/utils/partyName'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  CurrencyDollarIcon,
  ClockIcon,
  CheckCircleIcon,
  CalculatorIcon,
  BanknotesIcon,
  QueueListIcon,
  DocumentChartBarIcon,
  ArrowDownIcon,
  ArrowUpIcon
} from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import OwnerSelector from '@/shared/components/OwnerSelector.vue'
import type { OwnerSelectorItem } from '@/types/owner'

const { t } = useI18n()
const authStore = useAuthStore()

const userFullName = computed(() => authStore.userFullName)

// OwnerSelector state and handlers
const selectedOwner = ref<OwnerSelectorItem | null>(null)

const handleOwnerSelect = (owner: OwnerSelectorItem) => {
  selectedOwner.value = owner
  console.log('Selected owner:', owner)
  // TODO: Load financial data for selected owner
}

const handleToggleFavorite = (owner: OwnerSelectorItem) => {
  console.log('Toggled favorite for owner:', owner)
  // TODO: Update owner favorite status
}

const handleOwnerLoading = (isLoading: boolean) => {
  console.log('Owner selector loading:', isLoading)
  // TODO: Handle loading state
}

const handleOwnerError = (error: string | null) => {
  console.log('Owner selector error:', error)
  // TODO: Handle error state
}

// Mock data - would come from API
const recentTransactions = ref([
  {
    id: 1,
    type: 'payment',
    description: 'Rent payment - Amadou Diallo',
    amount: '75,000',
    time: '2 hours ago',
    status: 'Completed',
    icon: ArrowDownIcon
  },
  {
    id: 2,
    type: 'transfer',
    description: 'Owner transfer - Fatou Sow',
    amount: '125,000',
    time: '4 hours ago',
    status: 'Processing',
    icon: ArrowUpIcon
  },
  {
    id: 3,
    type: 'payment',
    description: 'Rent payment - Moussa Ndiaye',
    amount: '95,000',
    time: '6 hours ago',
    status: 'Completed',
    icon: ArrowDownIcon
  }
])

const pendingPayments = ref([
  {
    id: 1,
    owner: 'Mamadou Ba',
    property: 'Villa Rose - 3 units',
    amount: '225,000'
  },
  {
    id: 2,
    owner: 'Aissatou Fall',
    property: 'Apartment Complex A',
    amount: '450,000'
  },
  {
    id: 3,
    owner: 'Ibrahima Sarr',
    property: 'Commercial Building',
    amount: '875,000'
  }
])

const topOwners = ref([
  {
    id: 1,
    name: 'Mamadou Ba',
    properties: 5,
    revenue: '1,250,000',
    status: 'paid'
  },
  {
    id: 2,
    name: 'Fatou Sow',
    properties: 3,
    revenue: '875,000',
    status: 'pending'
  },
  {
    id: 3,
    name: 'Ousmane Diop',
    properties: 8,
    revenue: '2,100,000',
    status: 'paid'
  }
])
</script>