<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatMoney } from '@/lib/format'
import { hasCharges, leaseEnumLabel, recurringFees } from '../display'
import type { ApiLease } from '../types'

/**
 * What the renter pays: rent, recurring charges, when it is due, and the
 * deposit with who holds it. The late fee is left out: the API's value is
 * ambiguous (basis points in the domain, a default of 5 on creation).
 */
const props = defineProps<{ lease: ApiLease }>()

const { t, te, locale } = useI18n()

const money = (value: { amount: number; currency: string }) => formatMoney(value, locale.value)
const fees = computed(() => recurringFees(props.lease))
const terms = computed(() => props.lease.lease_terms ?? {})

const grace = computed(() => {
  const days = terms.value.grace_period_days ?? 0
  return days > 0 ? t('leases.detail.rent.graceDays', days) : t('leases.detail.rent.noGrace')
})
const custody = computed(() => {
  const value = props.lease.deposit_custody
  return value ? leaseEnumLabel(t, te, 'custody', value) : ''
})
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="lease-rent">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('leases.detail.sections.rent') }}</h2>
      </CardTitle>
    </CardHeader>
    <CardContent class="grid gap-5 px-4 sm:px-6">
      <dl class="grid gap-x-6 gap-y-4 text-sm sm:grid-cols-3">
        <div class="grid content-start gap-1">
          <dt class="text-muted-foreground">{{ t('leases.detail.rent.monthlyRent') }}</dt>
          <dd class="font-medium tabular-nums" data-testid="lease-detail-rent">
            {{ money(lease.monthly_rent) }}
          </dd>
        </div>
        <div v-if="hasCharges(lease)" class="grid content-start gap-1">
          <dt class="text-muted-foreground">{{ t('leases.detail.rent.withCharges') }}</dt>
          <dd class="font-medium tabular-nums" data-testid="lease-detail-total">
            {{ money(lease.total_monthly_charges!) }}
          </dd>
        </div>
        <div class="grid content-start gap-1">
          <dt class="text-muted-foreground">{{ t('leases.detail.rent.frequency') }}</dt>
          <dd class="font-medium">
            {{
              terms.payment_frequency
                ? leaseEnumLabel(t, te, 'frequencies', terms.payment_frequency)
                : '—'
            }}
          </dd>
        </div>
        <div class="grid content-start gap-1">
          <dt class="text-muted-foreground">{{ t('leases.detail.rent.dueDay') }}</dt>
          <dd class="font-medium tabular-nums">
            {{
              terms.payment_day
                ? t('leases.detail.rent.dayOfMonth', { day: terms.payment_day })
                : '—'
            }}
          </dd>
        </div>
        <div class="grid content-start gap-1">
          <dt class="text-muted-foreground">{{ t('leases.detail.rent.grace') }}</dt>
          <dd class="font-medium">{{ grace }}</dd>
        </div>
        <div class="grid content-start gap-1">
          <dt class="text-muted-foreground">{{ t('leases.detail.rent.deposit') }}</dt>
          <dd class="grid gap-0.5" data-testid="lease-detail-deposit">
            <span class="font-medium tabular-nums">{{ money(lease.security_deposit) }}</span>
            <span v-if="custody" class="text-xs text-muted-foreground">{{ custody }}</span>
          </dd>
        </div>
      </dl>

      <div v-if="fees.length > 0" class="grid gap-2">
        <h3 class="text-sm font-medium">{{ t('leases.detail.rent.recurringFees') }}</h3>
        <div class="overflow-hidden rounded-lg border">
          <Table data-testid="lease-recurring-fees">
            <TableHeader class="bg-muted/50">
              <TableRow class="hover:bg-transparent">
                <TableHead class="pl-4 text-muted-foreground">
                  {{ t('leases.detail.rent.fee') }}
                </TableHead>
                <TableHead class="text-muted-foreground">
                  {{ t('leases.detail.rent.feeFrequency') }}
                </TableHead>
                <TableHead class="pr-4 text-right text-muted-foreground">
                  {{ t('leases.detail.rent.amount') }}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="(fee, index) in fees"
                :key="fee.id || index"
                class="hover:bg-transparent"
              >
                <TableCell class="pl-4">{{ fee.name }}</TableCell>
                <TableCell class="text-muted-foreground">
                  {{ fee.frequency ? leaseEnumLabel(t, te, 'feeFrequencies', fee.frequency) : '—' }}
                </TableCell>
                <TableCell class="pr-4 text-right tabular-nums">{{ money(fee.amount) }}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </div>
    </CardContent>
  </Card>
</template>
