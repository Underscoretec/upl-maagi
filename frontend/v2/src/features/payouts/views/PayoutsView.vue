<script setup lang="ts">
import { computed, ref } from 'vue'
import { FileText, Layers, Plus, Search } from '@lucide/vue'
import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { currencyDigits } from '@/features/properties/create/units'
import { formatMoney, formatNumber } from '@/lib/format'
import { runDisbursementAction } from '@/features/owners/api'
import type { DisbursementAction } from '@/features/owners/types'
import { listExceptions, listOwnerFunds, payoutErrorKey, payoutKeys } from '../api'
import ApprovalsKpiStrip, { type ApprovalsKpiId } from '../components/ApprovalsKpiStrip.vue'
import ApprovalsPanel from '../components/ApprovalsPanel.vue'
import BatchPlanSheet from '../components/BatchPlanSheet.vue'
import BatchSheet from '../components/BatchSheet.vue'
import BatchesPanel from '../components/BatchesPanel.vue'
import BillPaidDialog from '../components/BillPaidDialog.vue'
import DisbursementActionDialog from '../components/DisbursementActionDialog.vue'
import DisbursementPaymentDialog from '../components/DisbursementPaymentDialog.vue'
import DisbursementSheet from '../components/DisbursementSheet.vue'
import FundsKpiStrip, { type FundsKpiId } from '../components/FundsKpiStrip.vue'
import FundsPanel from '../components/FundsPanel.vue'
import HistoryPanel from '../components/HistoryPanel.vue'
import NewDisbursementDialog, {
  type DisbursementCreated,
} from '../components/NewDisbursementDialog.vue'
import OwnerFundsSheet from '../components/OwnerFundsSheet.vue'
import PayablesPanel from '../components/PayablesPanel.vue'
import PayablesStepStrip from '../components/PayablesStepStrip.vue'
import {
  type ExceptionSection,
  type FundsGroup,
  billSupplier,
  isPastDay,
  matchesSearch,
  ownerLabel,
  payeeLabel,
} from '../display'
import type { DisbursementPromptAction } from '../schemas'
import type {
  ApiBatch,
  ApiDisbursementRow,
  ApprovedBill,
  ExceptionGroup,
  OwnerFundsRow,
  OwnerFundsStatus,
  PayableStatus,
  PayeeType,
} from '../types'

/**
 * Finance → Payouts (old app: Payment Center). Funds: what each owner can be
 * paid now, a batch for several owners, one disbursement to anyone. The tab,
 * the day read and the search are kept in the URL (?tab=, ?as_of=, ?q=).
 * Payables: the disbursements still to pay and the supplier bills; an open
 * disbursement is kept in ?d= so it can be linked to. Batches: the batches
 * prepared from Funds; an open batch is kept in ?b=. Approvals and
 * exceptions: everything about paying out that needs a person, and what is
 * only watched.
 */
const TABS = ['funds', 'payables', 'batches', 'approvals', 'history'] as const
type PayoutsTab = (typeof TABS)[number]
/** The old app's tab names, still in links and bookmarks. */
const LEGACY_TABS: Record<string, PayoutsTab> = {
  owners: 'funds',
  vendors: 'payables',
  blocked: 'approvals',
}

const { t, te, locale } = useI18n()
const queryClient = useQueryClient()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const { currency: agencyCurrency } = useAgencyCurrency()
const canPrepare = computed(() => auth.can('disbursements:prepare'))
/**
 * A disbursement's steps (PATCH /disbursements/{id}), its payments and a bill
 * recorded as paid (PATCH /expenses/{id}) need financial:update.
 */
const canUpdate = computed(() => auth.can('financial:update'))
/** Statements (Finance › Statements, a statement's review page) need agency_financials:view. */
const canViewStatements = computed(() => auth.can('agency_financials:view'))
/** PATCH /payment-batches/{id} (signatures, record as sent) needs financial:create. */
const canSendBatches = computed(() => auth.can('financial:create'))

const single = (value: unknown) => (Array.isArray(value) ? value[0] : value)
function setQuery(patch: Record<string, string | undefined>) {
  const query = { ...route.query }
  for (const [key, value] of Object.entries(patch)) {
    if (value) query[key] = value
    else delete query[key]
  }
  void router.replace({ query })
}

const tab = computed<PayoutsTab>({
  get: () => {
    const raw = String(single(route.query.tab) ?? '')
    return (TABS as readonly string[]).includes(raw)
      ? (raw as PayoutsTab)
      : (LEGACY_TABS[raw] ?? 'funds')
  },
  set: (value) => setQuery({ tab: value === 'funds' ? undefined : value }),
})
/** A past day the figures are read at; '' for today. */
const asOf = computed(() => {
  const raw = single(route.query.as_of)
  return isPastDay(raw) ? raw : ''
})
const past = computed(() => !!asOf.value)

const searchText = computed({
  get: () => String(single(route.query.q) ?? ''),
  set: (value: string) => setQuery({ q: value.trim() ? value : undefined }),
})
const search = refDebounced(searchText, 200)

/* ---------------- funds ---------------- */

const funds = useQuery({
  queryKey: computed(() => payoutKeys.funds(asOf.value)),
  queryFn: ({ signal }) => listOwnerFunds(asOf.value, signal),
  enabled: computed(() => tab.value === 'funds'),
})
const owners = computed(() => funds.data.value?.owners ?? [])
const currency = computed(() => funds.data.value?.totals.currency || agencyCurrency.value)
const shownOwners = computed(() =>
  search.value.trim()
    ? owners.value.filter((o) => matchesSearch(`${ownerLabel(t, o)} ${o.owner_code}`, search.value))
    : owners.value,
)

const group = ref<FundsGroup | null>(null)
const status = ref<OwnerFundsStatus | null>(null)
const breakdown = ref(false)
const narrowed = computed(() => !!(search.value.trim() || group.value || status.value))

/** A KPI card filters the table to the owners behind it; again, and it stops. */
const KPI_FILTERS: Record<
  FundsKpiId,
  { group: FundsGroup | null; status: OwnerFundsStatus | null }
> = {
  available: { group: 'with_funds', status: null },
  inProgress: { group: null, status: 'in_progress' },
  notCleared: { group: null, status: 'waiting_clearance' },
  owed: { group: 'debit', status: null },
}
const activeKpi = computed<FundsKpiId | null>(() => {
  const match = (Object.keys(KPI_FILTERS) as FundsKpiId[]).find(
    (id) => KPI_FILTERS[id].group === group.value && KPI_FILTERS[id].status === status.value,
  )
  return match ?? null
})
function toggleKpi(id: FundsKpiId) {
  const off = activeKpi.value === id
  group.value = off ? null : KPI_FILTERS[id].group
  status.value = off ? null : KPI_FILTERS[id].status
}
function clearFilters() {
  group.value = null
  status.value = null
  searchText.value = ''
}

/* ---------------- sheets and the dialog ---------------- */

const sheetOwner = ref<string | null>(null)
const sheetOpen = ref(false)
function viewOwner(row: OwnerFundsRow) {
  sheetOwner.value = row.owner_id
  sheetOpen.value = true
}

const planOwners = ref<OwnerFundsRow[]>([])
const planOpen = ref(false)
const fundsPanel = ref<InstanceType<typeof FundsPanel> | null>(null)
function prepareBatch(rows: OwnerFundsRow[]) {
  planOwners.value = rows
  planOpen.value = true
}
/** "Prepare a batch" in the toolbar: every owner with funds to pay out. */
const payableOwners = computed(() => owners.value.filter((o) => o.available > 0))

const dialogOpen = ref(false)
const prefill = ref<{
  payeeType: PayeeType
  payeeId: string
  payeeName?: string
  billIds?: string[]
} | null>(null)
function newDisbursement(row?: OwnerFundsRow) {
  prefill.value = row ? { payeeType: 'owner', payeeId: row.owner_id } : null
  sheetOpen.value = false
  dialogOpen.value = true
}

/** What happened, as a toast (the app's one way to say it). */
const toast = useToast()
function showNotice(text: string, tone: 'success' | 'error' = 'success') {
  toast[tone](text, { testId: 'payouts-notice' })
}
function onCreated(result: DisbursementCreated) {
  showNotice(
    result.kind === 'batch'
      ? t('payouts.notice.advance', { name: result.name, reference: result.reference ?? '' })
      : t('payouts.notice.draft', { name: result.name }),
  )
}
function onBatchCreated(batch: ApiBatch) {
  fundsPanel.value?.clearSelection()
  showNotice(
    t('payouts.notice.batch', {
      reference: batch.reference,
      amount: formatMoney(
        { amount: batch.total, currency: batch.currency || currency.value },
        locale.value,
      ),
    }),
  )
}

/* ---------------- Batches ---------------- */

const SAFE_ID = /^[A-Za-z0-9_-]+$/
/** The batch open in the side panel, kept in ?b= so it can be linked to. */
const openBatch = computed(() => {
  const raw = String(single(route.query.b) ?? '')
  return SAFE_ID.test(raw) ? raw : null
})
const batchOpen = computed({
  get: () => !!openBatch.value,
  set: (value: boolean) => {
    if (!value) setQuery({ b: undefined })
  },
})
/** Open a batch from anywhere on the page: its tab, its panel, and nothing else on top. */
function viewBatch(id: string | null | undefined) {
  if (!id || !SAFE_ID.test(id)) return
  planOpen.value = false
  setQuery({ tab: 'batches', b: id, d: undefined })
}

/* ---------------- Approvals and exceptions ---------------- */

const exceptions = useQuery({
  queryKey: payoutKeys.exceptionList('open'),
  queryFn: ({ signal }) => listExceptions(false, signal),
  enabled: computed(() => tab.value === 'approvals'),
})
const approvalsSection = ref<ExceptionSection>('queue')
const approvalsGroup = ref<ExceptionGroup | null>(null)
const approvalsHandler = ref<string | null>(null)
const myExceptions = computed(() => {
  const me = auth.user?.id
  return me
    ? (exceptions.data.value?.items ?? []).filter(
        (i) => i.group !== 'monitoring' && i.assignee_id === me,
      ).length
    : 0
})
/** The card whose part of the queue is shown now. */
const activeApprovalsKpi = computed<ApprovalsKpiId | null>(() => {
  if (approvalsSection.value === 'monitoring') return 'monitoring'
  if (approvalsSection.value !== 'queue') return null
  if (approvalsGroup.value === 'approval' || approvalsGroup.value === 'exception')
    return approvalsGroup.value
  return approvalsHandler.value === 'me' ? 'mine' : null
})
/** A card opens its part of the queue; again, and it shows the whole queue. */
function toggleApprovalsKpi(id: ApprovalsKpiId) {
  const off = activeApprovalsKpi.value === id
  approvalsSection.value = id === 'monitoring' && !off ? 'monitoring' : 'queue'
  approvalsGroup.value = !off && (id === 'approval' || id === 'exception') ? id : null
  approvalsHandler.value = !off && id === 'mine' ? 'me' : null
}
function openOwnerFunds(ownerId: string) {
  sheetOwner.value = ownerId
  sheetOpen.value = true
}

/* ---------------- Payables ---------------- */

/** The step and payee type the Payables figures and table show. */
const payablesStep = ref<PayableStatus | null>(null)
const payablesPayeeType = ref<string | null>(null)
const payablesPanel = ref<InstanceType<typeof PayablesPanel> | null>(null)

/** The disbursement open in the side panel, kept in ?d= (old app's deep link). */
const openDisbursement = computed(() => {
  const raw = String(single(route.query.d) ?? '')
  return SAFE_ID.test(raw) ? raw : null
})
const disbursementOpen = computed({
  get: () => !!openDisbursement.value,
  set: (value: boolean) => {
    if (!value) setQuery({ d: undefined })
  },
})
function viewDisbursement(row: ApiDisbursementRow) {
  setQuery({ d: row.id })
}

const nameOf = (row: ApiDisbursementRow) => payeeLabel(t, row) || t('payouts.payeeTypes.other')
async function refreshPayouts() {
  await queryClient.invalidateQueries({ queryKey: payoutKeys.all })
}

/** Request signature runs at once; the other steps ask for a reference or a reason first. */
const prompt = ref<{ row: ApiDisbursementRow; action: DisbursementPromptAction } | null>(null)
const promptOpen = ref(false)
const promptHasPayments = ref(false)
const requestSignature = useMutation({
  mutationFn: (row: ApiDisbursementRow) =>
    runDisbursementAction(row.id, { action: 'request_signature' }),
  onSuccess: async (_data, row) => {
    await refreshPayouts()
    showNotice(t('payouts.payables.done.request_signature', { name: nameOf(row) }))
  },
  onError: (e) => showNotice(t(payoutErrorKey(e, te)), 'error'),
})
function startAction(row: ApiDisbursementRow, action: DisbursementAction, hasPayments = false) {
  if (action === 'request_signature') {
    if (!requestSignature.isPending.value) requestSignature.mutate(row)
    return
  }
  prompt.value = { row, action }
  promptHasPayments.value = hasPayments
  promptOpen.value = true
}
async function onActionDone(row: ApiDisbursementRow, action: DisbursementPromptAction) {
  await refreshPayouts()
  showNotice(t(`payouts.payables.done.${action}`, { name: nameOf(row) }))
}

const payment = ref<{ row: ApiDisbursementRow; remaining: number } | null>(null)
const paymentOpen = ref(false)
function addPayment(row: ApiDisbursementRow, remaining: number) {
  payment.value = { row, remaining }
  paymentOpen.value = true
}
async function onPaymentAdded(amount: number) {
  const currency = payment.value?.row.amount.currency ?? agencyCurrency.value
  await refreshPayouts()
  // `amount` is what was typed, in major units.
  const minor = Math.round(amount * 10 ** currencyDigits(currency))
  showNotice(
    t('payouts.payables.detail.payments.added', {
      amount: formatMoney({ amount: minor, currency }, locale.value),
    }),
  )
}

/** A supplier bill: pay it through a vendor disbursement, or record it as paid. */
function prepareBill(bill: ApprovedBill) {
  if (!bill.vendor_id) return
  prefill.value = {
    payeeType: 'vendor',
    payeeId: bill.vendor_id,
    payeeName: billSupplier(t, bill),
    billIds: [bill.id],
  }
  dialogOpen.value = true
}
const paidBill = ref<ApprovedBill | null>(null)
const paidBillOpen = ref(false)
function billAlreadyPaid(bill: ApprovedBill) {
  paidBill.value = bill
  paidBillOpen.value = true
}
async function onBillPaid(bill: ApprovedBill) {
  await refreshPayouts()
  showNotice(t('payouts.payables.bills.paid', { name: billSupplier(t, bill) }))
}
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2" data-testid="payouts-view">
    <h1 class="sr-only">{{ t('agency.nav.pages.payouts') }}</h1>

    <FundsKpiStrip
      v-if="tab === 'funds'"
      :totals="funds.data.value?.totals ?? null"
      :loading="funds.isPending.value"
      :active="activeKpi"
      @toggle="toggleKpi"
    />
    <PayablesStepStrip
      v-else-if="tab === 'payables'"
      v-model:step="payablesStep"
      :payee-type="payablesPayeeType"
      :currency="agencyCurrency"
      @show-bills="payablesPanel?.showBills()"
    />
    <ApprovalsKpiStrip
      v-else-if="tab === 'approvals'"
      :list="exceptions.data.value ?? null"
      :mine="myExceptions"
      :loading="exceptions.isPending.value"
      :active="activeApprovalsKpi"
      :currency="agencyCurrency"
      @toggle="toggleApprovalsKpi"
    />

    <Tabs v-model="tab" class="gap-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <TabsList
          variant="pill"
          class="h-auto! max-w-full justify-start overflow-x-auto overflow-y-hidden [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
          :aria-label="t('payouts.tabs.label')"
        >
          <TabsTrigger
            v-for="id in TABS"
            :key="id"
            :value="id"
            class="flex-none rounded-full px-4 py-1.5 text-[0.8125rem] data-active:bg-background"
            :data-testid="`payouts-tab-${id}`"
          >
            {{ t(`payouts.tabs.${id}`) }}
            <Badge
              v-if="id === 'approvals' && exceptions.data.value?.action_total"
              variant="warning"
              class="ml-1.5 tabular-nums"
              data-testid="payouts-tab-approvals-count"
            >
              {{ formatNumber(exceptions.data.value.action_total, locale) }}
            </Badge>
          </TabsTrigger>
        </TabsList>

        <div
          v-if="tab === 'funds' || tab === 'payables' || tab === 'history'"
          class="flex flex-wrap items-center gap-2"
        >
          <InputGroup class="h-9 w-full rounded-full sm:w-64">
            <InputGroupAddon>
              <Search aria-hidden="true" />
            </InputGroupAddon>
            <InputGroupInput
              v-model="searchText"
              type="search"
              :aria-label="
                tab === 'funds' ? t('payouts.funds.searchLabel') : t('payouts.payables.searchLabel')
              "
              :placeholder="
                tab === 'funds'
                  ? t('payouts.funds.searchPlaceholder')
                  : t('payouts.payables.searchPlaceholder')
              "
              data-testid="payouts-search"
            />
          </InputGroup>
          <Button
            v-if="tab === 'history' && canViewStatements"
            as-child
            variant="outline-primary"
            shape="pill"
            size="lg"
            class="px-3"
          >
            <RouterLink
              :to="{ name: 'agency.statements' }"
              data-testid="payouts-generate-statement"
            >
              <FileText />
              {{ t('payouts.actions.generateStatement') }}
            </RouterLink>
          </Button>
          <template v-if="canPrepare && !past && tab !== 'history'">
            <Button
              v-if="tab === 'funds'"
              variant="outline-primary"
              shape="pill"
              size="lg"
              class="px-3"
              :disabled="payableOwners.length === 0"
              data-testid="payouts-prepare-batch"
              @click="prepareBatch(payableOwners)"
            >
              <Layers />
              {{ t('payouts.actions.prepareBatch') }}
            </Button>
            <Button
              shape="pill"
              size="lg"
              class="px-3"
              data-testid="payouts-new"
              @click="newDisbursement()"
            >
              <Plus />
              {{ t('payouts.actions.newDisbursement') }}
            </Button>
          </template>
        </div>
      </div>

      <TabsContent value="funds">
        <FundsPanel
          ref="fundsPanel"
          v-model:group="group"
          v-model:status="status"
          v-model:breakdown="breakdown"
          :owners="shownOwners"
          :currency="currency"
          :loading="funds.isPending.value"
          :error="funds.isError.value"
          :as-of="asOf"
          :narrowed="narrowed"
          @update:as-of="setQuery({ as_of: $event || undefined })"
          @view="viewOwner"
          @disburse="newDisbursement"
          @prepare-batch="prepareBatch"
          @retry="funds.refetch()"
          @clear-filters="clearFilters"
        />
      </TabsContent>

      <TabsContent value="payables">
        <PayablesPanel
          ref="payablesPanel"
          v-model:step="payablesStep"
          v-model:payee-type="payablesPayeeType"
          :search="search"
          :can-act="canUpdate"
          :can-prepare="canPrepare"
          :currency="agencyCurrency"
          @view="viewDisbursement"
          @view-batch="viewBatch"
          @action="startAction"
          @prepare-bill="prepareBill"
          @bill-already-paid="billAlreadyPaid"
          @notice="showNotice"
        />
      </TabsContent>

      <TabsContent value="batches">
        <BatchesPanel @view="viewBatch($event.id)" />
      </TabsContent>

      <TabsContent value="approvals">
        <ApprovalsPanel
          v-model:section="approvalsSection"
          v-model:group="approvalsGroup"
          v-model:handler="approvalsHandler"
          :list="exceptions.data.value"
          :loading="exceptions.isPending.value"
          :error="exceptions.isError.value"
          :can-act="canUpdate"
          :can-sort-out="auth.can('financial:review_decide')"
          :can-decide-plan="auth.can('financial:advance_approve')"
          :can-propose-plan="canPrepare"
          @retry="exceptions.refetch()"
          @open-disbursement="setQuery({ d: $event })"
          @open-funds="openOwnerFunds"
          @view-batch="viewBatch"
        />
      </TabsContent>

      <TabsContent value="history">
        <HistoryPanel
          :search="search"
          :currency="agencyCurrency"
          :can-view-statements="canViewStatements"
          @view="viewDisbursement"
          @view-batch="viewBatch"
        />
      </TabsContent>
    </Tabs>

    <OwnerFundsSheet
      v-model:open="sheetOpen"
      :owner-id="sheetOwner"
      :as-of="tab === 'funds' ? asOf : ''"
      @disburse="newDisbursement"
    />
    <BatchPlanSheet
      v-model:open="planOpen"
      :owners="planOwners"
      @created="onBatchCreated"
      @view="viewBatch($event.id)"
    />
    <BatchSheet v-model:open="batchOpen" :batch-id="openBatch" :can-act="canSendBatches" />
    <NewDisbursementDialog v-model:open="dialogOpen" :prefill="prefill" @created="onCreated" />

    <DisbursementSheet
      v-model:open="disbursementOpen"
      :disbursement-id="openDisbursement"
      :can-act="canUpdate"
      :can-view-statements="canViewStatements"
      @action="startAction"
      @add-payment="addPayment"
      @view-batch="viewBatch"
    />
    <DisbursementActionDialog
      v-if="promptOpen && prompt"
      v-model:open="promptOpen"
      :row="prompt.row"
      :action="prompt.action"
      :has-payments="promptHasPayments"
      @done="onActionDone"
    />
    <DisbursementPaymentDialog
      v-if="paymentOpen && payment"
      v-model:open="paymentOpen"
      :row="payment.row"
      :remaining="payment.remaining"
      @added="onPaymentAdded"
    />
    <BillPaidDialog
      v-if="paidBillOpen && paidBill"
      v-model:open="paidBillOpen"
      :bill="paidBill"
      :supplier="billSupplier(t, paidBill)"
      @paid="onBillPaid"
    />
  </div>
</template>
