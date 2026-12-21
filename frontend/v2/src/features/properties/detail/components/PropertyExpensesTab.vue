<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Badge, type BadgeVariants } from '@/components/ui/badge'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatDate, formatMoney } from '@/lib/format'
import { listPropertyExpenses, propertyDetailKeys } from '../api'
import TabDataState from './TabDataState.vue'

/** The property's expenses (GET /expenses?property_id=, needs financial:read), newest first as sent. */
const props = defineProps<{ propertyId: string }>()

const { t, te, locale } = useI18n()

const query = useQuery({
  queryKey: computed(() => propertyDetailKeys.expenses(props.propertyId)),
  queryFn: ({ signal }) => listPropertyExpenses(props.propertyId, signal),
})
const expenses = computed(() => query.data.value?.items ?? [])

const STATUS_VARIANT: Record<string, BadgeVariants['variant']> = {
  paid: 'success',
  approved: 'info',
  pending_approval: 'warning',
  rejected: 'destructive',
  draft: 'muted',
  voided: 'muted',
}

const label = (key: string, value: string) =>
  te(`${key}.${value}`) ? t(`${key}.${value}`) : value.replace(/_/g, ' ')
</script>

<template>
  <section
    class="grid gap-4"
    aria-labelledby="property-expenses-title"
    data-testid="property-expenses-tab"
  >
    <h2 id="property-expenses-title" class="text-base font-semibold">
      {{ t('properties.detail.expenses.title') }}
    </h2>
    <div v-if="expenses.length > 0" class="overflow-x-auto rounded-xl border dark:border-input">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{{ t('properties.detail.expenses.date') }}</TableHead>
            <TableHead>{{ t('properties.detail.expenses.description') }}</TableHead>
            <TableHead>{{ t('properties.detail.expenses.vendor') }}</TableHead>
            <TableHead class="text-right">{{ t('properties.detail.expenses.amount') }}</TableHead>
            <TableHead>{{ t('properties.detail.expenses.status') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="expense in expenses" :key="expense.id" data-testid="expense-row">
            <TableCell class="whitespace-nowrap">{{
              formatDate(expense.incurred_date, locale)
            }}</TableCell>
            <TableCell>
              <span class="block font-medium">{{ expense.description || '—' }}</span>
              <span class="block text-xs text-muted-foreground capitalize">
                {{ label('properties.detail.expenses.categories', expense.category) }}
              </span>
            </TableCell>
            <TableCell>{{ expense.vendor_name || '—' }}</TableCell>
            <TableCell class="text-right tabular-nums">
              {{ formatMoney(expense.total_amount, locale) }}
            </TableCell>
            <TableCell>
              <Badge :variant="STATUS_VARIANT[expense.status] ?? 'muted'">
                {{ label('properties.detail.expenses.statuses', expense.status) }}
              </Badge>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>
    <TabDataState
      v-else
      :state="query.isError.value ? 'error' : query.isPending.value ? 'pending' : 'empty'"
      empty-key="properties.detail.expenses.empty"
      error-key="properties.detail.expenses.error"
      :retrying="query.isFetching.value"
      @retry="query.refetch()"
    />
  </section>
</template>
