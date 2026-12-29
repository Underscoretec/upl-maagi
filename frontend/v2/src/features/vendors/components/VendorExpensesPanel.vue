<script setup lang="ts">
import { computed, watch } from 'vue'
import { keepPreviousData, useQuery } from '@tanstack/vue-query'
import { ReceiptText } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'

import ListPagination from '@/components/ListPagination.vue'
import { Badge } from '@/components/ui/badge'
import { Empty, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { useAuthStore } from '@/features/auth/store'
import { expenseStatusVariant } from '@/features/owners/display'
import { formatDate, formatMoney } from '@/lib/format'
import { listVendorExpenses, vendorKeys } from '../api'
import VendorLoadError from './VendorLoadError.vue'

/** The vendor's expenses, a page at a time (`?page=`). */
const props = defineProps<{ vendorId: string }>()

const { t, te, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const page = computed(() => {
  const asked = Math.floor(Number(route.query.page))
  return Number.isSafeInteger(asked) && asked > 1 ? asked : 1
})
const setPage = (next: number) =>
  void router.replace({ query: { ...route.query, page: next > 1 ? String(next) : undefined } })

const list = useQuery({
  queryKey: computed(() => vendorKeys.expenses(props.vendorId, page.value)),
  queryFn: ({ signal }) => listVendorExpenses(props.vendorId, page.value, signal),
  placeholderData: keepPreviousData,
  refetchOnMount: 'always',
})
// A page past the end (an old link): go to the last one.
watch(
  () => list.data.value,
  (data) => {
    if (!list.isPlaceholderData.value && data && data.total > 0 && page.value > data.totalPages) {
      setPage(data.totalPages)
    }
  },
)

const rows = computed(() => list.data.value?.items ?? [])
const label = (group: string, value: string) =>
  te(`owners.expenses.${group}.${value}`) ? t(`owners.expenses.${group}.${value}`) : value
</script>

<template>
  <VendorLoadError
    v-if="list.isError.value"
    :error="list.error.value"
    what="expenses"
    :busy="list.isFetching.value"
    data-testid="vendor-expenses-error"
    @retry="list.refetch()"
  />
  <div v-else-if="list.isPending.value" class="grid gap-2">
    <Skeleton v-for="n in 4" :key="n" class="h-12 rounded-lg" />
  </div>
  <div v-else class="overflow-hidden rounded-xl border bg-card">
    <Empty v-if="!rows.length" class="py-12" data-testid="vendor-expenses-empty">
      <EmptyHeader>
        <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
          <ReceiptText class="size-6" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{ t('vendors.detail.noExpenses') }}</EmptyTitle>
      </EmptyHeader>
    </Empty>
    <template v-else>
      <div :class="list.isPlaceholderData.value && 'opacity-60'">
        <Table class="text-table! table-fixed">
          <TableHeader class="bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="pl-4 text-muted-foreground">
                {{ t('finance.list.columns.description') }}
              </TableHead>
              <TableHead class="hidden w-32 text-muted-foreground @2xl:table-cell">
                {{ t('finance.list.columns.date') }}
              </TableHead>
              <TableHead class="w-32 text-right text-muted-foreground">
                {{ t('finance.list.columns.amount') }}
              </TableHead>
              <TableHead class="w-28 pr-4 text-muted-foreground">
                {{ t('finance.list.columns.status') }}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="expense in rows" :key="expense.id" data-testid="vendor-expense-row">
              <TableCell class="pl-4 whitespace-normal">
                <div class="grid gap-0.5 wrap-anywhere">
                  <RouterLink
                    v-if="auth.can('financial:read')"
                    :to="{ name: 'agency.expenses.view', params: { id: expense.id } }"
                    class="rounded-sm font-medium underline-offset-4 outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50"
                  >
                    {{ expense.description }}
                  </RouterLink>
                  <span v-else class="font-medium">{{ expense.description }}</span>
                  <span class="text-xs text-muted-foreground">
                    {{ label('categories', expense.category) }}
                    <span class="@2xl:hidden">
                      · {{ formatDate(expense.incurred_date, locale) }}
                    </span>
                  </span>
                </div>
              </TableCell>
              <TableCell class="hidden whitespace-nowrap @2xl:table-cell">
                {{ formatDate(expense.incurred_date, locale) || '—' }}
              </TableCell>
              <TableCell
                class="text-right font-medium whitespace-normal wrap-anywhere tabular-nums"
              >
                {{ formatMoney(expense.total_amount, locale) }}
              </TableCell>
              <TableCell class="pr-4">
                <Badge :variant="expenseStatusVariant(expense.status)">
                  {{ label('statuses', expense.status) }}
                </Badge>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
      <div class="border-t px-4 py-3">
        <ListPagination
          :page="Math.min(page, list.data.value!.totalPages)"
          :page-size="list.data.value!.pageSize"
          :total="list.data.value!.total"
          :total-pages="list.data.value!.totalPages"
          @update:page="setPage"
        />
      </div>
    </template>
  </div>
</template>
