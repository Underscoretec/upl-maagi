<script setup lang="ts">
import { ShieldCheck, TriangleAlert } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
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
import { formatMoney, formatNumber } from '@/lib/format'
import { actionLabel, exceptionLabel, linkRoute, slaText } from '../display'
import type { ControlCenterException } from '../types'

/**
 * The oldest unresolved items first (payments to match, failed or disputed,
 * payouts blocked), at most ten; `total` is how many there are in all.
 */
defineProps<{ rows: ControlCenterException[]; total: number; loading?: boolean }>()

const { t, te, locale } = useI18n()
</script>

<template>
  <Card class="gap-0 overflow-hidden py-0" data-testid="control-exceptions">
    <div class="flex items-center justify-between gap-3 px-5 pt-5 pb-3">
      <h2 class="text-sm font-semibold">{{ t('controlCenter.exceptions.title') }}</h2>
      <Badge v-if="total > 0" variant="warning" data-testid="control-exceptions-count">
        {{ t('controlCenter.exceptions.count', { count: formatNumber(total, locale) }, total) }}
      </Badge>
    </div>
    <CardContent v-if="loading" class="grid gap-2 px-5 pb-5">
      <Skeleton v-for="i in 3" :key="i" class="h-8" />
    </CardContent>
    <Empty v-else-if="rows.length === 0" class="py-10" data-testid="control-exceptions-empty">
      <EmptyHeader>
        <EmptyMedia class="size-11 rounded-full bg-success/10 text-success">
          <ShieldCheck class="size-5" aria-hidden="true" />
        </EmptyMedia>
        <EmptyTitle class="text-base">{{ t('controlCenter.exceptions.empty') }}</EmptyTitle>
        <EmptyDescription>{{ t('controlCenter.exceptions.emptyHint') }}</EmptyDescription>
      </EmptyHeader>
    </Empty>
    <Table v-else data-testid="control-exceptions-table">
      <TableHeader>
        <TableRow>
          <TableHead class="pl-5">{{ t('controlCenter.exceptions.columns.type') }}</TableHead>
          <TableHead class="text-right">{{
            t('controlCenter.exceptions.columns.amount')
          }}</TableHead>
          <TableHead>{{ t('controlCenter.exceptions.columns.responsible') }}</TableHead>
          <TableHead>{{ t('controlCenter.exceptions.columns.sla') }}</TableHead>
          <TableHead class="pr-5 text-right">
            <span class="sr-only">{{ t('controlCenter.exceptions.columns.action') }}</span>
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow
          v-for="(row, index) in rows"
          :key="`${row.type}-${index}`"
          :data-testid="`control-exception-${index}`"
        >
          <TableCell class="pl-5 font-medium">
            <span class="flex items-center gap-2">
              <TriangleAlert class="size-4 shrink-0 text-warning" aria-hidden="true" />
              {{ exceptionLabel(t, te, row.type, row.description) }}
            </span>
          </TableCell>
          <TableCell class="text-right tabular-nums">
            {{ formatMoney(row.amount, locale) }}
          </TableCell>
          <TableCell class="text-muted-foreground">{{ row.responsible || '—' }}</TableCell>
          <TableCell class="text-muted-foreground">{{ slaText(t, row.sla) }}</TableCell>
          <TableCell class="pr-5 text-right">
            <Button
              v-if="linkRoute(row.link_target)"
              as-child
              variant="outline"
              size="sm"
              shape="pill"
            >
              <RouterLink
                :to="linkRoute(row.link_target)!"
                :data-testid="`control-exception-${index}-action`"
              >
                {{ actionLabel(t, te, row.action) }}
              </RouterLink>
            </Button>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </Card>
</template>
