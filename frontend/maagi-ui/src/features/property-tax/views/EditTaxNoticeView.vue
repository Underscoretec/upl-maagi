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

    <!-- Edit Form -->
    <div v-else>
      <!-- Header -->
      <div class="mb-8">
        <div class="flex items-center justify-between">
          <div>
            <div class="flex items-center space-x-4">
              <router-link
                :to="{ name: 'property-tax-notices-detail', params: { id: route.params.id } }"
                class="text-gray-400 hover:text-gray-600"
              >
                <ArrowLeftIcon class="h-6 w-6" />
              </router-link>
              <div>
                <h1 class="text-2xl font-bold text-gray-900">{{ t('propertyTax.notice.editNotice') }}</h1>
                <p class="mt-1 text-sm text-gray-500">
                  {{ form.noticeNumber }} - {{ t('propertyTax.notice.taxYear') }} {{ form.taxYear }}
                </p>
              </div>
            </div>
          </div>
          <router-link
            :to="{ name: 'property-tax-notices-detail', params: { id: route.params.id } }"
            class="btn-outline"
          >
            {{ t('common.cancel') }}
          </router-link>
        </div>
      </div>

      <!-- Form -->
      <div class="max-w-4xl mx-auto">
        <form @submit.prevent="submitForm" class="space-y-8">
          <!-- Basic Information -->
          <div class="bg-white shadow rounded-lg overflow-hidden">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('property.basicInfo') }}
              </h3>
            </div>
            <div class="p-6 space-y-6">
              <div class="grid grid-cols-1 gap-6 sm:grid-cols-2">
                <!-- Notice Number -->
                <div>
                  <label class="label">
                    {{ t('propertyTax.notice.noticeNumber') }} *
                  </label>
                  <input
                    v-model="form.noticeNumber"
                    type="text"
                    :placeholder="t('propertyTax.notice.enterNoticeNumber')"
                    class="input"
                    :class="{ 'border-red-300': errors.noticeNumber }"
                    required
                  >
                  <p v-if="errors.noticeNumber" class="mt-1 text-sm text-red-600">
                    {{ errors.noticeNumber }}
                  </p>
                </div>

                <!-- Tax Year -->
                <div>
                  <label class="label">
                    {{ t('propertyTax.notice.taxYear') }} *
                  </label>
                  <select
                    v-model="form.taxYear"
                    class="input"
                    :class="{ 'border-red-300': errors.taxYear }"
                    required
                  >
                    <option value="">{{ t('propertyTax.notice.taxYear') }}</option>
                    <option v-for="year in availableYears" :key="year" :value="year">
                      {{ year }}
                    </option>
                  </select>
                  <p v-if="errors.taxYear" class="mt-1 text-sm text-red-600">
                    {{ errors.taxYear }}
                  </p>
                </div>

                <!-- Property -->
                <div>
                  <label class="label">
                    {{ t('propertyTax.notice.property') }} *
                  </label>
                  <select
                    v-model="form.propertyId"
                    class="input"
                    :class="{ 'border-red-300': errors.propertyId }"
                    required
                  >
                    <option value="">{{ t('propertyTax.notice.selectProperty') }}</option>
                    <option v-for="property in properties" :key="property.id" :value="property.id">
                      {{ property.title }} - {{ property.address }}
                    </option>
                  </select>
                  <p v-if="errors.propertyId" class="mt-1 text-sm text-red-600">
                    {{ errors.propertyId }}
                  </p>
                </div>

                <!-- Tax Center -->
                <div>
                  <label class="label">
                    {{ t('propertyTax.notice.taxCenter') }} *
                  </label>
                  <select
                    v-model="form.taxCenterId"
                    class="input"
                    :class="{ 'border-red-300': errors.taxCenterId }"
                    required
                  >
                    <option value="">{{ t('propertyTax.notice.selectTaxCenter') }}</option>
                    <option v-for="center in taxCenters" :key="center.id" :value="center.id">
                      {{ center.name }} - {{ center.code }}
                    </option>
                  </select>
                  <p v-if="errors.taxCenterId" class="mt-1 text-sm text-red-600">
                    {{ errors.taxCenterId }}
                  </p>
                </div>

                <!-- Notice Date -->
                <div>
                  <label class="label">
                    {{ t('propertyTax.notice.noticeDate') }} *
                  </label>
                  <input
                    v-model="form.noticeDate"
                    type="date"
                    class="input"
                    :class="{ 'border-red-300': errors.noticeDate }"
                    required
                  >
                  <p v-if="errors.noticeDate" class="mt-1 text-sm text-red-600">
                    {{ errors.noticeDate }}
                  </p>
                </div>

                <!-- Due Date -->
                <div>
                  <label class="label">
                    {{ t('propertyTax.notice.dueDate') }} *
                  </label>
                  <input
                    v-model="form.dueDate"
                    type="date"
                    class="input"
                    :class="{ 'border-red-300': errors.dueDate }"
                    required
                  >
                  <p v-if="errors.dueDate" class="mt-1 text-sm text-red-600">
                    {{ errors.dueDate }}
                  </p>
                </div>

                <!-- Total Amount -->
                <div>
                  <label class="label">
                    {{ t('propertyTax.notice.totalAmount') }} *
                  </label>
                  <div class="relative">
                    <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                      <span class="text-gray-500 sm:text-sm">$</span>
                    </div>
                    <input
                      v-model="form.totalAmount"
                      type="number"
                      step="0.01"
                      min="0"
                      placeholder="0.00"
                      class="input pl-7"
                      :class="{ 'border-red-300': errors.totalAmount }"
                      required
                    >
                  </div>
                  <p v-if="errors.totalAmount" class="mt-1 text-sm text-red-600">
                    {{ errors.totalAmount }}
                  </p>
                </div>

                <!-- Status -->
                <div>
                  <label class="label">
                    {{ t('propertyTax.notice.status') }}
                  </label>
                  <select
                    v-model="form.status"
                    class="input"
                  >
                    <option value="pending">{{ t('propertyTax.notice.status.pending') }}</option>
                    <option value="paid">{{ t('propertyTax.notice.status.paid') }}</option>
                    <option value="overdue">{{ t('propertyTax.notice.status.overdue') }}</option>
                    <option value="disputed">{{ t('propertyTax.notice.status.disputed') }}</option>
                  </select>
                </div>
              </div>

              <!-- Description -->
              <div>
                <label class="label">
                  {{ t('propertyTax.notice.description') }}
                </label>
                <textarea
                  v-model="form.description"
                  rows="3"
                  :placeholder="t('propertyTax.notice.enterDescription')"
                  class="input"
                ></textarea>
              </div>
            </div>
          </div>

          <!-- Installments -->
          <div class="bg-white shadow rounded-lg overflow-hidden">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                {{ t('propertyTax.installments') }}
              </h3>
              <p class="mt-1 text-sm text-gray-500">
                Update quarterly installment payment amounts
              </p>
            </div>
            <div class="p-6">
              <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div 
                  v-for="(installment, index) in form.installments" 
                  :key="index"
                  class="bg-gray-50 rounded-lg p-4 space-y-4"
                >
                  <div class="flex items-center justify-between">
                    <h4 class="text-sm font-medium text-gray-900">
                      {{ installment.label }}
                    </h4>
                    <span class="text-xs text-gray-500">
                      {{ installment.dueDate }}
                    </span>
                  </div>
                  
                  <div>
                    <label class="block text-xs font-medium text-gray-700 mb-1">
                      {{ t('propertyTax.installment.amount') }}
                    </label>
                    <div class="relative">
                      <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                        <span class="text-gray-500 text-sm">$</span>
                      </div>
                      <input
                        v-model="installment.amount"
                        type="number"
                        step="0.01"
                        min="0"
                        class="input pl-7"
                      >
                    </div>
                  </div>

                  <div v-if="installment.paidAmount > 0">
                    <label class="block text-xs font-medium text-gray-700 mb-1">
                      {{ t('propertyTax.installment.paidAmount') }}
                    </label>
                    <div class="relative">
                      <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                        <span class="text-gray-500 text-sm">$</span>
                      </div>
                      <input
                        v-model="installment.paidAmount"
                        type="number"
                        step="0.01"
                        min="0"
                        class="input pl-7"
                      >
                    </div>
                  </div>

                  <div v-if="installment.paidDate">
                    <label class="block text-xs font-medium text-gray-700 mb-1">
                      {{ t('propertyTax.installment.paidDate') }}
                    </label>
                    <input
                      v-model="installment.paidDate"
                      type="date"
                      class="input"
                    >
                  </div>
                </div>
              </div>
              
              <div class="mt-4 flex justify-between items-center">
                <button
                  type="button"
                  @click="distributeAmountEqually"
                  class="text-sm text-indigo-600 hover:text-indigo-900"
                >
                  Distribute total amount equally across installments
                </button>
                <div class="text-sm text-gray-600">
                  Total: {{ formatCurrency(totalInstallmentAmount) }}
                </div>
              </div>
            </div>
          </div>

          <!-- Change History -->
          <div v-if="changeHistory.length > 0" class="bg-white shadow rounded-lg overflow-hidden">
            <div class="px-6 py-4 border-b border-gray-200">
              <h3 class="text-lg font-medium text-gray-900">
                Change History
              </h3>
            </div>
            <div class="overflow-hidden">
              <table class="min-w-full divide-y divide-gray-200">
                <thead class="bg-gray-50">
                  <tr>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Date
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Field
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Previous Value
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      New Value
                    </th>
                    <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                      Changed By
                    </th>
                  </tr>
                </thead>
                <tbody class="bg-white divide-y divide-gray-200">
                  <tr v-for="change in changeHistory" :key="change.id">
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {{ formatDate(change.changeDate) }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {{ change.fieldName }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      {{ change.previousValue }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                      {{ change.newValue }}
                    </td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                      {{ change.changedBy }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Form Actions -->
          <div class="flex justify-end space-x-3">
            <router-link
              :to="{ name: 'property-tax-notices-detail', params: { id: route.params.id } }"
              class="btn-outline"
            >
              {{ t('common.cancel') }}
            </router-link>
            <button
              type="submit"
              :disabled="isSubmitting"
              class="btn-primary disabled:opacity-50"
            >
              <span v-if="isSubmitting">{{ t('common.saving') }}</span>
              <span v-else>{{ t('common.update') }}</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowLeftIcon } from '@heroicons/vue/24/outline'
import { getDefaultCurrency } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()

// Form state
const loading = ref(true)
const error = ref('')
const isSubmitting = ref(false)

const form = reactive({
  noticeNumber: '',
  taxYear: new Date().getFullYear(),
  propertyId: '',
  taxCenterId: '',
  noticeDate: '',
  dueDate: '',
  totalAmount: 0,
  status: 'pending',
  description: '',
  installments: [
    {
      label: t('propertyTax.installment.march'),
      dueDate: `${new Date().getFullYear()}-03-15`,
      amount: 0,
      paidAmount: 0,
      paidDate: ''
    },
    {
      label: t('propertyTax.installment.june'),
      dueDate: `${new Date().getFullYear()}-06-15`,
      amount: 0,
      paidAmount: 0,
      paidDate: ''
    },
    {
      label: t('propertyTax.installment.september'),
      dueDate: `${new Date().getFullYear()}-09-15`,
      amount: 0,
      paidAmount: 0,
      paidDate: ''
    },
    {
      label: t('propertyTax.installment.december'),
      dueDate: `${new Date().getFullYear()}-12-15`,
      amount: 0,
      paidAmount: 0,
      paidDate: ''
    }
  ]
})

const errors = ref<Record<string, string>>({})

// Mock data - replace with actual API calls
const availableYears = ref([2024, 2023, 2022, 2021, 2020])

const properties = ref([
  { id: '1', title: 'Downtown Apartment', address: '123 Main St, City' },
  { id: '2', title: 'Suburban House', address: '456 Oak Ave, Suburbs' },
  { id: '3', title: 'Commercial Office', address: '789 Business Blvd, Downtown' }
])

const taxCenters = ref([
  { id: '1', name: 'Downtown Tax Center', code: 'DTC-001' },
  { id: '2', name: 'West Tax Center', code: 'WTC-002' },
  { id: '3', name: 'Commercial Tax Center', code: 'CTC-003' }
])

const changeHistory = ref([
  {
    id: '1',
    changeDate: '2024-03-15',
    fieldName: 'Status',
    previousValue: 'Pending',
    newValue: 'Paid',
    changedBy: 'John Smith'
  },
  {
    id: '2',
    changeDate: '2024-02-10',
    fieldName: 'Total Amount',
    previousValue: '$5,000.00',
    newValue: '$5,200.00',
    changedBy: 'System Update'
  }
])

// Computed properties
const totalInstallmentAmount = computed(() => {
  return form.installments.reduce((total, installment) => total + Number(installment.amount || 0), 0)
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

function distributeAmountEqually(): void {
  if (form.totalAmount <= 0) return
  
  const amountPerInstallment = form.totalAmount / 4
  form.installments.forEach(installment => {
    installment.amount = Number(amountPerInstallment.toFixed(2))
  })
}

function validateForm(): boolean {
  errors.value = {}

  if (!form.noticeNumber) {
    errors.value.noticeNumber = t('propertyTax.validation.noticeNumberRequired')
  }

  if (!form.taxYear) {
    errors.value.taxYear = t('propertyTax.validation.taxYearRequired')
  }

  if (!form.propertyId) {
    errors.value.propertyId = t('propertyTax.validation.propertyRequired')
  }

  if (!form.taxCenterId) {
    errors.value.taxCenterId = t('propertyTax.validation.taxCenterRequired')
  }

  if (!form.noticeDate) {
    errors.value.noticeDate = t('propertyTax.validation.dateRequired')
  }

  if (!form.dueDate) {
    errors.value.dueDate = t('propertyTax.validation.dateRequired')
  }

  if (!form.totalAmount || form.totalAmount <= 0) {
    errors.value.totalAmount = t('propertyTax.validation.amountRequired')
  }

  return Object.keys(errors.value).length === 0
}

async function loadNoticeData(): Promise<void> {
  loading.value = true
  try {
    // Mock API call - replace with actual API implementation
    await new Promise(resolve => setTimeout(resolve, 1000))
    
    // Mock notice data - populate form with existing data
    Object.assign(form, {
      noticeNumber: 'TN-2024-001',
      taxYear: 2024,
      propertyId: '1',
      taxCenterId: '1',
      noticeDate: '2024-01-15',
      dueDate: '2024-12-15',
      totalAmount: 5200,
      status: 'pending',
      description: 'Annual property tax assessment for downtown commercial property.',
      installments: [
        {
          label: t('propertyTax.installment.march'),
          dueDate: '2024-03-15',
          amount: 1300,
          paidAmount: 1300,
          paidDate: '2024-03-10'
        },
        {
          label: t('propertyTax.installment.june'),
          dueDate: '2024-06-15',
          amount: 1300,
          paidAmount: 1300,
          paidDate: '2024-06-10'
        },
        {
          label: t('propertyTax.installment.september'),
          dueDate: '2024-09-15',
          amount: 1300,
          paidAmount: 1000,
          paidDate: '2024-09-05'
        },
        {
          label: t('propertyTax.installment.december'),
          dueDate: '2024-12-15',
          amount: 1300,
          paidAmount: 0,
          paidDate: ''
        }
      ]
    })
  } catch (err) {
    error.value = 'Failed to load tax notice data'
    console.error('Error loading notice:', err)
  } finally {
    loading.value = false
  }
}

async function submitForm(): Promise<void> {
  if (!validateForm()) return

  isSubmitting.value = true

  try {
    // Mock API call - replace with actual API implementation
    await new Promise(resolve => setTimeout(resolve, 1000))

    console.log('Updating tax notice:', form)
    
    // Show success message
    alert(t('propertyTax.updateSuccess'))
    
    // Navigate back to detail view
    router.push({ name: 'property-tax-notices-detail', params: { id: route.params.id } })
  } catch (error) {
    console.error('Error updating tax notice:', error)
    alert('Error updating tax notice')
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  loadNoticeData()
})
</script>