<script setup lang="ts">
import { ChevronRight, HandCoins } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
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
import { formatDate, formatMoney } from '@/lib/format'
import {
  PRIORITY_DOT,
  agingVariant,
  nextActionOf,
  priorityOf,
  propertyLabel,
  renterName,
} from '../display'
import type { ArrearsCase } from '../types'

/**
 * The renters in arrears, most overdue first (old app: the case table). A
 * row opens the renter's case; an open promise shows under the name.
 */
defineProps<{ rows: ArrearsCase[]; loading?: boolean; selected?: string | null }>()
const emit = defineEmits<{ open: [row: ArrearsCase] }>()

const { t, locale } = useI18n()

const money = (amount: number, currency: string) => formatMoney({ amount, currency }, locale.value)
</script>

<template>
  <Table data-testid="arrears-table">
    <TableHeader>
      <TableRow class="hover:bg-transparent">
        <TableHead class="w-10 pl-4">
          <span class="sr-only">{{ t('arrears.table.priority') }}</span>
        </TableHead>
        <TableHead>{{ t('arrears.table.renter') }}</TableHead>
        <TableHead class="text-right">{{ t('arrears.table.owed') }}</TableHead>
        <TableHead>{{ t('arrears.table.late') }}</TableHead>
        <TableHead>{{ t('arrears.table.nextAction') }}</TableHead>
        <TableHead class="w-12 pr-4">
          <span class="sr-only">{{ t('arrears.table.open') }}</span>
        </TableHead>
      </TableRow>
    </TableHeader>
    <TableBody>
      <template v-if="loading">
        <TableRow v-for="n in 6" :key="`skeleton-${n}`">
          <TableCell class="pl-4"><Skeleton class="size-2.5 rounded-full" /></TableCell>
          <TableCell><Skeleton class="h-4 w-44" /></TableCell>
          <TableCell><Skeleton class="ml-auto h-4 w-24" /></TableCell>
          <TableCell><Skeleton class="h-5 w-20 rounded-full" /></TableCell>
          <TableCell><Skeleton class="h-4 w-24" /></TableCell>
          <TableCell class="pr-4" />
        </TableRow>
      </template>
      <TableRow
        v-for="row in loading ? [] : rows"
        :key="row.renter_id"
        class="cursor-pointer"
        :class="selected === row.renter_id && 'bg-muted/50'"
        :data-testid="`arrears-row-${row.renter_id}`"
        @click="emit('open', row)"
      >
        <TableCell class="pl-4 align-top">
          <span
            class="mt-1.5 inline-block size-2.5 rounded-full"
            :class="PRIORITY_DOT[priorityOf(row.days_overdue)]"
            role="img"
            :aria-label="t(`arrears.priority.${priorityOf(row.days_overdue)}`)"
            :data-testid="`arrears-priority-${row.renter_id}`"
          />
        </TableCell>
        <TableCell class="align-top">
          <div class="font-medium" :data-testid="`arrears-renter-${row.renter_id}`">
            {{ renterName(t, row) }}
          </div>
          <div v-if="row.property_title" class="text-xs text-muted-foreground">
            {{ propertyLabel(row) }}
          </div>
          <div
            v-if="row.active_promise"
            class="mt-0.5 flex items-center gap-1 text-xs font-medium"
            :class="
              row.active_promise.status === 'partially_kept' ? 'text-warning' : 'text-success'
            "
            :data-testid="`arrears-promise-${row.renter_id}`"
          >
            <HandCoins class="size-3" aria-hidden="true" />
            {{
              t('arrears.promise.indicator', {
                amount: money(row.active_promise.promised_amount, row.active_promise.currency),
                date: formatDate(row.active_promise.promised_date, locale),
              })
            }}
          </div>
        </TableCell>
        <TableCell class="text-right align-top whitespace-nowrap">
          <div class="font-medium tabular-nums" :data-testid="`arrears-owed-${row.renter_id}`">
            {{ money(row.outstanding_amount, row.currency) }}
          </div>
          <div class="text-xs text-muted-foreground">
            {{ t('arrears.table.invoices', row.overdue_invoice_count) }}
          </div>
        </TableCell>
        <TableCell class="align-top">
          <Badge
            :variant="agingVariant(row.days_overdue)"
            :data-testid="`arrears-late-${row.renter_id}`"
          >
            {{ t('arrears.daysLate', row.days_overdue) }}
          </Badge>
        </TableCell>
        <TableCell
          class="align-top text-sm text-muted-foreground"
          :data-testid="`arrears-next-${row.renter_id}`"
        >
          {{ t(`arrears.nextAction.${nextActionOf(row.days_overdue)}`) }}
        </TableCell>
        <TableCell class="pr-4 text-right align-top">
          <Button
            variant="ghost"
            size="icon-sm"
            :aria-label="t('arrears.table.openCase', { name: renterName(t, row) })"
            :data-testid="`arrears-open-${row.renter_id}`"
            @click.stop="emit('open', row)"
          >
            <ChevronRight />
          </Button>
        </TableCell>
      </TableRow>
    </TableBody>
  </Table>
</template>
