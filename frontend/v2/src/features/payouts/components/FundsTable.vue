<script setup lang="ts">
import { computed } from 'vue'
import { ArrowDown, ArrowUp, ChevronsUpDown, CircleDollarSign, Eye } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatMoney, formatNumber } from '@/lib/format'
import { fundsStatusVariant, owesNow, ownerLabel } from '../display'
import type { OwnerFundsRow } from '../types'

/**
 * One row per owner: what is in progress, what can be paid out now, what they
 * owe the agency, and two actions (view the funds sheet, disburse). With the
 * breakdown on, the columns explain the balance instead. Past days are read-only.
 */
export type FundsSortField = 'owner' | 'in_progress' | 'available' | 'debit'
export interface FundsSort {
  field: FundsSortField
  direction: 'asc' | 'desc'
}

const props = defineProps<{
  rows: OwnerFundsRow[]
  currency: string
  sort: FundsSort | null
  breakdown: boolean
  /** A past day: no selection, no disbursing. */
  past: boolean
  selected: ReadonlySet<string>
  /** Owners that can be picked on this page (they do not owe the agency). */
  selectable: OwnerFundsRow[]
  loading?: boolean
}>()
const emit = defineEmits<{
  sort: [field: FundsSortField]
  toggle: [ownerId: string, checked: boolean]
  toggleAll: [checked: boolean]
  view: [row: OwnerFundsRow]
  disburse: [row: OwnerFundsRow]
}>()

const { t, locale } = useI18n()

const money = (amount: number) => formatMoney({ amount, currency: props.currency }, locale.value)
const name = (row: OwnerFundsRow) => ownerLabel(t, row)
/** The code under the name, unless the name already is the code (the API sent no name). */
const code = (row: OwnerFundsRow) =>
  row.owner_code && name(row) !== row.owner_code ? row.owner_code : ''
const hasAdjustments = computed(() => props.rows.some((r) => r.adjustments !== 0))

const allState = computed<boolean | 'indeterminate'>(() => {
  const picked = props.selectable.filter((r) => props.selected.has(r.owner_id)).length
  if (picked === 0) return false
  return picked === props.selectable.length ? true : 'indeterminate'
})

const direction = (field: FundsSortField) =>
  props.sort?.field === field ? props.sort.direction : null
const ariaSort = (field: FundsSortField) => {
  const dir = direction(field)
  return dir === 'asc' ? 'ascending' : dir === 'desc' ? 'descending' : undefined
}

interface Column {
  id: string
  sort?: FundsSortField
  numeric?: boolean
}
const columns = computed<Column[]>(() =>
  props.breakdown
    ? [
        { id: 'broughtForward', numeric: true },
        { id: 'collected', numeric: true },
        { id: 'deductions', numeric: true },
        ...(hasAdjustments.value ? [{ id: 'adjustments', numeric: true }] : []),
        { id: 'balance', numeric: true },
        { id: 'inProgress', sort: 'in_progress' as const, numeric: true },
      ]
    : [
        { id: 'inProgress', sort: 'in_progress' as const },
        { id: 'available', sort: 'available' as const, numeric: true },
        { id: 'debit', sort: 'debit' as const, numeric: true },
      ],
)

/** A click on a row opens the owner's funds, like the eye does (clicks on its controls excepted). */
function openRow(event: MouseEvent, row: OwnerFundsRow) {
  if ((event.target as Element).closest('a, button, [role="checkbox"]')) return
  if (window.getSelection()?.toString()) return
  emit('view', row)
}
</script>

<template>
  <Table data-testid="funds-table">
    <TableHeader class="bg-muted/50">
      <TableRow class="hover:bg-transparent">
        <TableHead v-if="!past" class="w-10 pl-4">
          <Checkbox
            :model-value="allState"
            :disabled="selectable.length === 0"
            :aria-label="t('payouts.funds.select.all')"
            data-testid="funds-select-all"
            @update:model-value="emit('toggleAll', $event === true)"
          />
        </TableHead>
        <TableHead
          scope="col"
          class="whitespace-nowrap text-muted-foreground"
          :class="past && 'pl-4'"
          :aria-sort="ariaSort('owner')"
        >
          <Button
            variant="ghost"
            size="xs"
            class="-mx-2 font-medium text-muted-foreground"
            data-testid="funds-sort-owner"
            @click="emit('sort', 'owner')"
          >
            {{ t('payouts.funds.col.owner') }}
            <ArrowUp v-if="direction('owner') === 'asc'" aria-hidden="true" />
            <ArrowDown v-else-if="direction('owner') === 'desc'" aria-hidden="true" />
            <ChevronsUpDown v-else class="opacity-50" aria-hidden="true" />
          </Button>
        </TableHead>
        <TableHead
          v-for="column in columns"
          :key="column.id"
          scope="col"
          class="whitespace-nowrap text-muted-foreground"
          :class="column.numeric && 'text-right'"
          :aria-sort="column.sort ? ariaSort(column.sort) : undefined"
        >
          <Button
            v-if="column.sort"
            variant="ghost"
            size="xs"
            class="-mx-2 font-medium text-muted-foreground"
            :data-testid="`funds-sort-${column.id}`"
            @click="emit('sort', column.sort)"
          >
            {{ t(`payouts.funds.col.${column.id}`) }}
            <ArrowUp v-if="direction(column.sort) === 'asc'" aria-hidden="true" />
            <ArrowDown v-else-if="direction(column.sort) === 'desc'" aria-hidden="true" />
            <ChevronsUpDown v-else class="opacity-50" aria-hidden="true" />
          </Button>
          <template v-else>{{ t(`payouts.funds.col.${column.id}`) }}</template>
        </TableHead>
        <TableHead scope="col" class="hidden text-muted-foreground md:table-cell">
          {{ t('payouts.funds.col.status') }}
        </TableHead>
        <TableHead scope="col" class="pr-4 text-right text-muted-foreground">
          {{ t('payouts.funds.col.actions') }}
        </TableHead>
      </TableRow>
    </TableHeader>

    <TableBody v-if="loading">
      <TableRow v-for="n in 8" :key="n" data-testid="funds-row-skeleton">
        <TableCell v-if="!past" class="pl-4"><Skeleton class="size-4" /></TableCell>
        <TableCell>
          <div class="grid gap-1.5"><Skeleton class="h-4 w-40" /><Skeleton class="h-3 w-24" /></div>
        </TableCell>
        <TableCell v-for="m in columns.length" :key="m"
          ><Skeleton class="ml-auto h-4 w-24"
        /></TableCell>
        <TableCell class="hidden md:table-cell"><Skeleton class="h-5 w-24" /></TableCell>
        <TableCell class="pr-4"><Skeleton class="ml-auto h-8 w-20" /></TableCell>
      </TableRow>
    </TableBody>

    <TableBody v-else>
      <TableRow
        v-for="row in rows"
        :key="row.owner_id"
        class="cursor-pointer"
        :data-state="selected.has(row.owner_id) ? 'selected' : undefined"
        :data-testid="`funds-row-${row.owner_id}`"
        @click="openRow($event, row)"
      >
        <TableCell v-if="!past" class="w-10 pl-4">
          <Checkbox
            :model-value="selected.has(row.owner_id)"
            :disabled="owesNow(row)"
            :title="owesNow(row) ? t('payouts.funds.select.owesAgency') : undefined"
            :aria-label="t('payouts.funds.select.one', { name: name(row) })"
            :data-testid="`funds-select-${row.owner_id}`"
            @update:model-value="emit('toggle', row.owner_id, $event === true)"
          />
        </TableCell>
        <TableCell :class="past && 'pl-4'">
          <div class="grid min-w-48">
            <span class="max-w-64 truncate font-medium" :title="name(row)">{{ name(row) }}</span>
            <span class="text-xs text-muted-foreground">
              <span v-if="code(row)" class="font-mono">{{ code(row) }}</span>
              <template v-if="code(row) && row.property_count"> · </template>
              <template v-if="row.property_count">{{
                t(
                  'payouts.funds.properties',
                  { count: formatNumber(row.property_count, locale) },
                  row.property_count,
                )
              }}</template>
            </span>
          </div>
        </TableCell>

        <template v-if="breakdown">
          <TableCell class="text-right tabular-nums text-muted-foreground">{{
            money(row.brought_forward)
          }}</TableCell>
          <TableCell class="text-right tabular-nums text-muted-foreground">{{
            money(row.collected)
          }}</TableCell>
          <TableCell class="text-right tabular-nums text-muted-foreground">{{
            money(-row.deductions)
          }}</TableCell>
          <TableCell v-if="hasAdjustments" class="text-right tabular-nums text-muted-foreground">{{
            money(row.adjustments)
          }}</TableCell>
          <TableCell class="text-right" :data-testid="`funds-balance-${row.owner_id}`">
            <span
              class="font-medium tabular-nums"
              :class="row.balance > 0 ? 'text-success' : row.balance < 0 ? 'text-destructive' : ''"
              >{{ money(row.balance) }}</span
            >
          </TableCell>
          <TableCell
            class="text-right tabular-nums"
            :class="row.in_progress ? 'text-info' : 'text-muted-foreground'"
          >
            {{ row.in_progress ? money(row.in_progress) : '—' }}
          </TableCell>
        </template>
        <template v-else>
          <TableCell class="tabular-nums" :class="row.in_progress ? 'text-info' : 'text-primary'">
            {{ row.in_progress ? money(row.in_progress) : '--' }}
          </TableCell>
          <TableCell class="text-right" :data-testid="`funds-available-${row.owner_id}`">
            <div class="grid justify-items-end">
              <span v-if="row.available > 0" class="tabular-nums text-success">{{
                money(row.available)
              }}</span>
              <span v-else class="text-muted-foreground">--</span>
              <span v-if="row.not_cleared" class="text-xs text-warning">{{
                t('payouts.funds.plusNotCleared', { amount: money(row.not_cleared) })
              }}</span>
            </div>
          </TableCell>
          <TableCell class="text-right" :data-testid="`funds-debit-${row.owner_id}`">
            <div class="grid justify-items-end">
              <span v-if="row.balance < 0" class="tabular-nums text-destructive">{{
                money(-row.balance)
              }}</span>
              <span v-else class="text-muted-foreground">--</span>
              <span v-if="row.deferred > 0" class="text-xs text-violet">{{
                t('payouts.funds.onPlan')
              }}</span>
            </div>
          </TableCell>
        </template>

        <TableCell class="hidden md:table-cell">
          <Badge
            :variant="fundsStatusVariant(row.status)"
            class="rounded-sm font-normal"
            :data-testid="`funds-status-${row.owner_id}`"
          >
            {{ t(`payouts.funds.status.${row.status}`) }}
          </Badge>
        </TableCell>
        <TableCell class="pr-4">
          <div class="flex items-center justify-end gap-2">
            <Button
              variant="outline"
              size="icon-sm"
              :aria-label="t('payouts.funds.viewFundsOf', { name: name(row) })"
              :title="t('payouts.funds.viewFunds')"
              :data-testid="`funds-view-${row.owner_id}`"
              @click="emit('view', row)"
            >
              <Eye aria-hidden="true" />
            </Button>
            <Button
              v-if="!past"
              variant="outline"
              size="icon-sm"
              :disabled="row.available <= 0"
              :aria-label="t('payouts.funds.disburseTo', { name: name(row) })"
              :title="
                row.available > 0
                  ? t('payouts.funds.disburse')
                  : t('payouts.funds.nothingToDisburse')
              "
              :data-testid="`funds-disburse-${row.owner_id}`"
              @click="emit('disburse', row)"
            >
              <CircleDollarSign aria-hidden="true" />
            </Button>
          </div>
        </TableCell>
      </TableRow>
    </TableBody>
  </Table>
</template>
