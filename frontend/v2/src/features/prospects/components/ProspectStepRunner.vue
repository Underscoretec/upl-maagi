<script setup lang="ts">
import { computed, ref } from 'vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { leaseKeys, listLeasePayments } from '@/features/leases/api'
import RecordPaymentDialog from '@/features/payments/components/RecordPaymentDialog.vue'
import type { PaymentTarget } from '@/features/payments/types'
import { useToast } from '@/composables/useToast'
import { prospectErrorKey, prospectKeys, rejectProspect, runProspectTransition } from '../api'
import { ACTION_KIND, isStageAction, prospectName } from '../display'
import type { ApiProspect } from '../types'
import ProspectConvertDialog from './ProspectConvertDialog.vue'
import ProspectRejectDialog from './ProspectRejectDialog.vue'
import ProspectStepDialog from './ProspectStepDialog.vue'
import ProspectVettingDialog from './ProspectVettingDialog.vue'
import ProspectVisitDialog from './ProspectVisitDialog.vue'

/**
 * Runs one of a prospect's workflow steps, wherever it is started from (the
 * prospect's page, a row of the list): a dialog (visit, vetting, first
 * payment, renter, reject), its own page (the application, the lease and its
 * proforma), or a confirmation with a note (approve, inspection, delivery,
 * keys, reopen). Renders only the dialogs; the caller shows the buttons and
 * `errorKey`, and calls `start(action)` / `openReject()`.
 */
const props = defineProps<{ prospect: ApiProspect }>()
const emit = defineEmits<{ done: [prospect: ApiProspect] }>()

const { t, te, locale } = useI18n()
const router = useRouter()
const queryClient = useQueryClient()
const toast = useToast()
const name = computed(() => prospectName(t, te, props.prospect))

/** Which dialog is open. */
const dialog = ref<null | 'step' | 'visit' | 'vetting' | 'convert' | 'reject' | 'payment'>(null)
const stepAction = ref<string | null>(null)
const busy = ref(false)
const errorKey = ref<string | null>(null)
/** The payment is recorded but the stage did not move: offer only that. */
const paymentRecorded = ref(false)
const paymentTarget = ref<PaymentTarget | null>(null)
const paymentCurrency = ref('')

const open = (kind: typeof dialog.value) => ({
  get: () => dialog.value === kind,
  set: (v: boolean) => (dialog.value = v ? kind : null),
})
const stepOpen = computed(open('step'))
const visitOpen = computed(open('visit'))
const vettingOpen = computed(open('vetting'))
const convertOpen = computed(open('convert'))
const paymentOpen = computed(open('payment'))

async function done(updated: ApiProspect) {
  errorKey.value = null
  queryClient.setQueryData(prospectKeys.detail(updated.id), updated)
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: prospectKeys.transitions(updated.id) }),
    queryClient.invalidateQueries({ queryKey: prospectKeys.lists() }),
    queryClient.invalidateQueries({ queryKey: prospectKeys.stats() }),
  ])
  emit('done', updated)
}

async function start(action: string) {
  errorKey.value = null
  if (!isStageAction(action)) {
    stepAction.value = action
    dialog.value = 'step'
    return
  }
  if (action === 'submit_application' || action === 'create_lease') {
    const route =
      action === 'submit_application' ? 'agency.prospects.application' : 'agency.prospects.lease'
    await router.push({ name: route, params: { id: props.prospect.id } })
    return
  }
  if (action === 'record_payment') return openPayment()
  if (ACTION_KIND[action] === 'confirm') {
    stepAction.value = action
    dialog.value = 'step'
    return
  }
  dialog.value =
    action === 'schedule_visit' ? 'visit' : action === 'start_vetting' ? 'vetting' : 'convert'
}

function openReject() {
  errorKey.value = null
  dialog.value = 'reject'
}

/**
 * The first payment: on the lease made from this prospect, for its renter.
 * The invoice proposed is the first one still to pay (as the old app did).
 */
async function openPayment() {
  const leaseId = props.prospect.lease_id
  if (!leaseId || !props.prospect.renter_profile_id) {
    errorKey.value = 'prospects.errors.paymentNeedsLease'
    return
  }
  busy.value = true
  try {
    const rows = await queryClient.fetchQuery({
      queryKey: leaseKeys.payments(leaseId, locale.value),
      queryFn: ({ signal }) => listLeasePayments(leaseId, signal),
    })
    const due = rows.find(
      (r) => r.invoice_id && ['pending', 'overdue', 'partial'].includes(r.status),
    )
    paymentCurrency.value = due?.amount_due.currency ?? rows[0]?.amount_due.currency ?? ''
    paymentTarget.value = due
      ? {
          invoiceId: due.invoice_id!,
          label: due.invoice_number || due.period?.label || '—',
          remaining: {
            amount: Math.max(0, due.amount_due.amount - due.amount_paid.amount),
            currency: due.amount_due.currency,
          },
          dueDate: due.due_date,
        }
      : null
    if (!paymentCurrency.value) {
      errorKey.value = 'prospects.errors.paymentNoInvoice'
      return
    }
    dialog.value = 'payment'
  } catch (error) {
    errorKey.value = prospectErrorKey(error)
  } finally {
    busy.value = false
  }
}

/** The payment is in: move the prospect to "payment received". */
async function afterPayment(result?: { pending: boolean }) {
  if (result?.pending) toast.warning(t('leases.detail.payments.savedPending'))
  paymentRecorded.value = true
  busy.value = true
  try {
    await done(await runProspectTransition(props.prospect.id, 'record_payment'))
    paymentRecorded.value = false
  } catch {
    errorKey.value = 'prospects.errors.paymentStageFailed'
  } finally {
    busy.value = false
    if (props.prospect.lease_id)
      void queryClient.invalidateQueries({ queryKey: leaseKeys.detail(props.prospect.lease_id) })
  }
}

async function reject(reason: string) {
  if (busy.value) return
  busy.value = true
  try {
    await done(await rejectProspect(props.prospect.id, reason))
    dialog.value = null
  } catch (error) {
    errorKey.value = prospectErrorKey(error)
  } finally {
    busy.value = false
  }
}

/** The error to show next to the buttons (the reject dialog shows its own). */
const visibleError = computed(() => (dialog.value === 'reject' ? null : errorKey.value))

defineExpose({ start, openReject, afterPayment, busy, paymentRecorded, visibleError })
</script>

<template>
  <ProspectStepDialog
    v-model:open="stepOpen"
    :prospect="prospect"
    :action="stepAction"
    @done="done"
  />
  <ProspectVisitDialog v-model:open="visitOpen" :prospect="prospect" @done="done" />
  <ProspectVettingDialog v-model:open="vettingOpen" :prospect="prospect" @done="done" />
  <ProspectConvertDialog v-model:open="convertOpen" :prospect="prospect" @done="done" />
  <RecordPaymentDialog
    v-if="prospect.renter_profile_id && paymentCurrency"
    v-model:open="paymentOpen"
    :client-id="prospect.renter_profile_id"
    :lease-id="prospect.lease_id ?? undefined"
    :currency="paymentCurrency"
    :target="paymentTarget"
    @recorded="afterPayment"
  />
  <ProspectRejectDialog
    :open="dialog === 'reject'"
    :name="name"
    :busy="busy"
    :error-key="dialog === 'reject' ? errorKey : null"
    @confirm="reject"
    @cancel="dialog = null"
  />
</template>
