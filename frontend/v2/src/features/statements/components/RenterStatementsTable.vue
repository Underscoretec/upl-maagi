<script setup lang="ts">
import { FileText } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { RouterLink } from 'vue-router'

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
import { renterBucketOf, renterName } from '../display'
import type { RenterStatementRow } from '../types'

/**
 * Active leases with what their renter owes today. The account statement is
 * cumulative from the start of the lease, so there is no month: "Statement"
 * opens the renter's account statement for that lease (Renters › statement).
 */
defineProps<{ rows: RenterStatementRow[]; loading?: boolean }>()

const { t, te, locale } = useI18n()

const name = (row: RenterStatementRow) => renterName(t, te, row)
const head = 'text-muted-foreground'
</script>

<template>
  <Table :aria-label="t('statements.renters.table.label')" data-testid="renter-statements-table">
    <TableHeader class="bg-muted/50">
      <TableRow class="hover:bg-transparent">
        <TableHead scope="col" class="pl-4" :class="head">
          {{ t('statements.renters.table.renter') }}
        </TableHead>
        <TableHead scope="col" :class="head">{{ t('statements.renters.table.since') }}</TableHead>
        <TableHead scope="col" class="text-right" :class="head">
          {{ t('statements.renters.table.owed') }}
        </TableHead>
        <TableHead scope="col" :class="head">{{ t('statements.renters.table.status') }}</TableHead>
        <TableHead scope="col" class="pr-4 text-right" :class="head">
          {{ t('statements.table.actions') }}
        </TableHead>
      </TableRow>
    </TableHeader>

    <TableBody v-if="loading">
      <TableRow v-for="n in 6" :key="n" data-testid="renter-statements-row-skeleton">
        <TableCell class="pl-4">
          <div class="grid gap-1.5"><Skeleton class="h-4 w-44" /><Skeleton class="h-3 w-24" /></div>
        </TableCell>
        <TableCell><Skeleton class="h-4 w-24" /></TableCell>
        <TableCell><Skeleton class="ml-auto h-4 w-24" /></TableCell>
        <TableCell><Skeleton class="h-5 w-20" /></TableCell>
        <TableCell class="pr-4"><Skeleton class="ml-auto h-8 w-28" /></TableCell>
      </TableRow>
    </TableBody>

    <TableBody v-else>
      <TableRow v-for="row in rows" :key="row.id" :data-testid="`renter-statements-row-${row.id}`">
        <TableCell class="pl-4 align-top whitespace-normal">
          <div class="grid max-w-80 min-w-48">
            <RouterLink
              :to="{ name: 'agency.renters.detail', params: { id: row.party_id } }"
              class="truncate font-medium hover:underline"
              :title="name(row)"
              :data-testid="`renter-statements-name-${row.id}`"
            >
              {{ name(row) }}
            </RouterLink>
            <span v-if="row.party_code" class="font-mono text-xs text-muted-foreground">
              {{ row.party_code }}
            </span>
          </div>
        </TableCell>
        <TableCell class="align-top text-muted-foreground">
          {{ row.period_start ? formatDate(row.period_start, locale) : '—' }}
        </TableCell>
        <TableCell
          class="text-right align-top font-medium tabular-nums"
          :class="row.amount_due > 0 ? 'text-foreground' : 'text-muted-foreground'"
          :data-testid="`renter-statements-owed-${row.id}`"
        >
          {{ formatMoney({ amount: row.amount_due, currency: row.currency }, locale) }}
        </TableCell>
        <TableCell class="align-top">
          <Badge
            :variant="renterBucketOf(row) === 'owes' ? 'warning' : 'success'"
            :data-testid="`renter-statements-status-${row.id}`"
          >
            {{ t(`statements.renters.status.${renterBucketOf(row)}`) }}
          </Badge>
        </TableCell>
        <TableCell class="pr-4 text-right align-top">
          <Button size="sm" shape="pill" variant="outline" class="px-3" as-child>
            <RouterLink
              :to="{
                name: 'agency.renters.statement',
                params: { id: row.party_id },
                query: { lease_id: row.id },
              }"
              :aria-label="t('statements.renters.table.open', { name: name(row) })"
              :data-testid="`renter-statements-open-${row.id}`"
            >
              <FileText />
              {{ t('statements.renters.table.statement') }}
            </RouterLink>
          </Button>
        </TableCell>
      </TableRow>
    </TableBody>
  </Table>
</template>
