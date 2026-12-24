<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import {
  Table,
  TableBody,
  TableCell,
  TableFooter,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatDate, formatMoney } from '@/lib/format'
import type { ApiRenterStatement } from '../types'
import RenterFacts from './RenterFacts.vue'
import RenterSection from './RenterSection.vue'

const props = defineProps<{ statement: ApiRenterStatement }>()

const { t, te, locale } = useI18n()
const money = (amount: number) =>
  formatMoney({ amount, currency: props.statement.currency }, locale.value)
const day = (value: string) => (value ? formatDate(value, locale.value) : '')
const docType = (value: string) =>
  te(`renters.statement.docTypes.${value}`) ? t(`renters.statement.docTypes.${value}`) : value

const renter = computed(() => {
  const r = props.statement.renter
  return [
    { label: t('renters.detail.fields.name'), value: r.display_name || r.name },
    { label: t('renters.statement.code'), value: r.code },
    { label: t('renters.detail.fields.phone'), value: r.phone },
    { label: t('renters.detail.fields.email'), value: r.email },
  ]
})
const lease = computed(() => {
  const l = props.statement.lease
  return [
    { label: t('renters.statement.property'), value: l.property_location },
    { label: t('renters.statement.contract'), value: l.contract_code },
    { label: t('renters.statement.rent'), value: money(l.monthly_rent) },
    { label: t('renters.statement.charges'), value: l.charges ? money(l.charges) : '' },
    { label: t('renters.statement.startDate'), value: day(l.start_date) },
  ]
})
const rows = computed(() => props.statement.transactions ?? [])
const balanceKey = computed(() => {
  const balance = props.statement.closing_balance
  return balance > 0 ? 'balanceDue' : balance < 0 ? 'creditBalance' : 'settled'
})
const COLUMNS = ['date', 'reference', 'label', 'debit', 'credit', 'balance']
const RIGHT = new Set(['debit', 'credit', 'balance'])
</script>

<template>
  <div class="grid gap-4" data-testid="statement-ledger">
    <p v-if="statement.multi_lease_note" class="rounded-lg border p-3 text-sm" role="status">
      {{ t('renters.statement.multiLease') }}
    </p>
    <div class="grid items-start gap-4 lg:grid-cols-2">
      <RenterSection :title="t('renters.statement.renter')">
        <RenterFacts :facts="renter" />
      </RenterSection>
      <RenterSection :title="t('renters.statement.lease')">
        <RenterFacts :facts="lease" />
      </RenterSection>
    </div>

    <p class="text-sm text-muted-foreground">
      {{
        t('renters.statement.period', {
          start: day(statement.period_start_iso),
          end: day(statement.period_end_iso),
        })
      }}
    </p>

    <div class="overflow-hidden rounded-xl border">
      <Table :aria-label="t('renters.statement.title')">
        <TableHeader class="bg-muted/50">
          <TableRow class="hover:bg-transparent">
            <TableHead
              v-for="column in COLUMNS"
              :key="column"
              class="text-muted-foreground first:pl-4 last:pr-4"
              :class="RIGHT.has(column) && 'text-right'"
            >
              {{ t(`renters.statement.columns.${column}`) }}
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="tabular-nums">
          <TableRow>
            <TableCell colspan="5" class="pl-4 font-medium">
              {{ t('renters.statement.opening') }}
            </TableCell>
            <TableCell class="pr-4 text-right">{{ money(statement.opening_balance) }}</TableCell>
          </TableRow>
          <TableRow v-if="rows.length === 0">
            <TableCell colspan="6" class="py-6 text-center text-muted-foreground">
              {{ t('renters.statement.noTransactions') }}
            </TableCell>
          </TableRow>
          <TableRow v-for="(row, index) in rows" :key="index" data-testid="statement-row">
            <TableCell class="pl-4 whitespace-nowrap">{{ day(row.date) }}</TableCell>
            <TableCell class="whitespace-nowrap">{{ row.reference || '—' }}</TableCell>
            <TableCell>
              <div class="flex flex-wrap items-center gap-2">
                <Badge variant="muted">{{ docType(row.doc_type) }}</Badge>
                {{ row.label }}
              </div>
            </TableCell>
            <TableCell class="text-right whitespace-nowrap">
              {{ row.debit ? money(row.debit) : '' }}
            </TableCell>
            <TableCell class="text-right whitespace-nowrap">
              {{ row.credit ? money(row.credit) : '' }}
            </TableCell>
            <TableCell class="pr-4 text-right whitespace-nowrap">{{
              money(row.balance)
            }}</TableCell>
          </TableRow>
        </TableBody>
        <TableFooter class="tabular-nums">
          <TableRow>
            <TableCell colspan="3" class="pl-4">{{ t('renters.statement.totals') }}</TableCell>
            <TableCell class="text-right">{{ money(statement.total_charged) }}</TableCell>
            <TableCell class="text-right">{{ money(statement.total_paid) }}</TableCell>
            <TableCell class="pr-4 text-right">{{ money(statement.closing_balance) }}</TableCell>
          </TableRow>
        </TableFooter>
      </Table>
    </div>

    <dl class="flex flex-wrap justify-end gap-x-10 gap-y-2 tabular-nums">
      <div class="grid justify-items-end">
        <dt class="text-xs text-muted-foreground">
          {{ t(`renters.statement.${balanceKey}`) }}
        </dt>
        <dd
          class="text-xl font-semibold"
          :class="statement.closing_balance > 0 && 'text-destructive'"
        >
          {{ money(Math.abs(statement.closing_balance)) }}
        </dd>
      </div>
      <div v-if="statement.credit_available > 0" class="grid justify-items-end">
        <dt class="text-xs text-muted-foreground">{{ t('renters.statement.credit') }}</dt>
        <dd class="text-xl font-semibold">{{ money(statement.credit_available) }}</dd>
      </div>
    </dl>
  </div>
</template>
