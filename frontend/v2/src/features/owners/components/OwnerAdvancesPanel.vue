<script setup lang="ts">
import ToolbarButton from '@/components/ToolbarButton.vue'
import { computed } from 'vue'
import { Eye, Plus } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import FilterPill from '@/components/FilterPill.vue'
import ListPagination from '@/components/ListPagination.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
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
import { formatDateTime, formatMoney, formatMonth } from '@/lib/format'
import { advanceStatusVariant } from '../display'
import { ADVANCE_STATUSES, type ApiAdvance, type OwnerAdvanceFilters } from '../types'
import type { Paginated } from '@/lib/api'

/**
 * The "Advances" tab: the owner's advances (money the agency paid the owner
 * before rent was collected), the status filter (applied by the SERVER) and
 * "Record an advance". There is no search box: the API has no search
 * parameter for advances. What the API cannot do yet is shown but disabled
 * with "Coming soon": the sort arrows (no sort parameter) and the row
 * checkboxes (no bulk action).
 */
defineProps<{
  ownerId: string
  page: Paginated<ApiAdvance> | undefined
  loading: boolean
  errorKey: string | null
  filters: OwnerAdvanceFilters
  hasFilters: boolean
  canRecord: boolean
}>()
const emit = defineEmits<{
  'update:page': [page: number]
  'update:filter': [name: 'status', value: string | null]
  record: []
  retry: []
}>()

const { t, te, locale } = useI18n()

const statusOptions = computed(() =>
  ADVANCE_STATUSES.map((value) => ({ value, label: t(`owners.advances.statuses.${value}`) })),
)
const label = (group: string, value: string) =>
  te(`owners.advances.${group}.${value}`) ? t(`owners.advances.${group}.${value}`) : value
const money = (m: { amount: number; currency: string }) =>
  formatMoney({ amount: m.amount, currency: m.currency }, locale.value)

/** The "Recovery" cell: when rent starts paying it back, or that it already has. */
function recovery(advance: ApiAdvance): string {
  if (advance.status === 'fully_recouped') return t('owners.advances.recovery.done')
  if (advance.status === 'rejected' || advance.status === 'written_off') return '—'
  const month = advance.recovery_start ? formatMonth(advance.recovery_start, locale.value) : ''
  return month
    ? t('owners.advances.recovery.from', { month })
    : t('owners.advances.recovery.nextSettlement')
}
</script>

<template>
  <div class="grid gap-4" data-testid="owner-advances">
    <div class="flex flex-wrap items-center gap-2">
      <FilterPill
        :model-value="filters.status ?? null"
        :label="t('owners.advances.filters.status')"
        :options="statusOptions"
        data-testid="owner-advance-filter-status"
        @update:model-value="emit('update:filter', 'status', $event)"
      />
      <ToolbarButton
        v-if="canRecord"
        variant="default"
        class="sm:ml-auto"
        data-testid="owner-advance-record"
        @click="emit('record')"
      >
        <Plus aria-hidden="true" />{{ t('owners.advances.record') }}
      </ToolbarButton>
    </div>

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-advances-error">
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        <span>{{ t(errorKey) }}</span>
        <Button variant="outline" size="sm" @click="emit('retry')">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <template v-else>
      <div v-if="loading && !page" class="grid gap-2" data-testid="owner-advances-loading">
        <Skeleton v-for="n in 6" :key="n" class="h-12 rounded-lg" />
      </div>

      <p
        v-else-if="!page || page.items.length === 0"
        class="rounded-xl border p-6 text-center text-sm text-muted-foreground"
        data-testid="owner-advances-empty"
      >
        {{ hasFilters ? t('owners.advances.emptyFiltered') : t('owners.advances.empty') }}
      </p>

      <template v-else>
        <div class="overflow-x-auto rounded-xl border" data-testid="owner-advances-table">
          <Table class="text-table!">
            <TableHeader class="bg-muted/50">
              <TableRow class="hover:bg-transparent">
                <TableHead class="w-10 pl-4">
                  <Checkbox
                    disabled
                    :aria-label="t('common.comingSoon')"
                    :title="t('common.comingSoon')"
                  />
                </TableHead>
                <TableHead class="text-muted-foreground">{{
                  t('owners.advances.columns.date')
                }}</TableHead>
                <TableHead class="min-w-56 text-muted-foreground">{{
                  t('owners.advances.columns.reason')
                }}</TableHead>
                <TableHead class="text-right text-muted-foreground">{{
                  t('owners.advances.columns.amount')
                }}</TableHead>
                <TableHead class="text-right text-muted-foreground">{{
                  t('owners.advances.columns.outstanding')
                }}</TableHead>
                <TableHead class="text-muted-foreground">{{
                  t('owners.advances.columns.status')
                }}</TableHead>
                <TableHead class="hidden text-muted-foreground md:table-cell">{{
                  t('owners.advances.columns.source')
                }}</TableHead>
                <TableHead class="text-muted-foreground">{{
                  t('owners.advances.columns.recovery')
                }}</TableHead>
                <TableHead class="w-12 pr-4"
                  ><span class="sr-only">{{
                    t('owners.advances.columns.actions')
                  }}</span></TableHead
                >
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="advance in page.items"
                :key="advance.id"
                data-testid="owner-advance-row"
              >
                <TableCell class="pl-4">
                  <Checkbox
                    disabled
                    :aria-label="t('common.comingSoon')"
                    :title="t('common.comingSoon')"
                  />
                </TableCell>
                <TableCell class="font-medium whitespace-nowrap">
                  {{ formatDateTime(advance.requested_at, locale) || '—' }}
                </TableCell>
                <TableCell class="whitespace-normal">
                  <span class="wrap-break-word">{{ advance.reason }}</span>
                </TableCell>
                <TableCell class="text-right tabular-nums whitespace-nowrap">
                  {{ money(advance.principal_amount) }}
                </TableCell>
                <TableCell class="text-right tabular-nums whitespace-nowrap">
                  {{ money(advance.outstanding_amount) }}
                </TableCell>
                <TableCell>
                  <Badge :variant="advanceStatusVariant(advance.status)">
                    {{ label('statuses', advance.status) }}
                  </Badge>
                </TableCell>
                <TableCell class="hidden md:table-cell">
                  {{ label('sources', advance.funding_source) }}
                </TableCell>
                <TableCell class="whitespace-nowrap">{{ recovery(advance) }}</TableCell>
                <TableCell class="pr-4">
                  <div class="flex justify-end">
                    <Button
                      variant="outline"
                      size="icon-sm"
                      as-child
                      :aria-label="t('owners.advances.view')"
                    >
                      <RouterLink
                        :to="{
                          name: 'agency.owners.advance',
                          params: { id: ownerId, advanceId: advance.id },
                        }"
                        data-testid="owner-advance-view"
                      >
                        <Eye />
                      </RouterLink>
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
