<script setup lang="ts">
import { CircleAlert, Eye, Layers, TriangleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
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
import { listBatches, payoutKeys } from '../api'
import { batchVariant } from '../display'
import type { ApiBatch } from '../types'

/**
 * Batches (old app: PaymentCenterBatchesTab): the batches prepared from the
 * Funds tab, newest first, with what comes from the owners' funds, what the
 * agency advances, and where each batch stands. A row opens the batch.
 */
const emit = defineEmits<{ view: [batch: ApiBatch] }>()

const { t, te, locale } = useI18n()

const list = useQuery({
  queryKey: payoutKeys.batches(),
  queryFn: ({ signal }) => listBatches(signal),
})

const money = (amount: number, currency: string) => formatMoney({ amount, currency }, locale.value)
const status = (b: ApiBatch) =>
  te(`payouts.batches.status.${b.status}`) ? t(`payouts.batches.status.${b.status}`) : b.status

/** A click on a row opens the batch (clicks on its button excepted). */
function openRow(event: MouseEvent, batch: ApiBatch) {
  if ((event.target as Element).closest('a, button')) return
  if (window.getSelection()?.toString()) return
  emit('view', batch)
}
</script>

<template>
  <Card class="gap-0 overflow-hidden py-0" data-testid="batches-panel">
    <div
      v-if="list.data.value?.length"
      class="flex items-center justify-end border-b px-4 py-3 text-sm text-muted-foreground tabular-nums"
      data-testid="batches-count"
    >
      {{
        t(
          'payouts.batches.count',
          { count: formatNumber(list.data.value.length, locale) },
          list.data.value.length,
        )
      }}
    </div>

    <Alert
      v-if="list.isError.value"
      variant="destructive"
      role="alert"
      class="m-3 w-auto"
      data-testid="batches-error"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t('payouts.batches.loadFailed') }}
        <Button variant="outline" size="sm" data-testid="batches-retry" @click="list.refetch()">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <Empty
      v-else-if="list.isSuccess.value && list.data.value?.length === 0"
      class="py-14"
      data-testid="batches-empty"
    >
      <EmptyHeader>
        <EmptyMedia class="size-12 rounded-full bg-muted text-muted-foreground">
          <Layers class="size-6" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{ t('payouts.batches.empty.title') }}</EmptyTitle>
        <EmptyDescription>{{ t('payouts.batches.empty.hint') }}</EmptyDescription>
      </EmptyHeader>
    </Empty>

    <Table v-else :aria-label="t('payouts.batches.label')" data-testid="batches-table">
      <TableHeader class="bg-muted/50">
        <TableRow class="hover:bg-transparent">
          <TableHead scope="col" class="pl-4 text-muted-foreground">
            {{ t('payouts.batches.table.batch') }}
          </TableHead>
          <TableHead scope="col" class="hidden text-right text-muted-foreground sm:table-cell">
            {{ t('payouts.batches.table.owners') }}
          </TableHead>
          <TableHead scope="col" class="hidden text-right text-muted-foreground md:table-cell">
            {{ t('payouts.batches.table.fromFunds') }}
          </TableHead>
          <TableHead scope="col" class="hidden text-right text-muted-foreground lg:table-cell">
            {{ t('payouts.batches.table.advances') }}
          </TableHead>
          <TableHead scope="col" class="text-right text-muted-foreground">
            {{ t('payouts.batches.table.total') }}
          </TableHead>
          <TableHead scope="col" class="text-muted-foreground">
            {{ t('payouts.batches.table.status') }}
          </TableHead>
          <TableHead scope="col" class="pr-4 text-right text-muted-foreground">
            <span class="sr-only">{{ t('payouts.batches.table.actions') }}</span>
          </TableHead>
        </TableRow>
      </TableHeader>

      <TableBody v-if="list.isPending.value">
        <TableRow v-for="n in 5" :key="n" data-testid="batches-row-skeleton">
          <TableCell class="pl-4">
            <div class="grid gap-1.5">
              <Skeleton class="h-4 w-32" /><Skeleton class="h-3 w-40" />
            </div>
          </TableCell>
          <TableCell class="hidden sm:table-cell"><Skeleton class="ml-auto h-4 w-8" /></TableCell>
          <TableCell class="hidden md:table-cell"><Skeleton class="ml-auto h-4 w-24" /></TableCell>
          <TableCell class="hidden lg:table-cell"><Skeleton class="ml-auto h-4 w-20" /></TableCell>
          <TableCell><Skeleton class="ml-auto h-4 w-24" /></TableCell>
          <TableCell><Skeleton class="h-5 w-24" /></TableCell>
          <TableCell class="pr-4"><Skeleton class="ml-auto size-8" /></TableCell>
        </TableRow>
      </TableBody>

      <TableBody v-else>
        <TableRow
          v-for="b in list.data.value"
          :key="b.id"
          class="cursor-pointer"
          :data-testid="`batches-row-${b.id}`"
          @click="openRow($event, b)"
        >
          <TableCell class="pl-4">
            <div class="grid min-w-40">
              <span class="font-mono font-medium">{{ b.reference }}</span>
              <span class="text-xs text-muted-foreground">
                {{ formatDate(b.created_at, locale) }}
                <template v-if="b.created_by_name">
                  · {{ t('payouts.batches.table.by', { name: b.created_by_name }) }}
                </template>
              </span>
            </div>
          </TableCell>
          <TableCell class="hidden text-right tabular-nums sm:table-cell">
            {{ formatNumber(b.rows_total, locale) }}
          </TableCell>
          <TableCell class="hidden text-right whitespace-nowrap tabular-nums md:table-cell">
            {{ money(b.from_funds_total, b.currency) }}
          </TableCell>
          <TableCell
            class="hidden text-right whitespace-nowrap tabular-nums lg:table-cell"
            :class="b.advance_total > 0 ? 'text-warning' : 'text-muted-foreground'"
          >
            {{ b.advance_total > 0 ? money(b.advance_total, b.currency) : '—' }}
          </TableCell>
          <TableCell
            class="text-right font-medium whitespace-nowrap tabular-nums"
            :data-testid="`batches-total-${b.id}`"
          >
            {{ money(b.total, b.currency) }}
          </TableCell>
          <TableCell>
            <div class="flex flex-wrap items-center gap-1.5">
              <Badge :variant="batchVariant(b.status)" :data-testid="`batches-status-${b.id}`">
                {{ status(b) }}
              </Badge>
              <span
                v-if="b.has_issues"
                class="inline-flex items-center gap-1 text-xs text-destructive"
                :data-testid="`batches-issues-${b.id}`"
              >
                <TriangleAlert class="size-3.5" aria-hidden="true" />
                {{ t('payouts.batches.issues') }}
              </span>
            </div>
          </TableCell>
          <TableCell class="pr-4 text-right">
            <Button
              variant="ghost"
              size="icon-sm"
              :aria-label="t('payouts.batches.table.open', { reference: b.reference })"
              :data-testid="`batches-view-${b.id}`"
              @click="emit('view', b)"
            >
              <Eye />
            </Button>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </Card>
</template>
