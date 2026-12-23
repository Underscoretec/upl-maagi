<script setup lang="ts">
import { computed } from 'vue'
import { CircleAlert, CircleCheck, FileText } from '@lucide/vue'
import { useI18n } from 'vue-i18n'

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import { formatDate, formatMoney } from '@/lib/format'
import {
  billedPerPeriod,
  commissionPerMonth,
  directTimeline,
  recurringPerMonth,
  type DefaultCommission,
  type DirectLeaseValues,
} from '../../direct'
import { isAmount, parseAmount, toMinor } from '../../schema'

/**
 * The lease as it stands (the old New Lease's right panel): what each period
 * bills, when billing starts, and how far the terms are from the agency's
 * defaults.
 */
const props = defineProps<{
  values: DirectLeaseValues
  currency: string
  defaultDepositMonths: number
  defaultCommission: DefaultCommission | null | undefined
}>()

const { t, locale } = useI18n()
const money = (amount: number) => formatMoney({ amount, currency: props.currency }, locale.value)
const day = (iso: string) => formatDate(`${iso}T00:00:00Z`, locale.value)

const rent = computed(() =>
  isAmount(props.values.monthly_rent, props.currency)
    ? toMinor(props.values.monthly_rent, props.currency)
    : null,
)
const recurring = computed(() => recurringPerMonth(props.values, props.currency))
const commission = computed(() => commissionPerMonth(props.values, props.currency))
const billed = computed(() => billedPerPeriod(props.values, props.currency))
const timeline = computed(() => directTimeline(props.values))

/** Where the terms differ from the agency's defaults (the old app's approval hint). */
const differences = computed(() => {
  const v = props.values
  const out: string[] = []
  if (v.deposit_months.trim() !== '' && Number(v.deposit_months) !== props.defaultDepositMonths)
    out.push(t('leases.form.approval.differences.deposit'))
  const def = props.defaultCommission
  if (
    def &&
    def.type !== 'tiered' &&
    v.commission_value.trim() !== '' &&
    (def.type !== v.commission_type || parseAmount(def.value) !== parseAmount(v.commission_value))
  )
    out.push(t('leases.form.approval.differences.commission'))
  for (const fee of v.fees) {
    const label = fee.name.trim()
    out.push(
      t(
        fee.kind === 'discount'
          ? 'leases.form.approval.differences.discount'
          : 'leases.form.approval.differences.customFee',
      ) + (label ? ` · ${label}` : ''),
    )
  }
  return out
})
</script>

<template>
  <Card class="gap-4 py-4 lg:sticky lg:top-4" data-testid="lease-summary">
    <CardHeader class="px-4">
      <CardTitle class="flex items-center gap-2 text-base font-medium">
        <FileText class="size-4 text-primary" aria-hidden="true" />
        {{ t('leases.form.summary.title') }}
      </CardTitle>
    </CardHeader>
    <CardContent class="grid gap-4 px-4 text-sm">
      <dl class="grid gap-2">
        <div class="flex justify-between gap-3">
          <dt class="text-muted-foreground">{{ t('leases.form.summary.rent') }}</dt>
          <dd class="font-medium tabular-nums" data-testid="lease-summary-rent">
            {{ rent == null ? '–' : money(rent) }}
          </dd>
        </div>
        <div class="flex justify-between gap-3">
          <dt class="text-muted-foreground">{{ t('leases.form.summary.charges') }}</dt>
          <dd class="font-medium tabular-nums" data-testid="lease-summary-charges">
            {{ money(recurring) }}
          </dd>
        </div>
        <div class="flex justify-between gap-3">
          <dt class="text-muted-foreground">{{ t('leases.form.summary.commission') }}</dt>
          <dd class="font-medium tabular-nums" data-testid="lease-summary-commission">
            {{ commission == null ? '–' : money(commission) }}
          </dd>
        </div>
        <Separator />
        <div class="flex justify-between gap-3">
          <dt>
            {{ t('leases.form.summary.billed') }}
            <span class="text-xs text-muted-foreground">
              {{ t(`leases.frequencies.${values.frequency}`) }}
            </span>
          </dt>
          <dd class="font-semibold tabular-nums" data-testid="lease-summary-billed">
            {{ billed == null ? '–' : money(billed) }}
          </dd>
        </div>
      </dl>

      <div class="grid gap-2" data-testid="lease-summary-timeline">
        <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">
          {{ t('leases.form.summary.timeline') }}
        </p>
        <ol class="grid gap-3 border-l-2 pl-4">
          <li class="relative">
            <span
              class="absolute top-1 -left-[1.4rem] size-3 rounded-full border-2 border-primary bg-background"
              aria-hidden="true"
            />
            <p class="text-xs font-medium tabular-nums">
              {{ timeline ? day(timeline.start) : '–' }}
            </p>
            <p class="text-xs">{{ t('leases.form.summary.start') }}</p>
            <p class="text-xs text-muted-foreground">{{ t('leases.form.summary.startDetail') }}</p>
          </li>
          <li class="relative">
            <span
              class="absolute top-1 -left-[1.4rem] size-3 rounded-full border-2 border-success bg-success"
              aria-hidden="true"
            />
            <p class="text-xs font-medium tabular-nums">
              {{ timeline ? day(timeline.firstRent) : '–' }}
            </p>
            <p class="text-xs">{{ t('leases.form.summary.firstRent') }}</p>
            <p class="text-xs text-muted-foreground">
              {{ t('leases.form.summary.firstRentDetail') }}
            </p>
          </li>
        </ol>
        <p class="text-xs text-muted-foreground">{{ t('leases.form.summary.note') }}</p>
      </div>

      <div
        class="grid gap-1 rounded-lg border p-3"
        :class="differences.length ? 'border-warning/50 bg-warning/5' : 'border-success/40 bg-success/5'"
        data-testid="lease-summary-approval"
      >
        <p class="flex items-center gap-1.5 text-xs font-medium">
          <CircleAlert v-if="differences.length" class="size-3.5 text-warning" aria-hidden="true" />
          <CircleCheck v-else class="size-3.5 text-success" aria-hidden="true" />
          {{
            differences.length
              ? t('leases.form.approval.required')
              : t('leases.form.approval.matchesDefaults')
          }}
        </p>
        <p class="text-xs text-muted-foreground">
          {{
            differences.length
              ? t('leases.form.approval.requiredBody', differences.length)
              : t('leases.form.approval.okBody')
          }}
        </p>
        <ul v-if="differences.length" class="grid gap-0.5 text-xs">
          <li v-for="(d, i) in differences" :key="i">• {{ d }}</li>
        </ul>
      </div>
    </CardContent>
  </Card>
</template>
