<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowRight, Banknote, CalendarDays, CircleAlert, Clock, Filter, X } from '@lucide/vue'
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
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { formatDate, formatMoney } from '@/lib/format'
import { FUNDS_GROUPS, fundsGroup, localDay, owesNow, type FundsGroup } from '../display'
import { OWNER_FUNDS_STATUSES, type OwnerFundsRow, type OwnerFundsStatus } from '../types'
import FundsTable, { type FundsSort, type FundsSortField } from './FundsTable.vue'

/**
 * The Funds tab's table card (the mockup): type and status filters, the day the
 * figures are read at, the breakdown switch, the owners, pagination, and the
 * selection bar that prepares a batch. Filtering, sorting and paging are done
 * here: the API returns every owner at once (GET /accounts/owners/funds).
 */
const props = defineProps<{
  /** Every owner (already matched against the search). */
  owners: OwnerFundsRow[]
  currency: string
  loading: boolean
  error: boolean
  /** A past day (YYYY-MM-DD), or '' for today. */
  asOf: string
  /** Something narrows the list (search, filter): the empty state says so. */
  narrowed: boolean
}>()
const group = defineModel<FundsGroup | null>('group', { required: true })
const status = defineModel<OwnerFundsStatus | null>('status', { required: true })
const breakdown = defineModel<boolean>('breakdown', { required: true })
const emit = defineEmits<{
  'update:asOf': [day: string]
  view: [row: OwnerFundsRow]
  disburse: [row: OwnerFundsRow]
  prepareBatch: [rows: OwnerFundsRow[]]
  retry: []
  clearFilters: []
}>()

const { t, locale } = useI18n()

const today = localDay()
const past = computed(() => props.asOf !== '' && props.asOf < today)

const groupOptions = computed(() =>
  FUNDS_GROUPS.map((value) => ({ value, label: t(`payouts.funds.groups.${value}`) })),
)
const statusOptions = computed(() =>
  OWNER_FUNDS_STATUSES.map((value) => ({ value, label: t(`payouts.funds.status.${value}`) })),
)

const filtered = computed(() =>
  props.owners.filter(
    (o) =>
      (!group.value || fundsGroup(o) === group.value) &&
      (!status.value || o.status === status.value),
  ),
)

/* sorting: by a column, else the old app's order (money to pay out first, then the largest debts) */
const sort = ref<FundsSort | null>(null)
function sortBy(field: FundsSortField) {
  const current = sort.value
  sort.value =
    current?.field !== field
      ? { field, direction: field === 'owner' ? 'asc' : 'desc' }
      : current.direction === 'desc'
        ? { field, direction: 'asc' }
        : null
}
const sortValue: Record<FundsSortField, (o: OwnerFundsRow) => number | string> = {
  owner: (o) => o.owner_name.toLocaleLowerCase(),
  in_progress: (o) => o.in_progress,
  available: (o) => o.available,
  debit: (o) => (o.balance < 0 ? -o.balance : 0),
}
const sorted = computed(() => {
  const rows = filtered.value.slice()
  const s = sort.value
  if (!s) {
    return rows.sort(
      (a, b) =>
        b.available - a.available ||
        a.balance - b.balance ||
        a.owner_name.localeCompare(b.owner_name),
    )
  }
  const value = sortValue[s.field]
  const sign = s.direction === 'asc' ? 1 : -1
  return rows.sort((a, b) => {
    const x = value(a)
    const y = value(b)
    return (typeof x === 'string' ? x.localeCompare(y as string) : x - (y as number)) * sign
  })
})

/* paging */
const PAGE_SIZES = [20, 50, 100] as const
const page = ref(1)
const pageSize = ref<number>(PAGE_SIZES[0])
const totalPages = computed(() => Math.max(1, Math.ceil(sorted.value.length / pageSize.value)))
const pageRows = computed(() =>
  sorted.value.slice((page.value - 1) * pageSize.value, page.value * pageSize.value),
)
watch([group, status, () => props.owners, pageSize], () => {
  page.value = 1
})
watch(totalPages, (n) => {
  if (page.value > n) page.value = n
})

/*
 * Selection, today only. Any owner who does not owe the agency can be picked:
 * one with nothing available can still be paid with an agency advance in the
 * batch. "Select all" picks the owners with money to pay out on this page.
 */
const selected = ref<Set<string>>(new Set())
const selectableOnPage = computed(() =>
  past.value ? [] : pageRows.value.filter((r) => r.available > 0 && !owesNow(r)),
)
const selectedRows = computed(() =>
  props.owners.filter((o) => selected.value.has(o.owner_id) && !owesNow(o)),
)
const selectedTotal = computed(() =>
  selectedRows.value.reduce((sum, o) => sum + Math.max(o.available, 0), 0),
)

function toggle(ownerId: string, checked: boolean) {
  const next = new Set(selected.value)
  if (checked) next.add(ownerId)
  else next.delete(ownerId)
  selected.value = next
}
function toggleAll(checked: boolean) {
  const next = new Set(selected.value)
  for (const r of selectableOnPage.value) {
    if (checked) next.add(r.owner_id)
    else next.delete(r.owner_id)
  }
  selected.value = next
}
function clearSelection() {
  selected.value = new Set()
}
// New figures: keep only owners who can still be paid; a past day has no selection.
watch(
  () => [props.owners, past.value] as const,
  ([owners, isPast]) => {
    if (isPast) return clearSelection()
    const still = new Set(owners.filter((o) => !owesNow(o)).map((o) => o.owner_id))
    selected.value = new Set([...selected.value].filter((id) => still.has(id)))
  },
)

const money = (amount: number) => formatMoney({ amount, currency: props.currency }, locale.value)

const dayModel = computed({
  get: () => props.asOf || today,
  set: (day: string) => emit('update:asOf', !day || day >= today ? '' : day),
})

defineExpose({ clearSelection })
</script>

<template>
  <div class="grid grid-cols-1 gap-3">
    <Alert
      v-if="past"
      role="status"
      class="border-warning/30 bg-warning/10"
      data-testid="funds-past-banner"
    >
      <Clock class="text-warning" />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-2 text-foreground">
        {{ t('payouts.funds.past.banner', { date: formatDate(`${asOf}T00:00:00Z`, locale) }) }}
        <Button
          variant="link"
          size="sm"
          class="h-auto p-0"
          data-testid="funds-back-to-today"
          @click="emit('update:asOf', '')"
        >
          {{ t('payouts.funds.past.backToToday') }}
        </Button>
      </AlertDescription>
    </Alert>

    <Card class="gap-0 overflow-hidden py-0" data-testid="funds-card">
      <div class="flex flex-wrap items-center gap-2 border-b px-3 py-3">
        <FilterPill
          v-model="group"
          :label="t('payouts.funds.filters.type')"
          :options="groupOptions"
          data-testid="funds-type-filter"
        />
        <FilterPill
          v-model="status"
          :label="t('payouts.funds.filters.status')"
          :options="statusOptions"
          data-testid="funds-status-filter"
        />
        <div class="ml-auto flex flex-wrap items-center gap-2">
          <div class="flex items-center gap-1.5">
            <CalendarDays class="size-3.5 text-muted-foreground" aria-hidden="true" />
            <DatePicker
              v-model="dayModel"
              :max="today"
              :aria-label="t('payouts.funds.asOf')"
              class="h-8 w-auto min-w-36 rounded-full px-3 text-[0.8125rem]"
              data-testid="funds-as-of"
            />
          </div>
          <div class="flex h-8 items-center gap-2 rounded-full border px-3">
            <Switch
              id="funds-breakdown"
              v-model="breakdown"
              size="sm"
              data-testid="funds-breakdown-toggle"
            />
            <Label
              for="funds-breakdown"
              class="text-xs font-normal"
              :title="t('payouts.funds.breakdownHint')"
            >
              {{ t('payouts.funds.showBreakdown') }}
            </Label>
          </div>
        </div>
      </div>

      <Alert
        v-if="error"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="funds-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('payouts.funds.loadFailed') }}
          <Button variant="outline" size="sm" data-testid="funds-retry" @click="emit('retry')">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>

      <Empty v-else-if="!loading && sorted.length === 0" class="py-14" data-testid="funds-empty">
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <Banknote class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">{{
            t(narrowed || group || status ? 'payouts.funds.emptyFiltered' : 'payouts.funds.empty')
          }}</EmptyTitle>
          <EmptyDescription>{{
            t(
              narrowed || group || status
                ? 'payouts.funds.emptyFilteredHint'
                : 'payouts.funds.emptyHint',
            )
          }}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent v-if="narrowed || group || status">
          <Button
            variant="outline"
            shape="pill"
            data-testid="funds-clear-filters"
            @click="emit('clearFilters')"
          >
            <Filter />
            {{ t('common.filter.clearAll') }}
          </Button>
        </EmptyContent>
      </Empty>

      <template v-else>
        <p v-if="breakdown" class="border-b px-4 py-1.5 text-right text-xs text-muted-foreground">
          {{ t('payouts.funds.breakdownHint') }}
        </p>
        <FundsTable
          :rows="pageRows"
          :currency="currency"
          :sort="sort"
          :breakdown="breakdown"
          :past="past"
          :selected="selected"
          :selectable="selectableOnPage"
          :loading="loading"
          @sort="sortBy"
          @toggle="toggle"
          @toggle-all="toggleAll"
          @view="emit('view', $event)"
          @disburse="emit('disburse', $event)"
        />
        <div class="border-t px-4 py-3">
          <ListPagination
            :page="page"
            :page-size="pageSize"
            :total="sorted.length"
            :total-pages="totalPages"
            :page-sizes="PAGE_SIZES"
            @update:page="page = $event"
            @update:page-size="pageSize = $event"
          />
        </div>
      </template>
    </Card>

    <!-- The selection: how many owners, how much, and the batch to prepare (the mockup's bottom bar). -->
    <div
      v-if="selectedRows.length > 0"
      class="sticky bottom-3 z-10 flex flex-wrap items-center justify-between gap-3 rounded-2xl border bg-background/95 px-4 py-3 shadow-lg backdrop-blur"
      role="region"
      :aria-label="t('payouts.funds.select.region')"
      data-testid="funds-selection-bar"
    >
      <div class="flex flex-wrap items-center gap-x-6 gap-y-2 text-sm">
        <span class="font-medium" data-testid="funds-selection-count">{{
          t('payouts.funds.select.count', { count: selectedRows.length }, selectedRows.length)
        }}</span>
        <span class="text-muted-foreground">{{ t('payouts.funds.select.total') }}</span>
        <span class="text-xl tabular-nums text-success" data-testid="funds-selection-total">{{
          money(selectedTotal)
        }}</span>
        <Button
          variant="outline-destructive"
          shape="pill"
          data-testid="funds-clear-selection"
          @click="clearSelection"
        >
          <X />
          {{ t('payouts.funds.select.clear') }}
        </Button>
      </div>
      <Button
        shape="pill"
        size="lg"
        class="px-4"
        data-testid="funds-prepare-batch"
        @click="emit('prepareBatch', selectedRows)"
      >
        {{ t('payouts.funds.select.prepare', { amount: money(selectedTotal) }) }}
        <ArrowRight />
      </Button>
    </div>
  </div>
</template>
