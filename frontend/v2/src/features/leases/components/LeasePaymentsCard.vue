<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { CircleAlert, Hourglass } from '@lucide/vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import RecordPaymentDialog from '@/features/payments/components/RecordPaymentDialog.vue'
import type { PaymentTarget } from '@/features/payments/types'
import { formatDate, formatMoney, formatPercent } from '@/lib/format'
import { getLeasePaymentSummary, leaseKeys, listLeasePayments } from '../api'
import { leaseEnumLabel, paymentStatusVariant } from '../display'
import type { ApiLease, ApiLeasePaymentRow } from '../types'
import ClearanceDialog from './ClearanceDialog.vue'

/**
 * The lease's billing so far: what was billed and collected from its start to
 * today (GET /leases/:id/payment-summary), then each invoice with what was
 * paid on it, and payments recorded without an invoice (GET /leases/:id/payments).
 * Each part loads and fails on its own, without blocking the rest of the page.
 */
const props = defineProps<{ lease: ApiLease }>()

const { t, te, locale } = useI18n()

const summary = useQuery({
  queryKey: computed(() => leaseKeys.paymentSummary(props.lease.id)),
  queryFn: ({ signal }) => getLeasePaymentSummary(props.lease.id, signal),
})
const payments = useQuery({
  queryKey: computed(() => leaseKeys.payments(props.lease.id, locale.value)),
  queryFn: ({ signal }) => listLeasePayments(props.lease.id, signal),
})

/** The summary's figures: minor units sent as numbers, in the lease's currency. */
const figures = computed(() => {
  const s = summary.data.value
  if (!s) return []
  const money = (amount: number) =>
    formatMoney({ amount: Math.round(amount), currency: s.currency }, locale.value)
  return [
    { id: 'billed', value: money(s.total_due) },
    { id: 'collected', value: money(s.total_paid) },
    { id: 'arrears', value: money(s.total_arrears), alert: s.total_arrears > 0 },
    {
      id: 'rate',
      value: s.total_due > 0 ? formatPercent(s.collection_rate, locale.value) : '—',
    },
  ]
})

const day = (value?: string | null) => (value ? formatDate(value, locale.value) : '—')
const money = (value: { amount: number; currency: string }) => formatMoney(value, locale.value)

/** "Jan 2026" from the server when it has it, else the invoice's dates. */
function periodOf(row: ApiLeasePaymentRow) {
  if (row.source === 'advance') return t('leases.detail.payments.advance')
  if (row.period?.label) return row.period.label
  if (row.period_start && row.period_end) return `${day(row.period_start)} – ${day(row.period_end)}`
  return '—'
}
const clearing = (row: ApiLeasePaymentRow) => row.clearance_status === 'pending'

const auth = useAuthStore()
const canSettle = (row: ApiLeasePaymentRow) =>
  clearing(row) && !!row.payment_id && auth.can('financial:update')
/** A payment needs the renter who pays: on any lease, against one invoice or none. */
const canRecord = computed(() => !!props.lease.renter_id && auth.can('financial:create'))
const UNPAID = ['pending', 'overdue', 'partial']
const canPay = (row: ApiLeasePaymentRow) =>
  canRecord.value && !!row.invoice_id && UNPAID.includes(row.status)

const paying = shallowRef(false)
const target = shallowRef<PaymentTarget | null>(null)
const currency = computed(
  () => target.value?.remaining.currency ?? props.lease.monthly_rent.currency,
)
/** Without a row, the server pays the renter's oldest open invoices first. */
function record(row?: ApiLeasePaymentRow) {
  target.value = row
    ? {
        invoiceId: row.invoice_id!,
        label: row.invoice_number || row.period?.label || '—',
        remaining: {
          amount: Math.max(0, row.amount_due.amount - row.amount_paid.amount),
          currency: row.amount_due.currency,
        },
        dueDate: row.due_date,
        pending: clearing(row) ? row.pending_amount : undefined,
      }
    : null
  paying.value = true
}

const toast = useToast()
const queryClient = useQueryClient()
async function recorded({ pending }: { pending: boolean }) {
  await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
  if (pending) toast.warning(t('leases.detail.payments.savedPending'))
  else toast.success(t('leases.detail.payments.recorded'))
}

const settling = shallowRef<{ row: ApiLeasePaymentRow; action: 'clear' | 'reverse' } | null>(null)
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="lease-payments">
    <CardHeader class="flex flex-row flex-wrap items-center justify-between gap-3 px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('leases.detail.sections.payments') }}</h2>
      </CardTitle>
      <Button
        v-if="canRecord"
        variant="outline"
        size="sm"
        data-testid="lease-payments-record"
        @click="record()"
      >
        {{ t('leases.detail.payments.record') }}
      </Button>
    </CardHeader>
    <CardContent class="grid gap-5 px-4 sm:px-6">
      <!-- The figures -->
      <Alert
        v-if="summary.isError.value"
        variant="destructive"
        role="alert"
        data-testid="lease-summary-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('leases.detail.payments.summaryError') }}
          <Button variant="outline" size="sm" @click="summary.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <div v-else-if="summary.isPending.value" class="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <Skeleton v-for="n in 4" :key="n" class="h-14 rounded-lg" />
      </div>
      <dl v-else class="grid grid-cols-2 gap-3 sm:grid-cols-4" data-testid="lease-payment-summary">
        <div
          v-for="figure in figures"
          :key="figure.id"
          class="grid gap-1 rounded-lg border px-3 py-2.5"
        >
          <dt class="text-xs text-muted-foreground">
            {{ t(`leases.detail.payments.figures.${figure.id}`) }}
          </dt>
          <dd
            class="font-medium tabular-nums"
            :class="figure.alert && 'text-destructive'"
            :data-testid="`lease-figure-${figure.id}`"
          >
            {{ figure.value }}
          </dd>
        </div>
      </dl>

      <!-- The invoices -->
      <Alert
        v-if="payments.isError.value"
        variant="destructive"
        role="alert"
        data-testid="lease-payments-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('leases.detail.payments.listError') }}
          <Button variant="outline" size="sm" @click="payments.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <div v-else-if="payments.isPending.value" class="grid gap-2">
        <Skeleton v-for="n in 3" :key="n" class="h-10 rounded-lg" />
      </div>
      <p
        v-else-if="(payments.data.value ?? []).length === 0"
        class="rounded-lg border border-dashed px-4 py-6 text-center text-sm text-muted-foreground"
        data-testid="lease-payments-empty"
      >
        {{ t('leases.detail.payments.empty') }}
      </p>
      <div v-else class="overflow-hidden rounded-lg border">
        <Table data-testid="lease-payments-table">
          <TableHeader class="bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="pl-4 text-muted-foreground">
                {{ t('leases.detail.payments.columns.invoice') }}
              </TableHead>
              <TableHead class="text-muted-foreground">
                {{ t('leases.detail.payments.columns.period') }}
              </TableHead>
              <TableHead class="text-muted-foreground">
                {{ t('leases.detail.payments.columns.due') }}
              </TableHead>
              <TableHead class="text-right text-muted-foreground">
                {{ t('leases.detail.payments.columns.amount') }}
              </TableHead>
              <TableHead class="text-right text-muted-foreground">
                {{ t('leases.detail.payments.columns.paid') }}
              </TableHead>
              <TableHead class="pr-4 text-muted-foreground">
                {{ t('leases.detail.payments.columns.status') }}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="row in payments.data.value"
              :key="row.id"
              class="hover:bg-transparent"
              data-testid="lease-payment-row"
            >
              <TableCell class="pl-4 font-mono text-xs whitespace-nowrap">
                {{ row.invoice_number || '—' }}
              </TableCell>
              <TableCell class="whitespace-nowrap">{{ periodOf(row) }}</TableCell>
              <TableCell class="whitespace-nowrap tabular-nums">{{ day(row.due_date) }}</TableCell>
              <TableCell class="text-right whitespace-nowrap tabular-nums">
                {{ row.source === 'advance' ? '—' : money(row.amount_due) }}
              </TableCell>
              <TableCell class="text-right whitespace-nowrap tabular-nums">
                <div class="grid justify-items-end">
                  <span>{{ money(row.amount_paid) }}</span>
                  <span
                    v-if="clearing(row) && row.pending_amount"
                    class="max-w-36 text-xs whitespace-normal text-muted-foreground"
                  >
                    {{
                      t('leases.detail.payments.pendingAmount', {
                        amount: money({
                          amount: row.pending_amount,
                          currency: row.amount_paid.currency || row.amount_due.currency,
                        }),
                      })
                    }}
                  </span>
                </div>
              </TableCell>
              <TableCell class="pr-4">
                <div class="grid justify-items-start gap-1">
                  <Badge :variant="paymentStatusVariant(row.status)">
                    {{ leaseEnumLabel(t, te, 'paymentStatuses', row.status) }}
                  </Badge>
                  <Badge
                    v-if="clearing(row)"
                    variant="warning"
                    data-testid="lease-payment-clearing"
                  >
                    <Hourglass aria-hidden="true" />
                    {{ t('leases.detail.payments.clearing') }}
                  </Badge>
                  <Button
                    v-if="canPay(row)"
                    variant="outline"
                    size="sm"
                    data-testid="lease-payment-record"
                    @click="record(row)"
                  >
                    {{ t('leases.detail.payments.record') }}
                  </Button>
                  <div v-if="canSettle(row)" class="flex flex-wrap gap-1">
                    <Button
                      variant="outline"
                      size="sm"
                      data-testid="lease-payment-clear"
                      @click="settling = { row, action: 'clear' }"
                    >
                      {{ t('leases.detail.clearance.clear.button') }}
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      class="text-destructive hover:text-destructive"
                      data-testid="lease-payment-reverse"
                      @click="settling = { row, action: 'reverse' }"
                    >
                      {{ t('leases.detail.clearance.reverse.button') }}
                    </Button>
                  </div>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>

      <RecordPaymentDialog
        v-if="canRecord"
        v-model:open="paying"
        :client-id="lease.renter_id!"
        :lease-id="lease.id"
        :currency="currency"
        :target="target"
        @recorded="recorded"
      />
      <ClearanceDialog
        v-if="settling"
        :row="settling.row"
        :action="settling.action"
        @close="settling = null"
      />
    </CardContent>
  </Card>
</template>
