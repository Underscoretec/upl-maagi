<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { Skeleton } from '@/components/ui/skeleton'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatDate, formatMoney, formatMonth } from '@/lib/format'
import { getOwnerFundsDetail, payoutKeys } from '../api'
import { ownerLabel, titledName } from '../display'
import type { OwnerFundsRow } from '../types'

/**
 * One owner's funds (GET /accounts/owners/funds/{id}): from what was brought
 * forward to what is available, then the movements behind it. "Disburse" opens
 * New Disbursement on this owner; a past day is read-only.
 */
const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ ownerId: string | null; asOf: string }>()
const emit = defineEmits<{ disburse: [row: OwnerFundsRow] }>()

const { t, te, locale } = useI18n()

const { data, isPending, isError, refetch } = useQuery({
  queryKey: computed(() => payoutKeys.ownerFunds(props.ownerId ?? '', props.asOf)),
  queryFn: ({ signal }) => getOwnerFundsDetail(props.ownerId!, props.asOf, signal),
  enabled: computed(() => open.value && !!props.ownerId),
})

const s = computed(() => data.value?.summary)
const money = (amount: number) =>
  formatMoney({ amount, currency: s.value?.currency ?? 'XOF' }, locale.value)
const day = (iso?: string | null) => (iso ? formatDate(iso, locale.value) : '—')
const month = (iso?: string | null) => (iso ? formatMonth(iso.slice(0, 7), locale.value) : '—')
const collections = computed(() => (data.value?.lines ?? []).filter((l) => l.kind === 'collection'))
const others = computed(() => (data.value?.lines ?? []).filter((l) => l.kind !== 'collection'))
const label = (prefix: string, value: string) =>
  te(`${prefix}.${value}`) ? t(`${prefix}.${value}`) : value
const unit = (property?: string, unitNumber?: string) =>
  [property, unitNumber].filter(Boolean).join(' · ')
</script>

<template>
  <Sheet v-model:open="open">
    <SheetContent
      class="w-full gap-0 data-[side=right]:sm:max-w-4xl"
      data-testid="owner-funds-sheet"
    >
      <SheetHeader class="border-b px-6 py-5">
        <p class="text-xs tracking-wide text-muted-foreground uppercase">
          {{ t('payouts.sheet.title') }}
        </p>
        <SheetTitle data-testid="owner-funds-name">
          <Skeleton v-if="isPending" class="h-6 w-48" />
          <template v-else>{{ ownerLabel(t, s) || '—' }}</template>
        </SheetTitle>
        <SheetDescription v-if="data">
          <span v-if="s?.owner_code" class="font-mono">{{ s.owner_code }} · </span>
          {{ t('payouts.sheet.period', { from: day(s?.period_start), to: day(data.as_of) }) }}
        </SheetDescription>
      </SheetHeader>

      <div class="grid min-h-0 flex-1 content-start gap-5 overflow-y-auto px-6 py-5">
        <Alert v-if="isError" variant="destructive" role="alert" data-testid="owner-funds-error">
          <CircleAlert />
          <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
            {{ t('payouts.funds.loadFailed') }}
            <Button variant="outline" size="sm" @click="refetch()">{{ t('common.retry') }}</Button>
          </AlertDescription>
        </Alert>

        <div v-else-if="isPending" class="grid gap-2">
          <Skeleton v-for="n in 7" :key="n" class="h-8 w-full" />
        </div>

        <template v-else-if="data && s">
          <!-- From what was brought forward to what can be paid out. -->
          <dl class="overflow-hidden rounded-xl border text-sm" data-testid="owner-funds-breakdown">
            <div class="flex justify-between px-4 py-2.5">
              <dt>{{ t('payouts.sheet.broughtForward') }}</dt>
              <dd class="tabular-nums">{{ money(s.brought_forward) }}</dd>
            </div>
            <div class="flex justify-between border-t px-4 py-2.5">
              <dt>{{ t('payouts.sheet.collected') }}</dt>
              <dd class="tabular-nums">{{ money(s.collected) }}</dd>
            </div>
            <div class="flex justify-between border-t py-2 pr-4 pl-8 text-muted-foreground">
              <dt>{{ t('payouts.sheet.commission') }}</dt>
              <dd class="tabular-nums">{{ money(-s.commission) }}</dd>
            </div>
            <div class="flex justify-between border-t py-2 pr-4 pl-8 text-muted-foreground">
              <dt>{{ t('payouts.sheet.otherDeductions') }}</dt>
              <dd class="tabular-nums">{{ money(-(s.deductions - s.commission)) }}</dd>
            </div>
            <div
              v-if="s.adjustments"
              class="flex justify-between border-t py-2 pr-4 pl-8 text-muted-foreground"
            >
              <dt>{{ t('payouts.sheet.adjustments') }}</dt>
              <dd class="tabular-nums">{{ money(s.adjustments) }}</dd>
            </div>
            <div class="flex justify-between border-t bg-muted/50 px-4 py-2.5 font-medium">
              <dt>{{ t('payouts.sheet.balance') }}</dt>
              <dd class="tabular-nums">{{ money(s.balance) }}</dd>
            </div>
            <div class="flex justify-between border-t py-2 pr-4 pl-8 text-info">
              <dt>{{ t('payouts.sheet.inProgress') }}</dt>
              <dd class="tabular-nums">{{ money(-s.in_progress) }}</dd>
            </div>
            <div
              class="flex items-baseline justify-between border-t-2 border-success bg-success/10 px-4 py-3"
            >
              <dt class="font-medium text-success">{{ t('payouts.sheet.available') }}</dt>
              <dd
                class="text-lg font-semibold tabular-nums"
                :class="s.available < 0 ? 'text-destructive' : 'text-success'"
                data-testid="owner-funds-available"
              >
                {{ money(s.available) }}
              </dd>
            </div>
          </dl>
          <Alert
            v-if="s.not_cleared"
            class="border-warning/30 bg-warning/10"
            data-testid="owner-funds-not-cleared"
          >
            <AlertDescription class="text-foreground">
              {{ t('payouts.sheet.notClearedNote', { amount: money(s.not_cleared) }) }}
            </AlertDescription>
          </Alert>
          <Alert
            v-if="data.unexplained"
            variant="destructive"
            data-testid="owner-funds-unexplained"
          >
            <CircleAlert />
            <AlertDescription>
              {{ t('payouts.sheet.unexplained', { amount: money(data.unexplained) }) }}
            </AlertDescription>
          </Alert>

          <section v-if="collections.length" class="grid gap-2">
            <h3 class="text-sm font-medium">{{ t('payouts.sheet.collections') }}</h3>
            <div class="overflow-hidden rounded-xl border">
              <Table>
                <TableHeader class="bg-muted/50">
                  <TableRow class="hover:bg-transparent">
                    <TableHead class="pl-3">{{ t('payouts.sheet.col.rentMonth') }}</TableHead>
                    <TableHead>{{ t('payouts.sheet.col.renter') }}</TableHead>
                    <TableHead>{{ t('payouts.sheet.col.received') }}</TableHead>
                    <TableHead class="text-right">{{ t('payouts.sheet.col.gross') }}</TableHead>
                    <TableHead class="text-right">{{
                      t('payouts.sheet.col.commission')
                    }}</TableHead>
                    <TableHead class="pr-3 text-right">{{
                      t('payouts.sheet.col.ownerShare')
                    }}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  <TableRow
                    v-for="line in collections"
                    :key="line.id"
                    :data-testid="`owner-funds-line-${line.id}`"
                  >
                    <TableCell class="pl-3 whitespace-nowrap">{{
                      month(line.rent_period_start)
                    }}</TableCell>
                    <TableCell>
                      <div class="grid">
                        <span>{{
                          titledName(t, line.renter_name, line.renter_salutation) || '—'
                        }}</span>
                        <span class="text-xs text-muted-foreground">{{
                          unit(line.property_title, line.unit_number)
                        }}</span>
                      </div>
                    </TableCell>
                    <TableCell class="whitespace-nowrap">
                      <div class="grid">
                        <span>{{ day(line.received_on ?? line.occurred_at) }}</span>
                        <span v-if="line.method" class="text-xs text-muted-foreground">{{
                          label('payouts.methods', line.method)
                        }}</span>
                      </div>
                    </TableCell>
                    <TableCell class="text-right tabular-nums">{{ money(line.gross) }}</TableCell>
                    <TableCell class="text-right tabular-nums text-muted-foreground">{{
                      money(-line.commission)
                    }}</TableCell>
                    <TableCell class="pr-3 text-right font-medium tabular-nums">{{
                      money(line.amount)
                    }}</TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>
          </section>

          <section v-if="others.length" class="grid gap-2">
            <h3 class="text-sm font-medium">{{ t('payouts.sheet.otherMovements') }}</h3>
            <ul class="divide-y rounded-xl border text-sm">
              <li
                v-for="line in others"
                :key="line.id"
                class="flex justify-between gap-4 px-4 py-2.5"
              >
                <div class="min-w-0">
                  <p>{{ label('payouts.sheet.lineKind', line.kind) }}</p>
                  <p class="truncate text-xs text-muted-foreground">
                    {{ day(line.occurred_at)
                    }}<template v-if="line.description"> · {{ line.description }}</template>
                  </p>
                </div>
                <span
                  class="whitespace-nowrap tabular-nums"
                  :class="line.amount < 0 ? '' : 'text-success'"
                  >{{ money(line.amount) }}</span
                >
              </li>
            </ul>
          </section>

          <section v-if="data.open_disbursements?.length" class="grid gap-2">
            <h3 class="text-sm font-medium">{{ t('payouts.sheet.openDisbursements') }}</h3>
            <ul class="divide-y rounded-xl border text-sm">
              <li
                v-for="d in data.open_disbursements"
                :key="d.id"
                class="flex justify-between gap-4 px-4 py-2.5"
              >
                <span
                  >{{ day(d.created_at) }} ·
                  {{ label('payouts.disbursementStatus', d.status) }}</span
                >
                <span class="tabular-nums text-info">{{ money(d.remaining) }}</span>
              </li>
            </ul>
          </section>

          <section v-if="data.uncleared_payments?.length" class="grid gap-2">
            <h3 class="text-sm font-medium">{{ t('payouts.sheet.uncleared') }}</h3>
            <ul class="divide-y rounded-xl border text-sm">
              <li
                v-for="p in data.uncleared_payments"
                :key="p.id"
                class="flex justify-between gap-4 px-4 py-2.5"
              >
                <div class="min-w-0">
                  <p>{{ titledName(t, p.renter_name, p.renter_salutation) || '—' }}</p>
                  <p class="text-xs text-muted-foreground">
                    {{ day(p.payment_date)
                    }}<template v-if="p.method">
                      · {{ label('payouts.methods', p.method) }}</template
                    >
                  </p>
                </div>
                <span class="tabular-nums text-warning">{{ money(p.amount) }}</span>
              </li>
            </ul>
          </section>
        </template>
      </div>

      <SheetFooter v-if="s" class="mt-0 flex-row justify-end border-t px-6 py-4">
        <Button variant="outline" shape="pill" @click="open = false">{{
          t('payouts.actions.close')
        }}</Button>
        <Button
          v-if="s.available > 0 && !asOf"
          shape="pill"
          data-testid="owner-funds-disburse"
          @click="emit('disburse', s)"
        >
          {{ t('payouts.sheet.disburse', { amount: money(s.available) }) }}
        </Button>
      </SheetFooter>
    </SheetContent>
  </Sheet>
</template>
