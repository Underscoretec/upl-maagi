<template>
  <div class="payment-history-item px-6 py-4 hover:bg-gray-50 transition-colors duration-200">
    <div class="flex items-center justify-between">
      <!-- Payment Info -->
      <div class="flex-1">
        <div class="flex items-start justify-between">
          <!-- Main Payment Details -->
          <div class="flex-1 min-w-0">
            <div class="flex items-center mb-2">
              <component
                :is="statusIcon"
                class="h-5 w-5 mr-2 flex-shrink-0"
                :class="statusIconClasses"
              />
              <div class="min-w-0 flex-1">
                <h4 class="text-sm font-medium text-gray-900 truncate">{{ payment.description }}</h4>
                <div class="flex items-center mt-1 space-x-4 text-xs text-gray-500">
                  <span>
                    <CalendarDaysIcon class="h-3 w-3 inline mr-1" />
                    {{ formattedDate }}
                  </span>
                  
                  <span v-if="payment.payment_reference">
                    <HashtagIcon class="h-3 w-3 inline mr-1" />
                    {{ payment.payment_reference }}
                  </span>
                  
                  <span>
                    <PaymentMethodIcon 
                      :method="payment.payment_method"
                      size="sm"
                      class="inline mr-1"
                    />
                    {{ paymentMethodDisplay }}
                  </span>
                </div>
              </div>
            </div>
            
            <!-- Property Info -->
            <div v-if="payment.property_address" class="text-xs text-gray-400 ml-7">
              <BuildingOfficeIcon class="h-3 w-3 inline mr-1" />
              {{ payment.property_address }}
              <span v-if="payment.unit_number"> - {{ payment.unit_number }}</span>
            </div>
          </div>
          
          <!-- Amount and Status -->
          <div class="flex items-center space-x-4 ml-4 flex-shrink-0">
            <!-- Status Badge -->
            <span 
              class="px-2 py-1 text-xs font-semibold rounded-full"
              :class="statusBadgeClasses"
            >
              {{ statusText }}
            </span>
            
            <!-- Amount -->
            <div class="text-right">
              <div class="text-base font-semibold" :class="amountClasses">
                {{ formattedAmount }}
              </div>
              <div class="text-xs text-gray-500">{{ payment.amount.currency.toUpperCase() }}</div>
            </div>
          </div>
        </div>
        
        <!-- Processing Info -->
        <div 
          v-if="showProcessingInfo"
          class="ml-7 mt-2 p-2 bg-blue-50 border border-blue-200 rounded-md"
        >
          <div class="flex items-start">
            <ClockIcon class="h-4 w-4 text-blue-500 mt-0.5 mr-2 flex-shrink-0" />
            <div class="text-xs text-blue-700">
              <p class="font-medium">{{ processingMessage }}</p>
              <p v-if="estimatedCompletion">{{ estimatedCompletion }}</p>
            </div>
          </div>
        </div>
        
        <!-- Failure Info -->
        <div 
          v-if="payment.status === 'failed'"
          class="ml-7 mt-2 p-2 bg-red-50 border border-red-200 rounded-md"
        >
          <div class="flex items-start">
            <ExclamationTriangleIcon class="h-4 w-4 text-red-500 mt-0.5 mr-2 flex-shrink-0" />
            <div class="text-xs text-red-700">
              <p class="font-medium">{{ $t('renter.payment.paymentFailed') }}</p>
              <p v-if="payment.failure_reason">{{ payment.failure_reason }}</p>
            </div>
          </div>
        </div>
        
        <!-- Refund Info -->
        <div 
          v-if="payment.status === 'refunded'"
          class="ml-7 mt-2 p-2 bg-purple-50 border border-purple-200 rounded-md"
        >
          <div class="flex items-start">
            <ArrowUturnLeftIcon class="h-4 w-4 text-purple-500 mt-0.5 mr-2 flex-shrink-0" />
            <div class="text-xs text-purple-700">
              <p class="font-medium">{{ $t('renter.payment.refundProcessed') }}</p>
              <p v-if="payment.refunded_at">
                {{ $t('renter.payment.refundDate', { date: formattedRefundDate }) }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <!-- Actions -->
    <div class="flex justify-end mt-3 space-x-2">
      <button
        v-if="payment.status === 'completed'"
        @click="$emit('view-receipt', payment.id)"
        class="px-3 py-1.5 text-xs font-medium text-blue-700 bg-blue-100 rounded-md hover:bg-blue-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors duration-200"
      >
        <EyeIcon class="h-3 w-3 mr-1" />
        {{ $t('renter.payment.viewReceipt') }}
      </button>
      
      <button
        v-if="payment.status === 'completed'"
        @click="$emit('download-receipt', payment.id)"
        class="px-3 py-1.5 text-xs font-medium text-green-700 bg-green-100 rounded-md hover:bg-green-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500 transition-colors duration-200"
      >
        <ArrowDownTrayIcon class="h-3 w-3 mr-1" />
        {{ $t('renter.payment.downloadReceipt') }}
      </button>
      
      <button
        @click="$emit('view-details', payment.id)"
        class="px-3 py-1.5 text-xs font-medium text-gray-700 bg-gray-100 rounded-md hover:bg-gray-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-gray-500 transition-colors duration-200"
      >
        <InformationCircleIcon class="h-3 w-3 mr-1" />
        {{ $t('common.details') }}
      </button>
      
      <button
        v-if="payment.status === 'failed'"
        @click="$emit('retry-payment', payment.id)"
        class="px-3 py-1.5 text-xs font-medium text-red-700 bg-red-100 rounded-md hover:bg-red-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-red-500 transition-colors duration-200"
      >
        <ArrowPathIcon class="h-3 w-3 mr-1" />
        {{ $t('renter.payment.retry') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { formatCalendarDate, formatTimestamp } from '@/utils/date'
import {
  CalendarDaysIcon,
  HashtagIcon,
  BuildingOfficeIcon,
  ClockIcon,
  ExclamationTriangleIcon,
  ArrowUturnLeftIcon,
  EyeIcon,
  ArrowDownTrayIcon,
  InformationCircleIcon,
  ArrowPathIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import { useI18n } from 'vue-i18n'
import PaymentMethodIcon from './PaymentMethodIcon.vue'
import type { Payment } from '@/types/payments'

interface Props {
  payment: Payment
}

interface Emits {
  (event: 'view-receipt', paymentId: string): void
  (event: 'download-receipt', paymentId: string): void
  (event: 'view-details', paymentId: string): void
  (event: 'retry-payment', paymentId: string): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()
const { t } = useI18n()

// Status information
const statusIcon = computed(() => {
  switch (props.payment.status) {
    case 'completed':
      return CheckCircleIcon
    case 'processing':
    case 'pending':
      return ClockIcon
    case 'failed':
    case 'cancelled':
      return XCircleIcon
    case 'refunded':
      return ArrowUturnLeftIcon
    case 'disputed':
      return ExclamationCircleIcon
    default:
      return ClockIcon
  }
})

const statusIconClasses = computed(() => {
  switch (props.payment.status) {
    case 'completed':
      return 'text-green-500'
    case 'processing':
    case 'pending':
      return 'text-blue-500'
    case 'failed':
    case 'cancelled':
      return 'text-red-500'
    case 'refunded':
      return 'text-purple-500'
    case 'disputed':
      return 'text-orange-500'
    default:
      return 'text-gray-500'
  }
})

const statusBadgeClasses = computed(() => {
  switch (props.payment.status) {
    case 'completed':
      return 'bg-green-100 text-green-800'
    case 'processing':
    case 'pending':
      return 'bg-blue-100 text-blue-800'
    case 'failed':
    case 'cancelled':
      return 'bg-red-100 text-red-800'
    case 'refunded':
      return 'bg-purple-100 text-purple-800'
    case 'disputed':
      return 'bg-orange-100 text-orange-800'
    default:
      return 'bg-gray-100 text-gray-800'
  }
})

const statusText = computed(() => {
  return t(`renter.payment.status.${props.payment.status}`)
})

const amountClasses = computed(() => {
  switch (props.payment.status) {
    case 'completed':
      return 'text-green-900'
    case 'processing':
    case 'pending':
      return 'text-blue-900'
    case 'failed':
    case 'cancelled':
      return 'text-red-900'
    case 'refunded':
      return 'text-purple-900'
    default:
      return 'text-gray-900'
  }
})

const showProcessingInfo = computed(() => {
  return ['processing', 'pending'].includes(props.payment.status)
})

// Formatting
const formattedAmount = computed(() => {
  const formatter = new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: props.payment.amount.currency,
    minimumFractionDigits: 0,
    maximumFractionDigits: 2
  })
  
  return formatter.format(props.payment.amount.amount).replace(/^[A-Z]{3}\s?/, '')
})

const formattedDate = computed(() => {
  const date = new Date(props.payment.completed_at || props.payment.initiated_at)
  return formatTimestamp(date, { format: { month: 'short', day: 'numeric', year: date.getFullYear() !== new Date().getFullYear() ? 'numeric' : undefined, hour: '2-digit', minute: '2-digit' } })
})

const formattedRefundDate = computed(() => {
  if (!props.payment.refunded_at) return ''
  const date = new Date(props.payment.refunded_at)
  return formatCalendarDate(date, { format: { month: 'short', day: 'numeric', year: date.getFullYear() !== new Date().getFullYear() ? 'numeric' : undefined } })
})

const paymentMethodDisplay = computed(() => {
  const method = props.payment.payment_method
  
  switch (method) {
    case 'card':
      return props.payment.card_last_four 
        ? `Card •••• ${props.payment.card_last_four}`
        : t('renter.payment.methods.card')
    case 'bank_transfer':
      return t('renter.payment.methods.bankTransfer')
    case 'orange_money':
      return t('renter.payment.methods.orangeMoney')
    case 'wave':
      return t('renter.payment.methods.wave')
    case 'mtn_momo':
      return t('renter.payment.methods.mtnMomo')
    default:
      return t('renter.payment.methods.other')
  }
})

const processingMessage = computed(() => {
  switch (props.payment.status) {
    case 'processing':
      return t('renter.payment.statusMessages.processing')
    case 'pending':
      return t('renter.payment.statusMessages.pending')
    default:
      return ''
  }
})

const estimatedCompletion = computed(() => {
  if (!showProcessingInfo.value) return ''
  
  const method = props.payment.payment_method
  
  switch (method) {
    case 'card':
      return t('renter.payment.estimatedTime.card')
    case 'bank_transfer':
      return t('renter.payment.estimatedTime.bankTransfer')
    case 'orange_money':
    case 'wave':
    case 'mtn_momo':
      return t('renter.payment.estimatedTime.mobileMoney')
    default:
      return t('renter.payment.estimatedTime.default')
  }
})
</script>

<style scoped>
.payment-history-item {
  transition: all 0.2s ease-in-out;
}

.payment-history-item:hover {
  background-color: rgb(249 250 251);
}

/* Button hover effects */
button:hover {
  transform: translateY(-1px);
}

button:active {
  transform: translateY(0);
}

/* Mobile responsiveness */
@media (max-width: 640px) {
  .payment-history-item {
    padding: 1rem;
  }
  
  .flex.items-center.justify-between {
    flex-direction: column;
    align-items: flex-start;
  }
  
  .flex.items-center.space-x-4 {
    width: 100%;
    margin-top: 0.75rem;
    margin-left: 0;
    justify-content: space-between;
  }
  
  .flex.justify-end.space-x-2 {
    justify-content: flex-start;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
  
  .flex.items-center.mt-1.space-x-4 {
    flex-direction: column;
    align-items: flex-start;
    space-x: 0;
    gap: 0.25rem;
  }
  
  .text-right {
    text-align: left;
  }
}

/* Focus styles for accessibility */
button:focus {
  outline: 2px solid rgb(59 130 246);
  outline-offset: 2px;
}

/* Smooth transitions */
.transition-colors {
  transition-property: color, background-color, border-color;
  transition-timing-function: cubic-bezier(0.4, 0, 0.2, 1);
  transition-duration: 200ms;
}
</style>