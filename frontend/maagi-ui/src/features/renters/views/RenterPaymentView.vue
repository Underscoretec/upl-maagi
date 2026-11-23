<template>
  <SmartRoleWrapper v-if="useUnifiedRoles" :profile="UIProfile.RENTER_PORTAL">
    <!-- Future unified role implementation -->
    <div class="unified-renter-payment">
      <h1>{{ t('payment.title') }}</h1>
      <!-- Unified role system will be implemented here -->
    </div>
  </SmartRoleWrapper>
  
  <div v-else class="legacy-renter-payment p-6 max-w-4xl mx-auto">
    <div class="mb-8">
      <h1 class="text-3xl font-bold text-gray-900">{{ t('payment.title') }}</h1>
      <p class="mt-2 text-gray-600">{{ t('payment.subtitle') }}</p>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
      <span class="ml-3 text-gray-600">Loading payment information...</span>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-md p-4 mb-6">
      <div class="flex">
        <svg class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
          <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
        </svg>
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">{{ error }}</h3>
        </div>
      </div>
    </div>

    <!-- Current Lease Balance -->
    <div v-else class="space-y-8">
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-xl font-semibold text-gray-900 mb-6">{{ t('payment.currentBalance') }}</h2>
        
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-6">
          <div class="text-center">
            <div class="text-3xl font-bold text-primary-600">${{ formatAmount(paymentInfo.currentRent) }}</div>
            <div class="text-sm text-gray-500">{{ t('payment.monthlyRent') }}</div>
          </div>
          <div class="text-center">
            <div class="text-3xl font-bold" :class="paymentInfo.balanceDue > 0 ? 'text-red-600' : 'text-green-600'">
              ${{ formatAmount(paymentInfo.balanceDue) }}
            </div>
            <div class="text-sm text-gray-500">{{ t('payment.balanceDue') }}</div>
          </div>
          <div class="text-center">
            <div class="text-3xl font-bold text-gray-900">${{ formatAmount(paymentInfo.totalDue) }}</div>
            <div class="text-sm text-gray-500">{{ t('payment.totalDue') }}</div>
          </div>
        </div>

        <div v-if="paymentInfo.dueDate" class="text-center p-4 bg-yellow-50 rounded-md">
          <p class="text-sm text-yellow-800">
            <strong>{{ t('payment.nextDueDate') }}:</strong> {{ formatDate(paymentInfo.dueDate) }}
          </p>
        </div>
      </div>

      <!-- Payment Form -->
      <div class="bg-white rounded-lg shadow p-6">
        <h2 class="text-xl font-semibold text-gray-900 mb-6">{{ t('payment.makePayment') }}</h2>
        
        <form @submit.prevent="submitPayment" class="space-y-6">
          <!-- Payment Amount -->
          <div>
            <label for="amount" class="block text-sm font-medium text-gray-700">
              {{ t('payment.amount') }} <span class="text-red-500">*</span>
            </label>
            <div class="mt-1 relative rounded-md shadow-sm">
              <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                <span class="text-gray-500 sm:text-sm">$</span>
              </div>
              <input
                v-model.number="form.amount"
                type="number"
                id="amount"
                step="0.01"
                min="0"
                :max="paymentInfo.totalDue"
                required
                class="pl-7 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
                :placeholder="formatAmount(paymentInfo.totalDue)"
              />
            </div>
            <p class="mt-1 text-xs text-gray-500">
              {{ t('payment.maxAmount') }}: ${{ formatAmount(paymentInfo.totalDue) }}
            </p>
          </div>

          <!-- Quick Amount Buttons -->
          <div>
            <p class="text-sm font-medium text-gray-700 mb-2">{{ t('payment.quickAmounts') }}:</p>
            <div class="flex flex-wrap gap-2">
              <button
                type="button"
                @click="form.amount = paymentInfo.currentRent"
                class="px-3 py-1 text-sm bg-gray-100 text-gray-700 rounded-md hover:bg-gray-200"
              >
                {{ t('payment.monthlyRent') }} (${{ formatAmount(paymentInfo.currentRent) }})
              </button>
              <button
                v-if="paymentInfo.balanceDue > 0"
                type="button"
                @click="form.amount = paymentInfo.balanceDue"
                class="px-3 py-1 text-sm bg-yellow-100 text-yellow-700 rounded-md hover:bg-yellow-200"
              >
                {{ t('payment.pastDue') }} (${{ formatAmount(paymentInfo.balanceDue) }})
              </button>
              <button
                type="button"
                @click="form.amount = paymentInfo.totalDue"
                class="px-3 py-1 text-sm bg-primary-100 text-primary-700 rounded-md hover:bg-primary-200"
              >
                {{ t('payment.payFull') }} (${{ formatAmount(paymentInfo.totalDue) }})
              </button>
            </div>
          </div>

          <!-- Payment Method -->
          <div>
            <label for="paymentMethod" class="block text-sm font-medium text-gray-700">
              {{ t('payment.paymentMethod') }} <span class="text-red-500">*</span>
            </label>
            <select
              v-model="form.paymentMethod"
              id="paymentMethod"
              required
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            >
              <option value="">{{ t('payment.selectMethod') }}</option>
              <option value="credit_card">{{ t('payment.methods.creditCard') }}</option>
              <option value="debit_card">{{ t('payment.methods.debitCard') }}</option>
              <option value="bank_transfer">{{ t('payment.methods.bankTransfer') }}</option>
              <option value="ach">{{ t('payment.methods.ach') }}</option>
            </select>
          </div>

          <!-- Payment Date -->
          <div>
            <label for="paymentDate" class="block text-sm font-medium text-gray-700">
              {{ t('payment.paymentDate') }}
            </label>
            <input
              v-model="form.paymentDate"
              type="date"
              id="paymentDate"
              :min="today"
              :max="futureDate"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
            />
            <p class="mt-1 text-xs text-gray-500">{{ t('payment.scheduledNote') }}</p>
          </div>

          <!-- Payment Notes -->
          <div>
            <label for="notes" class="block text-sm font-medium text-gray-700">
              {{ t('payment.notes') }}
            </label>
            <textarea
              v-model="form.notes"
              id="notes"
              rows="3"
              class="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500"
              :placeholder="t('payment.notesPlaceholder')"
            ></textarea>
          </div>

          <!-- Auto-pay Option -->
          <div class="flex items-center">
            <input
              v-model="form.enableAutoPay"
              type="checkbox"
              id="autoPay"
              class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
            />
            <label for="autoPay" class="ml-2 block text-sm text-gray-900">
              {{ t('payment.enableAutoPay') }}
            </label>
          </div>

          <!-- Submit Buttons -->
          <div class="flex justify-end space-x-3 pt-6 border-t">
            <router-link
              :to="{ name: 'renter-dashboard' }"
              class="px-4 py-2 border border-gray-300 rounded-md text-sm font-medium text-gray-700 hover:bg-gray-50"
            >
              {{ t('common.cancel') }}
            </router-link>
            <button
              type="submit"
              :disabled="submitting"
              class="inline-flex items-center px-4 py-2 border border-transparent rounded-md text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50"
            >
              <div v-if="submitting" class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
              {{ submitting ? t('payment.processing') : t('payment.submitPayment') }}
            </button>
          </div>
        </form>
      </div>

      <!-- Recent Payments -->
      <div v-if="recentPayments.length > 0" class="bg-white rounded-lg shadow p-6">
        <h2 class="text-xl font-semibold text-gray-900 mb-6">{{ t('payment.recentPayments') }}</h2>
        
        <div class="overflow-hidden">
          <table class="min-w-full divide-y divide-gray-200">
            <thead class="bg-gray-50">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('payment.table.date') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('payment.table.amount') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('payment.table.method') }}
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {{ t('payment.table.status') }}
                </th>
              </tr>
            </thead>
            <tbody class="bg-white divide-y divide-gray-200">
              <tr v-for="payment in recentPayments" :key="payment.id">
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                  {{ formatDate(payment.date) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900">
                  ${{ formatAmount(payment.amount) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                  {{ t(`payment.methods.${payment.method}`) }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span 
                    class="inline-flex px-2 py-1 text-xs font-semibold rounded-full"
                    :class="{
                      'bg-green-100 text-green-800': payment.status === 'completed',
                      'bg-yellow-100 text-yellow-800': payment.status === 'pending',
                      'bg-red-100 text-red-800': payment.status === 'failed'
                    }"
                  >
                    {{ t(`payment.status.${payment.status}`) }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Success Message -->
      <div v-if="successMessage" class="bg-green-50 border border-green-200 rounded-md p-4">
        <div class="flex">
          <svg class="h-5 w-5 text-green-400" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
          </svg>
          <div class="ml-3">
            <h3 class="text-sm font-medium text-green-800">{{ successMessage }}</h3>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useRoleAwareI18n } from '@/composables/useRoleAwareI18n'
import { formatCalendarDate } from '@/utils/date'
import { useUserContext } from '@/composables/useUserContext'
import { useOptimizedRoleSystem } from '@/composables/useOptimizedRoleSystem'
import SmartRoleWrapper from '@/components/adaptive/SmartRoleWrapper.vue'
import { UIProfile } from '@/types/auth'
import * as paymentApi from '@/features/renters/services/paymentApi'
import * as leaseApi from '@/services/leaseApi'

const router = useRouter()
const { t } = useRoleAwareI18n()
const { userFullName } = useUserContext()
const { currentProfile } = useOptimizedRoleSystem()

// Feature flag for unified roles (defaults to false for fallback)
const useUnifiedRoles = computed(() => false)

// Data
const loading = ref(true)
const submitting = ref(false)
const error = ref<string | null>(null)
const successMessage = ref<string | null>(null)

interface PaymentInfo {
  currentRent: number
  balanceDue: number
  totalDue: number
  dueDate: string | null
  propertyId: string
}

interface RecentPayment {
  id: string
  date: string
  amount: number
  method: string
  status: string
}

const paymentInfo = ref<PaymentInfo>({
  currentRent: 0,
  balanceDue: 0,
  totalDue: 0,
  dueDate: null,
  propertyId: ''
})

const recentPayments = ref<RecentPayment[]>([])

const form = ref({
  amount: 0,
  paymentMethod: '',
  paymentDate: new Date().toISOString().split('T')[0],
  notes: '',
  enableAutoPay: false
})

// Computed
const today = computed(() => new Date().toISOString().split('T')[0])
const futureDate = computed(() => {
  const future = new Date()
  future.setMonth(future.getMonth() + 1)
  return future.toISOString().split('T')[0]
})

// Methods
const formatAmount = (amount: number): string => {
  return amount.toFixed(2)
}

const formatDate = (dateString: string): string => {
  return formatCalendarDate(dateString)
}

const loadPaymentInfo = async () => {
  loading.value = true
  error.value = null
  
  try {
    // Get current lease information
    const leaseResponse = await leaseApi.leaseApi.getLeases()
    
    if (leaseResponse.leases && leaseResponse.leases.length > 0) {
      const lease = leaseResponse.leases[0]
      paymentInfo.value.propertyId = lease.propertyId
      
      // Get payment information
      const paymentResponse = await paymentApi.paymentApi.getPaymentInfo(lease.propertyId)
      
      paymentInfo.value = {
        currentRent: paymentResponse.currentRent || 1200,
        balanceDue: paymentResponse.balanceDue || 0,
        totalDue: paymentResponse.totalDue || paymentResponse.currentRent || 1200,
        dueDate: paymentResponse.dueDate,
        propertyId: lease.propertyId
      }
      
      // Set default payment amount to total due
      form.value.amount = paymentInfo.value.totalDue
      
      // Load recent payments
      const historyResponse = await paymentApi.paymentApi.getPaymentHistory()
      recentPayments.value = historyResponse.payments || []
      
    } else {
      error.value = 'No active lease found. Please contact your property manager.'
    }
  } catch (err) {
    console.error('Failed to load payment information:', err)
    error.value = 'Unable to load payment information. Please try again later.'
  } finally {
    loading.value = false
  }
}

const submitPayment = async () => {
  if (!form.value.amount || !form.value.paymentMethod) {
    error.value = 'Please fill in all required fields.'
    return
  }
  
  if (form.value.amount > paymentInfo.value.totalDue) {
    error.value = `Payment amount cannot exceed $${formatAmount(paymentInfo.value.totalDue)}`
    return
  }
  
  submitting.value = true
  error.value = null
  successMessage.value = null
  
  try {
    const paymentData = {
      propertyId: paymentInfo.value.propertyId,
      amount: form.value.amount,
      paymentMethod: form.value.paymentMethod,
      paymentDate: form.value.paymentDate,
      notes: form.value.notes,
      enableAutoPay: form.value.enableAutoPay
    }
    
    await paymentApi.paymentApi.submitPayment(paymentData)
    
    successMessage.value = `Payment of $${formatAmount(form.value.amount)} has been submitted successfully!`
    
    // Reset form
    form.value = {
      amount: paymentInfo.value.totalDue,
      paymentMethod: '',
      paymentDate: new Date().toISOString().split('T')[0],
      notes: '',
      enableAutoPay: false
    }
    
    // Reload payment info and history
    setTimeout(() => {
      loadPaymentInfo()
      successMessage.value = null
    }, 3000)
    
  } catch (err) {
    console.error('Payment submission failed:', err)
    error.value = 'Payment submission failed. Please try again or contact support.'
  } finally {
    submitting.value = false
  }
}

// Lifecycle
onMounted(() => {
  loadPaymentInfo()
})
</script>

<style scoped>
.legacy-renter-payment {
  /* Additional styling can be added here */
}
</style>