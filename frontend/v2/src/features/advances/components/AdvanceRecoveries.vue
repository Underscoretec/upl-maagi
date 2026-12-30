<script setup lang="ts">
import { computed } from 'vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  isAdvancePaidOut,
  listAdvanceRecoupments,
  ownerKeys,
  type ApiAdvance,
} from '@/features/owners'
import { formatDateTime, formatMoney } from '@/lib/format'

/** What rent has paid back on one advance. Not asked for before it is paid out. */
const props = defineProps<{ advance: ApiAdvance }>()

const { t, locale } = useI18n()

const paidOut = computed(() => isAdvancePaidOut(props.advance.status))
const { data, isPending, isError, refetch } = useQuery({
  queryKey: computed(() => ownerKeys.advanceRecoupments(props.advance.owner_id, props.advance.id)),
  queryFn: ({ signal }) => listAdvanceRecoupments(props.advance.owner_id, props.advance.id, signal),
  enabled: paidOut,
})
const rows = computed(() => data.value ?? [])
const showRemaining = computed(() => rows.value.some((r) => r.remaining_after))
const money = (m?: { amount: number; currency: string }) =>
  m ? formatMoney({ amount: m.amount, currency: m.currency }, locale.value) : '—'
</script>

<template>
  <Skeleton v-if="paidOut && isPending" class="h-10" />
  <p
    v-else-if="isError"
    class="flex flex-wrap items-center justify-between gap-2 text-sm text-destructive"
    role="alert"
    data-testid="advance-recoveries-error"
  >
    {{ t('advances.sheet.recoveriesError') }}
    <Button variant="outline" size="sm" @click="refetch()">{{ t('common.retry') }}</Button>
  </p>
  <p v-else-if="rows.length === 0" class="text-sm" data-testid="advance-recoveries-empty">
    {{ t('advances.sheet.noRecoveries') }}
  </p>
  <div v-else class="overflow-hidden rounded-lg border">
    <Table class="text-table!" data-testid="advance-recoveries">
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead class="pl-3">{{ t('advances.sheet.date') }}</TableHead>
          <TableHead class="text-right">{{ t('advances.sheet.recovered') }}</TableHead>
          <TableHead v-if="showRemaining" class="pr-3 text-right whitespace-normal">
            {{ t('advances.sheet.remaining') }}
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="row in rows" :key="row.id">
          <TableCell class="pl-3">{{ formatDateTime(row.recouped_at, locale) || '—' }}</TableCell>
          <TableCell class="text-right tabular-nums">{{ money(row.amount) }}</TableCell>
          <TableCell v-if="showRemaining" class="pr-3 text-right tabular-nums">
            {{ money(row.remaining_after) }}
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
