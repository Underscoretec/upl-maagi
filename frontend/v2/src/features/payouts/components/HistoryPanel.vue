<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, Filter, History, Receipt, X } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import DatePicker from '@/components/DatePicker.vue'
import FilterPill from '@/components/FilterPill.vue'
import ListPagination from '@/components/ListPagination.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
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
import { listDisbursements, listPaidBills, payoutKeys } from '../api'
import { billSupplier } from '../display'
import {
  HISTORY_STATUSES,
  PAYEE_TYPES,
  type ApiDisbursementRow,
  type HistoryStatus,
  type PaidBill,
  type PayeeType,
} from '../types'
import PayablesTable from './PayablesTable.vue'

/**
 * History (old app: Payment Center → History): the payments that are
 * finished (paid, cancelled or failed), newest first, by payee type, status
 * and the period the money left in (GET /disbursements?paid_from&paid_to),
 * with their total. Supplier bills paid outside a disbursement are expenses,
 * not disbursements: the period's count and total are shown beside, and
 * "Supplier bills" in the payee list shows them instead (GET
 * /expenses?status=paid). An owner's row opens their statements.
 */
const props = defineProps<{
  search: string
  currency: string
  /** May open an owner's statements (agency_financials:view). */
  canViewStatements: boolean
}>()
const emit = defineEmits<{
  view: [row: ApiDisbursementRow]
  viewBatch: [batchId: string]
}>()

const { t, locale } = useI18n()

const PAGE_SIZES = [20, 50, 100] as const
/** A payee type, or 'bills': the supplier bills paid instead of disbursements. */
const payeeType = ref<string | null>(null)
const status = ref<string | null>(null)
const paidFrom = ref('')
const paidTo = ref('')
const page = ref(1)
const pageSize = ref<number>(PAGE_SIZES[0])
const showBills = computed(() => payeeType.value === 'bills')

watch([payeeType, status, paidFrom, paidTo, () => props.search, pageSize], () => (page.value = 1))

const filters = computed(() => ({
  statuses: status.value ? [status.value] : HISTORY_STATUSES,
  payeeType: (showBills.value ? '' : (payeeType.value ?? '')) as PayeeType | '',
  q: props.search.trim(),
  paidFrom: paidFrom.value,
  paidTo: paidTo.value,
  page: page.value,
  pageSize: pageSize.value,
}))
const list = useQuery({
  queryKey: computed(() => payoutKeys.disbursementList(filters.value)),
  queryFn: ({ signal }) => listDisbursements(filters.value, signal),
  placeholderData: (previous) => previous,
  enabled: computed(() => !showBills.value),
})
const rows = computed(() => list.data.value?.items ?? [])

/** The bills paid in the period: their count and total beside the list, or the list itself. */
const billFilters = computed(() => ({
  paidFrom: paidFrom.value,
  paidTo: paidTo.value,
  page: showBills.value ? page.value : 1,
  pageSize: showBills.value ? pageSize.value : 1,
}))
const bills = useQuery({
  queryKey: computed(() => payoutKeys.paidBills(billFilters.value)),
  queryFn: ({ signal }) => listPaidBills(billFilters.value, signal),
  placeholderData: (previous) => previous,
})
const billRows = computed(() => bills.data.value?.items ?? [])

const money = (amount: number, currency?: string) =>
  formatMoney({ amount, currency: currency || props.currency }, locale.value)
const supplier = (bill: PaidBill) => billSupplier(t, bill)

const typeOptions = computed(() => [
  ...PAYEE_TYPES.map((value) => ({ value, label: t(`payouts.payeeTypes.${value}`) })),
  { value: 'bills', label: t('payouts.history.supplierBills') },
])
const statusOptions = computed(() =>
  HISTORY_STATUSES.map((value) => ({ value, label: t(`payouts.disbursementStatus.${value}`) })),
)
const statusFilter = computed<string | null>({
  get: () => status.value,
  set: (value) => {
    status.value = (HISTORY_STATUSES as readonly string[]).includes(value ?? '')
      ? (value as HistoryStatus)
      : null
  },
})
const narrowed = computed(
  () =>
    !!(payeeType.value || status.value || paidFrom.value || paidTo.value || props.search.trim()),
)
/** The picker's name says which end it is and the day picked. */
function dayLabel(field: 'from' | 'to', day: string) {
  return t('payouts.history.dayLabel', {
    field: t(`payouts.history.${field}`),
    date: day ? formatDate(day, locale.value) : t('payouts.history.noDay'),
  })
}
function clearPeriod() {
  paidFrom.value = ''
  paidTo.value = ''
}
function clearFilters() {
  payeeType.value = null
  status.value = null
  clearPeriod()
}

/** No day after today; the end of the period cannot come before its start. */
const today = new Date().toISOString().slice(0, 10)
/** History ticks nothing. */
const NONE: ReadonlySet<string> = new Set()
</script>

<template>
  <Card class="gap-0 overflow-hidden py-0" data-testid="history-panel">
    <div class="flex flex-wrap items-center gap-2 border-b px-3 py-3">
      <FilterPill
        v-model="payeeType"
        :label="t('payouts.payables.typeFilter.label')"
        :options="typeOptions"
        data-testid="history-type-filter"
      />
      <FilterPill
        v-if="!showBills"
        v-model="statusFilter"
        :label="t('payouts.payables.table.status')"
        :options="statusOptions"
        data-testid="history-status-filter"
      />
      <div
        class="flex flex-wrap items-center gap-2 text-sm text-muted-foreground"
        role="group"
        :aria-label="t('payouts.history.period')"
        data-testid="history-period"
      >
        <span>{{ t('payouts.history.period') }}</span>
        <DatePicker
          v-model="paidFrom"
          :max="paidTo || today"
          :placeholder="t('payouts.history.from')"
          :aria-label="dayLabel('from', paidFrom)"
          class="h-9 w-40"
          data-testid="history-paid-from"
        />
        <span aria-hidden="true">–</span>
        <DatePicker
          v-model="paidTo"
          :min="paidFrom || undefined"
          :max="today"
          :placeholder="t('payouts.history.to')"
          :aria-label="dayLabel('to', paidTo)"
          class="h-9 w-40"
          data-testid="history-paid-to"
        />
        <Button
          v-if="paidFrom || paidTo"
          variant="ghost"
          size="icon-sm"
          :aria-label="t('payouts.history.clearPeriod')"
          data-testid="history-period-clear"
          @click="clearPeriod"
        >
          <X />
        </Button>
      </div>
    </div>

    <!-- What matches: the payments and their total, and the supplier bills paid in the period. -->
    <div
      v-if="!showBills"
      class="flex flex-wrap items-center gap-x-6 gap-y-1 border-b px-4 py-2.5 text-sm text-muted-foreground"
      data-testid="history-totals"
    >
      <span v-if="list.data.value" data-testid="history-total">
        {{
          t(
            'payouts.history.payments',
            { count: formatNumber(list.data.value.total, locale) },
            list.data.value.total,
          )
        }}
        ·
        <span class="font-medium text-foreground tabular-nums">{{
          money(list.data.value.amount_total, list.data.value.currency)
        }}</span>
      </span>
      <span v-if="bills.data.value?.total" data-testid="history-bills-summary">
        {{
          t(
            'payouts.history.billsPaid',
            { count: formatNumber(bills.data.value.total, locale) },
            bills.data.value.total,
          )
        }}
        ·
        <span class="font-medium text-foreground tabular-nums">{{
          money(bills.data.value.amount_total ?? 0, bills.data.value.currency)
        }}</span>
        <Button
          variant="link"
          size="xs"
          class="ml-1 h-auto p-0"
          data-testid="history-bills-show"
          @click="payeeType = 'bills'"
        >
          {{ t('payouts.history.showBills') }}
        </Button>
      </span>
    </div>

    <!-- Supplier bills paid. -->
    <template v-if="showBills">
      <div
        v-if="bills.data.value?.total"
        class="flex flex-wrap items-baseline justify-between gap-2 border-b px-4 py-2.5"
      >
        <p class="text-xs text-muted-foreground">{{ t('payouts.history.billsHint') }}</p>
        <p class="text-sm text-muted-foreground tabular-nums" data-testid="history-bills-total">
          {{
            t(
              'payouts.history.billsPaid',
              { count: formatNumber(bills.data.value.total, locale) },
              bills.data.value.total,
            )
          }}
          ·
          <span class="font-medium text-foreground">{{
            money(bills.data.value.amount_total ?? 0, bills.data.value.currency)
          }}</span>
        </p>
      </div>
      <Alert
        v-if="bills.isError.value"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="history-bills-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('payouts.history.billsFailed') }}
          <Button variant="outline" size="sm" @click="bills.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <div v-else-if="bills.isPending.value" class="grid gap-2 p-4">
        <Skeleton v-for="n in 4" :key="n" class="h-8 w-full" />
      </div>
      <Empty v-else-if="billRows.length === 0" class="py-14" data-testid="history-bills-empty">
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <Receipt class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">{{ t('payouts.history.billsEmpty') }}</EmptyTitle>
        </EmptyHeader>
      </Empty>
      <template v-else>
        <Table :aria-label="t('payouts.history.supplierBills')" data-testid="history-bills-table">
          <TableHeader class="bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead scope="col" class="pl-4 text-muted-foreground">
                {{ t('payouts.payables.bills.supplier') }}
              </TableHead>
              <TableHead scope="col" class="text-right text-muted-foreground">
                {{ t('payouts.payables.bills.amount') }}
              </TableHead>
              <TableHead scope="col" class="pr-4 text-muted-foreground">
                {{ t('payouts.history.paidOn') }}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow
              v-for="bill in billRows"
              :key="bill.id"
              :data-testid="`history-bill-${bill.id}`"
            >
              <TableCell class="pl-4 whitespace-normal">
                <div class="grid max-w-md min-w-44">
                  <span class="font-medium">{{ supplier(bill) }}</span>
                  <span class="truncate text-xs text-muted-foreground" :title="bill.description">
                    <template v-if="bill.reference">
                      <span class="font-mono">{{ bill.reference }}</span> ·
                    </template>
                    {{ bill.description }}
                  </span>
                </div>
              </TableCell>
              <TableCell class="text-right font-medium whitespace-nowrap tabular-nums">
                {{ money(bill.total_amount.amount, bill.total_amount.currency) }}
              </TableCell>
              <TableCell class="pr-4 text-muted-foreground">
                {{ bill.paid_date ? formatDate(bill.paid_date, locale) : '—' }}
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <div v-if="bills.data.value" class="border-t px-4 py-3">
          <ListPagination
            :page="page"
            :page-size="pageSize"
            :total="bills.data.value.total"
            :total-pages="bills.data.value.total_pages"
            :page-sizes="PAGE_SIZES"
            @update:page="page = $event"
            @update:page-size="pageSize = $event"
          />
        </div>
      </template>
    </template>

    <!-- Finished payments. -->
    <template v-else>
      <Alert
        v-if="list.isError.value"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="history-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('payouts.history.loadFailed') }}
          <Button variant="outline" size="sm" data-testid="history-retry" @click="list.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <Empty
        v-else-if="!list.isPending.value && rows.length === 0"
        class="py-14"
        data-testid="history-empty"
      >
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <History class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">{{
            narrowed ? t('payouts.history.empty.filtered') : t('payouts.history.empty.title')
          }}</EmptyTitle>
          <EmptyDescription v-if="!narrowed">{{
            t('payouts.history.empty.hint')
          }}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent v-if="payeeType || status || paidFrom || paidTo">
          <Button
            variant="outline"
            shape="pill"
            data-testid="history-clear-filters"
            @click="clearFilters"
          >
            <Filter />
            {{ t('payouts.history.empty.clear') }}
          </Button>
        </EmptyContent>
      </Empty>
      <template v-else>
        <PayablesTable
          :rows="rows"
          :selected="NONE"
          :can-act="false"
          :loading="list.isPending.value"
          history
          :statements="canViewStatements"
          @view="emit('view', $event)"
          @view-batch="emit('viewBatch', $event)"
        />
        <div v-if="list.data.value" class="border-t px-4 py-3">
          <ListPagination
            :page="page"
            :page-size="pageSize"
            :total="list.data.value.total"
            :total-pages="list.data.value.total_pages"
            :page-sizes="PAGE_SIZES"
            @update:page="page = $event"
            @update:page-size="pageSize = $event"
          />
        </div>
      </template>
    </template>
  </Card>
</template>
