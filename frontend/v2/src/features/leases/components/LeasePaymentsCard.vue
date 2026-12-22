<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert, Hourglass } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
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
import { formatDate, formatMoney, formatPercent } from '@/lib/format'
import { getLeasePaymentSummary, leaseKeys, listLeasePayments } from '../api'
import { leaseEnumLabel, paymentStatusVariant } from '../display'
import type { ApiLeasePaymentRow } from '../types'

/**
 * The lease's billing so far: what was billed and collected from its start to
 * today (GET /leases/:id/payment-summary), then each invoice with what was
 * paid on it, and payments recorded without an invoice (GET /leases/:id/payments).
 * Each part loads and fails on its own, without blocking the rest of the page.
 */
const props = defineProps<{ leaseId: string }>()

const { t, te, locale } = useI18n()

const summary = useQuery({
  queryKey: computed(() => leaseKeys.paymentSummary(props.leaseId)),
  queryFn: ({ signal }) => getLeasePaymentSummary(props.leaseId, signal),
})
const payments = useQuery({
  queryKey: computed(() => leaseKeys.payments(props.leaseId, locale.value)),
  queryFn: ({ signal }) => listLeasePayments(props.leaseId, signal),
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
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="lease-payments">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('leases.detail.sections.payments') }}</h2>
      </CardTitle>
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
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </CardContent>
  </Card>
</template>
