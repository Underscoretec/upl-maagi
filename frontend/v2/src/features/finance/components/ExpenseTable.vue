<script setup lang="ts">
import { computed } from 'vue'
import { Eye, Trash2 } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { expenseStatusVariant } from '@/features/owners/display'
import type { ApiExpense } from '@/features/owners/types'
import { formatDate, formatMoney } from '@/lib/format'

/**
 * One page of expenses, in the order the server sends them (the API cannot
 * sort, so no column does). Only drafts have a tick box, to delete them.
 */
const props = defineProps<{
  rows: ApiExpense[]
  /** The ticked drafts (financial:delete only). */
  selected: ApiExpense[]
  /** financial:delete. The API deletes drafts only, so only they get the button. */
  canDelete: boolean
}>()
const emit = defineEmits<{
  remove: [expense: ApiExpense]
  toggle: [id: string, on: boolean]
  toggleAll: [on: boolean]
}>()

const selectedIds = computed(() => new Set(props.selected.map((e) => e.id)))
const draftCount = computed(() => props.rows.filter((e) => e.status === 'draft').length)
/** No tick boxes at all when nothing on the page can be deleted. */
const selectable = computed(() => props.canDelete && draftCount.value > 0)
const headerState = computed(() => {
  if (props.selected.length === 0) return false
  return props.selected.length === draftCount.value ? true : ('indeterminate' as const)
})

const { t, te, locale } = useI18n()

/** A value the app does not know is shown as sent. */
const label = (group: string, value: string) =>
  te(`owners.expenses.${group}.${value}`) ? t(`owners.expenses.${group}.${value}`) : value

const subtitle = (e: ApiExpense) =>
  [
    e.vendor_name,
    e.purpose ? label('purposes', e.purpose) : '',
    e.funded_by ? label('funding', e.funded_by) : '',
  ]
    .filter(Boolean)
    .join(' | ')
</script>

<template>
  <div class="@container overflow-x-auto">
    <Table class="text-table!">
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead v-if="selectable" class="w-10 pl-4">
            <Checkbox
              :model-value="headerState"
              :aria-label="t('finance.list.select.all')"
              data-testid="expense-select-all"
              @update:model-value="emit('toggleAll', $event === true)"
            />
          </TableHead>
          <TableHead class="min-w-40 text-muted-foreground" :class="!selectable && 'pl-4'">
            {{ t('finance.list.columns.description') }}
          </TableHead>
          <TableHead class="hidden @3xl:table-cell text-muted-foreground">
            {{ t('finance.list.columns.category') }}
          </TableHead>
          <TableHead class="hidden @4xl:table-cell text-muted-foreground">
            {{ t('finance.list.columns.bearer') }}
          </TableHead>
          <TableHead class="text-right text-muted-foreground">
            {{ t('finance.list.columns.amount') }}
          </TableHead>
          <TableHead class="hidden @2xl:table-cell text-muted-foreground">{{
            t('finance.list.columns.date')
          }}</TableHead>
          <TableHead class="text-muted-foreground">
            {{ t('finance.list.columns.status') }}
          </TableHead>
          <TableHead class="w-28 pr-4 text-right text-muted-foreground">
            {{ t('finance.list.columns.action') }}
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow
          v-for="expense in rows"
          :key="expense.id"
          :data-state="selectedIds.has(expense.id) ? 'selected' : undefined"
          data-testid="expense-row"
        >
          <TableCell v-if="selectable" class="pl-4">
            <Checkbox
              v-if="expense.status === 'draft'"
              :model-value="selectedIds.has(expense.id)"
              :aria-label="t('finance.list.select.one', { name: expense.description })"
              data-testid="expense-select"
              @update:model-value="emit('toggle', expense.id, $event === true)"
            />
          </TableCell>
          <TableCell class="whitespace-normal" :class="!selectable && 'pl-4'">
            <div class="grid gap-0.5">
              <span class="font-medium wrap-break-word">{{ expense.description }}</span>
              <span class="text-xs text-muted-foreground">{{ subtitle(expense) }}</span>
            </div>
          </TableCell>
          <TableCell class="hidden font-medium text-primary-accent @3xl:table-cell">
            {{ label('categories', expense.category) }}
          </TableCell>
          <TableCell class="hidden @4xl:table-cell">
            {{ label('bearers', expense.bearer_type) }}
          </TableCell>
          <TableCell class="text-right font-medium whitespace-nowrap tabular-nums">
            {{ formatMoney(expense.total_amount, locale) }}
          </TableCell>
          <TableCell class="hidden whitespace-nowrap @2xl:table-cell">
            {{ formatDate(expense.incurred_date, locale) || '—' }}
          </TableCell>
          <TableCell>
            <Badge :variant="expenseStatusVariant(expense.status)">
              {{ label('statuses', expense.status) }}
            </Badge>
          </TableCell>
          <TableCell class="pr-4">
            <div class="flex justify-end gap-1.5">
              <Button variant="outline" size="icon-sm" as-child>
                <RouterLink
                  :to="{ name: 'agency.expenses.view', params: { id: expense.id } }"
                  :aria-label="t('finance.list.view', { name: expense.description })"
                  data-testid="expense-view"
                >
                  <Eye />
                </RouterLink>
              </Button>
              <Button
                v-if="canDelete && expense.status === 'draft'"
                variant="outline-destructive"
                size="icon-sm"
                :aria-label="t('finance.list.delete.label', { name: expense.description })"
                data-testid="expense-delete"
                @click="emit('remove', expense)"
              >
                <Trash2 />
              </Button>
            </div>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
