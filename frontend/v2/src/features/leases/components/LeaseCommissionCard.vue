<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { formatDate, formatMoney } from '@/lib/format'
import {
  deleteCommissionRule,
  getEffectiveCommission,
  leaseKeys,
  listLeaseCommissions,
} from '../api'
import { commissionErrorKey } from '../rates'
import type { ApiCommissionRule, ApiLease } from '../types'
import LeaseCommissionDialog from './LeaseCommissionDialog.vue'

/** The agency's commission on this lease: the rate that applies, and the lease's own rates. */
const props = defineProps<{ lease: ApiLease }>()

const K = 'leases.detail.commission'
const { t, te, locale } = useI18n()
const auth = useAuthStore()
const toast = useToast()
const queryClient = useQueryClient()

const rules = useQuery({
  queryKey: computed(() => [...leaseKeys.all, 'commissions', props.lease.id] as const),
  queryFn: ({ signal }) => listLeaseCommissions(props.lease.id, signal),
})
const effective = useQuery({
  queryKey: computed(() => [...leaseKeys.all, 'commission-effective', props.lease.id] as const),
  queryFn: ({ signal }) => getEffectiveCommission(props.lease, signal),
})

const canEdit = computed(() => auth.can('leases:write') || auth.can('commissions:write'))
/** Newest first; a rate with no start covers the time before the others. */
const own = computed(() =>
  [...(rules.data.value ?? [])].sort((a, b) =>
    (b.effective_from ?? '').localeCompare(a.effective_from ?? ''),
  ),
)

function value(rule: ApiCommissionRule) {
  if (rule.calc_type === 'fixed' && rule.amount) return formatMoney(rule.amount, locale.value)
  if (rule.calc_type === 'percentage')
    return `${new Intl.NumberFormat(locale.value).format(rule.rate_percent ?? 0)} %`
  return t(`${K}.tiered`)
}
function period(rule: ApiCommissionRule) {
  const from = rule.effective_from ? formatDate(rule.effective_from, locale.value) : ''
  const to = rule.effective_to ? formatDate(rule.effective_to, locale.value) : ''
  if (from && to) return t(`${K}.between`, { from, to })
  if (from) return t(`${K}.since`, { from })
  if (to) return t(`${K}.until`, { to })
  return t(`${K}.always`)
}
const source = (rule: ApiCommissionRule) =>
  te(`${K}.sources.${rule.scope}`) ? t(`${K}.sources.${rule.scope}`) : ''

const adding = shallowRef(false)
const removing = shallowRef<ApiCommissionRule | null>(null)
const busy = shallowRef(false)

async function remove() {
  const rule = removing.value
  if (!rule) return
  busy.value = true
  try {
    await deleteCommissionRule(rule.id)
    toast.success(t(`${K}.removed`), { testId: 'commission-removed' })
  } catch (error) {
    toast.error(t(commissionErrorKey(error)))
  }
  await queryClient.invalidateQueries({ queryKey: leaseKeys.all })
  busy.value = false
  removing.value = null
}

function retry() {
  void rules.refetch()
  void effective.refetch()
}
</script>

<template>
  <Card class="py-4 sm:py-6" data-testid="lease-commission">
    <CardHeader class="flex flex-wrap items-center justify-between gap-2 px-4 sm:px-6">
      <CardTitle>
        <h2 class="text-base">{{ t(`${K}.title`) }}</h2>
      </CardTitle>
      <Button
        v-if="canEdit && rules.isSuccess.value"
        variant="outline"
        size="sm"
        data-testid="commission-add"
        @click="adding = true"
      >
        {{ t(`${K}.${own.length ? 'change' : 'set'}`) }}
      </Button>
    </CardHeader>
    <CardContent class="grid gap-3 px-4 text-sm sm:px-6">
      <Skeleton v-if="rules.isPending.value || effective.isPending.value" class="h-10" />
      <div
        v-else-if="rules.isError.value || effective.isError.value"
        class="flex flex-wrap items-center justify-between gap-2"
      >
        <p class="text-muted-foreground" role="alert">{{ t(`${K}.errors.load`) }}</p>
        <Button variant="outline" size="sm" @click="retry">{{ t(`${K}.retry`) }}</Button>
      </div>
      <template v-else>
        <div data-testid="commission-effective">
          <p class="text-muted-foreground">{{ t(`${K}.appliesNow`) }}</p>
          <template v-if="effective.data.value">
            <p class="text-2xl font-semibold">{{ value(effective.data.value) }}</p>
            <p class="text-muted-foreground">{{ source(effective.data.value) }}</p>
          </template>
          <p v-else class="font-medium">{{ t(`${K}.none`) }}</p>
        </div>
        <ul v-if="own.length" class="divide-y border-t">
          <li
            v-for="rule in own"
            :key="rule.id"
            class="flex items-center justify-between gap-3 py-2"
            data-testid="commission-rate-row"
          >
            <div class="min-w-0">
              <p class="font-medium">{{ value(rule) }}</p>
              <p class="text-muted-foreground">{{ period(rule) }}</p>
            </div>
            <Button
              v-if="canEdit"
              variant="ghost"
              size="sm"
              data-testid="commission-remove"
              :aria-label="t(`${K}.removeLabel`, { rate: value(rule) })"
              @click="removing = rule"
            >
              {{ t(`${K}.remove`) }}
            </Button>
          </li>
        </ul>
      </template>
    </CardContent>
    <LeaseCommissionDialog
      v-if="adding"
      :lease-id="lease.id"
      :currency="lease.monthly_rent.currency"
      :has-rates="own.length > 0"
      @close="adding = false"
    />
    <ConfirmActionDialog
      :open="!!removing"
      :title="t(`${K}.removeTitle`)"
      :description="t(`${K}.removeDescription`)"
      :confirm-label="t(`${K}.remove`)"
      :pending="busy"
      destructive
      @confirm="remove"
      @cancel="removing = null"
    />
  </Card>
</template>
