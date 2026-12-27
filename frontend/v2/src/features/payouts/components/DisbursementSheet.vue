<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert, Plus } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { listDisbursementPayments } from '@/features/owners/api'
import type { DisbursementAction, DisbursementLedgerEntry } from '@/features/owners/types'
import { isApiError } from '@/lib/api'
import { formatDate, formatDateTime, formatMoney } from '@/lib/format'
import { getDisbursement, payoutKeys } from '../api'
import { actionsFor, disbursementVariant, payeeCode, payeeLabel } from '../display'
import type { ApiDisbursementRow } from '../types'

/**
 * One disbursement in a wide side panel (old app: DisbursementDetailDrawer):
 * amount and funding, its lifecycle, where the money goes, the proof of
 * payment, the owner statement, the bills it pays, the ledger legs it posted,
 * and its partial payments. The status actions are in the pinned footer.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{
  disbursementId: string | null
  canAct: boolean
  /** May open the owner's statement (agency_financials:view); otherwise its number is plain text. */
  canViewStatements?: boolean
}>()
const emit = defineEmits<{
  action: [row: ApiDisbursementRow, action: DisbursementAction, hasPayments: boolean]
  addPayment: [row: ApiDisbursementRow, remaining: number]
  viewBatch: [batchId: string]
}>()

const { t, te, locale } = useI18n()

const detail = useQuery({
  queryKey: computed(() => payoutKeys.disbursement(props.disbursementId ?? '')),
  queryFn: ({ signal }) => getDisbursement(props.disbursementId ?? '', signal),
  enabled: computed(() => open.value && !!props.disbursementId),
})
const d = computed(() => detail.data.value)
const notFound = computed(() => isApiError(detail.error.value) && detail.error.value.status === 404)

/** Payments exist once it is signed (old app: pending_signature, deposited, confirmed). */
const showPayments = computed(
  () => !!d.value && ['pending_signature', 'deposited', 'confirmed'].includes(d.value.status),
)
const payments = useQuery({
  queryKey: computed(() => payoutKeys.disbursementPayments(props.disbursementId ?? '')),
  queryFn: ({ signal }) => listDisbursementPayments(props.disbursementId ?? '', signal),
  enabled: computed(() => open.value && showPayments.value),
})
const remaining = computed(() => payments.data.value?.remaining.amount ?? 0)
const hasPayments = computed(() => (payments.data.value?.payments ?? []).length > 0)
const canAddPayment = computed(
  () =>
    props.canAct &&
    d.value?.status === 'pending_signature' &&
    payments.isSuccess.value &&
    remaining.value > 0,
)

const money = (amount: number, currency = d.value?.amount.currency ?? 'XOF') =>
  formatMoney({ amount, currency }, locale.value)
const name = computed(() => (d.value ? payeeLabel(t, d.value) : '') || '—')
const label = (prefix: string, key: string | undefined) =>
  key && te(`${prefix}.${key}`) ? t(`${prefix}.${key}`) : (key ?? '—')

const timeline = computed(() => {
  const row = d.value
  if (!row) return []
  const events = [
    { id: 'created', at: row.created_at },
    { id: 'signatureRequested', at: row.signature_requested_at },
    { id: 'deposited', at: row.deposited_at },
    { id: 'confirmed', at: row.confirmed_at },
  ]
  if (row.cancelled_at) events.push({ id: 'cancelled', at: row.cancelled_at })
  if (row.failed_at) events.push({ id: 'failed', at: row.failed_at })
  return events
})

/** Only the label, kind and last digits of the account: never a full number. */
const destination = computed(() => {
  const snap = d.value?.destination_snapshot
  if (!snap) return null
  const text = (k: string) => (typeof snap[k] === 'string' ? (snap[k] as string).trim() : '')
  return {
    label: text('label') || text('name'),
    kind: text('kind'),
    tail: text('number_tail'),
  }
})

const ledgerAccount = (e: DisbursementLedgerEntry) => {
  const account = label('payouts.payables.detail.ledger.accounts', e.account_type)
  const known = te(`payouts.payables.detail.ledger.accounts.${e.account_type}`)
    ? account
    : t('payouts.payables.detail.ledger.accounts.other')
  const bucket = `payouts.payables.detail.ledger.buckets.${e.agency_bucket}`
  return e.agency_bucket && te(bucket) ? `${known} · ${t(bucket)}` : known
}
const ledgerCategory = (category: string) =>
  te(`payouts.payables.detail.ledger.categories.${category}`)
    ? t(`payouts.payables.detail.ledger.categories.${category}`)
    : t('payouts.payables.detail.ledger.categories.other')
/** As the owner funds read: only a positive credit is money in. */
const ledgerIn = (e: DisbursementLedgerEntry) => e.entry_type === 'credit' && e.amount >= 0

const mainActions = computed(() =>
  d.value ? actionsFor(d.value.status).filter((a) => a !== 'cancel' && a !== 'fail') : [],
)
const stopActions = computed(() =>
  d.value ? actionsFor(d.value.status).filter((a) => a === 'cancel' || a === 'fail') : [],
)
</script>

<template>
  <Sheet v-model:open="open">
    <SheetContent
      class="w-full gap-0 data-[side=right]:sm:max-w-4xl"
      data-testid="disbursement-sheet"
    >
      <SheetHeader class="border-b px-6 py-5">
        <p class="text-xs tracking-wide text-muted-foreground uppercase">
          {{
            d
              ? `${t('payouts.payables.detail.title')} · ${t(`payouts.payeeTypes.${d.payee_type}`)}`
              : t('payouts.payables.detail.title')
          }}
        </p>
        <SheetTitle class="flex flex-wrap items-center gap-2" data-testid="disbursement-sheet-name">
          <Skeleton v-if="detail.isPending.value && open" class="h-6 w-48" />
          <template v-else>
            {{ name }}
            <Badge
              v-if="d"
              :variant="disbursementVariant(d.status)"
              data-testid="disbursement-sheet-status"
            >
              {{ t(`payouts.disbursementStatus.${d.status}`) }}
            </Badge>
          </template>
        </SheetTitle>
        <SheetDescription v-if="d">
          <span v-if="payeeCode(d)" class="font-mono">{{ payeeCode(d) }} · </span>
          {{ formatDateTime(d.created_at, locale) }}
        </SheetDescription>
        <SheetDescription v-else class="sr-only">{{
          t('payouts.payables.detail.loading')
        }}</SheetDescription>
      </SheetHeader>

      <div class="grid min-h-0 flex-1 auto-rows-max content-start gap-6 overflow-y-auto px-6 py-5">
        <Alert v-if="detail.isError.value" variant="destructive" role="alert">
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{
              notFound
                ? t('payouts.payables.detail.notFound')
                : t('payouts.payables.detail.loadFailed')
            }}
            <Button v-if="!notFound" variant="outline" size="sm" @click="detail.refetch()">{{
              t('common.retry')
            }}</Button>
          </AlertDescription>
        </Alert>

        <div v-else-if="detail.isPending.value" class="grid gap-2" aria-busy="true">
          <Skeleton v-for="n in 7" :key="n" class="h-8 w-full" />
        </div>

        <template v-else-if="d">
          <!-- Amount, method and where the money comes from. -->
          <div class="grid gap-4 rounded-xl border p-4 sm:grid-cols-2">
            <div>
              <p class="text-xs text-muted-foreground">{{ t('payouts.payables.detail.amount') }}</p>
              <p
                class="text-3xl tracking-tight tabular-nums"
                data-testid="disbursement-sheet-amount"
              >
                {{ money(d.amount.amount) }}
              </p>
              <p class="text-sm text-muted-foreground">
                {{
                  t('payouts.payables.detail.viaMethod', {
                    method: label('payouts.methods', d.method),
                  })
                }}
              </p>
            </div>
            <div>
              <p class="text-xs text-muted-foreground">
                {{ t('payouts.payables.detail.funding') }}
              </p>
              <p class="font-medium">
                {{ label('payouts.payables.funding', d.funding?.source || 'owner_funds') }}
              </p>
              <p v-if="d.funding?.advance" class="text-sm text-warning">
                {{ t('payouts.payables.table.plusAdvance', { amount: money(d.funding.advance) }) }}
                <template v-if="d.funding.advance_status">
                  · {{ label('payouts.payables.advanceStatus', d.funding.advance_status) }}
                </template>
              </p>
              <p v-if="d.funding?.batch_reference" class="text-sm text-muted-foreground">
                <Button
                  v-if="d.funding.batch_id"
                  variant="link"
                  class="h-auto p-0 text-sm"
                  :aria-label="t('payouts.batches.view', { reference: d.funding.batch_reference })"
                  data-testid="disbursement-sheet-batch"
                  @click="emit('viewBatch', d.funding.batch_id)"
                >
                  {{ t('payouts.payables.table.batch', { reference: d.funding.batch_reference }) }}
                </Button>
                <template v-else>{{
                  t('payouts.payables.table.batch', { reference: d.funding.batch_reference })
                }}</template>
              </p>
            </div>
          </div>

          <div class="grid gap-6 md:grid-cols-2">
            <section class="grid content-start gap-2">
              <h3 class="text-sm font-medium">{{ t('payouts.payables.detail.timeline') }}</h3>
              <ol class="grid gap-2" data-testid="disbursement-sheet-timeline">
                <li
                  v-for="event in timeline"
                  :key="event.id"
                  class="grid border-l-2 pl-3 text-sm"
                  :class="
                    event.at
                      ? event.id === 'failed'
                        ? 'border-destructive'
                        : 'border-primary'
                      : 'border-border text-muted-foreground'
                  "
                  :data-testid="`disbursement-sheet-event-${event.id}`"
                >
                  <span class="font-medium">{{
                    t(`payouts.payables.detail.events.${event.id}`)
                  }}</span>
                  <span class="text-xs text-muted-foreground">{{
                    event.at
                      ? formatDateTime(event.at, locale)
                      : t('payouts.payables.detail.pending')
                  }}</span>
                </li>
              </ol>
              <div
                v-if="d.failure_reason"
                class="grid text-sm"
                data-testid="disbursement-sheet-reason"
              >
                <span class="text-xs text-muted-foreground">{{
                  t('payouts.payables.detail.failureReason')
                }}</span>
                <span class="text-destructive">{{ d.failure_reason }}</span>
              </div>
              <div
                v-if="d.cancellation_reason"
                class="grid text-sm"
                data-testid="disbursement-sheet-reason"
              >
                <span class="text-xs text-muted-foreground">{{
                  t('payouts.payables.detail.cancelReason')
                }}</span>
                <span>{{ d.cancellation_reason }}</span>
              </div>
            </section>

            <div class="grid content-start gap-6">
              <section class="grid gap-1">
                <h3 class="text-sm font-medium">{{ t('payouts.payables.detail.destination') }}</h3>
                <div
                  v-if="destination && (destination.label || destination.tail)"
                  class="text-sm"
                  data-testid="disbursement-sheet-destination"
                >
                  <p>
                    {{ destination.label || label('payouts.destination.kinds', destination.kind) }}
                  </p>
                  <p v-if="destination.tail" class="font-mono text-xs text-muted-foreground">
                    •••• {{ destination.tail }}
                  </p>
                </div>
                <p v-else class="text-sm text-muted-foreground">
                  {{
                    d.status === 'confirmed' &&
                    (d.method === 'bank_transfer' || d.method === 'mobile_money')
                      ? t('payouts.payables.detail.accountNotRecorded')
                      : t('payouts.payables.detail.noDestination')
                  }}
                </p>
              </section>

              <section
                v-if="d.deposit_reference || d.confirmation_reference"
                class="grid gap-1"
                data-testid="disbursement-sheet-proof"
              >
                <h3 class="text-sm font-medium">{{ t('payouts.payables.detail.proof') }}</h3>
                <dl class="grid gap-1 text-sm">
                  <div v-if="d.deposit_reference" class="flex flex-wrap gap-x-2">
                    <dt class="text-muted-foreground">
                      {{ t('payouts.payables.detail.sentReference') }}
                    </dt>
                    <dd class="font-mono">{{ d.deposit_reference }}</dd>
                  </div>
                  <div v-if="d.confirmation_reference" class="flex flex-wrap gap-x-2">
                    <dt class="text-muted-foreground">
                      {{ t('payouts.payables.detail.confirmationReference') }}
                    </dt>
                    <dd class="font-mono">{{ d.confirmation_reference }}</dd>
                  </div>
                </dl>
              </section>

              <section v-if="d.owner_statement && d.payee_type === 'owner'" class="grid gap-1">
                <h3 class="text-sm font-medium">
                  {{ t('payouts.payables.detail.ownerStatement') }}
                </h3>
                <p class="text-sm">
                  <RouterLink
                    v-if="canViewStatements"
                    :to="{
                      name: 'agency.statements.review',
                      params: { ownerId: d.payee_id, statementId: d.owner_statement.id },
                    }"
                    class="text-primary hover:underline"
                    data-testid="disbursement-sheet-statement"
                    >{{ d.owner_statement.statement_number }}</RouterLink
                  >
                  <span v-else data-testid="disbursement-sheet-statement">{{
                    d.owner_statement.statement_number
                  }}</span>
                  <span v-if="d.owner_statement.period_start" class="text-muted-foreground">
                    · {{ formatDate(d.owner_statement.period_start, locale) }}
                    <template v-if="d.owner_statement.period_end">
                      – {{ formatDate(d.owner_statement.period_end, locale) }}</template
                    >
                  </span>
                </p>
              </section>

              <section v-if="d.notes" class="grid gap-1">
                <h3 class="text-sm font-medium">{{ t('payouts.payables.detail.notes') }}</h3>
                <p class="text-sm whitespace-pre-line" data-testid="disbursement-sheet-notes">
                  {{ d.notes }}
                </p>
              </section>
            </div>
          </div>

          <section v-if="d.bills?.length" class="grid gap-2" data-testid="disbursement-sheet-bills">
            <h3 class="text-sm font-medium">{{ t('payouts.payables.detail.bills') }}</h3>
            <ul class="divide-y rounded-xl border text-sm">
              <li
                v-for="bill in d.bills"
                :key="bill.expense_id"
                class="flex items-center justify-between gap-4 px-4 py-2.5"
              >
                <div class="min-w-0">
                  <p class="truncate">{{ bill.description }}</p>
                  <p v-if="bill.reference" class="font-mono text-xs text-muted-foreground">
                    {{ bill.reference }}
                  </p>
                </div>
                <div class="flex items-center gap-2">
                  <Badge v-if="bill.released" variant="muted">{{
                    t('payouts.payables.detail.billReleased')
                  }}</Badge>
                  <span class="tabular-nums">{{ money(bill.amount, bill.currency) }}</span>
                </div>
              </li>
            </ul>
          </section>

          <section v-if="showPayments" class="grid gap-2" data-testid="disbursement-sheet-payments">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h3 class="text-sm font-medium">{{ t('payouts.payables.detail.payments.title') }}</h3>
              <Button
                v-if="canAddPayment"
                variant="outline-primary"
                size="sm"
                shape="pill"
                data-testid="disbursement-sheet-add-payment"
                @click="emit('addPayment', d, remaining)"
              >
                <Plus />
                {{ t('payouts.payables.detail.payments.add') }}
              </Button>
            </div>
            <Alert v-if="payments.isError.value" variant="destructive" role="alert">
              <CircleAlert />
              <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
                {{ t('payouts.payables.detail.payments.loadFailed') }}
                <Button variant="outline" size="sm" @click="payments.refetch()">{{
                  t('common.retry')
                }}</Button>
              </AlertDescription>
            </Alert>
            <Skeleton v-else-if="payments.isPending.value" class="h-16 w-full" />
            <template v-else-if="payments.data.value">
              <dl
                class="grid grid-cols-2 gap-px overflow-hidden rounded-xl border bg-border text-sm"
              >
                <div class="bg-background px-4 py-2.5">
                  <dt class="text-xs text-muted-foreground">
                    {{ t('payouts.payables.detail.payments.paid') }}
                  </dt>
                  <dd class="tabular-nums text-success" data-testid="disbursement-sheet-paid">
                    {{ money(payments.data.value.paid.amount, payments.data.value.paid.currency) }}
                  </dd>
                </div>
                <div class="bg-background px-4 py-2.5">
                  <dt class="text-xs text-muted-foreground">
                    {{ t('payouts.payables.detail.payments.remaining') }}
                  </dt>
                  <dd class="tabular-nums" data-testid="disbursement-sheet-remaining">
                    {{
                      money(
                        payments.data.value.remaining.amount,
                        payments.data.value.remaining.currency,
                      )
                    }}
                  </dd>
                </div>
              </dl>
              <p
                v-if="payments.data.value.payments.length === 0"
                class="text-sm text-muted-foreground"
              >
                {{ t('payouts.payables.detail.payments.empty') }}
              </p>
              <ul v-else class="divide-y rounded-xl border text-sm">
                <li
                  v-for="p in payments.data.value.payments"
                  :key="p.id"
                  class="flex justify-between gap-4 px-4 py-2.5"
                >
                  <div class="min-w-0">
                    <p>{{ label('payouts.payables.channels', p.channel) }}</p>
                    <p class="text-xs text-muted-foreground">
                      {{ formatDate(p.paid_at, locale)
                      }}<template v-if="p.reference">
                        · <span class="font-mono">{{ p.reference }}</span></template
                      >
                    </p>
                  </div>
                  <span class="tabular-nums">{{ money(p.amount.amount, p.amount.currency) }}</span>
                </li>
              </ul>
            </template>
          </section>

          <section
            v-if="d.ledger_entries?.length"
            class="grid gap-2"
            data-testid="disbursement-sheet-ledger"
          >
            <h3 class="text-sm font-medium">{{ t('payouts.payables.detail.ledger.title') }}</h3>
            <div class="overflow-hidden rounded-xl border">
              <Table>
                <TableHeader class="bg-muted/50">
                  <TableRow class="hover:bg-transparent">
                    <TableHead scope="col" class="pl-4 text-muted-foreground">{{
                      t('payouts.payables.detail.ledger.date')
                    }}</TableHead>
                    <TableHead scope="col" class="text-muted-foreground">{{
                      t('payouts.payables.detail.ledger.account')
                    }}</TableHead>
                    <TableHead scope="col" class="text-right text-muted-foreground">{{
                      t('payouts.payables.detail.ledger.out')
                    }}</TableHead>
                    <TableHead scope="col" class="pr-4 text-right text-muted-foreground">{{
                      t('payouts.payables.detail.ledger.in')
                    }}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  <TableRow v-for="(entry, i) in d.ledger_entries" :key="i">
                    <TableCell class="pl-4 whitespace-nowrap text-muted-foreground">{{
                      formatDate(entry.occurred_at, locale)
                    }}</TableCell>
                    <TableCell>
                      <p>{{ ledgerAccount(entry) }}</p>
                      <p class="text-xs text-muted-foreground">
                        {{ ledgerCategory(entry.category) }}
                      </p>
                    </TableCell>
                    <TableCell class="text-right tabular-nums">{{
                      ledgerIn(entry) ? '' : money(Math.abs(entry.amount), entry.currency)
                    }}</TableCell>
                    <TableCell class="pr-4 text-right tabular-nums text-success">{{
                      ledgerIn(entry) ? money(Math.abs(entry.amount), entry.currency) : ''
                    }}</TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>
          </section>
        </template>
      </div>

      <SheetFooter class="mt-0 flex-row flex-wrap justify-end gap-2 border-t px-6 py-4">
        <p
          v-if="d && actionsFor(d.status).length === 0"
          class="mr-auto self-center text-xs text-muted-foreground"
        >
          {{ t('payouts.payables.actions.none') }}
        </p>
        <template v-if="d && canAct">
          <Button
            v-for="action in stopActions"
            :key="action"
            variant="outline-destructive"
            shape="pill"
            :class="action === stopActions[0] && 'mr-auto'"
            :data-testid="`disbursement-sheet-${action}`"
            @click="emit('action', d, action, hasPayments)"
          >
            {{ t(`payouts.payables.actions.${action}`) }}
          </Button>
        </template>
        <Button variant="outline" shape="pill" @click="open = false">{{
          t('payouts.actions.close')
        }}</Button>
        <template v-if="d && canAct">
          <Button
            v-for="action in mainActions"
            :key="action"
            shape="pill"
            :data-testid="`disbursement-sheet-${action}`"
            @click="emit('action', d, action, hasPayments)"
          >
            {{ t(`payouts.payables.actions.${action}`) }}
          </Button>
        </template>
      </SheetFooter>
    </SheetContent>
  </Sheet>
</template>
