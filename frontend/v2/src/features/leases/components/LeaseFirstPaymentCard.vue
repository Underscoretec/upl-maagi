<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import { formatMoney, type Money } from '@/lib/format'
import type { ApiInitialObligation } from '../types'

/**
 * The first payment the renter makes before the lease starts (deposit,
 * rent paid ahead, entry fees), as billed on the lease's first invoice, and
 * how much of it is paid.
 */
const props = defineProps<{ obligation: ApiInitialObligation }>()

const { t, locale } = useI18n()
const money = (value: Money) => formatMoney(value, locale.value)

const lines = computed(() => {
  const o = props.obligation
  return [
    ...(o.deposit.amount
      ? [{ key: 'deposit', label: t('leases.detail.first.deposit'), amount: o.deposit }]
      : []),
    ...(o.prepaid_rent.amount
      ? [{ key: 'rent', label: t('leases.detail.first.prepaidRent'), amount: o.prepaid_rent }]
      : []),
    ...(o.fees ?? []).map((fee, index) => ({
      key: `fee-${fee.code || index}`,
      label: fee.label || fee.code,
      amount: fee.amount,
    })),
  ]
})
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="lease-first-payment">
    <CardHeader class="flex flex-wrap items-center justify-between gap-2 px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('leases.detail.sections.firstPayment') }}</h2>
      </CardTitle>
      <Badge
        :variant="obligation.settled ? 'success' : 'warning'"
        data-testid="lease-first-payment-status"
      >
        {{
          t(obligation.settled ? 'leases.detail.first.settled' : 'leases.detail.first.unsettled')
        }}
      </Badge>
    </CardHeader>
    <CardContent class="grid gap-3 px-4 text-sm sm:px-6">
      <dl class="grid gap-2">
        <div v-for="line in lines" :key="line.key" class="flex justify-between gap-3">
          <dt class="text-muted-foreground">{{ line.label }}</dt>
          <dd class="tabular-nums">{{ money(line.amount) }}</dd>
        </div>
      </dl>
      <Separator />
      <dl class="grid gap-2">
        <div class="flex justify-between gap-3 font-medium">
          <dt>{{ t('leases.detail.first.total') }}</dt>
          <dd class="tabular-nums" data-testid="lease-first-total">
            {{ money(obligation.total) }}
          </dd>
        </div>
        <div class="flex justify-between gap-3">
          <dt class="text-muted-foreground">{{ t('leases.detail.first.paid') }}</dt>
          <dd class="tabular-nums">{{ money(obligation.paid) }}</dd>
        </div>
        <div v-if="!obligation.settled" class="flex justify-between gap-3 font-medium">
          <dt>{{ t('leases.detail.first.outstanding') }}</dt>
          <dd class="tabular-nums" data-testid="lease-first-outstanding">
            {{ money(obligation.outstanding) }}
          </dd>
        </div>
      </dl>
    </CardContent>
  </Card>
</template>
