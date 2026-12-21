<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDate, formatMoney } from '@/lib/format'
import OwnerExpenseActions from '../components/OwnerExpenseActions.vue'
import { useOwnerAccess, useOwnerExpenseDetail } from '../composables/useOwnerDetails'
import { expenseStatusVariant } from '../display'
import type { ApiExpense, ExpenseActionInput } from '../types'

/**
 * One expense of an owner (`owners/:id/expenses/:expenseId`), opened from the
 * eye button of the Expenses tab: GET /expenses/{id}. Read-only details, and
 * the state changes the status allows for users with financial:update.
 */
const props = defineProps<{ id: string; expenseId: string }>()

const { t, te, locale } = useI18n()

const access = useOwnerAccess()
const { query, expense, change, errorKey, changeErrorKey } = useOwnerExpenseDetail(
  () => props.id,
  () => props.expenseId,
)

const backTo = computed(() => ({
  name: 'agency.owners.detail',
  params: { id: props.id },
  query: { tab: 'expenses' },
}))

const label = (group: string, value: string) =>
  te(`owners.expenses.${group}.${value}`) ? t(`owners.expenses.${group}.${value}`) : value
const money = (m?: { amount: number; currency: string } | null) =>
  m ? formatMoney({ amount: m.amount, currency: m.currency }, locale.value) : '—'
const day = (value?: string | null) => (value ? formatDate(value, locale.value) || '—' : '—')

interface Field {
  id: string
  label: string
  value: string
  wide?: boolean
}
const fields = computed<Field[]>(() => {
  const e: ApiExpense | null = expense.value
  if (!e) return []
  const rows: (Field | false)[] = [
    {
      id: 'category',
      label: t('owners.expenses.columns.category'),
      value: label('categories', e.category),
    },
    !!e.subcategory && {
      id: 'subcategory',
      label: t('owners.expenses.page.subcategory'),
      value: e.subcategory,
    },
    {
      id: 'bearer',
      label: t('owners.expenses.columns.bearer'),
      value: label('bearers', e.bearer_type),
    },
    { id: 'amount', label: t('owners.expenses.columns.amount'), value: money(e.amount) },
    !!e.tax_amount && {
      id: 'tax',
      label: t('owners.expenses.page.tax'),
      value: money(e.tax_amount),
    },
    { id: 'total', label: t('owners.expenses.page.total'), value: money(e.total_amount) },
    { id: 'incurred', label: t('owners.expenses.columns.date'), value: day(e.incurred_date) },
    { id: 'due', label: t('owners.expenses.detail.due'), value: day(e.due_date) },
    !!e.paid_date && {
      id: 'paid',
      label: t('owners.expenses.detail.paid'),
      value: day(e.paid_date),
    },
    !!e.reference && {
      id: 'reference',
      label: t('owners.expenses.detail.reference'),
      value: e.reference,
    },
    !!e.vendor_name && {
      id: 'vendor',
      label: t('owners.expenses.detail.vendor'),
      value: e.vendor_name,
    },
    {
      id: 'purpose',
      label: t('owners.expenses.page.purpose'),
      value: label('purposes', e.purpose),
    },
    !!e.funded_by && {
      id: 'funding',
      label: t('owners.expenses.page.funding'),
      value: label('funding', e.funded_by),
    },
    !!e.channel && {
      id: 'channel',
      label: t('owners.expenses.page.channel'),
      value: [e.channel, e.channel_detail].filter(Boolean).join(' · '),
    },
    !!e.payment_reference && {
      id: 'paymentRef',
      label: t('owners.expenses.page.paymentReference'),
      value: e.payment_reference,
    },
    !!e.recipient_name && {
      id: 'recipient',
      label: t('owners.expenses.page.recipient'),
      value: e.recipient_name,
    },
    {
      id: 'receipts',
      label: t('owners.expenses.page.receipts'),
      value: String(e.receipts?.length ?? 0),
    },
  ]
  return rows.filter((row): row is Field => row !== false)
})

const history = computed<Field[]>(() => {
  const e = expense.value
  if (!e) return []
  const rows: (Field | false)[] = [
    { id: 'created', label: t('owners.expenses.page.created'), value: day(e.created_at) },
    { id: 'updated', label: t('owners.expenses.page.updated'), value: day(e.updated_at) },
    !!e.approved_at && {
      id: 'approvedAt',
      label: t('owners.expenses.page.approvedAt'),
      value: day(e.approved_at),
    },
    !!e.rejected_at && {
      id: 'rejectedAt',
      label: t('owners.expenses.page.rejectedAt'),
      value: day(e.rejected_at),
    },
    !!e.rejection_note && {
      id: 'rejection',
      label: t('owners.expenses.detail.rejection'),
      value: e.rejection_note,
      wide: true,
    },
  ]
  return rows.filter((row): row is Field => row !== false)
})

async function onChange(input: ExpenseActionInput) {
  try {
    await change.mutateAsync(input)
  } catch {
    // Shown under the actions through changeErrorKey.
  }
}
</script>

<template>
  <div
    class="mx-auto grid w-full min-w-0 max-w-screen-2xl grid-cols-1 gap-4 py-2"
    data-testid="owner-expense-page"
  >
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="backTo" data-testid="owner-expense-back">
        <ArrowLeft />{{ t('owners.expenses.page.back') }}
      </RouterLink>
    </Button>

    <div
      v-if="query.isPending.value && !errorKey"
      class="grid gap-3"
      data-testid="owner-expense-loading"
    >
      <Skeleton class="h-10 w-2/3" />
      <Skeleton class="h-48 rounded-xl" />
    </div>

    <Alert
      v-else-if="errorKey"
      variant="destructive"
      role="alert"
      data-testid="owner-expense-load-error"
    >
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button
          v-if="
            query.isError.value &&
            errorKey !== 'owners.details.errors.expense_not_found' &&
            errorKey !== 'owners.details.errors.forbidden'
          "
          variant="outline"
          size="sm"
          @click="query.refetch()"
        >
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <template v-else-if="expense">
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div class="grid min-w-0 gap-1">
          <h1 class="text-lg font-medium wrap-break-word">{{ expense.description }}</h1>
          <p class="text-sm text-muted-foreground">
            {{ label('categories', expense.category) }}
          </p>
        </div>
        <div class="flex items-center gap-3">
          <span class="text-xl font-medium tabular-nums" data-testid="owner-expense-total">
            {{ money(expense.total_amount) }}
          </span>
          <Badge :variant="expenseStatusVariant(expense.status)" data-testid="owner-expense-status">
            {{ label('statuses', expense.status) }}
          </Badge>
        </div>
      </header>

      <section class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10">
        <h2 class="text-sm font-medium">{{ t('owners.expenses.page.details') }}</h2>
        <dl
          class="grid grid-cols-2 gap-3 text-sm lg:grid-cols-4"
          data-testid="owner-expense-fields"
        >
          <div v-for="field in fields" :key="field.id" class="grid min-w-0 gap-1">
            <dt class="text-xs text-muted-foreground uppercase">{{ field.label }}</dt>
            <dd class="wrap-break-word" :data-testid="`owner-expense-field-${field.id}`">
              {{ field.value }}
            </dd>
          </div>
        </dl>
      </section>

      <section class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10">
        <h2 class="text-sm font-medium">{{ t('owners.expenses.page.history') }}</h2>
        <dl class="grid grid-cols-2 gap-3 text-sm lg:grid-cols-4">
          <div
            v-for="field in history"
            :key="field.id"
            class="grid min-w-0 gap-1"
            :class="field.wide && 'col-span-2 lg:col-span-4'"
          >
            <dt class="text-xs text-muted-foreground uppercase">{{ field.label }}</dt>
            <dd class="wrap-break-word">{{ field.value }}</dd>
          </div>
        </dl>
      </section>

      <section
        v-if="access.canUpdateExpense.value"
        class="grid gap-3 rounded-xl border bg-background p-4 empty:hidden dark:bg-input/10"
      >
        <OwnerExpenseActions
          :expense="expense"
          :pending="change.isPending.value"
          :error-key="changeErrorKey"
          @change="onChange"
        />
      </section>
    </template>
  </div>
</template>
