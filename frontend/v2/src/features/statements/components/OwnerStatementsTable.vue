<script setup lang="ts">
import { computed } from 'vue'
import {
  CheckCircle2,
  Ellipsis,
  Eye,
  FileDown,
  FilePlus2,
  FileSearch,
  FileText,
  ListChecks,
  MailWarning,
  PenLine,
  Send,
  Undo2,
  type LucideIcon,
} from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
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
import { formatMoney } from '@/lib/format'
import { ownerName, reviewReasonText, rowActions, statusLabel, statusVariant } from '../display'
import type { OwnerMonthEstimate, OwnerMonthRow, StatementAction, StatementMoney } from '../types'

/**
 * The month's owners: their figures (the statement's, or an estimate computed
 * now in grey), the state of their statement with the reasons it waits for
 * review, and the next step. Owners without a statement can be ticked, to
 * generate for some of them only.
 */
const props = defineProps<{
  rows: OwnerMonthRow[]
  estimates: Record<string, OwnerMonthEstimate>
  selected: ReadonlySet<string>
  loading?: boolean
  /** A row action is running: actions wait. */
  busy?: boolean
}>()
const emit = defineEmits<{
  toggle: [ownerId: string, on: boolean]
  toggleAll: [on: boolean]
  action: [action: StatementAction, row: OwnerMonthRow]
}>()

const { t, locale } = useI18n()

const selectable = computed(() => props.rows.filter((r) => !r.statement))
const allState = computed<boolean | 'indeterminate'>(() => {
  const picked = selectable.value.filter((r) => props.selected.has(r.owner_id)).length
  if (picked === 0) return false
  return picked === selectable.value.length ? true : 'indeterminate'
})

const money = (m: StatementMoney) => formatMoney(m, locale.value)
const name = (row: OwnerMonthRow) => ownerName(t, row)
const status = (row: OwnerMonthRow) => row.statement?.status ?? 'none'

// LucideIcon, not Vue's Component: comparing eight icons' full prop types runs the type-check out of memory.
const ICONS: Record<StatementAction, LucideIcon> = {
  preview: Eye,
  generate: FilePlus2,
  openReview: FileSearch,
  approve: CheckCircle2,
  send: Send,
  pdf: FileDown,
  backToReview: Undo2,
  amend: PenLine,
  review: ListChecks,
}
/** The main step is a button; the others are in the row's menu. */
const primary = (row: OwnerMonthRow): StatementAction | null => {
  const [first] = rowActions(row)
  return first && first !== 'pdf' ? first : null
}
const others = (row: OwnerMonthRow) => {
  const main = primary(row)
  return rowActions(row).filter((a) => a !== main)
}
const actionLabel = (action: StatementAction, row: OwnerMonthRow) =>
  action === 'send' && status(row) !== 'finalized'
    ? t('statements.actions.resend')
    : t(`statements.actions.${action}`)
</script>

<template>
  <Table :aria-label="t('statements.table.label')" data-testid="statements-table">
    <TableHeader class="bg-muted/50">
      <TableRow class="hover:bg-transparent">
        <TableHead class="w-10 pl-4">
          <Checkbox
            :model-value="allState"
            :disabled="selectable.length === 0 || busy"
            :aria-label="t('statements.table.selectAll')"
            data-testid="statements-select-all"
            @update:model-value="emit('toggleAll', $event === true)"
          />
        </TableHead>
        <TableHead scope="col" class="text-muted-foreground">
          {{ t('statements.table.owner') }}
        </TableHead>
        <TableHead scope="col" class="text-right text-muted-foreground">
          {{ t('statements.table.rent') }}
        </TableHead>
        <TableHead scope="col" class="text-right text-muted-foreground">
          {{ t('statements.table.net') }}
        </TableHead>
        <TableHead scope="col" class="text-muted-foreground">
          {{ t('statements.table.status') }}
        </TableHead>
        <TableHead scope="col" class="pr-4 text-right text-muted-foreground">
          {{ t('statements.table.actions') }}
        </TableHead>
      </TableRow>
    </TableHeader>

    <TableBody v-if="loading">
      <TableRow v-for="n in 6" :key="n" data-testid="statements-row-skeleton">
        <TableCell class="pl-4"><Skeleton class="size-4" /></TableCell>
        <TableCell>
          <div class="grid gap-1.5"><Skeleton class="h-4 w-44" /><Skeleton class="h-3 w-28" /></div>
        </TableCell>
        <TableCell><Skeleton class="ml-auto h-4 w-24" /></TableCell>
        <TableCell><Skeleton class="ml-auto h-4 w-24" /></TableCell>
        <TableCell><Skeleton class="h-5 w-28" /></TableCell>
        <TableCell class="pr-4"><Skeleton class="ml-auto h-8 w-24" /></TableCell>
      </TableRow>
    </TableBody>

    <TableBody v-else>
      <TableRow
        v-for="row in rows"
        :key="row.owner_id"
        :data-state="selected.has(row.owner_id) ? 'selected' : undefined"
        :data-testid="`statements-row-${row.owner_id}`"
      >
        <TableCell class="w-10 pl-4 align-top">
          <Checkbox
            v-if="!row.statement"
            :model-value="selected.has(row.owner_id)"
            :disabled="busy"
            :aria-label="t('statements.table.select', { name: name(row) })"
            :data-testid="`statements-select-${row.owner_id}`"
            @update:model-value="emit('toggle', row.owner_id, $event === true)"
          />
        </TableCell>
        <TableCell class="align-top whitespace-normal">
          <div class="grid max-w-80 min-w-48">
            <RouterLink
              :to="{
                name: 'agency.owners.detail',
                params: { id: row.owner_id },
                query: { tab: 'statements' },
              }"
              class="truncate font-medium hover:underline"
              :title="name(row)"
              :data-testid="`statements-owner-${row.owner_id}`"
            >
              {{ name(row) }}
            </RouterLink>
            <span class="flex flex-wrap items-center gap-x-1.5 text-xs text-muted-foreground">
              <span v-if="row.owner_code" class="font-mono">{{ row.owner_code }}</span>
              <span v-if="row.owner_code" aria-hidden="true">·</span>
              <RouterLink
                v-if="row.statement"
                :to="{
                  name: 'agency.statements.review',
                  params: { ownerId: row.owner_id, statementId: row.statement.id },
                }"
                class="hover:text-foreground hover:underline"
                :data-testid="`statements-number-${row.owner_id}`"
              >
                {{ row.statement.statement_number }}
              </RouterLink>
              <span v-else>{{ t('statements.table.noStatement') }}</span>
            </span>
            <span
              v-if="!row.has_email"
              class="mt-0.5 inline-flex items-center gap-1 text-xs text-warning"
              :data-testid="`statements-no-email-${row.owner_id}`"
            >
              <MailWarning class="size-3" aria-hidden="true" />
              {{ t('statements.table.noEmail') }}
            </span>
          </div>
        </TableCell>
        <TableCell class="text-right align-top tabular-nums">
          <span v-if="row.statement">{{ money(row.statement.gross_rental_income) }}</span>
          <span
            v-else-if="estimates[row.owner_id]"
            class="text-muted-foreground"
            :title="t('statements.table.estimate')"
            :data-testid="`statements-estimate-rent-${row.owner_id}`"
          >
            {{ money(estimates[row.owner_id]!.gross_rental_income) }}
          </span>
          <span v-else class="text-muted-foreground">—</span>
        </TableCell>
        <TableCell class="text-right align-top font-medium tabular-nums">
          <span v-if="row.statement" :data-testid="`statements-net-${row.owner_id}`">
            {{ money(row.statement.net_amount) }}
          </span>
          <span
            v-else-if="estimates[row.owner_id]"
            class="font-normal text-muted-foreground"
            :title="t('statements.table.estimate')"
            :data-testid="`statements-estimate-net-${row.owner_id}`"
          >
            {{ money(estimates[row.owner_id]!.net_amount) }}
          </span>
          <span v-else class="font-normal text-muted-foreground">—</span>
        </TableCell>
        <TableCell class="align-top whitespace-normal">
          <Badge
            :variant="statusVariant(status(row))"
            :data-testid="`statements-status-${row.owner_id}`"
          >
            {{ statusLabel(t, status(row)) }}
          </Badge>
          <ul
            v-if="row.statement?.review_reasons?.length && status(row) !== 'sent'"
            class="mt-1 grid max-w-64 gap-0.5 text-xs text-muted-foreground"
            :data-testid="`statements-reasons-${row.owner_id}`"
          >
            <li v-for="(reason, i) in row.statement.review_reasons" :key="`${reason.code}-${i}`">
              {{ reviewReasonText(t, reason, locale) }}
            </li>
          </ul>
        </TableCell>
        <TableCell class="pr-4 text-right align-top">
          <div class="flex items-center justify-end gap-1.5">
            <Button
              v-if="primary(row)"
              size="sm"
              shape="pill"
              :variant="
                primary(row) === 'generate' || primary(row) === 'openReview' ? 'outline' : 'default'
              "
              class="px-3"
              :disabled="busy"
              :data-testid="`statements-primary-${row.owner_id}`"
              @click="emit('action', primary(row)!, row)"
            >
              <component :is="ICONS[primary(row)!]" />
              {{ actionLabel(primary(row)!, row) }}
            </Button>
            <DropdownMenu>
              <DropdownMenuTrigger as-child>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  :aria-label="t('statements.table.menu', { name: name(row) })"
                  :data-testid="`statements-menu-${row.owner_id}`"
                >
                  <Ellipsis />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" class="min-w-48">
                <DropdownMenuItem
                  v-for="action in others(row)"
                  :key="action"
                  :disabled="
                    busy && action !== 'pdf' && action !== 'preview' && action !== 'review'
                  "
                  :data-testid="`statements-${action}-${row.owner_id}`"
                  @select="emit('action', action, row)"
                >
                  <component :is="ICONS[action]" />{{ actionLabel(action, row) }}
                </DropdownMenuItem>
                <DropdownMenuItem as-child>
                  <RouterLink
                    :to="{
                      name: 'agency.owners.detail',
                      params: { id: row.owner_id },
                      query: { tab: 'statements' },
                    }"
                    :data-testid="`statements-history-${row.owner_id}`"
                  >
                    <FileText />{{ t('statements.actions.history') }}
                  </RouterLink>
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </TableCell>
      </TableRow>
    </TableBody>
  </Table>
</template>
