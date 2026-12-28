<script setup lang="ts">
import { ArrowUpRight, FileText, UserRound } from '@lucide/vue'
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
import { formatDate, formatMoney, formatNumber } from '@/lib/format'
import { balanceTone, ownerStatusVariant, statusLabel } from '../display'
import type { OwnerAccount } from '../types'

/** Owner accounts: what the agency holds for each owner; a row opens its ledger. */
defineProps<{ rows: OwnerAccount[]; loading?: boolean; canStatements: boolean }>()

const { t, te, locale } = useI18n()
const router = useRouter()
const name = (row: OwnerAccount) =>
  titledName(t, row.owner_name, row.owner_salutation) || t('ledger.unnamed')
const open = (row: OwnerAccount) =>
  router.push({ name: 'agency.ledger.account', params: { type: 'owner', id: row.id } })
/** Shown only when the owner is not simply active (old app). */
const lifecycle = (row: OwnerAccount) =>
  row.lifecycle && row.lifecycle !== 'active' && te(`ledger.lifecycle.${row.lifecycle}`)
    ? t(`ledger.lifecycle.${row.lifecycle}`)
    : ''
</script>

<template>
  <Table data-testid="ledger-owners-table">
    <TableHeader>
      <TableRow>
        <TableHead class="pl-4">{{ t('ledger.table.owner') }}</TableHead>
        <TableHead>{{ t('ledger.table.status') }}</TableHead>
        <TableHead class="text-right">{{ t('ledger.table.balance') }}</TableHead>
        <TableHead class="text-right">{{ t('ledger.table.commission') }}</TableHead>
        <TableHead>{{ t('ledger.table.lastPayout') }}</TableHead>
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
        :data-testid="`ledger-owner-${row.id}`"
        @click="open(row)"
      >
        <TableCell class="max-w-64 pl-4">
          <p class="flex items-center gap-2">
            <span class="truncate font-medium" :title="name(row)">{{ name(row) }}</span>
            <Badge v-if="lifecycle(row)" variant="muted" class="shrink-0">
              {{ lifecycle(row) }}
            </Badge>
            <Badge
              v-if="row.has_no_managed_properties"
              variant="warning"
              class="shrink-0"
              :data-testid="`ledger-owner-${row.id}-no-property`"
            >
              {{ t('ledger.noManagedProperty') }}
            </Badge>
          </p>
          <p v-if="row.owner_email" class="truncate text-xs text-muted-foreground">
            {{ row.owner_email }}
          </p>
        </TableCell>
        <TableCell>
          <Badge :variant="ownerStatusVariant(row.status)">
            {{ statusLabel(t, te, 'owner', row.status) }}
          </Badge>
        </TableCell>
        <TableCell
          class="text-right tabular-nums"
          :class="balanceTone('owner', row.balance.amount)"
          :data-testid="`ledger-owner-${row.id}-balance`"
        >
          {{ formatMoney(row.balance, locale) }}
        </TableCell>
        <TableCell class="text-right tabular-nums">
          {{ formatNumber(row.commission_rate, locale) }} %
        </TableCell>
        <TableCell class="text-muted-foreground">
          {{ row.last_payout_date ? formatDate(row.last_payout_date, locale) : '—' }}
        </TableCell>
        <TableCell class="pr-4 text-right" @click.stop>
          <div class="flex justify-end gap-1">
            <Button v-if="canStatements" as-child variant="ghost" size="icon-sm">
              <RouterLink
                :to="{ name: 'agency.statements', query: { owner: row.owner_id } }"
                :aria-label="t('ledger.actions.statement', { name: name(row) })"
                :title="t('ledger.actions.statement', { name: name(row) })"
              >
                <FileText />
              </RouterLink>
            </Button>
            <Button v-if="row.owner_id" as-child variant="ghost" size="icon-sm">
              <RouterLink
                :to="{ name: 'agency.owners.detail', params: { id: row.owner_id } }"
                :aria-label="t('ledger.actions.openOwner', { name: name(row) })"
                :title="t('ledger.actions.openOwner', { name: name(row) })"
              >
                <UserRound />
              </RouterLink>
            </Button>
            <Button as-child variant="ghost" size="icon-sm">
              <RouterLink
                :to="{ name: 'agency.ledger.account', params: { type: 'owner', id: row.id } }"
                :aria-label="t('ledger.actions.openLedger', { name: name(row) })"
                :title="t('ledger.actions.openLedger', { name: name(row) })"
                :data-testid="`ledger-owner-${row.id}-open`"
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
