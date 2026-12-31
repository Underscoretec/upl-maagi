<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { todayUtc } from '@/features/engagements/display'
import { formatDate } from '@/lib/format'
import { getWithholdingRule, leaseKeys, setRentWithholding } from '../api'
import { withholdingErrorKey } from '../rates'
import type { ApiLease } from '../types'
import LeaseWithholdingDialog from './LeaseWithholdingDialog.vue'
import RenterTaxNumberPrompt from './RenterTaxNumberPrompt.vue'

/**
 * Whether the renter keeps the owner's tax instalment back from the rent.
 * Shown only where the country has the rule, or the lease already withholds.
 */
const props = defineProps<{ lease: ApiLease }>()

const { t, locale } = useI18n()
const auth = useAuthStore()
const toast = useToast()
const queryClient = useQueryClient()

/** The rule in force today, or on the first day of a lease still to come. */
const ruleDay = computed(() => {
  const start = props.lease.start_date.slice(0, 10)
  const today = todayUtc()
  return start > today ? start : today
})
const rule = useQuery({
  queryKey: computed(() => [...leaseKeys.all, 'withholding-rule', ruleDay.value] as const),
  queryFn: ({ signal }) => getWithholdingRule(ruleDay.value, signal),
})

const current = computed(() => props.lease.rent_withholding ?? null)
const available = computed(() => rule.data.value?.available === true)
const over = computed(() => ['terminated', 'expired', 'cancelled'].includes(props.lease.status))
const canEdit = computed(() => auth.can('leases:write') && !over.value)
const status = computed(() => {
  const w = current.value
  const K = 'leases.detail.withholding'
  if (!w) return t(`${K}.none`)
  const from = formatDate(w.from, locale.value)
  return w.to
    ? t(`${K}.between`, { from, to: formatDate(w.to, locale.value) })
    : t(`${K}.since`, { from })
})

/** "12% or 15%": one rate, or the lowest and highest when it depends on the owner. */
const rateHint = computed(() => {
  const rates = [...new Set(rule.data.value?.rule?.rates?.map((r) => r.rate_bps) ?? [])].sort(
    (a, b) => a - b,
  )
  if (rates.length === 0) return ''
  const percent = (bps: number) =>
    new Intl.NumberFormat(locale.value, { style: 'percent', maximumFractionDigits: 2 }).format(
      bps / 10_000,
    )
  const K = 'leases.detail.withholding'
  return rates.length === 1
    ? t(`${K}.rateOne`, { rate: percent(rates[0]!) })
    : t(`${K}.rateByOwner`, { low: percent(rates[0]!), high: percent(rates[rates.length - 1]!) })
})

const editing = shallowRef(false)
const stopping = shallowRef(false)
const busy = shallowRef(false)

async function stop() {
  busy.value = true
  try {
    await setRentWithholding(props.lease.id, null)
    toast.success(t('leases.detail.withholding.stopped'), { testId: 'withholding-stopped' })
  } catch (error) {
    toast.error(t(withholdingErrorKey(error)))
  }
  await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
  busy.value = false
  stopping.value = false
}
</script>

<template>
  <Card v-if="current || available" class="py-4 sm:py-6" data-testid="lease-withholding">
    <CardHeader class="px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t('leases.detail.withholding.title') }}</h2>
      </CardTitle>
    </CardHeader>
    <CardContent class="grid justify-items-start gap-3 px-4 text-sm sm:px-6">
      <div class="grid gap-0.5">
        <p data-testid="withholding-status">{{ status }}</p>
        <p v-if="rateHint" class="text-muted-foreground" data-testid="withholding-rate">
          {{ rateHint }}
        </p>
      </div>
      <!-- Hidden while the dialog asks, so the number is asked for once. -->
      <RenterTaxNumberPrompt
        v-if="current && lease.renter_id && !editing"
        :renter-id="lease.renter_id"
      />
      <div v-if="canEdit" class="flex flex-wrap gap-2">
        <Button
          v-if="available"
          variant="outline"
          size="sm"
          data-testid="withholding-edit"
          @click="editing = true"
        >
          {{ t('leases.detail.withholding.change') }}
        </Button>
        <Button
          v-if="current"
          variant="outline"
          size="sm"
          data-testid="withholding-stop"
          @click="stopping = true"
        >
          {{ t('leases.detail.withholding.stop') }}
        </Button>
      </div>
    </CardContent>
    <LeaseWithholdingDialog
      v-if="editing"
      :lease="lease"
      :requires-tax-number="rule.data.value?.rule?.requires_renter_tax_number === true"
      @close="editing = false"
    />
    <ConfirmActionDialog
      :open="stopping"
      :title="t('leases.detail.withholding.stopTitle')"
      :description="t('leases.detail.withholding.stopDescription')"
      :confirm-label="t('leases.detail.withholding.stop')"
      :pending="busy"
      destructive
      @confirm="stop"
      @cancel="stopping = false"
    />
  </Card>
</template>
