<script setup lang="ts">
import { ArrowUpRight, FileSignature, UserRound } from '@lucide/vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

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
import { titledName } from '@/features/payouts/display'
import { formatDate, formatMoney } from '@/lib/format'
import { balanceTone, renterStatusVariant, statusLabel } from '../display'
import type { RenterAccount } from '../types'

/** Renter accounts: what each renter owes; a row opens its ledger. */
defineProps<{ rows: RenterAccount[]; loading?: boolean }>()

const { t, te, locale } = useI18n()
const router = useRouter()
const name = (row: RenterAccount) =>
  titledName(t, row.renter_name, row.renter_salutation) || t('ledger.unnamed')
const open = (row: RenterAccount) =>
  router.push({ name: 'agency.ledger.account', params: { type: 'renter', id: row.id } })
</script>

<template>
  <Table data-testid="ledger-renters-table">
    <TableHeader>
      <TableRow>
        <TableHead class="pl-4">{{ t('ledger.table.renter') }}</TableHead>
        <TableHead>{{ t('ledger.table.status') }}</TableHead>
        <TableHead class="text-right">{{ t('ledger.table.balance') }}</TableHead>
        <TableHead class="text-right">{{ t('ledger.table.deposit') }}</TableHead>
        <TableHead>{{ t('ledger.table.opened') }}</TableHead>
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
      <TableRow
        v-for="row in rows"
        v-else
        :key="row.id"
        class="cursor-pointer"
        :data-testid="`ledger-renter-${row.id}`"
        @click="open(row)"
      >
        <TableCell class="max-w-64 pl-4">
          <p class="truncate font-medium" :title="name(row)">{{ name(row) }}</p>
          <p v-if="row.renter_email" class="truncate text-xs text-muted-foreground">
            {{ row.renter_email }}
          </p>
        </TableCell>
        <TableCell>
          <Badge :variant="renterStatusVariant(row.status)">
            {{ statusLabel(t, te, 'renter', row.status) }}
          </Badge>
        </TableCell>
        <TableCell
          class="text-right tabular-nums"
          :class="balanceTone('renter', row.balance.amount)"
          :data-testid="`ledger-renter-${row.id}-balance`"
        >
          {{ formatMoney(row.balance, locale) }}
        </TableCell>
        <TableCell class="text-right tabular-nums">
          {{ formatMoney(row.security_deposit_held, locale) }}
        </TableCell>
        <TableCell class="text-muted-foreground">{{ formatDate(row.opened_at, locale) }}</TableCell>
        <TableCell class="pr-4 text-right" @click.stop>
          <div class="flex justify-end gap-1">
            <Button v-if="row.lease_id" as-child variant="ghost" size="icon-sm">
              <RouterLink
                :to="{ name: 'agency.leases.view', params: { id: row.lease_id } }"
                :aria-label="t('ledger.actions.openLease', { name: name(row) })"
                :title="t('ledger.actions.openLease', { name: name(row) })"
              >
                <FileSignature />
              </RouterLink>
            </Button>
            <Button v-if="row.renter_id" as-child variant="ghost" size="icon-sm">
              <RouterLink
                :to="{ name: 'agency.renters.detail', params: { id: row.renter_id } }"
                :aria-label="t('ledger.actions.openRenter', { name: name(row) })"
                :title="t('ledger.actions.openRenter', { name: name(row) })"
              >
                <UserRound />
              </RouterLink>
            </Button>
            <Button as-child variant="ghost" size="icon-sm">
              <RouterLink
                :to="{ name: 'agency.ledger.account', params: { type: 'renter', id: row.id } }"
                :aria-label="t('ledger.actions.openLedger', { name: name(row) })"
                :title="t('ledger.actions.openLedger', { name: name(row) })"
                :data-testid="`ledger-renter-${row.id}-open`"
              >
                <ArrowUpRight />
              </RouterLink>
            </Button>
          </div>
        </TableCell>
      </TableRow>
    </TableBody>
  </Table>
</template>
