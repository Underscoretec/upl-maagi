<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowRight, CircleAlert, RotateCcw, X } from '@lucide/vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { leaseKeys, listLeasePayments } from '@/features/leases/api'
import RecordPaymentDialog from '@/features/payments/components/RecordPaymentDialog.vue'
import type { PaymentTarget } from '@/features/payments/types'
import {
  getProspectTransitions,
  prospectErrorKey,
  prospectKeys,
  rejectProspect,
  runProspectTransition,
} from '../api'
import {
  ACTION_KIND,
  isStageAction,
  offeredActions,
  prospectEnumLabel,
  prospectName,
} from '../display'
import type { ApiProspect } from '../types'
import ProspectConvertDialog from './ProspectConvertDialog.vue'
import ProspectRejectDialog from './ProspectRejectDialog.vue'
import ProspectStepDialog from './ProspectStepDialog.vue'
import ProspectVettingDialog from './ProspectVettingDialog.vue'
import ProspectVisitDialog from './ProspectVisitDialog.vue'

/**
 * What can happen next to this prospect, as the agency's prospect workflow
 * says (GET /prospects/:id/transitions). Each step opens what it needs: a
 * dialog (visit, vetting, first payment, renter), its own page (the
 * application, the lease and its proforma), or a confirmation with a note
 * (approve, inspection, delivery, keys). Then reopen and reject. Closing has
 * no working endpoint yet (backend request #28) and is not offered.
 */
const props = defineProps<{ prospect: ApiProspect }>()

const { t, te, locale } = useI18n()
const router = useRouter()
const queryClient = useQueryClient()

const transitions = useQuery({
  queryKey: computed(() => prospectKeys.transitions(props.prospect.id)),
  queryFn: ({ signal }) => getProspectTransitions(props.prospect.id, signal),
})
const offered = computed(() =>
  transitions.data.value ? offeredActions(transitions.data.value) : null,
)
const nothing = computed(
  () =>
    !!offered.value &&
    !offered.value.steps.length &&
    !offered.value.reject &&
    !offered.value.reopen,
)
const name = computed(() => prospectName(t, te, props.prospect))
const label = (action: string) => prospectEnumLabel(t, te, 'actions', action)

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
}

async function start(action: string) {
  errorKey.value = null
  if (!isStageAction(action)) {
    stepAction.value = action
    dialog.value = 'step'
    return
  }
  if (action === 'submit_application' || action === 'create_lease') {
    const name =
      action === 'submit_application' ? 'agency.prospects.application' : 'agency.prospects.lease'
    await router.push({ name, params: { id: props.prospect.id } })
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
    const open = rows.find(
      (r) => r.invoice_id && ['pending', 'overdue', 'partial'].includes(r.status),
    )
    paymentCurrency.value = open?.amount_due.currency ?? rows[0]?.amount_due.currency ?? ''
    paymentTarget.value = open
      ? {
          invoiceId: open.invoice_id!,
          label: open.invoice_number || open.period?.label || '—',
          remaining: {
            amount: Math.max(0, open.amount_due.amount - open.amount_paid.amount),
            currency: open.amount_due.currency,
          },
          dueDate: open.due_date,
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
async function afterPayment() {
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

const primary = computed(() => offered.value?.steps[0] ?? null)
const secondary = computed(() => offered.value?.steps.slice(1) ?? [])
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="prospect-actions">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('prospects.detail.sections.next') }}</h2>
      </CardTitle>
      <CardDescription>
        {{
          t('prospects.detail.currentStage', {
            stage: prospectEnumLabel(t, te, 'statuses', prospect.status),
          })
        }}
      </CardDescription>
    </CardHeader>
    <CardContent class="grid gap-3 px-4 sm:px-6">
      <Alert
        v-if="errorKey && dialog !== 'reject'"
        variant="destructive"
        role="alert"
        data-testid="prospect-action-error"
      >
        <CircleAlert />
        <AlertDescription class="grid gap-2">
          {{ t(errorKey) }}
          <Button
            v-if="paymentRecorded"
            variant="outline"
            size="sm"
            class="w-fit"
            :disabled="busy"
            data-testid="prospect-payment-stage-retry"
            @click="afterPayment"
          >
            {{ t('prospects.actions.record_payment_stage') }}
          </Button>
        </AlertDescription>
      </Alert>

      <template v-if="transitions.isPending.value">
        <Skeleton class="h-9 w-full rounded-full" />
        <Skeleton class="h-9 w-full rounded-full" />
      </template>

      <Alert
        v-else-if="transitions.isError.value && !transitions.data.value"
        variant="destructive"
        role="alert"
        data-testid="prospect-transitions-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('prospects.errors.transitions') }}
          <Button
            variant="outline"
            size="sm"
            :disabled="transitions.isFetching.value"
            @click="transitions.refetch()"
          >
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>

      <template v-else-if="offered">
        <Button
          v-if="primary"
          class="w-full rounded-full"
          :disabled="busy"
          :data-testid="`prospect-action-${primary}`"
          @click="start(primary)"
        >
          {{ label(primary) }}
          <ArrowRight />
        </Button>
        <Button
          v-for="step in secondary"
          :key="step"
          variant="outline"
          class="w-full rounded-full"
          :disabled="busy"
          :data-testid="`prospect-action-${step}`"
          @click="start(step)"
        >
          {{ label(step) }}
        </Button>

        <Button
          v-if="offered.reopen"
          variant="outline"
          class="w-full rounded-full"
          data-testid="prospect-action-reopen"
          @click="start('reopen')"
        >
          <RotateCcw />
          {{ t('prospects.actions.reopen') }}
        </Button>

        <Button
          v-if="offered.reject"
          variant="outline"
          class="w-full rounded-full text-destructive hover:text-destructive"
          data-testid="prospect-action-reject"
          @click="((errorKey = null), (dialog = 'reject'))"
        >
          <X />
          {{ t('prospects.actions.reject') }}
        </Button>

        <p v-if="nothing" class="text-sm text-muted-foreground" data-testid="prospect-no-actions">
          {{ t('prospects.detail.noActions') }}
        </p>
      </template>
    </CardContent>
  </Card>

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
