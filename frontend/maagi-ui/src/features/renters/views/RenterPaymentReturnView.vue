<template>
  <div class="flex min-h-[50vh] items-center justify-center p-6">
    <!-- Cancelled: the renter abandoned the provider checkout. No polling, no
         false success — just a clear message and a way back. -->
    <div v-if="cancelled" class="max-w-sm text-center" role="status" aria-live="polite">
      <XCircleIcon class="mx-auto mb-3 h-12 w-12 text-gray-400" aria-hidden="true" />
      <h2 class="text-lg font-semibold text-gray-900">
        {{ t('payments.mobileMoney.cancelledTitle') }}
      </h2>
      <p class="mt-2 text-gray-600">{{ t('payments.mobileMoney.cancelledBody') }}</p>
      <button
        type="button"
        class="mt-5 rounded-lg bg-blue-600 px-4 py-2 font-medium text-white hover:bg-blue-700"
        @click="goToInvoices"
      >
        {{ t('payments.mobileMoney.status.backToInvoices') }}
      </button>
    </div>

    <!-- Default: resume on the status page, which polls to a terminal state. -->
    <div v-else class="text-center">
      <div
        class="mx-auto mb-4 h-10 w-10 animate-spin rounded-full border-2 border-blue-600 border-t-transparent"
        aria-hidden="true"
      ></div>
      <p class="text-gray-600">{{ t('payments.mobileMoney.returning') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { XCircleIcon } from '@heroicons/vue/24/outline'

// ---------------------------------------------------------------------------
// Return target for redirect-model mobile-money providers.
//
// Flow (mock/dev, and Phase 2 real providers alike):
//   MobileMoneyPaymentModal → window.location.href = redirect_url (provider's
//   hosted checkout page) → provider redirects the browser back to this route
//   → we resume on the in-app status page, which polls to a terminal state.
//
// The payment id is stashed in localStorage by the modal right before the
// hand-off (a query param would also work, but providers are not guaranteed
// to echo arbitrary params back, so localStorage is the reliable channel).
//
// TODO(Phase 2 — real provider keys): once Wave/Orange Money are live, this
// route stays the single return target for all providers; just make sure the
// initiate call configures each provider's return/callback URL to point here
// (`${origin}/renter/payments/return`).
// ---------------------------------------------------------------------------

const PENDING_PAYMENT_ID_KEY = 'maagi_pending_momo_payment_id'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()

// The provider's hosted checkout appends ?status=cancelled when the renter
// cancels/abandons. In that case we must NOT poll to a (mis-)terminal state —
// the payment was never confirmed, so we show a clear "cancelled" message.
const cancelled = ref(route.query.status === 'cancelled')

function goToInvoices(): void {
  router.replace({ name: 'renter-invoices' })
}

onMounted(() => {
  let pendingId: string | null = null
  try {
    pendingId = localStorage.getItem(PENDING_PAYMENT_ID_KEY)
    if (pendingId) {
      localStorage.removeItem(PENDING_PAYMENT_ID_KEY)
    }
  } catch {
    // localStorage may be unavailable (private browsing) — non-fatal.
  }

  if (cancelled.value) {
    return // stay on this view and render the cancelled message
  }

  if (pendingId) {
    router.replace({ name: 'renter-payment-status', params: { id: pendingId } })
  } else {
    // No pending payment on file (direct nav, cleared storage, etc.) — send
    // the renter back to a place they can retry from.
    router.replace({ name: 'renter-invoices' })
  }
})
</script>
