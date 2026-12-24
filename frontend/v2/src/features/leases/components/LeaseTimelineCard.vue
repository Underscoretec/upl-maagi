<script setup lang="ts">
import { computed, type Component } from 'vue'
import {
  Banknote,
  CircleAlert,
  CircleCheck,
  CircleX,
  Clock,
  FilePlus,
  PenLine,
  RefreshCw,
} from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDate, formatMoney } from '@/lib/format'
import { leaseKeys, listLeasePayments } from '../api'
import type { ApiLease } from '../types'

/**
 * What happened on the lease, newest first: built from its dates and its
 * invoices (there is no history endpoint; the old app builds it the same way).
 */
const props = defineProps<{ lease: ApiLease }>()

const { t, locale } = useI18n()

const payments = useQuery({
  queryKey: computed(() => leaseKeys.payments(props.lease.id, locale.value)),
  queryFn: ({ signal }) => listLeasePayments(props.lease.id, signal),
})

interface Event {
  id: string
  type: string
  date: string
  icon: Component
  detail?: string
  alert?: boolean
}

const events = computed(() => {
  const l = props.lease
  const list: Event[] = []
  const add = (type: string, date: string | null | undefined, icon: Component, extra = {}) => {
    if (date) list.push({ id: `${type}-${list.length}`, type, date, icon, ...extra })
  }
  const past = (date: string) => new Date(date).getTime() <= Date.now()
  add('created', l.created_at, FilePlus, { detail: l.lease_number })
  add('signed', l.signed_date, PenLine)
  if (l.status !== 'draft' && l.status !== 'pending' && past(l.start_date))
    add('started', l.start_date, CircleCheck)
  if (l.status === 'terminated') add('terminated', l.termination_date ?? l.end_date, CircleX)
  if (l.status === 'expired') add('expired', l.end_date, CircleX)
  if (l.status === 'renewed') add('renewed', l.end_date, RefreshCw)
  for (const row of payments.data.value ?? []) {
    if (row.paid_date && row.amount_paid.amount > 0)
      add('paymentReceived', row.paid_date, Banknote, {
        detail: formatMoney(row.amount_paid, locale.value),
      })
    if (row.source !== 'advance' && ['pending', 'partial', 'overdue'].includes(row.status))
      add(row.status === 'overdue' ? 'paymentOverdue' : 'paymentDue', row.due_date, Clock, {
        detail: formatMoney(
          {
            amount: Math.max(0, row.amount_due.amount - row.amount_paid.amount),
            currency: row.amount_due.currency,
          },
          locale.value,
        ),
        alert: row.status === 'overdue',
      })
  }
  return list.sort((a, b) => new Date(b.date).getTime() - new Date(a.date).getTime())
})
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="lease-timeline">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('leases.detail.tabs.timeline') }}</h2>
      </CardTitle>
    </CardHeader>
    <CardContent class="grid gap-4 px-4 sm:px-6">
      <Skeleton v-if="payments.isPending.value" class="h-24 rounded-lg" />
      <Alert v-else-if="payments.isError.value" variant="destructive" role="alert">
        <CircleAlert />
        <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
          {{ t('leases.detail.payments.listError') }}
          <Button variant="outline" size="sm" @click="payments.refetch()">
            {{ t('common.retry') }}
          </Button>
        </AlertDescription>
      </Alert>
      <ol class="grid gap-4">
        <li v-for="event in events" :key="event.id" class="flex items-start gap-3">
          <span
            class="grid size-8 shrink-0 place-items-center rounded-full bg-muted"
            :class="event.alert && 'text-destructive'"
          >
            <component :is="event.icon" class="size-4" aria-hidden="true" />
          </span>
          <span class="grid min-w-0 flex-1 gap-0.5">
            <span class="font-medium">{{ t(`leases.detail.timeline.${event.type}`) }}</span>
            <span v-if="event.detail" class="truncate text-muted-foreground">
              {{ event.detail }}
            </span>
          </span>
          <time :datetime="event.date" class="shrink-0 text-muted-foreground tabular-nums">
            {{ formatDate(event.date, locale) }}
          </time>
        </li>
      </ol>
    </CardContent>
  </Card>
</template>
