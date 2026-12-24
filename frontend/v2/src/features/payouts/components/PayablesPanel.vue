<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { CircleAlert, CircleCheck, Filter, Signature, X } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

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
import { runDisbursementAction } from '@/features/owners/api'
import type { DisbursementAction } from '@/features/owners/types'
import { formatMoney, formatNumber } from '@/lib/format'
import { listApprovedBills, listDisbursements, payoutErrorKey, payoutKeys } from '../api'
import {
  PAYABLE_STATUSES,
  PAYEE_TYPES,
  type ApiDisbursementRow,
  type ApprovedBill,
  type PayableStatus,
  type PayeeType,
} from '../types'
import PayablesBillsPanel from './PayablesBillsPanel.vue'
import PayablesTable from './PayablesTable.vue'

/**
 * Payables (old app: Payment Center → Payables): the disbursements still to
 * pay, by step (to send for signature, awaiting signature, sent), and the
 * supplier bills waiting for a payment. The step and payee type are the
 * page's (its step cards, above the tabs, filter this table too); drafts can
 * be sent for signature together.
 */
const props = defineProps<{
  search: string
  /** May run a disbursement's steps and record a bill as paid (financial:update). */
  canAct: boolean
  /** May prepare a disbursement for a bill (disbursements:prepare). */
  canPrepare: boolean
  currency: string
}>()
const emit = defineEmits<{
  view: [row: ApiDisbursementRow]
  viewBatch: [batchId: string]
  action: [row: ApiDisbursementRow, action: DisbursementAction]
  prepareBill: [bill: ApprovedBill]
  billAlreadyPaid: [bill: ApprovedBill]
  notice: [text: string, tone: 'success' | 'error']
}>()

const { t, te, locale } = useI18n()
const queryClient = useQueryClient()

const PAGE_SIZES = [20, 50, 100] as const
/** The step shown (null: every open step), shared with the step cards. */
const step = defineModel<PayableStatus | null>('step', { default: null })
const payeeType = defineModel<string | null>('payeeType', { default: null })
const page = ref(1)
const pageSize = ref<number>(PAGE_SIZES[0])

const filters = computed(() => ({
  statuses: step.value ? [step.value] : PAYABLE_STATUSES,
  payeeType: (payeeType.value ?? '') as PayeeType | '',
  q: props.search.trim(),
  page: page.value,
  pageSize: pageSize.value,
}))
watch(
  () => [step.value, payeeType.value, props.search, pageSize.value],
  () => {
    page.value = 1
    selected.value = new Set()
  },
)

const list = useQuery({
  queryKey: computed(() => payoutKeys.disbursementList(filters.value)),
  queryFn: ({ signal }) => listDisbursements(filters.value, signal),
  placeholderData: (previous) => previous,
})
const rows = computed(() => list.data.value?.items ?? [])
const bills = useQuery({
  queryKey: payoutKeys.approvedBills(),
  queryFn: ({ signal }) => listApprovedBills(signal),
})
const billRows = computed(() => bills.data.value ?? [])

const listCurrency = computed(() => list.data.value?.currency || props.currency)
const money = (amount: number, currency = listCurrency.value) =>
  formatMoney({ amount, currency }, locale.value)

const billsPanel = ref<InstanceType<typeof PayablesBillsPanel> | null>(null)
/** The supplier bills card above the tabs scrolls down to them. */
function showBills() {
  const el = (billsPanel.value?.$el as HTMLElement | undefined) ?? null
  el?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
}

const typeOptions = computed(() =>
  PAYEE_TYPES.map((value) => ({ value, label: t(`payouts.payeeTypes.${value}`) })),
)
const statusOptions = computed(() =>
  PAYABLE_STATUSES.map((value) => ({ value, label: t(`payouts.disbursementStatus.${value}`) })),
)
/** The status pill and the step cards are the same filter. */
const stepFilter = computed<string | null>({
  get: () => step.value,
  set: (value) => {
    step.value = (PAYABLE_STATUSES as readonly string[]).includes(value ?? '')
      ? (value as PayableStatus)
      : null
  },
})
const narrowed = computed(() => !!(step.value || payeeType.value || props.search.trim()))
function clearFilters() {
  step.value = null
  payeeType.value = null
}

/* ---------------- selection: request signatures together ---------------- */

const selected = ref<Set<string>>(new Set())
function toggle(id: string, checked: boolean) {
  const next = new Set(selected.value)
  if (checked) next.add(id)
  else next.delete(id)
  selected.value = next
}
function toggleAll(checked: boolean) {
  selected.value = checked
    ? new Set(rows.value.filter((r) => r.status === 'draft').map((r) => r.id))
    : new Set()
}
const selectedDrafts = computed(() =>
  rows.value.filter((r) => r.status === 'draft' && selected.value.has(r.id)),
)
const selectedTotal = computed(() =>
  selectedDrafts.value.reduce((sum, r) => sum + r.amount.amount, 0),
)

/** One request per draft, in turn, so a refusal stops nothing else. */
const bulk = useMutation({
  mutationFn: async (drafts: ApiDisbursementRow[]) => {
    let done = 0
    let firstError: unknown = null
    for (const row of drafts) {
      try {
        await runDisbursementAction(row.id, { action: 'request_signature' })
        done++
      } catch (e) {
        firstError ??= e
      }
    }
    return { done, total: drafts.length, firstError }
  },
  onSuccess: async ({ done, total, firstError }) => {
    selected.value = new Set()
    await queryClient.invalidateQueries({ queryKey: payoutKeys.all })
    if (firstError)
      emit(
        'notice',
        t('payouts.payables.bulk.partial', {
          done: formatNumber(done, locale.value),
          total: formatNumber(total, locale.value),
          error: t(payoutErrorKey(firstError, te)),
        }),
        'error',
      )
    else
      emit(
        'notice',
        t('payouts.payables.bulk.done', { count: formatNumber(done, locale.value) }, done),
        'success',
      )
  },
})

defineExpose({ clearSelection: () => (selected.value = new Set()), showBills })
</script>

<template>
  <div class="grid gap-4" data-testid="payables-panel">
    <Card class="gap-0 overflow-hidden py-0" data-testid="payables-card">
      <div class="flex flex-wrap items-center gap-2 border-b px-3 py-3">
        <FilterPill
          v-model="payeeType"
          :label="t('payouts.payables.typeFilter.label')"
          :options="typeOptions"
          data-testid="payables-type-filter"
        />
        <FilterPill
          v-model="stepFilter"
          :label="t('payouts.payables.table.status')"
          :options="statusOptions"
          data-testid="payables-status-filter"
        />
        <p
          v-if="list.data.value && list.data.value.total > 0"
          class="ml-auto text-sm text-muted-foreground tabular-nums"
          data-testid="payables-total"
        >
          {{
            t(
              'payouts.payables.table.total',
              {
                count: formatNumber(list.data.value.total, locale),
                amount: money(
                  list.data.value.amount_total,
                  list.data.value.currency || listCurrency,
                ),
              },
              list.data.value.total,
            )
          }}
        </p>
      </div>

      <Alert
        v-if="list.isError.value"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="payables-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('payouts.payables.loadFailed') }}
          <Button variant="outline" size="sm" data-testid="payables-retry" @click="list.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>

      <Empty
        v-else-if="!list.isPending.value && rows.length === 0"
        class="py-14"
        data-testid="payables-empty"
      >
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <CircleCheck class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">{{
            narrowed ? t('payouts.payables.empty.filtered') : t('payouts.payables.empty.title')
          }}</EmptyTitle>
          <EmptyDescription v-if="!narrowed">{{
            t('payouts.payables.empty.hint')
          }}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent v-if="step || payeeType">
          <Button
            variant="outline"
            shape="pill"
            data-testid="payables-clear-filters"
            @click="clearFilters"
          >
            <Filter />
            {{ t('payouts.payables.empty.clear') }}
          </Button>
        </EmptyContent>
      </Empty>

      <template v-else>
        <PayablesTable
          :rows="rows"
          :selected="selected"
          :can-act="canAct"
          :loading="list.isPending.value"
          @toggle="toggle"
          @toggle-all="toggleAll"
          @view="emit('view', $event)"
          @view-batch="emit('viewBatch', $event)"
          @action="(row, action) => emit('action', row, action)"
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
    </Card>

    <PayablesBillsPanel
      ref="billsPanel"
      :bills="billRows"
      :loading="bills.isPending.value"
      :error="bills.isError.value"
      :can-prepare="canPrepare"
      :can-mark-paid="canAct"
      @prepare="emit('prepareBill', $event)"
      @already-paid="emit('billAlreadyPaid', $event)"
      @retry="bills.refetch()"
    />

    <!-- Drafts ticked: ask for their signatures together. -->
    <div
      v-if="selectedDrafts.length > 0"
      class="sticky bottom-3 z-10 flex flex-wrap items-center justify-between gap-3 rounded-2xl border bg-background/95 px-4 py-3 shadow-lg backdrop-blur"
      role="region"
      :aria-label="
        t('payouts.payables.bulk.selected', { count: selectedDrafts.length }, selectedDrafts.length)
      "
      data-testid="payables-selection-bar"
    >
      <div class="flex flex-wrap items-center gap-x-6 gap-y-2 text-sm">
        <span class="font-medium" data-testid="payables-selection-count">{{
          t(
            'payouts.payables.bulk.selected',
            { count: formatNumber(selectedDrafts.length, locale) },
            selectedDrafts.length,
          )
        }}</span>
        <span class="text-xl tabular-nums">{{
          money(selectedTotal, selectedDrafts[0]?.amount.currency)
        }}</span>
        <Button
          variant="outline-destructive"
          shape="pill"
          :disabled="bulk.isPending.value"
          data-testid="payables-clear-selection"
          @click="selected = new Set()"
        >
          <X />
          {{ t('payouts.payables.bulk.clear') }}
        </Button>
      </div>
      <Button
        shape="pill"
        size="lg"
        class="px-4"
        :disabled="bulk.isPending.value"
        data-testid="payables-request-signatures"
        @click="bulk.mutate(selectedDrafts)"
      >
        <Signature />
        {{
          t('payouts.payables.bulk.requestSignature', {
            count: formatNumber(selectedDrafts.length, locale),
          })
        }}
      </Button>
    </div>
  </div>
</template>
