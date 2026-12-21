<template>
  <div class="space-y-5" data-testid="funds-tab">
    <div
      v-if="past"
      class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-amber-200 bg-amber-50 px-4 py-2.5 text-sm text-amber-900"
      role="status"
      data-testid="funds-past-banner"
    >
      <span class="inline-flex items-center gap-2">
        <ClockIcon class="h-4 w-4 flex-none" aria-hidden="true" />
        {{ t('paymentCenter.funds.past.banner', { date: formatCalendarDate(asOf) }) }}
      </span>
      <button type="button" class="font-medium underline hover:no-underline" data-testid="funds-back-to-today" @click="emit('update:asOf', '')">
        {{ t('paymentCenter.funds.past.backToToday') }}
      </button>
    </div>

    <!-- One row of figures, only money the agency can act on. Each card filters the table. -->
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4" data-testid="funds-kpis">
      <PaymentCenterKpiCard
        v-for="card in cards"
        :key="card.key"
        :label="card.label"
        :value="card.value"
        :sub="card.sub"
        :icon="card.icon"
        :tone="card.tone"
        :tone-value="card.toneValue"
        :active="filter === card.key"
        :data-testid="`funds-kpi-${card.key}`"
        @click="toggleFilter(card.key)"
      />
    </div>

    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2" role="group" :aria-label="t('paymentCenter.funds.filters')">
        <button
          v-for="chip in chips"
          :key="chip.key"
          type="button"
          class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-sm font-medium transition-colors"
          :class="filter === chip.key ? 'border-primary-600 bg-primary-600 text-white' : 'border-gray-300 bg-white text-gray-700 hover:bg-gray-50'"
          :aria-pressed="filter === chip.key"
          :data-testid="`funds-chip-${chip.key}`"
          @click="filter = chip.key"
        >
          {{ t(`paymentCenter.funds.chips.${chip.key}`) }}
          <span class="text-xs" :class="filter === chip.key ? 'text-primary-100' : 'text-gray-500'">{{ chip.count }}</span>
        </button>
        <span v-if="cardOnly" class="inline-flex items-center gap-1 rounded-full bg-primary-50 px-2.5 py-1 text-xs font-medium text-primary-700" data-testid="funds-active-filter">
          {{ t(`paymentCenter.funds.status.${filter}`) }}
          <button type="button" class="rounded-full p-0.5 hover:bg-primary-100" :aria-label="t('paymentCenter.funds.clearFilter')" @click="filter = 'all'">
            <XMarkIcon class="h-3.5 w-3.5" />
          </button>
        </span>
      </div>
      <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
        <label for="funds-as-of" class="inline-flex items-center gap-2 text-xs font-medium text-gray-500">
          {{ t('paymentCenter.funds.asOfLabel') }}
          <input
            id="funds-as-of"
            type="date"
            :value="asOf || today"
            :max="today"
            class="rounded-md border border-gray-300 bg-white px-2 py-1 text-sm text-gray-700 focus:border-primary-500 focus:outline-none focus:ring-1 focus:ring-primary-500"
            data-testid="funds-as-of"
            @change="onAsOfChange"
          >
        </label>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 text-sm font-medium text-primary-600 hover:text-primary-800"
          :aria-pressed="breakdown"
          :title="t('paymentCenter.funds.breakdownHint')"
          data-testid="funds-breakdown-toggle"
          @click="breakdown = !breakdown"
        >
          <TableCellsIcon class="h-4 w-4" aria-hidden="true" />
          {{ breakdown ? t('paymentCenter.funds.hideBreakdown') : t('paymentCenter.funds.showBreakdown') }}
        </button>
      </div>
    </div>

    <div v-if="loading" class="rounded-xl border border-gray-200 bg-white py-16 text-center text-sm text-gray-500" data-testid="funds-loading">{{ t('paymentCenter.funds.loading') }}</div>
    <div v-else-if="error" class="rounded-xl bg-red-50 p-4 text-sm text-red-700" data-testid="funds-error">{{ t('paymentCenter.funds.loadFailed') }}</div>
    <div v-else-if="rows.length === 0" class="rounded-xl border border-dashed border-gray-300 bg-white py-14 text-center" data-testid="funds-empty">
      <BanknotesIcon class="mx-auto h-10 w-10 text-gray-300" aria-hidden="true" />
      <p class="mt-3 text-sm font-medium text-gray-900">{{ t(filter !== 'all' || search ? 'paymentCenter.funds.emptyFiltered' : 'paymentCenter.funds.empty') }}</p>
      <p class="mt-1 text-sm text-gray-500">{{ t(filter !== 'all' || search ? 'paymentCenter.funds.emptyFilteredHint' : 'paymentCenter.funds.emptyHint') }}</p>
    </div>
    <div v-else class="overflow-x-auto rounded-xl border border-gray-200 bg-white shadow-sm">
      <p v-if="breakdown" class="border-b border-gray-100 px-4 py-1.5 text-right text-xs text-gray-500" data-testid="funds-amounts-in">
        {{ t('paymentCenter.funds.amountsIn', { currency: symbol }) }}
      </p>
      <table class="w-full table-auto divide-y divide-gray-200" data-testid="funds-table">
        <thead class="bg-gray-50">
          <tr>
            <th v-if="!past" scope="col" class="w-10 py-2.5 pl-4 pr-1">
              <input
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                :checked="allSelected"
                :indeterminate="someSelected && !allSelected"
                :disabled="selectableRows.length === 0"
                :aria-label="t('paymentCenter.funds.select.all')"
                data-testid="funds-select-all"
                @change="toggleAll"
              >
            </th>
            <th scope="col" :class="[thBase, past ? 'px-4' : 'pl-2 pr-4', 'text-left']">{{ t('paymentCenter.funds.col.owner') }}</th>
            <template v-if="breakdown">
              <th scope="col" :class="numTh">{{ t('paymentCenter.funds.col.broughtForward') }}</th>
              <th scope="col" :class="numTh">{{ t('paymentCenter.funds.col.collected') }}</th>
              <th scope="col" :class="numTh">{{ t('paymentCenter.funds.col.deductions') }}</th>
              <th v-if="hasAdjustments" scope="col" :class="numTh">{{ t('paymentCenter.funds.col.adjustments') }}</th>
              <th scope="col" :class="numTh">{{ t('paymentCenter.funds.col.balance') }}</th>
              <th scope="col" :class="numTh">{{ t('paymentCenter.funds.col.inProgress') }}</th>
            </template>
            <template v-else>
              <th scope="col" :class="numTh">{{ t('paymentCenter.funds.col.inProgress') }}</th>
              <th scope="col" :class="numTh">{{ t('paymentCenter.funds.col.available') }}</th>
              <th scope="col" :class="numTh">{{ t('paymentCenter.funds.col.debit') }}</th>
            </template>
            <th scope="col" :class="[thBase, cellX, 'hidden text-left md:table-cell']">{{ t('paymentCenter.funds.col.status') }}</th>
            <th scope="col" :class="[thBase, 'px-4 text-right']">{{ t('paymentCenter.funds.col.actions') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          <tr
            v-for="row in rows"
            :key="row.ownerId"
            class="cursor-pointer transition-colors"
            :class="selected.has(row.ownerId) ? 'bg-primary-50/60' : 'hover:bg-primary-50/40'"
            :data-testid="`funds-row-${row.ownerId}`"
            @click="openSheet(row.ownerId)"
          >
            <td v-if="!past" class="w-10 py-2 pl-4 pr-1" @click.stop>
              <input
                type="checkbox"
                class="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500 disabled:cursor-not-allowed disabled:opacity-40"
                :checked="selected.has(row.ownerId)"
                :disabled="owesNow(row)"
                :title="owesNow(row) ? t('paymentCenter.funds.select.owesAgency') : undefined"
                :aria-label="t('paymentCenter.funds.select.one', { name: titledName(row.ownerName, row.ownerSalutation, t) })"
                :data-testid="`funds-select-${row.ownerId}`"
                @change="toggle(row.ownerId)"
              >
            </td>
            <td class="py-2" :class="[past ? 'px-4' : 'pl-2 pr-4', breakdown ? 'min-w-[10rem] max-w-[15rem]' : 'min-w-[14rem]']">
              <p class="text-sm font-medium leading-snug text-gray-900">{{ titledName(row.ownerName, row.ownerSalutation, t) }}</p>
              <p class="text-xs text-gray-500">
                <span v-if="row.ownerCode" :data-testid="`funds-code-${row.ownerId}`">{{ row.ownerCode }}</span>
                <template v-if="row.ownerCode && row.propertyCount"> · </template>
                <span v-if="row.propertyCount">{{ t('paymentCenter.funds.col.properties', { count: row.propertyCount }, row.propertyCount) }}</span>
              </p>
            </td>
            <template v-if="breakdown">
              <td :class="numTd">{{ amount(row.broughtForward) }}</td>
              <td :class="numTd">{{ amount(row.collected) }}</td>
              <td :class="numTd">{{ row.deductions ? amount(-row.deductions) : '0' }}</td>
              <td v-if="hasAdjustments" :class="numTd">{{ row.adjustments ? amount(row.adjustments) : '0' }}</td>
              <td class="whitespace-nowrap py-2 text-right" :class="cellX" :data-testid="`funds-balance-${row.ownerId}`">
                <span class="text-sm font-semibold tabular-nums" :class="row.balance > 0 ? 'text-green-700' : row.balance < 0 ? 'text-red-700' : 'text-gray-900'">{{ amount(row.balance) }}</span>
                <p v-if="row.notCleared" class="text-xs text-amber-700">{{ t('paymentCenter.funds.plusNotCleared', { amount: amount(row.notCleared) }) }}</p>
              </td>
              <td :class="[numTd, row.inProgress ? 'text-blue-700' : 'text-gray-400']">{{ row.inProgress ? amount(row.inProgress) : dash }}</td>
            </template>
            <template v-else>
              <td :class="[numTd, row.inProgress ? 'text-blue-700' : 'text-gray-400']">{{ row.inProgress ? money(row.inProgress) : dash }}</td>
              <td class="whitespace-nowrap py-2 text-right" :class="cellX" :data-testid="`funds-available-${row.ownerId}`">
                <span v-if="row.available > 0" class="text-sm font-semibold tabular-nums text-green-700">{{ money(row.available) }}</span>
                <span v-else class="text-sm text-gray-400">{{ dash }}</span>
                <p v-if="row.notCleared" class="text-xs text-amber-700">{{ t('paymentCenter.funds.plusNotCleared', { amount: money(row.notCleared) }) }}</p>
              </td>
              <td class="whitespace-nowrap py-2 text-right" :class="cellX" :data-testid="`funds-debit-${row.ownerId}`">
                <span v-if="row.balance < 0" class="text-sm font-semibold tabular-nums text-red-700">{{ money(-row.balance) }}</span>
                <span v-else class="text-sm text-gray-400">{{ dash }}</span>
                <p v-if="row.deferred > 0" class="text-xs text-violet-700" :data-testid="`funds-plan-${row.ownerId}`">{{ t('paymentCenter.recovery.panel.onPlan') }}</p>
              </td>
            </template>
            <td class="hidden py-2 md:table-cell" :class="cellX">
              <span
                class="inline-flex items-center gap-1.5 whitespace-nowrap rounded-full px-2 py-0.5 text-xs font-medium"
                :class="statusStyle[row.status].pill"
                :title="t(`paymentCenter.funds.status.${row.status}`)"
                :data-testid="`funds-status-${row.ownerId}`"
              >
                <span class="h-1.5 w-1.5 rounded-full" :class="statusStyle[row.status].dot" aria-hidden="true" />
                {{ t(`paymentCenter.funds.${breakdown ? 'statusShort' : 'status'}.${row.status}`) }}
              </span>
            </td>
            <td class="whitespace-nowrap px-4 py-2 text-right">
              <div class="inline-flex items-center gap-0.5">
                <button
                  type="button"
                  class="rounded-md p-1.5 text-gray-400 hover:bg-gray-100 hover:text-gray-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
                  :title="t('paymentCenter.funds.viewFunds')"
                  :aria-label="t('paymentCenter.funds.viewFundsOf', { name: titledName(row.ownerName, row.ownerSalutation, t) })"
                  :data-testid="`funds-view-${row.ownerId}`"
                  @click.stop="openSheet(row.ownerId)"
                >
                  <DocumentMagnifyingGlassIcon class="h-5 w-5" />
                </button>
                <template v-if="!past">
                  <button
                    v-if="row.available > 0"
                    type="button"
                    class="rounded-md p-1.5 text-primary-600 hover:bg-primary-50 hover:text-primary-800 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500"
                    :title="t('paymentCenter.funds.disburse')"
                    :aria-label="t('paymentCenter.funds.disburseTo', { name: titledName(row.ownerName, row.ownerSalutation, t) })"
                    :data-testid="`funds-disburse-${row.ownerId}`"
                    @click.stop="emit('disburse', row)"
                  >
                    <BanknotesIcon class="h-5 w-5" />
                  </button>
                  <span v-else class="inline-block w-8" aria-hidden="true" />
                </template>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div
      v-if="selectedRows.length > 0"
      class="sticky bottom-0 z-10 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-gray-200 bg-white/95 px-4 py-3 shadow-lg backdrop-blur"
      style="padding-bottom: calc(0.75rem + env(safe-area-inset-bottom, 0px))"
      data-testid="funds-selection-bar"
    >
      <div class="flex flex-wrap items-center gap-x-6 gap-y-1 text-sm">
        <span class="font-medium text-gray-700">{{ t('paymentCenter.funds.select.count', { count: selectedRows.length }, selectedRows.length) }}</span>
        <span class="text-gray-600">
          {{ t('paymentCenter.funds.select.total') }}
          <span class="ml-1 text-base font-semibold tabular-nums text-primary-700" data-testid="funds-selection-total">{{ money(selectedTotal) }}</span>
        </span>
        <button type="button" class="text-sm font-medium text-primary-600 hover:text-primary-800" data-testid="funds-clear-selection" @click="clearSelection">
          {{ t('paymentCenter.funds.select.clear') }}
        </button>
      </div>
      <button
        type="button"
        class="inline-flex items-center gap-2 rounded-md bg-primary-600 px-4 py-2 text-sm font-medium text-white shadow-sm hover:bg-primary-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500 focus-visible:ring-offset-2"
        data-testid="funds-prepare-batch"
        @click="emit('prepareBatch', selectedRows)"
      >
        {{ t('paymentCenter.funds.select.prepare', { amount: money(selectedTotal) }) }}
        <ArrowRightIcon class="h-4 w-4" aria-hidden="true" />
      </button>
    </div>

    <OwnerFundsDrawer
      v-model="sheetOpen"
      :owner-id="sheetOwnerId"
      :as-of="asOf"
      @disburse="onSheetDisburse"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { titledName } from '@/utils/partyName'
import {
  ArrowRightIcon,
  BanknotesIcon,
  ClockIcon,
  DocumentMagnifyingGlassIcon,
  ExclamationTriangleIcon,
  PaperAirplaneIcon,
  TableCellsIcon,
  XMarkIcon,
} from '@heroicons/vue/24/outline'
import { ownerFundsApi, type OwnerFundsList, type OwnerFundsStatus, type OwnerFundsSummary } from '@/services/ownerFundsApi'
import { currencySymbol, formatAmount, formatMoney } from '@/utils/currency'
import { formatCalendarDate } from '@/utils/date'
import { matchesSearch } from '@/utils/searchKey'
import OwnerFundsDrawer from './OwnerFundsDrawer.vue'
import PaymentCenterKpiCard, { type KpiTone } from '../PaymentCenterKpiCard.vue'

// Chips group every owner once; the in-progress and clearance cards filter by status.
type ChipKey = 'all' | 'with_funds' | 'debit' | 'zero'
type CardKey = 'with_funds' | 'in_progress' | 'waiting_clearance' | 'debit'
type FilterKey = ChipKey | CardKey

// asOf is a calendar day (YYYY-MM-DD) in the past, or '' for today. Past days are read-only:
// disbursements are only made from today's figures.
const props = withDefaults(defineProps<{ search?: string; asOf?: string }>(), { search: '', asOf: '' })
const emit = defineEmits<{
  (e: 'disburse', owner: OwnerFundsSummary): void
  (e: 'update:asOf', day: string): void
  (e: 'prepareBatch', owners: OwnerFundsSummary[]): void
}>()

const { t } = useI18n()

const list = ref<OwnerFundsList | null>(null)
const loading = ref(false)
const error = ref(false)
const filter = ref<FilterKey>('all')
const breakdown = ref(false)
const sheetOpen = ref(false)
const sheetOwnerId = ref<string | null>(null)

const dash = '—'
const today = localDay(new Date())
const past = computed(() => props.asOf !== '' && props.asOf < today)

// The breakdown adds up to six number columns: tighter cells and headers that may wrap.
const cellX = computed(() => (breakdown.value ? 'px-2' : 'px-3'))
const thBase = 'py-2.5 text-xs font-medium uppercase tracking-wider text-gray-500'
const numTh = computed(() => [thBase, cellX.value, 'text-right align-bottom', breakdown.value ? 'leading-tight' : 'whitespace-nowrap'])
const numTd = computed(() => ['whitespace-nowrap py-2 text-right text-sm tabular-nums text-gray-600', cellX.value])

const statusStyle: Record<OwnerFundsStatus, { pill: string; dot: string }> = {
  ready: { pill: 'bg-green-50 text-green-700 ring-1 ring-inset ring-green-600/20', dot: 'bg-green-500' },
  in_progress: { pill: 'bg-blue-50 text-blue-700 ring-1 ring-inset ring-blue-600/20', dot: 'bg-blue-500' },
  waiting_clearance: { pill: 'bg-amber-50 text-amber-800 ring-1 ring-inset ring-amber-600/20', dot: 'bg-amber-500' },
  owes_agency: { pill: 'bg-red-50 text-red-700 ring-1 ring-inset ring-red-600/20', dot: 'bg-red-500' },
  nothing_to_pay: { pill: 'bg-gray-50 text-gray-600 ring-1 ring-inset ring-gray-500/20', dot: 'bg-gray-400' },
}

const totals = computed(() => list.value?.totals ?? null)
const owners = computed(() => (list.value?.owners ?? []).filter(o => matchesSearch(`${o.ownerName} ${o.ownerCode}`, props.search)))
const hasAdjustments = computed(() => owners.value.some(o => o.adjustments !== 0))

const currency = computed(() => totals.value?.currency ?? 'XOF')
const symbol = computed(() => currencySymbol(currency.value))

function money(value: number | undefined): string {
  return formatMoney(value ?? 0, currency.value)
}

// Breakdown cells state the currency once, above the table.
function amount(value: number | undefined): string {
  return formatAmount(value ?? 0, currency.value)
}

function localDay(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

function onAsOfChange(event: Event): void {
  const day = (event.target as HTMLInputElement).value
  emit('update:asOf', !day || day >= today ? '' : day)
}

function group(o: OwnerFundsSummary): Exclude<ChipKey, 'all'> {
  if (o.available > 0) return 'with_funds'
  if (o.balance < 0) return 'debit'
  return 'zero'
}

function matches(o: OwnerFundsSummary, key: FilterKey): boolean {
  switch (key) {
    case 'all': return true
    case 'in_progress':
    case 'waiting_clearance': return o.status === key
    default: return group(o) === key
  }
}

const chips = computed(() => (['all', 'with_funds', 'debit', 'zero'] as ChipKey[])
  .map(key => ({ key, count: owners.value.filter(o => matches(o, key)).length })))

const cardOnly = computed(() => filter.value === 'in_progress' || filter.value === 'waiting_clearance')

const cards = computed<Array<{
  key: CardKey; label: string; value: string; sub: string; icon: Component; tone: KpiTone; toneValue: boolean
}>>(() => [
  {
    key: 'with_funds',
    label: t('paymentCenter.funds.kpi.available'),
    value: money(totals.value?.available),
    sub: t('paymentCenter.funds.kpi.owners', { count: totals.value?.ownersReady ?? 0 }),
    icon: BanknotesIcon, tone: 'green', toneValue: true,
  },
  {
    key: 'in_progress',
    label: t('paymentCenter.funds.kpi.inProgress'),
    value: money(totals.value?.inProgress),
    sub: t('paymentCenter.funds.kpi.owners', { count: totals.value?.ownersInFlight ?? 0 }),
    icon: PaperAirplaneIcon, tone: 'blue', toneValue: false,
  },
  {
    key: 'waiting_clearance',
    label: t('paymentCenter.funds.kpi.notCleared'),
    value: money(totals.value?.notCleared),
    sub: t('paymentCenter.funds.kpi.notClearedSub'),
    icon: ClockIcon, tone: 'amber', toneValue: true,
  },
  {
    key: 'debit',
    label: t('paymentCenter.funds.kpi.owed'),
    value: money(totals.value?.owedByOwners),
    sub: t('paymentCenter.funds.kpi.owners', { count: totals.value?.ownersOwing ?? 0 }),
    icon: ExclamationTriangleIcon, tone: 'red', toneValue: true,
  },
])

// Owners with money to disburse first, then the largest debits, then by name.
const rows = computed(() => owners.value
  .filter(o => matches(o, filter.value))
  .slice()
  .sort((a, b) => b.available - a.available || a.balance - b.balance || a.ownerName.localeCompare(b.ownerName)))

// Owners picked for a batch, on today only. Any owner who does not owe the agency can be picked: one
// with nothing available can still be paid by an agency advance. "Select all" picks the owners
// with money to disburse, the usual run.
const selected = ref<Set<string>>(new Set())
const selectableRows = computed(() => (past.value ? [] : rows.value.filter(r => r.available > 0)))
/** Owes the agency now: a debt on a recovery plan only counts for the instalments due. */
function owesNow(o: OwnerFundsSummary): boolean {
  return o.balance + o.deferred < 0
}

const selectedRows = computed(() => (list.value?.owners ?? []).filter(o => selected.value.has(o.ownerId) && !owesNow(o)))
const selectedTotal = computed(() => selectedRows.value.reduce((sum, o) => sum + o.available, 0))
const allSelected = computed(() => selectableRows.value.length > 0 && selectableRows.value.every(r => selected.value.has(r.ownerId)))
const someSelected = computed(() => selectableRows.value.some(r => selected.value.has(r.ownerId)))

function toggle(ownerId: string): void {
  const next = new Set(selected.value)
  if (next.has(ownerId)) next.delete(ownerId)
  else next.add(ownerId)
  selected.value = next
}

function toggleAll(): void {
  const next = new Set(selected.value)
  if (allSelected.value) selectableRows.value.forEach(r => next.delete(r.ownerId))
  else selectableRows.value.forEach(r => next.add(r.ownerId))
  selected.value = next
}

function clearSelection(): void {
  selected.value = new Set()
}

function toggleFilter(key: CardKey): void {
  filter.value = filter.value === key ? 'all' : key
}

function openSheet(ownerId: string): void {
  sheetOwnerId.value = ownerId
  sheetOpen.value = true
}

function onSheetDisburse(owner: OwnerFundsSummary): void {
  sheetOpen.value = false
  emit('disburse', owner)
}

// Only the latest request may land, so a slow answer for an earlier day never replaces a newer one.
let requestSeq = 0

async function load(): Promise<void> {
  const seq = ++requestSeq
  loading.value = true
  error.value = false
  try {
    const result = past.value ? await ownerFundsApi.list(props.asOf) : await ownerFundsApi.list()
    if (seq === requestSeq) {
      list.value = result
      // Figures changed: keep only owners who still have money to disburse.
      const still = new Set(result.owners.filter(o => o.available > 0).map(o => o.ownerId))
      selected.value = past.value ? new Set() : new Set([...selected.value].filter(id => still.has(id)))
    }
  } catch {
    if (seq === requestSeq) error.value = true
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

// Every owner with money to disburse today (the toolbar's "Prepare a batch").
function readyOwners(): OwnerFundsSummary[] {
  return past.value ? [] : (list.value?.owners ?? []).filter(o => o.available > 0)
}

defineExpose({ reload: load, readyOwners })

onMounted(load)
watch(() => props.asOf, () => { void load() })
</script>
