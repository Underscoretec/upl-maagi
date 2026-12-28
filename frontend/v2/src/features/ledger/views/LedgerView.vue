<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { BookOpen, CircleAlert, Filter, Info, Search, X } from '@lucide/vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { refDebounced } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import DatePicker from '@/components/DatePicker.vue'
import FilterPill from '@/components/FilterPill.vue'
import ListPagination from '@/components/ListPagination.vue'
import RangeFilterPill from '@/components/RangeFilterPill.vue'
import TextFilterPill from '@/components/TextFilterPill.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@/components/ui/input-group'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAgencyCurrency } from '@/features/agency/useAgencyCurrency'
import { useAuthStore } from '@/features/auth/store'
import { formatDate, formatMoney, formatNumber, type Money } from '@/lib/format'
import {
  getAccountStats,
  getAgencyStats,
  getPeriodSummary,
  ledgerErrorKey,
  ledgerKeys,
  listAccounts,
  listAgencyEntries,
} from '../api'
import AgencyEntriesTable from '../components/AgencyEntriesTable.vue'
import CashFlowCard from '../components/CashFlowCard.vue'
import EntryFiltersBar, { type EntryFilterPatch } from '../components/EntryFiltersBar.vue'
import LedgerKpis, { type LedgerKpi } from '../components/LedgerKpis.vue'
import OwnerAccountsTable from '../components/OwnerAccountsTable.vue'
import RenterAccountsTable from '../components/RenterAccountsTable.vue'
import TransactionLegsDialog from '../components/TransactionLegsDialog.vue'
import TrustCashCard from '../components/TrustCashCard.vue'
import { statusLabel } from '../display'
import {
  LEDGER_TABS,
  OWNER_STATUSES,
  RENTER_STATUSES,
  type AccountFilters,
  type EntryFilters,
  type LedgerTab,
  type OwnerAccount,
  type RenterAccount,
} from '../types'

/**
 * Ledger (old app: Finance → General ledger): renter accounts, owner trust
 * accounts and the agency's own cash and P&L, read only. Every filter, the
 * tab and the page are kept in the URL, so a link can open a tab already
 * filtered (?tab=agency&cat=rent_collection&cp=<owner account>).
 */
const { t, te, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const { currency: agencyCurrency } = useAgencyCurrency()

const PAGE_SIZES = [10, 20, 50]
const single = (value: unknown) => (Array.isArray(value) ? value[0] : value)
const text = (key: string) => String(single(route.query[key]) ?? '')
const isDay = (value: string) => /^\d{4}-\d{2}-\d{2}$/.test(value)
const amountOf = (key: string) => {
  const raw = text(key)
  const value = Number(raw)
  return raw !== '' && Number.isFinite(value) && value >= 0 ? value : undefined
}
function setQuery(patch: Record<string, string | number | undefined>, keepPage = false) {
  const query = { ...route.query }
  for (const [key, value] of Object.entries(patch)) {
    if (value === undefined || value === '') delete query[key]
    else query[key] = String(value)
  }
  if (!keepPage) delete query.page
  void router.replace({ query })
}

const tab = computed<LedgerTab>({
  get: () => {
    const raw = text('tab')
    return (LEDGER_TABS as readonly string[]).includes(raw) ? (raw as LedgerTab) : 'renter'
  },
  // Each tab has its own filters, as in the old app.
  set: (value) => {
    searchText.value = ''
    void router.replace({ query: value === 'renter' ? {} : { tab: value } })
  },
})
const page = computed({
  get: () => Math.max(1, Number.parseInt(text('page'), 10) || 1),
  set: (value: number) => setQuery({ page: value > 1 ? value : undefined }, true),
})
const pageSize = ref(20)
watch(pageSize, () => setQuery({}))

/* ---------------- the filters, from the URL ---------------- */

const searchText = ref(text('q'))
const searchDebounced = refDebounced(searchText, 250)
watch(searchDebounced, (value) => {
  if (value.trim() !== text('q')) setQuery({ q: value.trim() || undefined })
})
watch(
  () => text('q'),
  (value) => {
    if (value !== searchText.value.trim()) searchText.value = value
  },
)

const from = computed(() => (isDay(text('from')) ? text('from') : ''))
const to = computed(() => (isDay(text('to')) ? text('to') : ''))
const badRange = computed(() => !!from.value && !!to.value && from.value > to.value)

const accountFilters = computed<AccountFilters>(() => ({
  search: text('q'),
  status: text('status'),
  propertyCode: text('pcode'),
  renterCode: text('rcode'),
  from: from.value,
  to: to.value,
  amountMin: amountOf('min'),
  amountMax: amountOf('max'),
  page: page.value,
  pageSize: pageSize.value,
}))
const entryFilters = computed<EntryFilters>(() => ({
  from: from.value,
  to: to.value,
  category: text('cat'),
  entryType: text('type'),
  sourceType: text('src'),
  search: text('q'),
  propertyCode: text('pcode'),
  counterparty: text('cp'),
  amountMin: amountOf('min'),
  amountMax: amountOf('max'),
  page: page.value,
  pageSize: pageSize.value,
}))
function onEntryFilters(patch: EntryFilterPatch) {
  const map: Record<string, string> = {
    from: 'from',
    to: 'to',
    category: 'cat',
    entryType: 'type',
    sourceType: 'src',
    search: 'q',
    propertyCode: 'pcode',
    counterparty: 'cp',
    amountMin: 'min',
    amountMax: 'max',
  }
  const query: Record<string, string | number | undefined> = {}
  for (const [key, value] of Object.entries(patch)) query[map[key]!] = value as string | number
  setQuery(query)
}

/* ---------------- reads ---------------- */

const renterStats = useQuery({
  queryKey: ledgerKeys.stats('renter'),
  queryFn: ({ signal }) => getAccountStats('renter', signal),
})
const ownerStats = useQuery({
  queryKey: ledgerKeys.stats('owner'),
  queryFn: ({ signal }) => getAccountStats('owner', signal),
})
const agencyStats = useQuery({
  queryKey: ledgerKeys.stats('agency'),
  queryFn: ({ signal }) => getAgencyStats(signal),
})
const accounts = useQuery({
  queryKey: computed(() =>
    ledgerKeys.accounts(tab.value === 'owner' ? 'owner' : 'renter', accountFilters.value),
  ),
  queryFn: ({ signal }) =>
    listAccounts<RenterAccount | OwnerAccount>(
      tab.value === 'owner' ? 'owner' : 'renter',
      accountFilters.value,
      signal,
    ),
  enabled: computed(() => tab.value !== 'agency' && !badRange.value),
  placeholderData: keepPreviousData,
})
const summary = useQuery({
  queryKey: computed(() => ledgerKeys.summary(from.value, to.value)),
  queryFn: ({ signal }) => getPeriodSummary(from.value, to.value, signal),
  enabled: computed(() => tab.value === 'agency' && !badRange.value),
  placeholderData: keepPreviousData,
})
const entries = useQuery({
  queryKey: computed(() => ledgerKeys.agencyEntries(entryFilters.value)),
  queryFn: ({ signal }) => listAgencyEntries(entryFilters.value, signal),
  enabled: computed(() => tab.value === 'agency' && !badRange.value),
  placeholderData: keepPreviousData,
})

const list = computed(() => (tab.value === 'agency' ? entries : accounts))
const total = computed(() =>
  tab.value === 'agency'
    ? (entries.data.value?.total_count ?? 0)
    : (accounts.data.value?.total_count ?? 0),
)
const totalPages = computed(() =>
  Math.max(
    1,
    tab.value === 'agency'
      ? (entries.data.value?.total_pages ?? 0)
      : (accounts.data.value?.total_pages ?? 0),
  ),
)
/** A link past the last page goes to the last one. */
watch(
  () => [list.value.data.value, list.value.isPlaceholderData.value] as const,
  ([data, placeholder]) => {
    if (!data || placeholder) return
    if (total.value > 0 && page.value > totalPages.value) page.value = totalPages.value
  },
)

const renterRows = computed(() =>
  tab.value === 'renter' ? ((accounts.data.value?.accounts ?? []) as RenterAccount[]) : [],
)
const ownerRows = computed(() =>
  tab.value === 'owner' ? ((accounts.data.value?.accounts ?? []) as OwnerAccount[]) : [],
)
const entryRows = computed(() => entries.data.value?.entries ?? [])
const loadingList = computed(() => list.value.isPending.value && !badRange.value)
const legsOf = ref('')

/* ---------------- figures ---------------- */

const money = (value: Money | undefined) =>
  formatMoney(
    { amount: value?.amount ?? 0, currency: value?.currency || agencyCurrency.value },
    locale.value,
  )
const count = (value: number) => formatNumber(value, locale.value)
const tabCount = (stats: typeof renterStats) => {
  const s = stats.data.value
  if (!s) return 0
  return s.total_count || Object.values(s.counts_by_status).reduce((a, b) => a + b, 0)
}
const tone = (amount: number) =>
  amount > 0 ? 'text-success' : amount < 0 ? 'text-destructive' : 'text-muted-foreground'

const kpis = computed<LedgerKpi[]>(() => {
  const trust = agencyStats.data.value?.trust_breakdown
  if (tab.value === 'renter') {
    const s = renterStats.data.value
    return [
      { id: 'total', label: t('ledger.kpi.renterAccounts'), value: count(tabCount(renterStats)) },
      {
        id: 'arrears',
        label: t('ledger.kpi.inArrears'),
        value: count(s?.counts_by_status.in_arrears ?? 0),
        tone: (s?.counts_by_status.in_arrears ?? 0) > 0 ? 'text-destructive' : undefined,
      },
      { id: 'outstanding', label: t('ledger.kpi.outstanding'), value: money(s?.total_outstanding) },
      ...(trust
        ? [
            {
              id: 'received',
              label: t('ledger.kpi.received'),
              value: money(trust.collected),
              hint: t('ledger.kpi.toDate'),
            },
          ]
        : []),
    ]
  }
  if (tab.value === 'owner') {
    const s = ownerStats.data.value
    return [
      { id: 'total', label: t('ledger.kpi.ownerAccounts'), value: count(tabCount(ownerStats)) },
      {
        id: 'pending',
        label: t('ledger.kpi.pendingPayout'),
        value: count(s?.counts_by_status.pending_payout ?? 0),
      },
      { id: 'owed', label: t('ledger.kpi.owed'), value: money(s?.total_owed) },
      ...(trust
        ? [
            {
              id: 'paid',
              label: t('ledger.kpi.paidOut'),
              value: money(trust.paid_to_owners),
              hint: t('ledger.kpi.toDate'),
            },
          ]
        : []),
    ]
  }
  const sum = summary.data.value
  const period = sum
    ? t(from.value && to.value ? 'ledger.agency.period' : 'ledger.agency.monthToDate', {
        from: formatDate(sum.period_start, locale.value),
        to: formatDate(sum.period_end, locale.value),
      })
    : undefined
  return [
    {
      id: 'commission',
      label: t('ledger.agency.commission'),
      value: money(sum?.commission_earned),
      hint: period,
    },
    { id: 'fees', label: t('ledger.agency.fees'), value: money(sum?.fees_earned), hint: period },
    {
      id: 'outflow',
      label: t('ledger.agency.outflow'),
      value: money(sum?.operating_outflow),
      hint: period,
    },
    {
      id: 'net',
      label: t('ledger.agency.net'),
      value: money(sum?.net_position),
      hint: period,
      tone: tone(sum?.net_position.amount ?? 0),
    },
  ]
})
const kpiLoading = computed(() =>
  tab.value === 'agency'
    ? summary.isPending.value
    : (tab.value === 'renter' ? renterStats : ownerStats).isPending.value,
)

/* ---------------- account filters ---------------- */

const statusOptions = computed(() =>
  (tab.value === 'owner' ? OWNER_STATUSES : RENTER_STATUSES).map((value) => ({
    value,
    label: statusLabel(t, te, tab.value === 'owner' ? 'owner' : 'renter', value),
  })),
)
const pill = (value: string) => value || null
const accountsNarrowed = computed(() => {
  const f = accountFilters.value
  return !!(
    f.search ||
    f.status ||
    f.propertyCode ||
    f.renterCode ||
    f.from ||
    f.to ||
    f.amountMin !== undefined ||
    f.amountMax !== undefined
  )
})
const entriesNarrowed = computed(() => {
  const f = entryFilters.value
  return !!(
    f.from ||
    f.to ||
    f.category ||
    f.entryType ||
    f.sourceType ||
    f.search ||
    f.propertyCode ||
    f.counterparty ||
    f.amountMin !== undefined ||
    f.amountMax !== undefined
  )
})
const narrowed = computed(() =>
  tab.value === 'agency' ? entriesNarrowed.value : accountsNarrowed.value,
)
function clearFilters() {
  searchText.value = ''
  void router.replace({ query: tab.value === 'renter' ? {} : { tab: tab.value } })
}
const today = new Date().toISOString().slice(0, 10)
const canStatements = computed(() => auth.can('agency_financials:view'))
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2" data-testid="ledger-view">
    <div class="grid gap-1">
      <h1 class="text-lg font-semibold">{{ t('ledger.title') }}</h1>
      <p class="text-sm text-muted-foreground">{{ t('ledger.subtitle') }}</p>
    </div>

    <Tabs v-model="tab">
      <TabsList variant="pill" class="h-auto! flex-wrap" :aria-label="t('ledger.tabs.label')">
        <TabsTrigger
          v-for="id in LEDGER_TABS"
          :key="id"
          :value="id"
          class="flex-none gap-2 rounded-full px-4 py-1.5 text-[0.8125rem] data-active:bg-background"
          :data-testid="`ledger-tab-${id}`"
        >
          {{ t(`ledger.tabs.${id}`) }}
          <Badge
            v-if="id !== 'agency' && tabCount(id === 'renter' ? renterStats : ownerStats) > 0"
            variant="muted"
            class="px-1.5"
          >
            {{ count(tabCount(id === 'renter' ? renterStats : ownerStats)) }}
          </Badge>
        </TabsTrigger>
      </TabsList>
    </Tabs>
    <p class="-mt-2 text-sm text-muted-foreground" data-testid="ledger-tab-hint">
      {{ t(`ledger.tabs.${tab}Hint`) }}
    </p>

    <LedgerKpis
      :cards="kpis"
      :loading="kpiLoading"
      :label="t('ledger.kpi.label')"
      testid="ledger-kpis"
    />

    <template v-if="tab === 'agency' && summary.data.value">
      <CashFlowCard :summary="summary.data.value" />
    </template>
    <div v-if="tab === 'agency' && agencyStats.data.value" class="grid gap-5 lg:grid-cols-3">
      <Card class="gap-0 py-0" data-testid="ledger-net-balance">
        <CardContent class="grid gap-2 p-5">
          <p class="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
            {{ t('ledger.agency.netBalance') }}
          </p>
          <p
            class="text-2xl tabular-nums"
            :class="tone(agencyStats.data.value.net_balance?.amount ?? 0)"
          >
            {{ money(agencyStats.data.value.net_balance) }}
          </p>
          <p class="flex items-start gap-1.5 text-xs text-muted-foreground">
            <Info class="mt-0.5 size-3.5 shrink-0" aria-hidden="true" />
            {{ t('ledger.agency.readOnly') }}
          </p>
        </CardContent>
      </Card>
      <TrustCashCard
        v-if="agencyStats.data.value.trust_cash"
        class="lg:col-span-2"
        :trust-cash="agencyStats.data.value.trust_cash"
        :breakdown="agencyStats.data.value.trust_breakdown"
      />
    </div>

    <Card class="gap-0 overflow-hidden py-0" data-testid="ledger-panel">
      <div class="flex flex-wrap items-center gap-2 border-b px-3 py-3">
        <template v-if="tab === 'agency'">
          <EntryFiltersBar
            v-model:search="searchText"
            :filters="entryFilters"
            show-source
            @change="onEntryFilters"
          />
        </template>
        <template v-else>
          <InputGroup class="h-9 w-full rounded-full sm:w-64">
            <InputGroupAddon>
              <Search aria-hidden="true" />
            </InputGroupAddon>
            <InputGroupInput
              v-model="searchText"
              type="search"
              maxlength="200"
              :aria-label="t(`ledger.search.${tab}`)"
              :placeholder="t(`ledger.search.${tab}`)"
              data-testid="ledger-search"
            />
          </InputGroup>
          <FilterPill
            :model-value="pill(accountFilters.status)"
            :label="t('ledger.filters.status')"
            :options="statusOptions"
            data-testid="ledger-status"
            @update:model-value="setQuery({ status: $event ?? undefined })"
          />
          <TextFilterPill
            :model-value="pill(accountFilters.propertyCode)"
            :label="t('ledger.filters.propertyCode')"
            data-testid="ledger-property-code"
            @update:model-value="setQuery({ pcode: ($event ?? '').slice(0, 32) || undefined })"
          />
          <TextFilterPill
            v-if="tab === 'renter'"
            :model-value="pill(accountFilters.renterCode)"
            :label="t('ledger.filters.renterCode')"
            data-testid="ledger-renter-code"
            @update:model-value="setQuery({ rcode: ($event ?? '').slice(0, 32) || undefined })"
          />
          <RangeFilterPill
            :model-value="{ min: accountFilters.amountMin, max: accountFilters.amountMax }"
            :label="t('ledger.filters.balance')"
            data-testid="ledger-balance-range"
            @update:model-value="setQuery({ min: $event.min, max: $event.max })"
          />
          <div
            class="flex items-center gap-1.5 text-sm text-muted-foreground"
            role="group"
            :aria-label="t('ledger.filters.activity')"
          >
            <span>{{ t('ledger.filters.activity') }}</span>
            <DatePicker
              :model-value="from"
              :max="to || today"
              :placeholder="t('ledger.filters.from')"
              class="h-9 w-36"
              data-testid="ledger-from"
              @update:model-value="setQuery({ from: $event || undefined })"
            />
            <span aria-hidden="true">–</span>
            <DatePicker
              :model-value="to"
              :min="from || undefined"
              :max="today"
              :placeholder="t('ledger.filters.to')"
              class="h-9 w-36"
              data-testid="ledger-to"
              @update:model-value="setQuery({ to: $event || undefined })"
            />
            <Button
              v-if="from || to"
              variant="ghost"
              size="icon-sm"
              :aria-label="t('ledger.filters.clearDays')"
              @click="setQuery({ from: undefined, to: undefined })"
            >
              <X />
            </Button>
          </div>
        </template>
      </div>

      <Alert
        v-if="badRange"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="ledger-bad-range"
      >
        <CircleAlert />
        <AlertDescription>{{ t('ledger.errors.codes.invalid_date_range') }}</AlertDescription>
      </Alert>
      <Alert
        v-else-if="list.isError.value"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="ledger-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(ledgerErrorKey(list.error.value, te, 'ledger.errors.load')) }}
          <Button variant="outline" size="sm" @click="list.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <Empty v-else-if="!loadingList && total === 0" class="py-14" data-testid="ledger-empty">
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <BookOpen class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">
            {{ narrowed ? t('ledger.empty.filtered') : t(`ledger.empty.${tab}`) }}
          </EmptyTitle>
          <EmptyDescription v-if="!narrowed">{{ t(`ledger.empty.${tab}Hint`) }}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent v-if="narrowed">
          <Button variant="outline" shape="pill" data-testid="ledger-clear" @click="clearFilters">
            <Filter />
            {{ t('ledger.filters.clear') }}
          </Button>
        </EmptyContent>
      </Empty>
      <template v-else>
        <RenterAccountsTable v-if="tab === 'renter'" :rows="renterRows" :loading="loadingList" />
        <OwnerAccountsTable
          v-else-if="tab === 'owner'"
          :rows="ownerRows"
          :loading="loadingList"
          :can-statements="canStatements"
        />
        <AgencyEntriesTable
          v-else
          :rows="entryRows"
          :loading="loadingList"
          @legs="legsOf = $event"
        />
        <div v-if="!loadingList" class="border-t px-4 py-3">
          <ListPagination
            :page="Math.min(page, totalPages)"
            :page-size="pageSize"
            :total="total"
            :total-pages="totalPages"
            :page-sizes="PAGE_SIZES"
            @update:page="page = $event"
            @update:page-size="pageSize = $event"
          />
        </div>
      </template>
    </Card>

    <TransactionLegsDialog v-model:transaction-id="legsOf" />
  </div>
</template>
