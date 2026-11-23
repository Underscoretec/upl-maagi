<template>
  <div class="p-6 max-w-xl mx-auto">
    <div class="mb-6 text-center">
      <h1 class="text-2xl font-bold text-gray-900">{{ t('payments.mobileMoney.status.title') }}</h1>
      <p v-if="payment?.payment_reference" class="mt-1 text-sm text-gray-500">
        {{ t('payments.reference') }}: {{ payment.payment_reference }}
      </p>
    </div>

    <div class="bg-white rounded-lg border shadow-sm p-6">
      <!-- Initial load -->
      <div v-if="!payment && isPolling" class="text-center py-8" role="status" aria-live="polite">
        <div
          class="animate-spin rounded-full h-10 w-10 border-b-2 border-primary-600 mx-auto"
          aria-hidden="true"
        ></div>
        <p class="mt-4 text-gray-600">{{ t('payments.mobileMoney.status.checking') }}</p>
      </div>

      <!-- Load failed before any payment data was ever retrieved -->
      <div v-else-if="!payment && !isPolling" class="text-center py-8">
        <ExclamationTriangleIcon class="h-12 w-12 text-red-400 mx-auto mb-4" aria-hidden="true" />
        <p class="text-gray-700 mb-4">{{ error || t('payments.mobileMoney.status.notFound') }}</p>
        <button class="btn-outline px-4 py-2 rounded-md border border-gray-300" @click="checkNow">
          {{ t('actions.retry.default') }}
        </button>
      </div>

      <div v-else class="text-center py-4" role="status" aria-live="polite">
        <!-- Completed -->
        <template v-if="payment!.status === 'completed'">
          <CheckCircleIcon class="h-14 w-14 text-green-500 mx-auto mb-4" aria-hidden="true" />
          <h2 class="text-lg font-semibold text-gray-900" data-testid="payment-status-completed">{{ t('payments.mobileMoney.status.completedTitle') }}</h2>
          <p class="mt-2 text-gray-600">
            {{ t('payments.mobileMoney.status.completedBody', { amount: formattedAmount }) }}
          </p>
        </template>

        <!-- Failed / cancelled / expired -->
        <template v-else-if="['failed', 'cancelled', 'expired'].includes(payment!.status)">
          <XCircleIcon class="h-14 w-14 text-red-500 mx-auto mb-4" aria-hidden="true" />
          <h2 data-testid="payment-status-closed" class="text-lg font-semibold text-gray-900">
            {{ t(`payments.mobileMoney.status.${payment!.status}Title`) }}
          </h2>
          <p class="mt-2 text-gray-600">{{ t('payments.mobileMoney.status.failedBody') }}</p>
        </template>

        <!-- Still pending / processing -->
        <template v-else>
          <ClockIcon class="h-14 w-14 text-amber-500 mx-auto mb-4" aria-hidden="true" />
          <template v-if="isPISPI">
            <h2 class="text-lg font-semibold text-gray-900" data-testid="pispi-pending-title">{{ t('payments.mobileMoney.status.pispiPendingTitle') }}</h2>
            <p class="mt-2 text-gray-600">{{ t('payments.mobileMoney.status.pispiPendingBody', { amount: formattedAmount }) }}</p>
            <!-- Dev/test only: the mock rail returns a link to its stand-in banking app. -->
            <a
              v-if="mockApprovalUrl"
              :href="mockApprovalUrl"
              target="_blank"
              rel="noopener"
              data-testid="pispi-mock-approval-link"
              class="mt-4 inline-flex items-center text-sm font-medium text-blue-600 hover:text-blue-800"
            >
              {{ t('payments.mobileMoney.status.mockApprovalLink') }}
            </a>
          </template>
          <template v-else>
            <h2 class="text-lg font-semibold text-gray-900">{{ t('payments.mobileMoney.status.pendingTitle') }}</h2>
            <p class="mt-2 text-gray-600">{{ t('payments.mobileMoney.status.pendingBody') }}</p>
          </template>

          <div v-if="payment!.instructions" class="mt-4 rounded-md bg-amber-50 border border-amber-200 p-4 text-left">
            <p class="text-sm text-amber-800 whitespace-pre-line">{{ payment!.instructions }}</p>
          </div>

          <div v-if="payment!.qr_code" class="mt-4 flex flex-col items-center">
            <QrCodeIcon class="h-6 w-6 text-gray-400 mb-2" aria-hidden="true" />
            <img
              :src="payment!.qr_code"
              :alt="t('payments.mobileMoney.status.qrAlt')"
              class="h-40 w-40 border rounded-md"
            />
          </div>

          <div v-if="timedOut" class="mt-6 rounded-md bg-gray-50 border border-gray-200 p-4">
            <p class="text-sm text-gray-700">{{ t('payments.mobileMoney.status.timedOut') }}</p>
            <button
              class="mt-3 inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
              @click="checkNow"
            >
              <ArrowPathIcon class="h-4 w-4 mr-2" aria-hidden="true" />
              {{ t('payments.mobileMoney.status.checkAgain') }}
            </button>
          </div>
          <div v-else class="mt-4 text-xs text-gray-400">
            {{ t('payments.mobileMoney.status.autoRefresh') }}
          </div>
        </template>

        <div class="mt-8">
          <router-link
            :to="{ name: 'renter-invoices' }"
            class="text-sm font-medium text-blue-600 hover:text-blue-800"
          >
            {{ t('payments.mobileMoney.status.backToInvoices') }}
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import {
  CheckCircleIcon,
  XCircleIcon,
  ClockIcon,
  QrCodeIcon,
  ArrowPathIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { usePaymentPolling } from '../composables/usePaymentPolling'
import { formatMoney, fromMinorUnits } from '@/utils/currency'
import { TERMINAL_PAYMENT_STATUSES } from '@/types/payments'

const { t } = useI18n()
const route = useRoute()

const paymentId = computed(() => String(route.params.id ?? ''))

const { payment, isPolling, timedOut, error, start, checkNow } = usePaymentPolling(paymentId)

const isPISPI = computed(() => payment.value?.provider === 'pispi')
const mockApprovalUrl = computed(() => {
  const url = payment.value?.payment_data?.mock_approval_url
  return typeof url === 'string' ? url : ''
})

const formattedAmount = computed(() => {
  if (!payment.value) return ''
  return formatMoney(fromMinorUnits(payment.value.amount, payment.value.currency), payment.value.currency)
})

const PENDING_KEY = 'maagi_pending_momo_payment_id'

watch(
  payment,
  (value) => {
    if (value && (TERMINAL_PAYMENT_STATUSES as readonly string[]).includes(value.status)) {
      try {
        if (localStorage.getItem(PENDING_KEY) === value.id) {
          localStorage.removeItem(PENDING_KEY)
        }
      } catch {
        // Ignore storage errors.
      }
    }
  }
)

onMounted(() => {
  if (paymentId.value) {
    start()
  }
})
</script>
