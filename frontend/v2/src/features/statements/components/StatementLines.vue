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
import { formatMoney } from '@/lib/format'
import { rentLinesTotal } from '../display'
import type { OwnerStatementDetail, StatementMoney } from '../types'

/**
 * A statement's lines, read-only: rent by renter (received, still owed, the
 * agency's commission), the expenses charged to the owner and the manual
 * adjustments. Lines not approved are shown but do not count in the totals,
 * as the backend computes them.
 */
const props = defineProps<{ statement: OwnerStatementDetail }>()

const { t, te, locale } = useI18n()

/** The owners' expense label when the category is a known one, the raw value otherwise. */
const categoryLabel = (category: string) =>
  te(`owners.expenses.categories.${category}`)
    ? t(`owners.expenses.categories.${category}`)
    : category

const currency = computed(() => props.statement.gross_rental_income?.currency || 'XOF')
const money = (m?: StatementMoney | null) =>
  m
    ? formatMoney(m, locale.value)
    : formatMoney({ amount: 0, currency: currency.value }, locale.value)
const sum = (values: (StatementMoney | undefined)[]) =>
  money({ amount: values.reduce((s, m) => s + (m?.amount ?? 0), 0), currency: currency.value })

const rent = computed(() => props.statement.rental_incomes ?? [])
const expenses = computed(() => props.statement.expenses ?? [])
const adjustments = computed(() => props.statement.adjustments ?? [])

const rentTotals = computed(() => ({
  received: money({ amount: rentLinesTotal(props.statement), currency: currency.value }),
  owed: sum(rent.value.map((l) => l.outstanding_amount)),
  commission: sum(rent.value.map((l) => l.commission_amount)),
}))

const head = 'text-muted-foreground'
</script>

<template>
  <section
    class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10"
    data-testid="statement-review-rent"
  >
    <h2 class="text-sm font-medium">{{ t('statements.review.rent.title') }}</h2>
    <p v-if="rent.length === 0" class="py-4 text-center text-sm text-muted-foreground">
      {{ t('statements.review.rent.empty') }}
    </p>
    <Table v-else :aria-label="t('statements.review.rent.title')">
      <TableHeader>
        <TableRow class="hover:bg-transparent">
          <TableHead scope="col" :class="head">{{
            t('statements.review.rent.property')
          }}</TableHead>
          <TableHead scope="col" :class="head">{{ t('statements.review.rent.renter') }}</TableHead>
          <TableHead scope="col" class="text-right" :class="head">
            {{ t('statements.review.rent.monthly') }}
          </TableHead>
          <TableHead scope="col" class="text-right" :class="head">
            {{ t('statements.review.rent.received') }}
          </TableHead>
          <TableHead scope="col" class="text-right" :class="head">
            {{ t('statements.review.rent.owed') }}
          </TableHead>
          <TableHead scope="col" class="text-right" :class="head">
            {{ t('statements.review.rent.commission') }}
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow
          v-for="(line, i) in rent"
          :key="`${line.property_id ?? line.property_address}-${line.renter_name ?? ''}-${i}`"
          :data-testid="`statement-rent-line-${i}`"
        >
          <TableCell class="whitespace-normal">
            <span class="font-medium">{{ line.property_address || '—' }}</span>
            <span v-if="line.rent_period" class="block text-xs text-muted-foreground">
              {{ line.rent_period }}
            </span>
          </TableCell>
          <TableCell class="whitespace-normal">{{ line.renter_name || '—' }}</TableCell>
          <TableCell class="text-right tabular-nums">{{ money(line.monthly_rent) }}</TableCell>
          <TableCell class="text-right font-medium tabular-nums">
            {{ money(line.rent_received) }}
          </TableCell>
          <TableCell
            class="text-right tabular-nums"
            :class="line.outstanding_amount?.amount ? 'text-destructive' : 'text-muted-foreground'"
          >
            {{ money(line.outstanding_amount) }}
          </TableCell>
          <TableCell class="text-right tabular-nums">{{ money(line.commission_amount) }}</TableCell>
        </TableRow>
      </TableBody>
      <TableFooter v-if="rent.length > 1">
        <TableRow class="hover:bg-transparent">
          <TableCell colspan="3" class="font-medium">{{ t('statements.review.total') }}</TableCell>
          <TableCell class="text-right font-medium tabular-nums">{{
            rentTotals.received
          }}</TableCell>
          <TableCell class="text-right tabular-nums">{{ rentTotals.owed }}</TableCell>
          <TableCell class="text-right tabular-nums">{{ rentTotals.commission }}</TableCell>
        </TableRow>
      </TableFooter>
    </Table>
  </section>

  <section
    class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10"
    data-testid="statement-review-expenses"
  >
    <h2 class="text-sm font-medium">{{ t('statements.review.expenses.title') }}</h2>
    <p v-if="expenses.length === 0" class="py-4 text-center text-sm text-muted-foreground">
      {{ t('statements.review.expenses.empty') }}
    </p>
    <Table v-else :aria-label="t('statements.review.expenses.title')">
      <TableHeader>
        <TableRow class="hover:bg-transparent">
          <TableHead scope="col" :class="head">
            {{ t('statements.review.expenses.description') }}
          </TableHead>
          <TableHead scope="col" :class="head">
            {{ t('statements.review.expenses.property') }}
          </TableHead>
          <TableHead scope="col" :class="head">{{
            t('statements.review.expenses.vendor')
          }}</TableHead>
          <TableHead scope="col" class="text-right" :class="head">
            {{ t('statements.review.expenses.amount') }}
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow
          v-for="(line, i) in expenses"
          :key="line.id || i"
          :data-testid="`statement-expense-line-${i}`"
        >
          <TableCell class="whitespace-normal">
            <span class="font-medium">{{ line.description || '—' }}</span>
            <span v-if="line.category" class="block text-xs text-muted-foreground">
              {{ categoryLabel(line.category) }}
            </span>
            <Badge v-if="!line.is_approved" variant="muted" class="mt-1">
              {{ t('statements.review.notCounted') }}
            </Badge>
          </TableCell>
          <TableCell class="whitespace-normal">{{ line.property_address || '—' }}</TableCell>
          <TableCell class="whitespace-normal">
            {{ line.vendor_name || '—' }}
            <span v-if="line.invoice_reference" class="block text-xs text-muted-foreground">
              {{ line.invoice_reference }}
            </span>
          </TableCell>
          <TableCell
            class="text-right tabular-nums"
            :class="line.is_approved ? 'font-medium' : 'text-muted-foreground line-through'"
          >
            {{ money(line.amount) }}
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </section>

  <section
    v-if="adjustments.length > 0"
    class="grid gap-3 rounded-xl border bg-background p-4 dark:bg-input/10"
    data-testid="statement-review-adjustments"
  >
    <h2 class="text-sm font-medium">{{ t('statements.review.adjustments.title') }}</h2>
    <Table :aria-label="t('statements.review.adjustments.title')">
      <TableHeader>
        <TableRow class="hover:bg-transparent">
          <TableHead scope="col" :class="head">
            {{ t('statements.review.adjustments.description') }}
          </TableHead>
          <TableHead scope="col" class="text-right" :class="head">
            {{ t('statements.review.adjustments.amount') }}
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow
          v-for="(line, i) in adjustments"
          :key="line.id || i"
          :data-testid="`statement-adjustment-line-${i}`"
        >
          <TableCell class="whitespace-normal">
            <span class="font-medium">{{ line.description || '—' }}</span>
            <span v-if="line.reason" class="block text-xs text-muted-foreground">
              {{ line.reason }}
            </span>
            <Badge v-if="!line.is_approved" variant="muted" class="mt-1">
              {{ t('statements.review.notCounted') }}
            </Badge>
          </TableCell>
          <TableCell
            class="text-right font-medium tabular-nums"
            :class="[
              line.is_credit ? 'text-success' : 'text-destructive',
              !line.is_approved && 'line-through opacity-60',
            ]"
          >
            {{ line.is_credit ? '+' : '−' }}{{ money(line.amount) }}
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </section>
</template>
