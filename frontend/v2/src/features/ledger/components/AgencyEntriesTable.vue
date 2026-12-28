<script setup lang="ts">
import { Search, UserRound } from '@lucide/vue'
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
import { categoryLabel, entryLabel, signedMoney } from '../display'
import type { LedgerEntry } from '../types'

/**
 * The agency's own entries, newest first, with the balance after each. A
 * commission links to the owner account it came from; an entry of a
 * transaction opens its legs.
 */
defineProps<{ rows: LedgerEntry[]; loading?: boolean }>()
const emit = defineEmits<{ legs: [transactionId: string] }>()

const { t, te, locale } = useI18n()
</script>

<template>
  <Table data-testid="ledger-agency-table">
    <TableHeader>
      <TableRow>
        <TableHead class="pl-4">{{ t('ledger.table.date') }}</TableHead>
        <TableHead>{{ t('ledger.table.description') }}</TableHead>
        <TableHead>{{ t('ledger.table.category') }}</TableHead>
        <TableHead class="text-right">{{ t('ledger.table.amount') }}</TableHead>
        <TableHead class="text-right">{{ t('ledger.table.balanceAfter') }}</TableHead>
        <TableHead class="pr-4 text-right">
          <span class="sr-only">{{ t('ledger.table.actions') }}</span>
        </TableHead>
      </TableRow>
    </TableHeader>
    <TableBody>
      <template v-if="loading">
        <TableRow v-for="i in 5" :key="i">
          <TableCell v-for="c in 6" :key="c"><Skeleton class="h-5" /></TableCell>
        </TableRow>
      </template>
      <TableRow v-for="row in rows" v-else :key="row.id" :data-testid="`ledger-entry-${row.id}`">
        <TableCell class="pl-4 whitespace-nowrap text-muted-foreground">
          {{ formatDate(row.occurred_at || row.posted_at || '', locale) }}
        </TableCell>
        <TableCell class="max-w-80">
          <p class="truncate font-medium" :title="row.description">{{ entryLabel(t, te, row) }}</p>
          <p v-if="row.notes" class="truncate text-xs text-muted-foreground">{{ row.notes }}</p>
        </TableCell>
        <TableCell>
          <Badge v-if="row.category" variant="muted">{{
            categoryLabel(t, te, row.category)
          }}</Badge>
        </TableCell>
        <TableCell
          class="text-right tabular-nums"
          :class="row.amount.amount >= 0 ? 'text-success' : 'text-destructive'"
          :data-testid="`ledger-entry-${row.id}-amount`"
        >
          {{ signedMoney(row.amount, locale) }}
        </TableCell>
        <TableCell class="text-right tabular-nums">{{
          formatMoney(row.balance, locale)
        }}</TableCell>
        <TableCell class="pr-4 text-right">
          <div class="flex justify-end gap-1">
            <Button
              v-if="row.counterparty_account_id && row.counterparty_account_type === 'owner'"
              as-child
              variant="ghost"
              size="icon-sm"
            >
              <RouterLink
                :to="{
                  name: 'agency.ledger.account',
                  params: { type: 'owner', id: row.counterparty_account_id },
                }"
                :aria-label="t('ledger.actions.ownerSide')"
                :title="t('ledger.actions.ownerSide')"
                :data-testid="`ledger-entry-${row.id}-owner`"
              >
                <UserRound />
              </RouterLink>
            </Button>
            <Button
              v-if="row.transaction_id"
              variant="ghost"
              size="icon-sm"
              :aria-label="t('ledger.actions.transaction')"
              :title="t('ledger.actions.transaction')"
              :data-testid="`ledger-entry-${row.id}-legs`"
              @click="emit('legs', row.transaction_id)"
            >
              <Search />
            </Button>
          </div>
        </TableCell>
      </TableRow>
    </TableBody>
  </Table>
</template>
