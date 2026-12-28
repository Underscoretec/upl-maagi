<script setup lang="ts">
import { ArrowDownLeft, ArrowUpRight, Search } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDateTime, formatMoney } from '@/lib/format'
import {
  balanceTone,
  categoryLabel,
  entryFacts,
  entryLabel,
  entryTypeLabel,
  isMoneyIn,
  signedAmount,
  signedMoney,
} from '../display'
import type { AccountType, LedgerEntry } from '../types'
import CounterpartyLink from './CounterpartyLink.vue'

/**
 * One account's entries, newest first, each with what it was, its details,
 * the account on the other side and the balance after it.
 */
const props = defineProps<{
  type: AccountType
  accountId: string
  rows: LedgerEntry[]
  loading?: boolean
}>()
const emit = defineEmits<{ legs: [transactionId: string] }>()

const { t, te, locale } = useI18n()
const isAccountType = (value: string | undefined): value is AccountType =>
  value === 'renter' || value === 'owner'
/** The agency's commissions on this owner's rent (old app: View commissions). */
const commissions = () => ({
  name: 'agency.ledger',
  query: { tab: 'agency', cat: 'rent_collection', cp: props.accountId },
})
</script>

<template>
  <div v-if="loading" class="grid gap-2 p-4">
    <Skeleton v-for="i in 4" :key="i" class="h-14" />
  </div>
  <ul v-else class="divide-y" data-testid="ledger-account-entries">
    <li
      v-for="row in rows"
      :key="row.id"
      class="flex flex-col gap-3 px-4 py-3 sm:flex-row sm:items-start sm:justify-between"
      :data-testid="`ledger-entry-${row.id}`"
    >
      <div class="flex min-w-0 items-start gap-3">
        <span
          class="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-full"
          :class="
            isMoneyIn(row.entry_type)
              ? 'bg-success/10 text-success'
              : 'bg-destructive/10 text-destructive'
          "
          aria-hidden="true"
        >
          <ArrowDownLeft v-if="isMoneyIn(row.entry_type)" class="size-4" />
          <ArrowUpRight v-else class="size-4" />
        </span>
        <div class="grid min-w-0 gap-1">
          <p class="font-medium" :title="row.description">{{ entryLabel(t, te, row) }}</p>
          <p class="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
            <span>{{ entryTypeLabel(t, te, row.entry_type) }}</span>
            <Badge v-if="row.category" variant="muted">{{
              categoryLabel(t, te, row.category)
            }}</Badge>
            <span>{{ formatDateTime(row.occurred_at, locale) }}</span>
          </p>
          <p
            v-if="entryFacts(t, te, row, locale).length"
            class="flex flex-wrap gap-x-3 text-xs text-muted-foreground"
          >
            <span
              v-for="fact in entryFacts(t, te, row, locale)"
              :key="fact.id"
              :data-testid="`ledger-entry-${row.id}-${fact.id}`"
            >
              {{ fact.text }}
            </span>
          </p>
          <p v-if="row.notes" class="text-xs text-muted-foreground">{{ row.notes }}</p>
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
            <CounterpartyLink
              v-if="row.counterparty_account_id && isAccountType(row.counterparty_account_type)"
              :type="row.counterparty_account_type"
              :id="row.counterparty_account_id"
            />
            <RouterLink
              v-if="type === 'owner' && row.category === 'owner_period_payout'"
              :to="commissions()"
              class="text-primary underline-offset-4 hover:underline"
              :data-testid="`ledger-entry-${row.id}-commissions`"
            >
              {{ t('ledger.actions.commissions') }}
            </RouterLink>
            <Button
              v-if="row.transaction_id"
              variant="link"
              size="sm"
              class="h-auto p-0 text-xs"
              :data-testid="`ledger-entry-${row.id}-legs`"
              @click="emit('legs', row.transaction_id)"
            >
              <Search />
              {{ t('ledger.actions.transaction') }}
            </Button>
          </div>
        </div>
      </div>
      <div class="shrink-0 text-right sm:pl-4">
        <p
          class="font-medium tabular-nums"
          :class="balanceTone(type, signedAmount(type, row).amount)"
          :data-testid="`ledger-entry-${row.id}-amount`"
        >
          {{ signedMoney(signedAmount(type, row), locale) }}
        </p>
        <p
          class="text-xs text-muted-foreground tabular-nums"
          :data-testid="`ledger-entry-${row.id}-after`"
        >
          {{ t('ledger.balanceAfter', { amount: formatMoney(row.balance, locale) }) }}
        </p>
      </div>
    </li>
  </ul>
</template>
