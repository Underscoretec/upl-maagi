<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useCurrentAgency } from '@/features/agency/useAgencyCurrency'
import { getDepositCustodyDefault, getFinancialDefaults, leaseKeys } from '../api'
import LeaseCreateForm from '../create/components/LeaseCreateForm.vue'
import type { DirectLeaseDefaults } from '../create/direct'
import { BILLING_BASES, PAYMENT_FREQUENCIES, type PaymentFrequency } from '../types'

/**
 * Leasing → Leases → New lease. The form needs the agency's currency and its
 * payment terms and deposit (GET /settings/financial/effective) before it can
 * start; who holds a deposit by default comes from the agency's config (the
 * agency holds it when that can't be read, as in the old app).
 */
const { t } = useI18n()

const agency = useCurrentAgency()
const currency = computed(() => agency.data.value?.currency || null)

const financial = useQuery({
  queryKey: leaseKeys.financialDefaults(),
  queryFn: ({ signal }) => getFinancialDefaults(signal),
})
const custody = useQuery({
  queryKey: leaseKeys.custodyDefault(),
  queryFn: ({ signal }) => getDepositCustodyDefault(signal),
  retry: false,
})

const defaults = computed<DirectLeaseDefaults | null>(() => {
  const data = financial.data.value
  if (!data || custody.isPending.value) return null
  const pp = data.payment_profile?.effective ?? {}
  const fp = data.first_payment?.effective ?? {}
  return {
    frequency: (PAYMENT_FREQUENCIES as readonly string[]).includes(pp.frequency ?? '')
      ? (pp.frequency as PaymentFrequency)
      : 'monthly',
    basis: pp.basis === 'arrears' ? 'arrears' : BILLING_BASES[0],
    dueDay: typeof pp.due_day === 'number' && pp.due_day > 0 ? Math.min(28, pp.due_day) : 1,
    graceDays: typeof pp.grace_days === 'number' ? pp.grace_days : null,
    depositMonths: typeof fp.deposit_months === 'number' ? fp.deposit_months : 0,
    custody: custody.data.value ?? 'held_by_agency',
  }
})

/** The agency has no currency set: nothing can be priced. */
const noCurrency = computed(() => agency.isSuccess.value && !currency.value)
const failed = computed(() => agency.isError.value || financial.isError.value)

function retry() {
  if (agency.isError.value) void agency.refetch()
  if (financial.isError.value) void financial.refetch()
}
</script>

<template>
  <div class="mx-auto grid w-full max-w-6xl gap-5 py-2">
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.leases' }" data-testid="lease-form-back">
        <ArrowLeft />
        {{ t('agency.nav.pages.leases') }}
      </RouterLink>
    </Button>

    <header class="grid gap-1">
      <h1 class="text-2xl font-semibold tracking-tight">{{ t('leases.form.title') }}</h1>
      <p class="text-sm text-muted-foreground">{{ t('leases.form.directDescription') }}</p>
    </header>

    <Alert
      v-if="noCurrency"
      variant="destructive"
      role="alert"
      data-testid="lease-form-no-currency"
    >
      <CircleAlert />
      <AlertDescription>{{ t('leases.form.errors.noCurrency') }}</AlertDescription>
    </Alert>

    <Alert
      v-else-if="failed"
      variant="destructive"
      role="alert"
      data-testid="lease-form-load-error"
    >
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t('leases.form.errors.load') }}
        <Button variant="outline" size="sm" data-testid="lease-form-retry" @click="retry">
          {{ t('common.retry') }}
        </Button>
      </AlertDescription>
    </Alert>

    <LeaseCreateForm v-else-if="currency && defaults" :currency="currency" :defaults="defaults" />

    <div v-else class="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]" aria-busy="true">
      <div class="grid gap-5">
        <Skeleton v-for="n in 3" :key="n" class="h-40 rounded-xl" />
      </div>
      <Skeleton class="h-64 rounded-xl" />
    </div>
  </div>
</template>
