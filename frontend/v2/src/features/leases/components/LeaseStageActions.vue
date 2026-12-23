<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { useAuthStore } from '@/features/auth/store'
import RecordPaymentDialog from '@/features/payments/components/RecordPaymentDialog.vue'
import { formatDate, formatMoney } from '@/lib/format'
import { leaseKeys, listLeasePayments } from '../api'
import { useFirstPayment } from '../composables/useFirstPayment'
import { useActivateLease } from '../composables/useLeaseActions'
import type { LeaseStage } from '../display'
import type { ApiLease, ApiLeasePaymentRow } from '../types'
import ClearanceDialog from './ClearanceDialog.vue'
import LeaseSignDialog from './LeaseSignDialog.vue'

/**
 * The next step of a lease that has not started: sign it, record its first
 * payment, or activate it. Signing and activating need leases:write, recording
 * a payment financial:create.
 */
const props = defineProps<{ lease: ApiLease; stage: LeaseStage }>()

const { t, locale } = useI18n()
const auth = useAuthStore()
const canWrite = computed(() => auth.can('leases:write'))
const canRecord = computed(() => auth.can('financial:create'))
const payment = useFirstPayment(() => props.lease)
const { target, open: paying, loading: findingInvoice } = payment

const invoices = useQuery({
  queryKey: computed(() => leaseKeys.payments(props.lease.id, locale.value)),
  queryFn: ({ signal }) => listLeasePayments(props.lease.id, signal),
  enabled: computed(() => props.stage === 'awaiting_initial_payment'),
})
/** A cheque or transfer already recorded, waiting for someone to confirm it. */
const waiting = computed(() =>
  invoices.data.value?.find((r) => r.clearance_status === 'pending' && r.payment_id),
)
const canSettle = computed(() => auth.can('financial:update'))
const settling = shallowRef<{ row: ApiLeasePaymentRow; action: 'clear' | 'reverse' } | null>(null)

const signing = ref(false)
const confirming = ref(false)
const activation = useActivateLease()

/** The API refuses activation outside the lease's dates, without saying why. */
const blocked = computed(() => {
  if (new Date(props.lease.start_date).getTime() > Date.now())
    return t('leases.detail.activate.notStarted', {
      date: formatDate(props.lease.start_date, locale.value),
    })
  if (new Date(props.lease.end_date).getTime() < Date.now())
    return t('leases.detail.activate.ended')
  return ''
})

async function activate() {
  // The failure is reported by the hook's toast.
  await activation.mutateAsync(props.lease.id).catch(() => undefined)
  confirming.value = false
}
</script>

<template>
  <div class="mt-2 flex flex-wrap items-center gap-3 empty:hidden">
    <Button
      v-if="stage === 'ready_for_signature' && canWrite"
      size="sm"
      data-testid="lease-sign"
      @click="signing = true"
    >
      {{ t('leases.detail.sign.button') }}
    </Button>
    <template v-else-if="stage === 'awaiting_initial_payment' && waiting">
      <p class="w-full" data-testid="lease-payment-waiting">
        {{
          t('leases.detail.firstPayment.waiting', {
            amount: formatMoney(
              {
                amount: waiting.pending_amount ?? 0,
                currency: waiting.amount_due.currency,
              },
              locale,
            ),
          })
        }}
      </p>
      <template v-if="canSettle">
        <Button
          size="sm"
          data-testid="lease-confirm-money"
          @click="settling = { row: waiting, action: 'clear' }"
        >
          {{ t('leases.detail.firstPayment.confirm') }}
        </Button>
        <Button variant="outline" size="sm" @click="settling = { row: waiting, action: 'reverse' }">
          {{ t('leases.detail.firstPayment.cancel') }}
        </Button>
      </template>
    </template>
    <template v-else-if="stage === 'awaiting_initial_payment' && canRecord">
      <span v-if="!lease.renter_id">{{ t('leases.detail.firstPayment.noRenter') }}</span>
      <Button
        v-else
        size="sm"
        :disabled="findingInvoice"
        data-testid="lease-record-payment"
        @click="payment.start"
      >
        <Spinner v-if="findingInvoice" />
        {{ t('leases.detail.firstPayment.button') }}
      </Button>
    </template>
    <template v-else-if="stage === 'ready_to_activate' && canWrite">
      <Button
        size="sm"
        :disabled="!!blocked"
        data-testid="lease-activate"
        @click="confirming = true"
      >
        {{ t('leases.detail.activate.button') }}
      </Button>
      <span v-if="blocked">{{ blocked }}</span>
    </template>

    <ClearanceDialog
      v-if="settling"
      :row="settling.row"
      :action="settling.action"
      @close="settling = null"
    />
    <LeaseSignDialog v-model:open="signing" :lease="lease" />
    <RecordPaymentDialog
      v-if="lease.renter_id && target"
      v-model:open="paying"
      :client-id="lease.renter_id"
      :lease-id="lease.id"
      :currency="target.remaining.currency"
      :target="target"
      @recorded="payment.recorded"
    />
    <ConfirmActionDialog
      :open="confirming"
      :title="t('leases.detail.activate.title', { number: lease.lease_number })"
      :description="t('leases.detail.activate.description')"
      :confirm-label="t('leases.detail.activate.confirm')"
      :pending="activation.isPending.value"
      @confirm="activate"
      @cancel="confirming = false"
    />
  </div>
</template>
