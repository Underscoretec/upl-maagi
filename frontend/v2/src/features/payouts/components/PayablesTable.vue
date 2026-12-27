<script setup lang="ts">
import { computed } from 'vue'
import { Ellipsis, Eye, FileText } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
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
import type { DisbursementAction } from '@/features/owners/types'
import { formatDate, formatMoney, formatNumber } from '@/lib/format'
import {
  actionsFor,
  ageInDays,
  destinationText,
  disbursementVariant,
  leftOn,
  payeeCode,
  payeeLabel,
  statementMonth,
} from '../display'
import type { ApiDisbursementRow } from '../types'

/**
 * Payables: one row per disbursement still to pay, as the old Payment Center
 * lists them (payee, amount, funding, destination, method, status, age) with
 * the status actions in a menu. Drafts can be ticked to ask for signatures
 * together. In History the payments are finished: no ticks and no steps, and
 * the day the money left (or the payment was stopped) instead of the age.
 */
const props = defineProps<{
  rows: ApiDisbursementRow[]
  selected: ReadonlySet<string>
  /** May run the status actions (PATCH /disbursements/{id}: financial:update). */
  canAct: boolean
  loading?: boolean
  /** History: finished payments (paid, cancelled, failed). */
  history?: boolean
  /** May open statements (agency_financials:view): History's owner rows open Finance › Statements for their month. */
  statements?: boolean
}>()
const emit = defineEmits<{
  toggle: [id: string, checked: boolean]
  toggleAll: [checked: boolean]
  view: [row: ApiDisbursementRow]
  viewBatch: [batchId: string]
  action: [row: ApiDisbursementRow, action: DisbursementAction]
}>()

const { t, locale } = useI18n()

const money = (row: ApiDisbursementRow, amount = row.amount.amount) =>
  formatMoney({ amount, currency: row.amount.currency }, locale.value)
const name = (row: ApiDisbursementRow) => payeeLabel(t, row) || t('payouts.payeeTypes.other')

/** Drafts can be ticked only in Payables, by whoever may send them for signature. */
const ticks = computed(() => props.canAct && !props.history)
const drafts = computed(() => props.rows.filter((r) => r.status === 'draft'))
const allState = computed<boolean | 'indeterminate'>(() => {
  const picked = drafts.value.filter((r) => props.selected.has(r.id)).length
  if (picked === 0) return false
  return picked === drafts.value.length ? true : 'indeterminate'
})

function age(row: ApiDisbursementRow) {
  const days = ageInDays(row.created_at)
  return days === 0
    ? t('payouts.payables.table.ageToday')
    : t('payouts.payables.table.ageDays', { count: formatNumber(days, locale.value) }, days)
}

/** The primary step first, then cancel / fail behind a separator. */
const mainActions = (row: ApiDisbursementRow) =>
  actionsFor(row.status).filter((a) => a !== 'cancel' && a !== 'fail')
const stopActions = (row: ApiDisbursementRow) =>
  actionsFor(row.status).filter((a) => a === 'cancel' || a === 'fail')

/** A click on a row opens the disbursement (clicks on its controls excepted). */
function openRow(event: MouseEvent, row: ApiDisbursementRow) {
  if ((event.target as Element).closest('a, button, [role="checkbox"], [role="menuitem"]')) return
  if (window.getSelection()?.toString()) return
  emit('view', row)
}
</script>

<template>
  <Table
    :aria-label="history ? t('payouts.history.label') : t('payouts.payables.table.label')"
    data-testid="payables-table"
  >
    <TableHeader class="bg-muted/50">
      <TableRow class="hover:bg-transparent">
        <TableHead v-if="ticks" class="w-10 pl-4">
          <Checkbox
            :model-value="allState"
            :disabled="drafts.length === 0"
            :aria-label="t('payouts.payables.table.selectAll')"
            data-testid="payables-select-all"
            @update:model-value="emit('toggleAll', $event === true)"
          />
        </TableHead>
        <TableHead scope="col" class="text-muted-foreground" :class="!ticks && 'pl-4'">
          {{ t('payouts.payables.table.payee') }}
        </TableHead>
        <TableHead scope="col" class="text-right text-muted-foreground">
          {{ t('payouts.payables.table.amount') }}
        </TableHead>
        <TableHead scope="col" class="hidden text-muted-foreground lg:table-cell">
          {{ t('payouts.payables.table.funding') }}
        </TableHead>
        <TableHead scope="col" class="hidden text-muted-foreground xl:table-cell">
          {{ t('payouts.payables.table.destination') }}
        </TableHead>
        <TableHead scope="col" class="hidden text-muted-foreground md:table-cell">
          {{ t('payouts.payables.table.method') }}
        </TableHead>
        <TableHead scope="col" class="text-muted-foreground">
          {{ t('payouts.payables.table.status') }}
        </TableHead>
        <TableHead scope="col" class="hidden text-muted-foreground sm:table-cell">
          {{ history ? t('payouts.history.table.date') : t('payouts.payables.table.age') }}
        </TableHead>
        <TableHead scope="col" class="pr-4 text-right text-muted-foreground">
          {{ t('payouts.payables.table.actions') }}
        </TableHead>
      </TableRow>
    </TableHeader>

    <TableBody v-if="loading">
      <TableRow v-for="n in 6" :key="n" data-testid="payables-row-skeleton">
        <TableCell v-if="ticks" class="pl-4"><Skeleton class="size-4" /></TableCell>
        <TableCell>
          <div class="grid gap-1.5"><Skeleton class="h-4 w-40" /><Skeleton class="h-3 w-24" /></div>
        </TableCell>
        <TableCell><Skeleton class="ml-auto h-4 w-24" /></TableCell>
        <TableCell class="hidden lg:table-cell"><Skeleton class="h-4 w-28" /></TableCell>
        <TableCell class="hidden xl:table-cell"><Skeleton class="h-4 w-32" /></TableCell>
        <TableCell class="hidden md:table-cell"><Skeleton class="h-4 w-20" /></TableCell>
        <TableCell><Skeleton class="h-5 w-24" /></TableCell>
        <TableCell class="hidden sm:table-cell"><Skeleton class="h-4 w-12" /></TableCell>
        <TableCell class="pr-4"><Skeleton class="ml-auto size-8" /></TableCell>
      </TableRow>
    </TableBody>

    <TableBody v-else>
      <TableRow
        v-for="row in rows"
        :key="row.id"
        class="cursor-pointer"
        :data-state="selected.has(row.id) ? 'selected' : undefined"
        :data-testid="`payables-row-${row.id}`"
        @click="openRow($event, row)"
      >
        <TableCell v-if="ticks" class="w-10 pl-4">
          <Checkbox
            v-if="row.status === 'draft'"
            :model-value="selected.has(row.id)"
            :aria-label="t('payouts.payables.table.selectRow', { name: name(row) })"
            :data-testid="`payables-select-${row.id}`"
            @update:model-value="emit('toggle', row.id, $event === true)"
          />
        </TableCell>
        <TableCell :class="!ticks && 'pl-4'">
          <div class="grid min-w-44">
            <span class="max-w-64 truncate font-medium" :title="name(row)">{{ name(row) }}</span>
            <span class="text-xs text-muted-foreground">
              {{ t(`payouts.payeeTypes.${row.payee_type}`) }}
              <template v-if="payeeCode(row)">
                · <span class="font-mono">{{ payeeCode(row) }}</span>
              </template>
            </span>
          </div>
        </TableCell>
        <TableCell class="text-right" :data-testid="`payables-amount-${row.id}`">
          <span class="font-medium whitespace-nowrap tabular-nums">{{ money(row) }}</span>
        </TableCell>
        <TableCell class="hidden lg:table-cell">
          <div class="grid text-sm">
            <span>{{
              row.funding?.source
                ? t(`payouts.payables.funding.${row.funding.source}`)
                : t('payouts.payables.funding.owner_funds')
            }}</span>
            <span v-if="row.funding?.advance" class="text-xs text-warning">{{
              t('payouts.payables.table.plusAdvance', { amount: money(row, row.funding.advance) })
            }}</span>
            <template v-if="row.funding?.batch_reference">
              <Button
                v-if="row.funding.batch_id"
                variant="link"
                class="h-auto justify-start p-0 text-xs font-normal text-muted-foreground"
                :aria-label="t('payouts.batches.view', { reference: row.funding.batch_reference })"
                :data-testid="`payables-batch-${row.id}`"
                @click="emit('viewBatch', row.funding.batch_id)"
              >
                {{ t('payouts.payables.table.batch', { reference: row.funding.batch_reference }) }}
              </Button>
              <span v-else class="text-xs text-muted-foreground">{{
                t('payouts.payables.table.batch', { reference: row.funding.batch_reference })
              }}</span>
            </template>
          </div>
        </TableCell>
        <TableCell class="hidden max-w-56 truncate text-sm xl:table-cell">
          <span
            :class="!row.destination_snapshot?.label && 'text-muted-foreground'"
            :title="destinationText(t, row)"
            >{{ destinationText(t, row) }}</span
          >
        </TableCell>
        <TableCell class="hidden text-sm md:table-cell">
          {{ t(`payouts.methods.${row.method}`) }}
        </TableCell>
        <TableCell>
          <Badge
            :variant="disbursementVariant(row.status)"
            :data-testid="`payables-status-${row.id}`"
          >
            {{ t(`payouts.disbursementStatus.${row.status}`) }}
          </Badge>
        </TableCell>
        <TableCell class="hidden text-sm whitespace-nowrap text-muted-foreground sm:table-cell">
          <template v-if="history">
            <span :data-testid="`payables-left-${row.id}`">{{
              leftOn(row) ? formatDate(leftOn(row), locale) : '—'
            }}</span>
          </template>
          <template v-else>{{ age(row) }}</template>
        </TableCell>
        <TableCell class="pr-4 text-right">
          <div class="flex items-center justify-end gap-1">
            <Button
              variant="ghost"
              size="icon-sm"
              :aria-label="t('payouts.payables.table.open', { name: name(row) })"
              :data-testid="`payables-view-${row.id}`"
              @click="emit('view', row)"
            >
              <Eye />
            </Button>
            <Button
              v-if="history && statements && row.payee_type === 'owner' && row.payee_id"
              as-child
              variant="ghost"
              size="icon-sm"
            >
              <RouterLink
                :to="{
                  name: 'agency.statements',
                  query: { month: statementMonth(row), owner: row.payee_id },
                }"
                :aria-label="t('payouts.history.table.statements', { name: name(row) })"
                :title="t('payouts.history.table.statements', { name: name(row) })"
                :data-testid="`payables-statements-${row.id}`"
              >
                <FileText />
              </RouterLink>
            </Button>
            <DropdownMenu v-if="ticks && actionsFor(row.status).length > 0">
              <DropdownMenuTrigger as-child>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  :aria-label="t('payouts.payables.rowActions', { name: name(row) })"
                  :data-testid="`payables-actions-${row.id}`"
                >
                  <Ellipsis />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" class="min-w-48">
                <DropdownMenuItem
                  v-for="action in mainActions(row)"
                  :key="action"
                  :data-testid="`payables-action-${action}-${row.id}`"
                  @select="emit('action', row, action)"
                >
                  {{ t(`payouts.payables.actions.${action}`) }}
                </DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem
                  v-for="action in stopActions(row)"
                  :key="action"
                  variant="destructive"
                  :data-testid="`payables-action-${action}-${row.id}`"
                  @select="emit('action', row, action)"
                >
                  {{ t(`payouts.payables.actions.${action}`) }}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </TableCell>
      </TableRow>
    </TableBody>
  </Table>
</template>
