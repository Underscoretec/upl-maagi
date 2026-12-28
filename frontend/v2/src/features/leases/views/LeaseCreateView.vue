<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { useCurrentAgency } from '@/features/agency/useAgencyCurrency'
import { getFinancialDefaults, leaseKeys, previewFirstInvoice } from '../api'
import LeaseCreateForm from '../create/components/LeaseCreateForm.vue'
import { agencyTermsFrom } from '../create/schema'
import type { FirstInvoicePreviewInput } from '../types'

/**
 * Leasing → Leases → New lease. The form needs the agency's currency and its
 * first-payment rules (deposit and advance in months, catalog fees) before it
 * can start: both are loaded first.
 */
const { t, locale } = useI18n()

const agency = useCurrentAgency()
const currency = computed(() => agency.data.value?.currency || null)

const rulesInput = computed<FirstInvoicePreviewInput>(() => ({
  currency: currency.value ?? '',
  leaseType: 'residential',
}))
const rules = useQuery({
  queryKey: computed(() => leaseKeys.firstInvoice(rulesInput.value, locale.value)),
  queryFn: ({ signal }) => previewFirstInvoice(rulesInput.value, signal),
  enabled: computed(() => !!currency.value),
})

/** The agency's payment terms, for a lease that leaves them as they are. Not waited for: without them the form keeps the server's defaults. */
const financial = useQuery({
  queryKey: leaseKeys.financialDefaults(),
  queryFn: ({ signal }) => getFinancialDefaults(signal),
})
const terms = computed(() => agencyTermsFrom(financial.data.value))
/** The agency has no currency set: nothing can be priced. */
const noCurrency = computed(() => agency.isSuccess.value && !currency.value)
const failed = computed(() => agency.isError.value || rules.isError.value)

function retry() {
  if (agency.isError.value) void agency.refetch()
  else void rules.refetch()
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
      <p class="text-sm text-muted-foreground">{{ t('leases.form.description') }}</p>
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

    <LeaseCreateForm
      v-else-if="currency && rules.data.value"
      :currency="currency"
      :rules="rules.data.value"
      :terms="terms"
    />

    <div v-else class="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]" aria-busy="true">
      <div class="grid gap-5">
        <Skeleton v-for="n in 3" :key="n" class="h-40 rounded-xl" />
      </div>
      <Skeleton class="h-64 rounded-xl" />
    </div>
  </div>
</template>
