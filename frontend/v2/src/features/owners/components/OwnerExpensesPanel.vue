<script setup lang="ts">
import ToolbarButton from '@/components/ToolbarButton.vue'
import { computed } from 'vue'
import { Clock, ClipboardList, Eye, FilePen, Pencil, Plus, Trash2, Wallet } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import FilterPill from '@/components/FilterPill.vue'
import ListPagination from '@/components/ListPagination.vue'
import StatCard from '@/components/StatCard.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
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
import { expenseStatusVariant } from '../display'
import {
  EXPENSE_BEARER_TYPES,
  EXPENSE_CATEGORIES,
  EXPENSE_STATUSES,
  type ApiExpense,
  type OwnerExpenseFigures,
  type OwnerExpenseFilters,
  type OwnerExpensesPage,
} from '../types'

/**
 * The "Expenses" tab: four figures, the filters (category, status, incurred
 * dates, all applied by the SERVER), "Record expense", then the table. Rows
 * are the expenses booked on this owner. There are no sort arrows or bulk
 * checkboxes: the API cannot sort and has no bulk action.
 */
const props = defineProps<{
  figures: OwnerExpenseFigures | undefined
  figuresErrorKey: string | null
  page: OwnerExpensesPage | undefined
  loading: boolean
  errorKey: string | null
  filters: OwnerExpenseFilters
  hasFilters: boolean
  canRecord: boolean
  /** For the link to one expense's page. */
  ownerId: string
  /** financial:update / financial:delete. Edit and delete are offered on drafts only (backend rule). */
  canEdit: boolean
  canDelete: boolean
}>()
const emit = defineEmits<{
  'update:page': [page: number]
  'update:filter': [name: 'status' | 'category' | 'bearer' | 'from' | 'to', value: string | null]
  edit: [expense: ApiExpense]
  remove: [expense: ApiExpense]
  retry: []
}>()

const { t, te, locale } = useI18n()

const num = (value: number | undefined) =>
  value === undefined ? '—' : formatNumber(value, locale.value)
const kpis = computed(() => {
  const f = props.figures
  return [
    { id: 'total', icon: ClipboardList, value: num(f?.total) },
    { id: 'pending', icon: Clock, value: num(f?.pendingApproval) },
    {
      id: 'pendingAmount',
      icon: Wallet,
      value: f?.pendingAmount ? formatMoney(f.pendingAmount, locale.value) : '—',
    },
    { id: 'drafts', icon: FilePen, value: num(f?.drafts) },
  ] as const
})

const categoryOptions = computed(() =>
  EXPENSE_CATEGORIES.map((value) => ({ value, label: t(`owners.expenses.categories.${value}`) })),
)
const statusOptions = computed(() =>
  EXPENSE_STATUSES.map((value) => ({ value, label: t(`owners.expenses.statuses.${value}`) })),
)

const bearerOptions = computed(() =>
  EXPENSE_BEARER_TYPES.map((value) => ({ value, label: t(`owners.expenses.bearers.${value}`) })),
)

const label = (group: string, value: string) =>
  te(`owners.expenses.${group}.${value}`) ? t(`owners.expenses.${group}.${value}`) : value
const subtitle = (e: ApiExpense) =>
  [label('purposes', e.purpose), e.funded_by ? label('funding', e.funded_by) : '']
    .filter(Boolean)
    .join(' | ')

const onDate = (name: 'from' | 'to', event: Event) =>
  emit('update:filter', name, (event.target as HTMLInputElement).value || null)
</script>

<template>
  <div class="grid gap-4" data-testid="owner-expenses">
    <section
      class="grid grid-cols-2 gap-3 lg:grid-cols-4"
      :aria-label="t('owners.expenses.figures')"
      data-testid="owner-expense-kpis"
    >
      <StatCard
        v-for="kpi in kpis"
        :key="kpi.id"
        :label="t(`owners.expenses.${kpi.id}`)"
        :value="kpi.value"
        :icon="kpi.icon"
        :data-testid="`owner-expense-kpi-${kpi.id}`"
      />
    </section>
    <p v-if="figuresErrorKey" class="text-xs text-destructive" role="alert">
      {{ t(figuresErrorKey) }}
    </p>
    <p v-else class="-mt-2 text-xs text-muted-foreground" data-testid="owner-expense-kpi-scope">
      {{ t('owners.expenses.figuresScope') }}
    </p>

    <div class="flex flex-wrap items-center gap-2">
      <FilterPill
        :model-value="filters.category ?? null"
        :label="t('owners.expenses.filters.category')"
        :options="categoryOptions"
        data-testid="owner-expense-filter-category"
        @update:model-value="emit('update:filter', 'category', $event)"
      />
      <FilterPill
        :model-value="filters.bearerType ?? null"
        :label="t('owners.expenses.filters.bearer')"
        :options="bearerOptions"
        data-testid="owner-expense-filter-bearer"
        @update:model-value="emit('update:filter', 'bearer', $event)"
      />
      <FilterPill
        :model-value="filters.status ?? null"
        :label="t('owners.expenses.filters.status')"
        :options="statusOptions"
        data-testid="owner-expense-filter-status"
        @update:model-value="emit('update:filter', 'status', $event)"
      />
      <label class="sr-only" for="owner-expense-from">{{
        t('owners.expenses.filters.fromLabel')
      }}</label>
      <Input
        id="owner-expense-from"
        type="date"
        class="h-8 w-auto rounded-full px-3 text-[0.8125rem] md:text-[0.8125rem]"
        :model-value="filters.incurredFrom ?? ''"
        :max="filters.incurredTo"
        data-testid="owner-expense-from"
        @change="onDate('from', $event)"
      />
      <label class="sr-only" for="owner-expense-to">{{
        t('owners.expenses.filters.toLabel')
      }}</label>
      <Input
        id="owner-expense-to"
        type="date"
        class="h-8 w-auto rounded-full px-3 text-[0.8125rem] md:text-[0.8125rem]"
        :model-value="filters.incurredTo ?? ''"
        :min="filters.incurredFrom"
        data-testid="owner-expense-to"
        @change="onDate('to', $event)"
      />
      <ToolbarButton v-if="canRecord" variant="default" class="sm:ml-auto" as-child>
        <RouterLink
          :to="{ name: 'agency.expenses.new', query: { owner: ownerId } }"
          data-testid="owner-expense-record"
        >
          <Plus aria-hidden="true" />{{ t('owners.expenses.record') }}
        </RouterLink>
      </ToolbarButton>
    </div>

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-expenses-error">
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button variant="outline" size="sm" @click="emit('retry')">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <template v-else>
      <div v-if="loading && !page" class="grid gap-2" data-testid="owner-expenses-loading">
        <Skeleton v-for="n in 6" :key="n" class="h-12 rounded-lg" />
      </div>

      <p
        v-else-if="!page || page.items.length === 0"
        class="rounded-xl border p-6 text-center text-sm text-muted-foreground"
        data-testid="owner-expenses-empty"
      >
        {{ hasFilters ? t('owners.expenses.emptyFiltered') : t('owners.expenses.empty') }}
      </p>

      <template v-else>
        <div class="overflow-x-auto rounded-xl border" data-testid="owner-expenses-table">
          <Table class="text-table!">
            <TableHeader class="bg-muted/50">
              <TableRow class="hover:bg-transparent">
                <TableHead class="min-w-56 pl-4 text-muted-foreground">
                  {{ t('owners.expenses.columns.description') }}
                </TableHead>
                <TableHead class="text-muted-foreground">
                  {{ t('owners.expenses.columns.category') }}
                </TableHead>
                <TableHead class="hidden text-muted-foreground md:table-cell">
                  {{ t('owners.expenses.columns.bearer') }}
                </TableHead>
                <TableHead class="text-right text-muted-foreground">
                  {{ t('owners.expenses.columns.amount') }}
                </TableHead>
                <TableHead class="text-muted-foreground">
                  {{ t('owners.expenses.columns.date') }}
                </TableHead>
                <TableHead class="text-muted-foreground">
                  {{ t('owners.expenses.columns.status') }}
                </TableHead>
                <TableHead class="w-28 pr-4 text-right text-muted-foreground">
                  {{ t('owners.expenses.columns.action') }}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="expense in page.items"
                :key="expense.id"
                data-testid="owner-expense-row"
              >
                <TableCell class="pl-4 whitespace-normal">
                  <div class="grid gap-0.5">
                    <span class="font-medium wrap-break-word">{{ expense.description }}</span>
                    <span class="text-xs text-muted-foreground">{{ subtitle(expense) }}</span>
                  </div>
                </TableCell>
                <TableCell class="font-medium text-primary-accent">
                  {{ label('categories', expense.category) }}
                </TableCell>
                <TableCell class="hidden md:table-cell">
                  {{ label('bearers', expense.bearer_type) }}
                </TableCell>
                <TableCell class="text-right font-medium tabular-nums">
                  {{
                    formatMoney(
                      {
                        amount: expense.total_amount.amount,
                        currency: expense.total_amount.currency,
                      },
                      locale,
                    )
                  }}
                </TableCell>
                <TableCell class="whitespace-nowrap">
                  {{ formatDate(expense.incurred_date, locale) || '—' }}
                </TableCell>
                <TableCell>
                  <Badge :variant="expenseStatusVariant(expense.status)">
                    {{ label('statuses', expense.status) }}
                  </Badge>
                </TableCell>
                <TableCell class="pr-4">
                  <div class="flex justify-end gap-1.5">
                    <Button
                      variant="outline"
                      size="icon-sm"
                      as-child
                      :aria-label="t('owners.expenses.view', { name: expense.description })"
                    >
                      <RouterLink
                        :to="{
                          name: 'agency.owners.expense',
                          params: { id: ownerId, expenseId: expense.id },
                        }"
                        data-testid="owner-expense-view"
                      >
                        <Eye />
                      </RouterLink>
                    </Button>
                    <Button
                      v-if="canEdit && expense.status === 'draft'"
                      variant="outline"
                      size="icon-sm"
                      :aria-label="t('owners.expenses.edit', { name: expense.description })"
                      data-testid="owner-expense-edit"
                      @click="emit('edit', expense)"
                    >
                      <Pencil />
                    </Button>
                    <Button
                      v-if="canDelete && expense.status === 'draft'"
                      variant="outline-destructive"
                      size="icon-sm"
                      :aria-label="t('owners.expenses.delete', { name: expense.description })"
                      data-testid="owner-expense-delete"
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
        <ListPagination
          :page="page.page"
          :page-size="page.pageSize"
          :total="page.total"
          :total-pages="page.totalPages"
          @update:page="emit('update:page', $event)"
        />
      </template>
    </template>
  </div>
</template>
