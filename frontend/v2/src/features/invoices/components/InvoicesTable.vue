<script setup lang="ts">
import { ChevronRight } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'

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
import { clientName, invoiceStatusLabel, invoiceStatusVariant } from '../display'
import type { Invoice } from '../types'

/**
 * The invoices, as the old register: number, renter, issued, due, total and
 * status. A row opens the invoice (the list keeps its filters in the URL, so
 * Back returns to the same place).
 */
defineProps<{ rows: Invoice[]; loading?: boolean }>()

const { t, te, locale } = useI18n()
const router = useRouter()

const to = (row: Invoice) => ({ name: 'agency.invoices.view', params: { id: row.id } })
</script>

<template>
  <Table data-testid="invoices-table">
    <TableHeader>
      <TableRow class="hover:bg-transparent">
        <TableHead class="pl-4">{{ t('invoices.table.number') }}</TableHead>
        <TableHead>{{ t('invoices.table.client') }}</TableHead>
        <TableHead>{{ t('invoices.table.issued') }}</TableHead>
        <TableHead>{{ t('invoices.table.due') }}</TableHead>
        <TableHead class="text-right">{{ t('invoices.table.total') }}</TableHead>
        <TableHead>{{ t('invoices.table.status') }}</TableHead>
        <TableHead class="w-12 pr-4">
          <span class="sr-only">{{ t('invoices.table.open') }}</span>
        </TableHead>
      </TableRow>
    </TableHeader>
    <TableBody>
      <template v-if="loading">
        <TableRow v-for="n in 6" :key="`skeleton-${n}`">
          <TableCell class="pl-4"><Skeleton class="h-4 w-32" /></TableCell>
          <TableCell><Skeleton class="h-4 w-44" /></TableCell>
          <TableCell><Skeleton class="h-4 w-24" /></TableCell>
          <TableCell><Skeleton class="h-4 w-24" /></TableCell>
          <TableCell><Skeleton class="ml-auto h-4 w-24" /></TableCell>
          <TableCell><Skeleton class="h-5 w-16 rounded-full" /></TableCell>
          <TableCell class="pr-4" />
        </TableRow>
      </template>
      <TableRow
        v-for="row in loading ? [] : rows"
        :key="row.id"
        class="cursor-pointer"
        :data-testid="`invoices-row-${row.id}`"
        @click="router.push(to(row))"
      >
        <TableCell class="pl-4 font-medium whitespace-nowrap">{{ row.invoice_number }}</TableCell>
        <TableCell class="max-w-72">
          <div class="truncate" :data-testid="`invoices-client-${row.id}`">
            {{ clientName(t, row) }}
          </div>
          <div v-if="row.client_email" class="truncate text-xs text-muted-foreground">
            {{ row.client_email }}
          </div>
        </TableCell>
        <TableCell class="whitespace-nowrap text-muted-foreground">
          {{ formatDate(row.issue_date, locale) }}
        </TableCell>
        <TableCell class="whitespace-nowrap text-muted-foreground">
          {{ formatDate(row.due_date, locale) }}
        </TableCell>
        <TableCell
          class="text-right font-medium whitespace-nowrap tabular-nums"
          :data-testid="`invoices-total-${row.id}`"
        >
          {{ formatMoney({ amount: row.total_amount, currency: row.currency }, locale) }}
        </TableCell>
        <TableCell>
          <Badge
            :variant="invoiceStatusVariant(row.status)"
            :data-testid="`invoices-status-${row.id}`"
          >
            {{ invoiceStatusLabel(t, te, row.status) }}
          </Badge>
        </TableCell>
        <TableCell class="pr-4 text-right" @click.stop>
          <Button
            as-child
            variant="ghost"
            size="icon-sm"
            :aria-label="t('invoices.table.openInvoice', { number: row.invoice_number })"
          >
            <RouterLink :to="to(row)" :data-testid="`invoices-open-${row.id}`">
              <ChevronRight />
            </RouterLink>
          </Button>
        </TableCell>
      </TableRow>
    </TableBody>
  </Table>
</template>
