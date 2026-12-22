<script setup lang="ts">
import { Plus } from '@lucide/vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDate, formatDateTime, formatMoney } from '@/lib/format'
import { hasPayments, useOwnerPayout } from '../composables/useOwnerPayout'
import { disbursementStatusVariant } from '../display'
import type {
  CreateDisbursementPaymentPayload,
  DisbursementAction,
  DisbursementActionInput,
} from '../types'
import OwnerPayoutActionDialog from './OwnerPayoutActionDialog.vue'
import OwnerPayoutPaymentForm from './OwnerPayoutPaymentForm.vue'

/**
 * One payout to the owner, in a side panel: where it stands (timeline), where
 * the money goes (masked), its proof (references), how it was funded, the
 * ledger legs it posted, its statement, its partial payments; and, with
 * financial:update, the next steps and "Record a payment".
 */
const disbursementId = defineModel<string | null>('disbursementId', { required: true })
const props = defineProps<{ ownerId: string; canUpdate: boolean }>()
const emit = defineEmits<{ done: [key: string] }>()

const { t, te, locale } = useI18n()
const payout = useOwnerPayout(() => props.ownerId, disbursementId)

const open = computed({
  get: () => disbursementId.value !== null,
  set: (value: boolean) => {
    if (!value && !busy.value) disbursementId.value = null
  },
})
const busy = computed(() => payout.action.isPending.value || payout.pay.isPending.value)

const label = (group: string, value: string) =>
  te(`owners.disbursements.${group}.${value}`) ? t(`owners.disbursements.${group}.${value}`) : value
const plain = (group: string, value: string) =>
  te(`owners.payout.${group}.${value}`) ? t(`owners.payout.${group}.${value}`) : value
const money = (amount: number, currency: string) => formatMoney({ amount, currency }, locale.value)
const when = (iso?: string | null) => (iso ? formatDateTime(iso, locale.value) : '')

const d = computed(() => payout.payout.value)

/** The steps the payout went through, oldest first; only those that happened. */
const timeline = computed(() => {
  const p = d.value
  if (!p) return []
  return [
    { id: 'created', at: p.created_at },
    { id: 'signature', at: p.signature_requested_at },
    { id: 'deposited', at: p.deposited_at },
    { id: 'confirmed', at: p.confirmed_at },
    { id: 'cancelled', at: p.cancelled_at, note: p.cancellation_reason },
    { id: 'failed', at: p.failed_at, note: p.failure_reason },
  ].filter((step) => !!step.at)
})

/** Where the money goes: label, kind and last digits only (never a full number). */
const destination = computed(() => {
  const s = d.value?.destination_snapshot
  if (!s || typeof s !== 'object') return null
  const text = (key: string) => (typeof s[key] === 'string' ? (s[key] as string) : '')
  const tail = text('number_tail').slice(-4)
  return {
    label: text('label'),
    kind: text('kind'),
    tail: tail ? `•••• ${tail}` : '',
  }
})

/* Transitions --------------------------------------------------------- */
const pendingAction = ref<DisbursementAction | null>(null)
function ask(action: DisbursementAction) {
  payout.action.reset()
  pendingAction.value = action
}
async function runAction(input: DisbursementActionInput) {
  try {
    await payout.action.mutateAsync(input)
    pendingAction.value = null
    emit('done', `owners.payout.done.${input.action}`)
  } catch {
    // Shown in the dialog.
  }
}

/* Partial payments ----------------------------------------------------- */
const paying = ref(false)
const canPay = computed(
  () =>
    props.canUpdate &&
    d.value?.status === 'pending_signature' &&
    (payout.payments.data.value?.remaining.amount ?? 0) > 0,
)
function startPayment() {
  payout.pay.reset()
  paying.value = true
}
async function recordPayment(payload: CreateDisbursementPaymentPayload) {
  try {
    await payout.pay.mutateAsync(payload)
    paying.value = false
    emit('done', 'owners.payout.done.payment')
  } catch {
    // Shown in the form.
  }
}

// Another payout (or none): forget the half-done steps of the previous one.
watch(disbursementId, () => {
  paying.value = false
  pendingAction.value = null
})
</script>

<template>
  <Sheet v-model:open="open">
    <SheetContent class="w-full overflow-y-auto sm:max-w-xl" data-testid="owner-payout-sheet">
      <SheetHeader>
        <SheetTitle>{{ t('owners.payout.title') }}</SheetTitle>
        <SheetDescription>{{ t('owners.payout.description') }}</SheetDescription>
      </SheetHeader>

      <div class="grid gap-5 px-4 pb-6">
        <div v-if="payout.detail.isPending.value" class="grid gap-2">
          <Skeleton class="h-16 rounded-lg" />
          <Skeleton class="h-32 rounded-lg" />
        </div>

        <Alert
          v-else-if="payout.detailErrorKey.value"
          variant="destructive"
          role="alert"
          data-testid="owner-payout-error"
        >
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            <span>{{ t(payout.detailErrorKey.value) }}</span>
            <Button variant="outline" size="sm" @click="payout.detail.refetch()">{{
              t('common.retry')
            }}</Button>
          </AlertDescription>
        </Alert>

        <template v-else-if="d">
          <!-- Amount and status -->
          <section class="grid gap-1" data-testid="owner-payout-summary">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-2xl font-semibold tabular-nums">{{
                money(d.amount.amount, d.amount.currency)
              }}</span>
              <Badge :variant="disbursementStatusVariant(d.status)">
                {{ label('statuses', d.status) }}
              </Badge>
            </div>
            <p class="text-sm text-muted-foreground">
              {{ label('methods', d.method) }}
              <template v-if="d.reference"> · {{ d.reference }}</template>
            </p>
          </section>

          <!-- Next steps -->
          <section
            v-if="canUpdate && payout.actions.value.length > 0"
            class="flex flex-wrap gap-2"
            data-testid="owner-payout-actions"
          >
            <Button
              v-for="action in payout.actions.value"
              :key="action"
              size="sm"
              :variant="
                action === 'cancel' || action === 'fail' ? 'outline-destructive' : 'default'
              "
              class="rounded-full"
              :disabled="busy"
              :data-testid="`owner-payout-action-${action}`"
              @click="ask(action)"
            >
              {{ t(`owners.payout.actions.${action}`) }}
            </Button>
          </section>

          <!-- Timeline -->
          <section class="grid gap-2">
            <h3 class="text-sm font-medium">{{ t('owners.payout.sections.timeline') }}</h3>
            <ol class="grid gap-2" data-testid="owner-payout-timeline">
              <li v-for="step in timeline" :key="step.id" class="grid border-l-2 pl-3 text-sm">
                <span class="font-medium">{{ t(`owners.payout.timeline.${step.id}`) }}</span>
                <span class="text-xs text-muted-foreground">{{ when(step.at) }}</span>
                <span v-if="step.note" class="text-xs text-muted-foreground">{{ step.note }}</span>
              </li>
            </ol>
          </section>

          <!-- Destination, proof, funding -->
          <dl class="grid gap-3 text-sm sm:grid-cols-2" data-testid="owner-payout-facts">
            <div class="grid gap-0.5">
              <dt class="text-xs text-muted-foreground">
                {{ t('owners.payout.fields.destination') }}
              </dt>
              <dd v-if="destination">
                {{ destination.label || plain('kinds', destination.kind) || '—' }}
                <span v-if="destination.tail" class="text-muted-foreground tabular-nums">
                  {{ destination.tail }}</span
                >
              </dd>
              <dd v-else class="text-muted-foreground">{{ t('owners.payout.noDestination') }}</dd>
            </div>
            <div v-if="d.deposit_reference" class="grid gap-0.5">
              <dt class="text-xs text-muted-foreground">
                {{ t('owners.payout.fields.depositReference') }}
              </dt>
              <dd class="break-all">{{ d.deposit_reference }}</dd>
            </div>
            <div v-if="d.confirmation_reference" class="grid gap-0.5">
              <dt class="text-xs text-muted-foreground">
                {{ t('owners.payout.fields.confirmationReference') }}
              </dt>
              <dd class="break-all">{{ d.confirmation_reference }}</dd>
            </div>
            <div v-if="d.funding" class="grid gap-0.5">
              <dt class="text-xs text-muted-foreground">{{ t('owners.payout.fields.funding') }}</dt>
              <dd>
                {{ plain('sources', d.funding.source) }}
                <template v-if="d.funding.advance > 0">
                  ·
                  {{
                    t('owners.payout.advancePart', {
                      amount: money(d.funding.advance, d.amount.currency),
                    })
                  }}
                </template>
                <template v-if="d.funding.batch_reference">
                  · {{ d.funding.batch_reference }}</template
                >
              </dd>
            </div>
            <div v-if="d.owner_statement" class="grid gap-0.5">
              <dt class="text-xs text-muted-foreground">
                {{ t('owners.payout.fields.statement') }}
              </dt>
              <dd>
                <RouterLink
                  :to="{
                    name: 'agency.owners.detail',
                    params: { id: ownerId },
                    query: { tab: 'statements' },
                  }"
                  class="text-primary hover:underline"
                  data-testid="owner-payout-statement"
                  >{{ d.owner_statement.statement_number }}</RouterLink
                >
                <span v-if="d.owner_statement.period_start" class="text-muted-foreground">
                  ·
                  {{ formatDate(d.owner_statement.period_start, locale) }}
                  – {{ formatDate(d.owner_statement.period_end ?? '', locale) }}</span
                >
              </dd>
            </div>
            <div v-if="d.notes" class="grid gap-0.5 sm:col-span-2">
              <dt class="text-xs text-muted-foreground">{{ t('owners.payout.fields.notes') }}</dt>
              <dd class="whitespace-pre-line">{{ d.notes }}</dd>
            </div>
          </dl>

          <!-- Partial payments -->
          <section
            v-if="hasPayments(d.status)"
            class="grid gap-2"
            data-testid="owner-payout-payments"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h3 class="text-sm font-medium">{{ t('owners.payout.sections.payments') }}</h3>
              <Button
                v-if="canPay && !paying"
                size="sm"
                variant="outline"
                class="rounded-full"
                data-testid="owner-payout-payment-add"
                @click="startPayment"
              >
                <Plus aria-hidden="true" />{{ t('owners.payout.payments.add') }}
              </Button>
            </div>
            <p v-if="payout.paymentsErrorKey.value" class="text-xs text-destructive" role="alert">
              {{ t(payout.paymentsErrorKey.value) }}
            </p>
            <template v-else-if="payout.payments.data.value">
              <p class="text-xs text-muted-foreground">
                {{
                  t('owners.payout.payments.summary', {
                    paid: formatMoney(payout.payments.data.value.paid, locale),
                    remaining: formatMoney(payout.payments.data.value.remaining, locale),
                  })
                }}
              </p>
              <ul v-if="payout.payments.data.value.payments.length > 0" class="grid gap-1.5">
                <li
                  v-for="p in payout.payments.data.value.payments"
                  :key="p.id"
                  class="flex flex-wrap items-center justify-between gap-2 rounded-md border px-3 py-2 text-sm"
                  data-testid="owner-payout-payment"
                >
                  <span>
                    {{ formatDate(p.paid_at, locale) }} · {{ plain('channels', p.channel) }}
                    <span v-if="p.reference" class="text-muted-foreground">
                      · {{ p.reference }}</span
                    >
                  </span>
                  <span class="font-medium tabular-nums">{{ formatMoney(p.amount, locale) }}</span>
                </li>
              </ul>
              <p v-else class="text-sm text-muted-foreground">
                {{ t('owners.payout.payments.none') }}
              </p>
              <OwnerPayoutPaymentForm
                v-if="paying"
                :remaining="payout.payments.data.value.remaining"
                :pending="payout.pay.isPending.value"
                :error-key="payout.payErrorKey.value"
                @submit="recordPayment"
                @cancel="paying = false"
              />
            </template>
          </section>

          <!-- Ledger legs -->
          <section
            v-if="d.ledger_entries && d.ledger_entries.length > 0"
            class="grid gap-2"
            data-testid="owner-payout-ledger"
          >
            <h3 class="text-sm font-medium">{{ t('owners.payout.sections.ledger') }}</h3>
            <ul class="grid gap-1 text-sm">
              <li
                v-for="(entry, index) in d.ledger_entries"
                :key="index"
                class="flex flex-wrap items-center justify-between gap-2 border-b py-1 last:border-0"
              >
                <span>
                  {{ formatDate(entry.occurred_at, locale) }} ·
                  {{ plain('categories', entry.category) }}
                  <span class="text-muted-foreground">({{ entry.account_type }})</span>
                </span>
                <span
                  class="tabular-nums"
                  :class="entry.entry_type === 'credit' ? 'text-success' : ''"
                  >{{ entry.entry_type === 'debit' ? '−' : '+'
                  }}{{ money(entry.amount, entry.currency) }}</span
                >
              </li>
            </ul>
          </section>
        </template>
      </div>
    </SheetContent>
  </Sheet>

  <OwnerPayoutActionDialog
    :action="pendingAction"
    :pending="payout.action.isPending.value"
    :error-key="payout.actionErrorKey.value"
    @submit="runAction"
    @cancel="pendingAction = null"
  />
</template>
