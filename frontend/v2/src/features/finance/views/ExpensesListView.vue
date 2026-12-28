<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert, ClipboardList, Clock, FilePen, Plus, ReceiptText, Wallet } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import ListPagination from '@/components/ListPagination.vue'
import StatCard from '@/components/StatCard.vue'
import ToolbarButton from '@/components/ToolbarButton.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuthStore } from '@/features/auth/store'
import { formatMoney, formatNumber } from '@/lib/format'
import { EXPENSE_PAGE_SIZES } from '../api'
import ExpenseFilters from '../components/ExpenseFilters.vue'
import ExpenseTable from '../components/ExpenseTable.vue'
import { useExpenseDelete } from '../composables/useExpenseDelete'
import { useExpenseList } from '../composables/useExpenseList'
import { useExpenseSelection } from '../composables/useExpenseSelection'
import { expenseListErrorKey } from '../errors'

/**
 * Finance → Expenses: every expense of the agency (GET /expenses, financial:read),
 * whoever bears it, with four figures above (GET /expenses/statistics). The
 * filters and the page are kept in the URL.
 */
const { t, locale } = useI18n()
const auth = useAuthStore()
const {
  filters,
  narrowed,
  badRange,
  list,
  figures,
  setFilter,
  setPage,
  setPageSize,
  showStatus,
  clearPeriod,
  clearFilters,
} = useExpenseList()

const remove = useExpenseDelete()

const rows = computed(() => list.data.value?.items ?? [])

const selection = useExpenseSelection(rows, () => JSON.stringify(filters.value))

const cards = computed(() => {
  // A failed reload shows no figure rather than an old one.
  const f = figures.isError.value ? undefined : figures.data.value
  const count = (value: number | undefined) =>
    value === undefined ? '—' : formatNumber(value, locale.value)
  return [
    { id: 'total', icon: ClipboardList, value: count(f?.total), status: undefined },
    { id: 'pending', icon: Clock, value: count(f?.pendingApproval), status: 'pending_approval' },
    {
      id: 'pendingAmount',
      icon: Wallet,
      value: f?.pendingAmount ? formatMoney(f.pendingAmount, locale.value) : '—',
      status: 'pending_approval',
    },
    { id: 'drafts', icon: FilePen, value: count(f?.drafts), status: 'draft' },
  ] as const
})
</script>

<template>
  <div class="grid grid-cols-1 gap-5 py-2" data-testid="expenses-view">
    <header class="flex flex-wrap items-center justify-between gap-3">
      <div class="grid gap-1">
        <h1 class="text-xl font-semibold tracking-tight">{{ t('finance.list.title') }}</h1>
        <p class="text-table text-muted-foreground">{{ t('finance.list.subtitle') }}</p>
      </div>
      <ToolbarButton v-if="auth.can('financial:create')" variant="default" as-child>
        <RouterLink :to="{ name: 'agency.expenses.new' }" data-testid="expenses-record">
          <Plus aria-hidden="true" />{{ t('finance.list.record') }}
        </RouterLink>
      </ToolbarButton>
    </header>

    <section
      class="grid grid-cols-2 gap-3 lg:grid-cols-4"
      :aria-label="t('finance.list.figures.label')"
    >
      <StatCard
        v-for="card in cards"
        :key="card.id"
        :label="t(`finance.list.figures.${card.id}`)"
        :value="card.value"
        :icon="card.icon"
        :loading="figures.isPending.value"
        :action-text="t('finance.list.figures.viewDetails')"
        :link-label="
          t('finance.list.figures.viewDetailsOf', { label: t(`finance.list.figures.${card.id}`) })
        "
        :action-testid="`expenses-figure-view-${card.id}`"
        @action="showStatus(card.status)"
        :data-testid="`expenses-figure-${card.id}`"
      />
    </section>
    <Alert
      v-if="figures.isError.value"
      variant="destructive"
      role="alert"
      data-testid="expenses-figures-error"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(expenseListErrorKey(figures.error.value)) }}
        <Button variant="outline" size="sm" @click="figures.refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <ExpenseFilters
      :filters="filters"
      :narrowed="narrowed"
      :searching="!!filters.search && list.isFetching.value"
      @change="setFilter"
      @clear="clearFilters"
      @clear-period="clearPeriod"
    />

    <div class="overflow-hidden rounded-xl border bg-card">
      <Alert
        v-if="badRange"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="expenses-bad-range"
      >
        <CircleAlert />
        <AlertDescription>{{ t('finance.list.filters.badRange') }}</AlertDescription>
      </Alert>
      <Alert
        v-else-if="list.isError.value"
        variant="destructive"
        role="alert"
        class="m-3 w-auto"
        data-testid="expenses-error"
      >
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t(expenseListErrorKey(list.error.value)) }}
          <Button variant="outline" size="sm" @click="list.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <div
        v-else-if="list.isPending.value"
        class="grid gap-2 p-3"
        role="status"
        :aria-label="t('finance.list.loading')"
        data-testid="expenses-loading"
      >
        <Skeleton v-for="n in 6" :key="n" class="h-12 rounded-lg" />
      </div>
      <Empty v-else-if="rows.length === 0" class="py-14" data-testid="expenses-empty">
        <EmptyHeader>
          <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
            <ReceiptText class="size-6" aria-hidden="true" />
          </EmptyMedia>
          <EmptyTitle class="text-base">
            {{ t(narrowed ? 'finance.list.empty.filtered' : 'finance.list.empty.title') }}
          </EmptyTitle>
          <EmptyDescription v-if="!narrowed">{{ t('finance.list.empty.hint') }}</EmptyDescription>
        </EmptyHeader>
      </Empty>
      <template v-else>
        <!-- Shown while drafts are ticked. -->
        <div
          v-if="selection.selected.value.length > 0"
          class="flex flex-wrap items-center justify-between gap-3 border-b bg-primary/5 px-4 py-2 text-table"
          data-testid="expenses-selection"
        >
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
            <span class="font-medium" role="status">
              {{ t('finance.list.select.count', selection.selected.value.length) }}
            </span>
            <Button variant="link" size="sm" class="h-auto p-0" @click="selection.clear">
              {{ t('finance.list.select.clear') }}
            </Button>
          </div>
          <Button
            variant="destructive"
            size="sm"
            data-testid="expenses-delete-selected"
            @click="remove.ask(selection.selected.value)"
          >
            {{ t('finance.list.select.delete') }}
          </Button>
        </div>
        <ExpenseTable
          :rows="rows"
          :can-delete="auth.can('financial:delete')"
          :selected="selection.selected.value"
          @remove="remove.ask([$event])"
          @toggle="selection.toggle"
          @toggle-all="selection.toggleAll"
        />
        <div class="border-t px-4 py-3">
          <ListPagination
            :page="Math.min(filters.page, list.data.value?.totalPages ?? 1)"
            :page-size="filters.pageSize"
            :page-sizes="EXPENSE_PAGE_SIZES"
            :total="list.data.value?.total ?? 0"
            :total-pages="list.data.value?.totalPages ?? 1"
            @update:page="setPage"
            @update:page-size="setPageSize"
          />
        </div>
      </template>
    </div>

    <ConfirmActionDialog
      :open="remove.targets.value.length > 0"
      :title="t('finance.list.delete.title', remove.targets.value.length)"
      :description="
        remove.targets.value.length === 1
          ? t('finance.list.delete.description', { name: remove.targets.value[0]!.description })
          : t('finance.list.delete.descriptionMany', remove.targets.value.length)
      "
      :confirm-label="t('finance.list.delete.confirm')"
      destructive
      :pending="remove.pending.value"
      @confirm="remove.confirm"
      @cancel="remove.cancel"
    >
      <Alert
        v-if="remove.errorKey.value"
        variant="destructive"
        role="alert"
        data-testid="expense-delete-error"
      >
        <CircleAlert />
        <AlertDescription>
          <p>{{ t('finance.list.delete.failed', remove.failedCount.value) }}</p>
          <p>{{ t(remove.errorKey.value) }}</p>
        </AlertDescription>
      </Alert>
    </ConfirmActionDialog>
  </div>
</template>
