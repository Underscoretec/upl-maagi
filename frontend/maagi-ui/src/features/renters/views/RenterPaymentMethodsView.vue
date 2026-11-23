<template>
  <div class="renter-payment-methods p-6 space-y-6">
    <!-- Page Header -->
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">{{ $t('renter.payment.methods.title') }}</h1>
        <p class="text-sm text-gray-600 mt-1">{{ $t('renter.payment.methods.subtitle') }}</p>
      </div>
      <div class="flex space-x-3">
        <button
          @click="showAddMethodModal = true"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
        >
          <PlusIcon class="h-4 w-4 mr-2" />
          {{ $t('renter.payment.methods.addNew') }}
        </button>
      </div>
    </div>

    <!-- Security Notice -->
    <div class="bg-blue-50 border border-blue-200 rounded-lg p-4">
      <div class="flex">
        <ShieldCheckIcon class="h-5 w-5 text-blue-500 flex-shrink-0" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-blue-800">{{ $t('renter.payment.methods.securityNotice') }}</h3>
          <p class="mt-1 text-sm text-blue-700">{{ $t('renter.payment.methods.securityMessage') }}</p>
        </div>
      </div>
    </div>

    <!-- Error Alert -->
    <div 
      v-if="error"
      class="rounded-md bg-red-50 p-4 border border-red-200"
    >
      <div class="flex">
        <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-red-800">{{ $t('common.error') }}</h3>
          <p class="mt-1 text-sm text-red-700">{{ error.message }}</p>
          <div class="mt-3">
            <button
              @click="clearError"
              class="text-sm bg-red-100 text-red-800 rounded px-2 py-1 hover:bg-red-200"
            >
              {{ $t('common.dismiss') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div 
      v-if="loading && !hasLoadedData"
      class="animate-pulse space-y-4"
    >
      <div v-for="i in 3" :key="i" class="bg-gray-200 rounded-lg h-32"></div>
    </div>

    <!-- Payment Methods Grid -->
    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <!-- Payment Method Cards -->
      <div
        v-for="method in paymentMethods"
        :key="method.id"
        class="payment-method-card bg-white rounded-lg shadow border p-6 relative"
        :class="{ 'ring-2 ring-green-500': method.is_default }"
      >
        <!-- Default Badge -->
        <div v-if="method.is_default" class="absolute top-4 right-4">
          <span class="px-2 py-1 text-xs font-semibold bg-green-100 text-green-800 rounded-full">
            {{ $t('renter.payment.methods.default') }}
          </span>
        </div>

        <!-- Method Icon and Type -->
        <div class="flex items-center mb-4">
          <PaymentMethodIcon 
            :method="method.method"
            size="lg"
            variant="colored"
            class="mr-3"
          />
          <div>
            <h3 class="text-lg font-medium text-gray-900">{{ getMethodTypeLabel(method.method) }}</h3>
            <p class="text-sm text-gray-600">{{ method.name || method.display_name }}</p>
          </div>
        </div>

        <!-- Method Details -->
        <div class="space-y-2 mb-4">
          <!-- Card Details -->
          <div v-if="method.method === 'card'" class="text-sm text-gray-600">
            <div class="flex items-center">
              <CreditCardIcon class="h-4 w-4 mr-2 text-gray-400" />
              <span>•••• •••• •••• {{ method.last_four }}</span>
            </div>
            <div class="flex items-center mt-1">
              <CalendarDaysIcon class="h-4 w-4 mr-2 text-gray-400" />
              <span>{{ $t('renter.payment.methods.expires') }} {{ method.expiry_month }}/{{ method.expiry_year }}</span>
            </div>
          </div>

          <!-- Bank Transfer Details -->
          <div v-else-if="method.method === 'bank_transfer'" class="text-sm text-gray-600">
            <div class="flex items-center">
              <BuildingLibraryIcon class="h-4 w-4 mr-2 text-gray-400" />
              <span>{{ method.account_name }}</span>
            </div>
            <div v-if="method.account_last_four" class="flex items-center mt-1">
              <HashtagIcon class="h-4 w-4 mr-2 text-gray-400" />
              <span>•••• {{ method.account_last_four }}</span>
            </div>
          </div>

          <!-- Mobile Money Details -->
          <div v-else-if="['orange_money', 'wave', 'mtn_momo'].includes(method.method)" class="text-sm text-gray-600">
            <div class="flex items-center">
              <DevicePhoneMobileIcon class="h-4 w-4 mr-2 text-gray-400" />
              <span>{{ method.phone_number }}</span>
            </div>
          </div>

          <!-- Verification Status -->
          <div class="flex items-center mt-2">
            <component
              :is="method.is_verified ? CheckCircleIcon : ExclamationCircleIcon"
              class="h-4 w-4 mr-1"
              :class="method.is_verified ? 'text-green-500' : 'text-yellow-500'"
            />
            <span class="text-xs" :class="method.is_verified ? 'text-green-700' : 'text-yellow-700'">
              {{ method.is_verified ? $t('renter.payment.methods.verified') : $t('renter.payment.methods.unverified') }}
            </span>
          </div>
        </div>

        <!-- Actions -->
        <div class="flex space-x-2">
          <button
            v-if="!method.is_default"
            @click="setAsDefault(method.id)"
            :disabled="settingDefault === method.id"
            class="flex-1 px-3 py-2 text-xs font-medium text-blue-700 bg-blue-100 rounded-md hover:bg-blue-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
          >
            <StarIcon class="h-3 w-3 mr-1 inline" />
            {{ $t('renter.payment.methods.setDefault') }}
          </button>
          
          <button
            @click="editMethod(method)"
            class="px-3 py-2 text-xs font-medium text-gray-700 bg-gray-100 rounded-md hover:bg-gray-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-gray-500"
          >
            <PencilIcon class="h-3 w-3 mr-1 inline" />
            {{ $t('common.edit') }}
          </button>
          
          <button
            @click="confirmDelete(method)"
            :disabled="method.is_default"
            class="px-3 py-2 text-xs font-medium text-red-700 bg-red-100 rounded-md hover:bg-red-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <TrashIcon class="h-3 w-3 mr-1 inline" />
            {{ $t('common.delete') }}
          </button>
        </div>
      </div>

      <!-- Add Payment Method Card -->
      <button
        @click="showAddMethodModal = true"
        class="payment-method-card bg-gray-50 border-2 border-dashed border-gray-300 rounded-lg p-6 hover:bg-gray-100 hover:border-gray-400 transition-colors duration-200 flex flex-col items-center justify-center text-gray-600 hover:text-gray-800"
      >
        <PlusCircleIcon class="h-12 w-12 mb-3" />
        <span class="text-sm font-medium">{{ $t('renter.payment.methods.addNew') }}</span>
        <span class="text-xs text-gray-500 mt-1">{{ $t('renter.payment.methods.supportedMethods') }}</span>
      </button>
    </div>

    <!-- Empty State -->
    <div v-if="!loading && paymentMethods.length === 0" class="text-center py-12 bg-white rounded-lg shadow border">
      <CreditCardIcon class="h-12 w-12 text-gray-300 mx-auto mb-4" />
      <h3 class="text-lg font-medium text-gray-900 mb-2">{{ $t('renter.payment.methods.noMethods') }}</h3>
      <p class="text-sm text-gray-500 mb-6">{{ $t('renter.payment.methods.noMethodsMessage') }}</p>
      <button
        @click="showAddMethodModal = true"
        class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
      >
        <PlusIcon class="h-4 w-4 mr-2" />
        {{ $t('renter.payment.methods.addFirst') }}
      </button>
    </div>

    <!-- Add/Edit Payment Method Modal -->
    <PaymentMethodModal
      v-if="showAddMethodModal || editingMethod"
      :visible="showAddMethodModal || !!editingMethod"
      :method="editingMethod"
      @save="handleSaveMethod"
      @cancel="handleCancelModal"
    />

    <!-- Delete Confirmation Modal -->
    <ConfirmationModal
      v-if="deletingMethod"
      :visible="!!deletingMethod"
      :title="$t('renter.payment.methods.deleteTitle')"
      :message="$t('renter.payment.methods.deleteMessage', { method: deletingMethod?.display_name })"
      :confirm-text="$t('common.delete')"
      :cancel-text="$t('common.cancel')"
      variant="danger"
      @confirm="handleDeleteMethod"
      @cancel="deletingMethod = null"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  PlusIcon,
  PlusCircleIcon,
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  CreditCardIcon,
  CalendarDaysIcon,
  BuildingLibraryIcon,
  HashtagIcon,
  DevicePhoneMobileIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  StarIcon,
  PencilIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import { useI18n } from 'vue-i18n'
import { usePayments } from '../composables/usePayments'
import PaymentMethodIcon from '../components/payment/PaymentMethodIcon.vue'
import PaymentMethodModal from '../components/payment/PaymentMethodModal.vue'
import ConfirmationModal from '@/components/common/ConfirmationModal.vue'
import type { PaymentMethodDetails } from '@/types/payments'

const router = useRouter()
const { t } = useI18n()

// Initialize payments composable
const {
  state,
  fetchPaymentMethods,
  addPaymentMethod,
  updatePaymentMethod,
  deletePaymentMethod,
  setDefaultPaymentMethod,
  clearError
} = usePayments()

// Local state
const showAddMethodModal = ref(false)
const editingMethod = ref<PaymentMethodDetails | null>(null)
const deletingMethod = ref<PaymentMethodDetails | null>(null)
const settingDefault = ref<string | null>(null)

// Computed properties
const paymentMethods = computed(() => state.payment_methods)
const loading = computed(() => state.loading)
const error = computed(() => state.error)
const hasLoadedData = computed(() => state.has_loaded_initial_data)

// Methods
const getMethodTypeLabel = (method: string): string => {
  const labels: Record<string, string> = {
    card: t('renter.payment.methods.card'),
    bank_transfer: t('renter.payment.methods.bankTransfer'),
    orange_money: t('renter.payment.methods.orangeMoney'),
    wave: t('renter.payment.methods.wave'),
    mtn_momo: t('renter.payment.methods.mtnMomo'),
    crypto: t('renter.payment.methods.crypto'),
    cash: t('renter.payment.methods.cash'),
    check: t('renter.payment.methods.check')
  }
  
  return labels[method] || method
}

const setAsDefault = async (methodId: string): Promise<void> => {
  settingDefault.value = methodId
  
  try {
    await setDefaultPaymentMethod(methodId)
    // Show success notification
    console.log('Payment method set as default')
  } catch (error) {
    console.error('Failed to set default payment method:', error)
  } finally {
    settingDefault.value = null
  }
}

const editMethod = (method: PaymentMethodDetails): void => {
  editingMethod.value = method
}

const confirmDelete = (method: PaymentMethodDetails): void => {
  if (!method.is_default) {
    deletingMethod.value = method
  }
}

const handleSaveMethod = async (methodData: any): Promise<void> => {
  try {
    if (editingMethod.value) {
      await updatePaymentMethod(editingMethod.value.id, methodData)
    } else {
      await addPaymentMethod(methodData)
    }
    
    showAddMethodModal.value = false
    editingMethod.value = null
    
    // Show success notification
    console.log('Payment method saved successfully')
  } catch (error) {
    console.error('Failed to save payment method:', error)
  }
}

const handleCancelModal = (): void => {
  showAddMethodModal.value = false
  editingMethod.value = null
}

const handleDeleteMethod = async (): Promise<void> => {
  if (!deletingMethod.value) return
  
  try {
    await deletePaymentMethod(deletingMethod.value.id)
    deletingMethod.value = null
    
    // Show success notification
    console.log('Payment method deleted successfully')
  } catch (error) {
    console.error('Failed to delete payment method:', error)
  }
}

// Lifecycle
onMounted(async () => {
  await fetchPaymentMethods()
})
</script>

<style scoped>
.renter-payment-methods {
  min-height: 100vh;
}

.payment-method-card {
  transition: all 0.2s ease-in-out;
}

.payment-method-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 10px 25px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05);
}

/* Default card ring animation */
@keyframes pulse-green {
  0%, 100% {
    box-shadow: 0 0 0 0 rgba(34, 197, 94, 0.4);
  }
  50% {
    box-shadow: 0 0 0 8px rgba(34, 197, 94, 0);
  }
}

.ring-2.ring-green-500 {
  animation: pulse-green 2s infinite;
}

/* Loading animation */
@keyframes pulse {
  0%, 100% {
    opacity: 1;
  }
  50% {
    opacity: 0.5;
  }
}

.animate-pulse {
  animation: pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite;
}

/* Responsive adjustments */
@media (max-width: 768px) {
  .renter-payment-methods {
    padding: 1rem;
  }
  
  .grid.grid-cols-1.md\\:grid-cols-2.lg\\:grid-cols-3 {
    grid-template-columns: 1fr;
  }
}

/* Button hover effects */
button:hover:not(:disabled) {
  transform: translateY(-1px);
}

button:active:not(:disabled) {
  transform: translateY(0);
}

/* Focus styles */
button:focus {
  outline: 2px solid rgb(59 130 246);
  outline-offset: 2px;
}
</style>