<template>
  <div class="p-6">
    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center items-center min-h-screen">
      <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-indigo-600"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="text-center">
      <div class="bg-red-50 border border-red-200 rounded-md p-4">
        <h3 class="text-lg font-medium text-red-800">{{ t('common.error') }}</h3>
        <p class="text-sm text-red-600 mt-1">{{ error }}</p>
      </div>
    </div>

    <!-- Tax Notice Details -->
    <div v-else-if="notice">
      <!-- Header -->
      <div class="mb-8">
        <div class="flex items-center justify-between">
          <div>
            <div class="flex items-center space-x-4">
              <router-link
                :to="{ name: 'property-tax-notices' }"
                class="text-gray-400 hover:text-gray-600"
              >
                <ArrowLeftIcon class="h-6 w-6" />
              </router-link>
              <div>
                <h1 class="text-2xl font-bold text-gray-900">
                  {{ notice.noticeNumber }}
                </h1>
                <p class="mt-1 text-sm text-gray-500">
                  {{ notice.propertyName }} - {{ t('propertyTax.notice.taxYear') }} {{ notice.taxYear }}
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <span 
              :class="getStatusClass(notice.status)"
              class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium"
            >
              {{ t(`propertyTax.notice.status.${notice.status}`) }}
            </span>
            <div class="relative" ref="dropdownRef">
              <button
                @click="toggleDropdown"
                class="btn-outline"
              >
                {{ t('common.actionsTitle') }}
                <ChevronDownIcon class="ml-2 h-4 w-4" />
              </button>
              <div
                v-if="showDropdown"
                class="origin-top-right absolute right-0 mt-2 w-48 rounded-md shadow-lg bg-white ring-1 ring-black ring-opacity-5 z-10"
              >
                <div class="py-1">
                  <router-link
                    :to="{ name: 'property-tax-notices-edit', params: { id: notice.id } }"
                    class="block px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                  >
                    {{ t('common.edit') }}
                  </router-link>
                  <button
                    v-if="notice.status !== 'paid'"
                    @click="recordPayment"
                    class="block w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                  >
                    {{ t('propertyTax.actions.recordPayment') }}
                  </button>
                  <button
                    @click="generateReport"
                    class="block w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                  >
                    {{ t('propertyTax.actions.generateReport') }}
                  </button>
                  <button
                    @click="createLegalProceeding"
                    class="block w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                  >
                    {{ t('propertyTax.actions.createLegalProceeding') }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Main Content -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <!-- Left Column -->
        <div class="lg:col-span-2 space-y-8">
          <!-- Tax Notice Information -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('propertyTax.notice.title') }}
              </h3>
            </div>
            <div class="p-6">
              <dl class="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2">
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.notice.noticeNumber') }}</dt>
                  <dd class="mt-1 text-sm text-gray-900">{{ notice.noticeNumber }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.notice.taxYear') }}</dt>
                  <dd class="mt-1 text-sm text-gray-900">{{ notice.taxYear }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.notice.noticeDate') }}</dt>
                  <dd class="mt-1 text-sm text-gray-900">{{ formatDate(notice.noticeDate) }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.notice.dueDate') }}</dt>
                  <dd class="mt-1 text-sm text-gray-900">
                    {{ formatDate(notice.dueDate) }}
                    <span v-if="isOverdue(notice.dueDate)" class="ml-2 text-xs text-red-600 font-medium">
                      ({{ t('propertyTax.messages.paymentOverdue') }})
                    </span>
                  </dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.notice.totalAmount') }}</dt>
                  <dd class="mt-1 text-lg font-semibold text-gray-900">{{ formatCurrency(notice.totalAmount) }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.notice.taxCenter') }}</dt>
                  <dd class="mt-1 text-sm text-gray-900">{{ notice.taxCenterName }}</dd>
                </div>
                <div v-if="notice.description" class="sm:col-span-2">
                  <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.notice.description') }}</dt>
                  <dd class="mt-1 text-sm text-gray-900">{{ notice.description }}</dd>
                </div>
              </dl>
            </div>
          </div>

          <!-- Property Information -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('propertyTax.notice.property') }}
              </h3>
            </div>
            <div class="p-6">
              <dl class="grid grid-cols-1 gap-x-4 gap-y-6 sm:grid-cols-2">
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ t('property.title') }}</dt>
                  <dd class="mt-1 text-sm text-gray-900">{{ notice.propertyName }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ t('property.address') }}</dt>
                  <dd class="mt-1 text-sm text-gray-900">{{ notice.propertyAddress }}</dd>
                </div>
                <div>
                  <dt class="text-sm font-medium text-gray-500">{{ t('propertyTax.managementType.title') }}</dt>
                  <dd class="mt-1">
                    <span 
                      :class="notice.managementType === 'maagi_managed' ? 'bg-blue-100 text-blue-800' : 'bg-gray-100 text-gray-800'"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    >
                      {{ t(`propertyTax.managementType.${notice.managementType}`) }}
                    </span>
                  </dd>
                </div>
              </dl>
            </div>
          </div>

          <!-- Installments -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('propertyTax.installments') }}
              </h3>
            </div>
            <div class="p-6">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div 
                  v-for="(installment, index) in installments" 
                  :key="index"
                  class="bg-gray-50 rounded-lg p-4"
                >
                  <div class="flex items-center justify-between mb-3">
                    <h4 class="text-sm font-medium text-gray-900">
                      {{ installment.label }}
                    </h4>
                    <span 
                      :class="getInstallmentStatusClass(installment.status)"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    >
                      {{ t(`propertyTax.installment.status.${installment.status}`) }}
                    </span>
                  </div>
                  <div class="space-y-2">
                    <div class="flex justify-between text-sm">
                      <span class="text-gray-500">{{ t('propertyTax.installment.amount') }}:</span>
                      <span class="font-medium">{{ formatCurrency(installment.amount) }}</span>
                    </div>
                    <div class="flex justify-between text-sm">
                      <span class="text-gray-500">{{ t('propertyTax.installment.paidAmount') }}:</span>
                      <span class="font-medium">{{ formatCurrency(installment.paidAmount) }}</span>
                    </div>
                    <div v-if="installment.remainingAmount > 0" class="flex justify-between text-sm">
                      <span class="text-gray-500">{{ t('propertyTax.installment.remainingAmount') }}:</span>
                      <span class="font-medium text-red-600">{{ formatCurrency(installment.remainingAmount) }}</span>
                    </div>
                    <div class="flex justify-between text-sm">
                      <span class="text-gray-500">{{ t('propertyTax.installment.dueDate') }}:</span>
                      <span class="font-medium">{{ formatDate(installment.dueDate) }}</span>
                    </div>
                  </div>
                  <div v-if="installment.status !== 'paid'" class="mt-3">
                    <button
                      @click="recordInstallmentPayment(installment)"
                      class="w-full text-center px-3 py-2 border border-indigo-300 rounded-md text-sm font-medium text-indigo-700 bg-indigo-50 hover:bg-indigo-100"
                    >
                      {{ t('propertyTax.actions.recordPayment') }}
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Payment History -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('propertyTax.summary.paymentHistory') }}
              </h3>
            </div>
            <div class="overflow-hidden">
              <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.payment.paymentDate') }}
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.payment.amount') }}
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.payment.paymentMethod') }}
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      {{ t('propertyTax.payment.transactionReference') }}
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                  <tr v-for="payment in payments" :key="payment.id">
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {{ formatDate(payment.paymentDate) }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                      {{ formatCurrency(payment.amount) }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {{ t(`propertyTax.payment.methods.${payment.paymentMethod}`) }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {{ payment.transactionReference }}
                    </td>
                  </tr>
                  <tr v-if="payments.length === 0">
                    <td colspan="4" class="px-6 py-4 text-center text-sm text-gray-500">
                      {{ t('propertyTax.messages.noPayments') }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- Right Column -->
        <div class="space-y-8">
          <!-- Quick Actions -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('common.quickActions') }}
              </h3>
            </div>
            <div class="p-6 space-y-3">
              <button
                v-if="notice.status !== 'paid'"
                @click="recordPayment"
                class="w-full flex items-center justify-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700"
              >
                <CurrencyDollarIcon class="h-4 w-4 mr-2" />
                {{ t('propertyTax.actions.recordPayment') }}
              </button>
              
              <router-link
                :to="{ name: 'property-tax-notices-edit', params: { id: notice.id } }"
                class="w-full flex items-center justify-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
              >
                <PencilIcon class="h-4 w-4 mr-2" />
                {{ t('common.edit') }}
              </router-link>
              
              <button
                @click="generateReport"
                class="w-full flex items-center justify-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
              >
                <DocumentTextIcon class="h-4 w-4 mr-2" />
                {{ t('propertyTax.actions.generateReport') }}
              </button>
              
              <button
                @click="createLegalProceeding"
                class="w-full flex items-center justify-center px-4 py-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
              >
                <ScaleIcon class="h-4 w-4 mr-2" />
                {{ t('propertyTax.actions.createLegalProceeding') }}
              </button>
            </div>
          </div>

          <!-- Summary -->
          <div class="bg-white shadow rounded-lg">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('propertyTax.summary.title') }}
              </h3>
            </div>
            <div class="p-6 space-y-4">
              <div class="flex justify-between">
                <span class="text-sm text-gray-500">{{ t('propertyTax.summary.totalBilled') }}:</span>
                <span class="text-sm font-medium text-gray-900">{{ formatCurrency(notice.totalAmount) }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-sm text-gray-500">{{ t('propertyTax.summary.totalPaid') }}:</span>
                <span class="text-sm font-medium text-green-600">{{ formatCurrency(totalPaid) }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-sm text-gray-500">{{ t('propertyTax.summary.totalPending') }}:</span>
                <span class="text-sm font-medium text-yellow-600">{{ formatCurrency(totalPending) }}</span>
              </div>
              <div v-if="totalOverdue > 0" class="flex justify-between">
                <span class="text-sm text-gray-500">{{ t('propertyTax.summary.totalOverdue') }}:</span>
                <span class="text-sm font-medium text-red-600">{{ formatCurrency(totalOverdue) }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import {
  ArrowLeftIcon,
  ChevronDownIcon,
  CurrencyDollarIcon,
  PencilIcon,
  DocumentTextIcon,
  ScaleIcon
} from '@heroicons/vue/24/outline'
const { t, locale } = useI18n()
const route = useRoute()

// Reactive data
const loading = ref(true)
const error = ref('')
const notice = ref<any>(null)
const showDropdown = ref(false)
const dropdownRef = ref<HTMLElement>()

// Mock data - replace with actual API calls
const installments = ref([
  {
    label: t('propertyTax.installment.march'),
    dueDate: '2024-03-15',
    amount: 1300,
    paidAmount: 1300,
    remainingAmount: 0,
    status: 'paid'
  },
  {
    label: t('propertyTax.installment.june'),
    dueDate: '2024-06-15',
    amount: 1300,
    paidAmount: 1300,
    remainingAmount: 0,
    status: 'paid'
  },
  {
    label: t('propertyTax.installment.september'),
    dueDate: '2024-09-15',
    amount: 1300,
    paidAmount: 1000,
    remainingAmount: 300,
    status: 'partial'
  },
  {
    label: t('propertyTax.installment.december'),
    dueDate: '2024-12-15',
    amount: 1300,
    paidAmount: 0,
    remainingAmount: 1300,
    status: 'pending'
  }
])

const payments = ref([
  {
    id: '1',
    paymentDate: '2024-03-10',
    amount: 1300,
    paymentMethod: 'bank_transfer',
    transactionReference: 'TXN-001234'
  },
  {
    id: '2',
    paymentDate: '2024-06-10',
    amount: 1300,
    paymentMethod: 'online',
    transactionReference: 'TXN-001235'
  },
  {
    id: '3',
    paymentDate: '2024-09-05',
    amount: 1000,
    paymentMethod: 'check',
    transactionReference: 'CHK-789123'
  }
])

// Computed properties
const totalPaid = computed(() => {
  return payments.value.reduce((total, payment) => total + payment.amount, 0)
})

const totalPending = computed(() => {
  return installments.value.reduce((total, installment) => total + installment.remainingAmount, 0)
})

const totalOverdue = computed(() => {
  const today = new Date()
  return installments.value
    .filter(installment => new Date(installment.dueDate) < today && installment.remainingAmount > 0)
    .reduce((total, installment) => total + installment.remainingAmount, 0)
})

// Methods
function formatCurrency(amount: number): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: getDefaultCurrency()
  }).format(amount)
}

function formatDate(dateString: string | null | undefined): string {
  return formatCalendarDate(dateString, { locale: locale.value })
}

function isOverdue(dueDate: string): boolean {
  return new Date(dueDate) < new Date()
}

function getStatusClass(status: string): string {
  const classes = {
    pending: 'bg-yellow-100 text-yellow-800',
    paid: 'bg-green-100 text-green-800',
    overdue: 'bg-red-100 text-red-800',
    disputed: 'bg-purple-100 text-purple-800'
  }
  return classes[status as keyof typeof classes] || 'bg-gray-100 text-gray-800'
}

function getInstallmentStatusClass(status: string): string {
  const classes = {
    pending: 'bg-yellow-100 text-yellow-800',
    paid: 'bg-green-100 text-green-800',
    overdue: 'bg-red-100 text-red-800',
    partial: 'bg-orange-100 text-orange-800'
  }
  return classes[status as keyof typeof classes] || 'bg-gray-100 text-gray-800'
}

function toggleDropdown(): void {
  showDropdown.value = !showDropdown.value
}

function recordPayment(): void {
  console.log('Record payment for notice:', notice.value?.id)
  // Navigate to payment recording form or show modal
}

function recordInstallmentPayment(installment: any): void {
  console.log('Record payment for installment:', installment)
  // Navigate to payment recording form or show modal
}

function generateReport(): void {
  console.log('Generate report for notice:', notice.value?.id)
  // Generate and download report
}

function createLegalProceeding(): void {
  console.log('Create legal proceeding for notice:', notice.value?.id)
  // Navigate to legal proceeding creation form
}

function handleClickOutside(event: Event): void {
  const target = event.target as HTMLElement
  if (dropdownRef.value && !dropdownRef.value.contains(target)) {
    showDropdown.value = false
  }
}

async function loadNoticeData(): Promise<void> {
  loading.value = true
  try {
    // Mock API call - replace with actual API implementation
    await new Promise(resolve => setTimeout(resolve, 1000))
    
    // Mock notice data
    notice.value = {
      id: route.params.id,
      noticeNumber: 'TN-2024-001',
      propertyName: 'Downtown Apartment',
      propertyAddress: '123 Main St, City',
      taxYear: 2024,
      taxCenterName: 'Downtown Tax Center',
      totalAmount: 5200,
      status: 'pending',
      dueDate: '2024-12-15',
      noticeDate: '2024-01-15',
      managementType: 'maagi_managed',
      description: 'Annual property tax assessment for downtown commercial property. Includes municipal taxes and school board taxes.'
    }
  } catch (err) {
    error.value = 'Failed to load tax notice details'
    console.error('Error loading notice:', err)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadNoticeData()
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>