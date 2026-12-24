<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown, CircleAlert, LoaderCircle, Receipt } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatDate, formatMoney, formatNumber } from '@/lib/format'
import { billSupplier, localDay } from '../display'
import type { ApprovedBill } from '../types'

/**
 * Supplier bills to pay (old app: PayablesBillsPanel): approved bills with no
 * payment yet, soonest due first. A vendor's bill is paid through a vendor
 * disbursement (signature, then Payables) or recorded as already paid; a bill
 * with no vendor can only be recorded as paid. Preparing a payment needs
 * disbursements:prepare (POST /disbursements); recording a bill as paid needs
 * financial:update (PATCH /expenses/{id}).
 */
const props = defineProps<{
  bills: ApprovedBill[]
  loading?: boolean
  error?: boolean
  canPrepare: boolean
  canMarkPaid: boolean
}>()
const emit = defineEmits<{
  prepare: [bill: ApprovedBill]
  alreadyPaid: [bill: ApprovedBill]
  retry: []
}>()

const { t, locale } = useI18n()
const today = localDay()

/** Soonest due first; bills with no due date last. */
const sorted = computed(() =>
  [...props.bills].sort((a, b) => {
    const da = a.due_date?.slice(0, 10) ?? '9999-12-31'
    const db = b.due_date?.slice(0, 10) ?? '9999-12-31'
    return da.localeCompare(db)
  }),
)
const currency = computed(() => sorted.value[0]?.total_amount.currency ?? 'XOF')
const total = computed(() => props.bills.reduce((sum, b) => sum + b.total_amount.amount, 0))

const supplier = (bill: ApprovedBill) => billSupplier(t, bill)
const overdue = (bill: ApprovedBill) => !!bill.due_date && bill.due_date.slice(0, 10) < today
function funding(bill: ApprovedBill) {
  const key = bill.funded_by === 'agency' ? 'agency' : bill.bearer_type
  return key && ['owner', 'renter', 'agency', 'passthrough'].includes(key)
    ? t(`payouts.payables.bills.bearers.${key}`)
    : '—'
}
</script>

<template>
  <Card class="gap-0 overflow-hidden py-0" data-testid="payables-bills">
    <div class="flex flex-wrap items-baseline justify-between gap-2 border-b px-4 py-3">
      <div>
        <h2 class="text-sm font-medium">{{ t('payouts.payables.bills.title') }}</h2>
        <p class="text-xs text-muted-foreground">{{ t('payouts.payables.bills.hint') }}</p>
      </div>
      <p
        v-if="!loading && !error && bills.length"
        class="text-sm text-muted-foreground tabular-nums"
        data-testid="payables-bills-total"
      >
        {{
          t(
            'payouts.payables.bills.total',
            {
              count: formatNumber(bills.length, locale),
              amount: formatMoney({ amount: total, currency }, locale),
            },
            bills.length,
          )
        }}
      </p>
    </div>

    <Alert v-if="error" variant="destructive" role="alert" class="m-3 w-auto">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t('payouts.payables.bills.loadFailed') }}
        <Button
          variant="outline"
          size="sm"
          data-testid="payables-bills-retry"
          @click="emit('retry')"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <div v-else-if="loading" class="grid gap-2 p-4">
      <Skeleton v-for="n in 3" :key="n" class="h-8 w-full" />
    </div>

    <p
      v-else-if="sorted.length === 0"
      class="flex items-center gap-2 px-4 py-6 text-sm text-muted-foreground"
      data-testid="payables-bills-empty"
    >
      <Receipt class="size-4" aria-hidden="true" />
      {{ t('payouts.payables.bills.empty') }}
    </p>

    <Table v-else :aria-label="t('payouts.payables.bills.title')">
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead scope="col" class="pl-4 text-muted-foreground">
            {{ t('payouts.payables.bills.supplier') }}
          </TableHead>
          <TableHead scope="col" class="text-right text-muted-foreground">
            {{ t('payouts.payables.bills.amount') }}
          </TableHead>
          <TableHead scope="col" class="hidden text-muted-foreground md:table-cell">
            {{ t('payouts.payables.bills.funding') }}
          </TableHead>
          <TableHead scope="col" class="text-muted-foreground">
            {{ t('payouts.payables.bills.due') }}
          </TableHead>
          <TableHead
            v-if="canPrepare || canMarkPaid"
            scope="col"
            class="pr-4 text-right text-muted-foreground"
          >
            <span class="sr-only">{{ t('payouts.payables.table.actions') }}</span>
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="bill in sorted" :key="bill.id" :data-testid="`payables-bill-${bill.id}`">
          <TableCell class="pl-4">
            <div class="grid min-w-40">
              <span class="max-w-64 truncate font-medium" :title="supplier(bill)">{{
                supplier(bill)
              }}</span>
              <span class="max-w-72 truncate text-xs text-muted-foreground">
                <span v-if="bill.reference" class="font-mono">{{ bill.reference }} · </span
                >{{ bill.description }}
              </span>
            </div>
          </TableCell>
          <TableCell class="text-right font-medium whitespace-nowrap tabular-nums">
            {{ formatMoney(bill.total_amount, locale) }}
          </TableCell>
          <TableCell class="hidden text-sm md:table-cell">{{ funding(bill) }}</TableCell>
          <TableCell class="text-sm whitespace-nowrap">
            <span
              v-if="bill.due_date"
              :class="overdue(bill) ? 'font-medium text-destructive' : ''"
              :data-testid="`payables-bill-due-${bill.id}`"
            >
              {{ formatDate(bill.due_date, locale) }}
              <span v-if="overdue(bill)" class="sr-only"
                >({{ t('payouts.payables.bills.overdue') }})</span
              >
            </span>
            <span v-else class="text-muted-foreground">{{
              t('payouts.payables.bills.noDue')
            }}</span>
          </TableCell>
          <TableCell v-if="canPrepare || canMarkPaid" class="pr-4 text-right">
            <Badge
              v-if="bill.payment_in_progress"
              variant="info"
              class="gap-1"
              :data-testid="`payables-bill-progress-${bill.id}`"
            >
              <LoaderCircle class="size-3" aria-hidden="true" />
              {{
                t('payouts.payables.bills.inProgress', {
                  status: t(
                    `payouts.disbursementStatus.${bill.payment_in_progress.disbursement_status}`,
                  ),
                })
              }}
            </Badge>
            <!-- A vendor's bill, both allowed: the two ways, in a menu. -->
            <DropdownMenu v-else-if="bill.vendor_id && canPrepare && canMarkPaid">
              <DropdownMenuTrigger as-child>
                <Button
                  variant="outline-primary"
                  size="sm"
                  shape="pill"
                  :aria-label="t('payouts.payables.bills.payFor', { name: supplier(bill) })"
                  :data-testid="`payables-bill-pay-${bill.id}`"
                >
                  {{ t('payouts.payables.bills.pay') }}
                  <ChevronDown aria-hidden="true" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" class="w-72">
                <DropdownMenuItem
                  class="grid items-start gap-0.5"
                  :data-testid="`payables-bill-prepare-${bill.id}`"
                  @select="emit('prepare', bill)"
                >
                  <span class="font-medium">{{ t('payouts.payables.bills.prepare') }}</span>
                  <span class="text-xs text-muted-foreground">{{
                    t('payouts.payables.bills.prepareHint')
                  }}</span>
                </DropdownMenuItem>
                <DropdownMenuItem
                  class="grid items-start gap-0.5"
                  :data-testid="`payables-bill-already-paid-${bill.id}`"
                  @select="emit('alreadyPaid', bill)"
                >
                  <span class="font-medium">{{ t('payouts.payables.bills.alreadyPaid') }}</span>
                  <span class="text-xs text-muted-foreground">{{
                    t('payouts.payables.bills.alreadyPaidHint')
                  }}</span>
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
            <!-- Only one way open: that one, as a button. -->
            <Button
              v-else-if="bill.vendor_id && canPrepare"
              variant="outline-primary"
              size="sm"
              shape="pill"
              :aria-label="t('payouts.payables.bills.payFor', { name: supplier(bill) })"
              :title="t('payouts.payables.bills.prepareHint')"
              :data-testid="`payables-bill-pay-${bill.id}`"
              @click="emit('prepare', bill)"
            >
              {{ t('payouts.payables.bills.prepare') }}
            </Button>
            <Button
              v-else-if="canMarkPaid"
              variant="outline-primary"
              size="sm"
              shape="pill"
              :aria-label="t('payouts.payables.bills.payFor', { name: supplier(bill) })"
              :title="t('payouts.payables.bills.alreadyPaidHint')"
              :data-testid="`payables-bill-pay-${bill.id}`"
              @click="emit('alreadyPaid', bill)"
            >
              {{ t('payouts.payables.bills.alreadyPaid') }}
            </Button>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </Card>
</template>
