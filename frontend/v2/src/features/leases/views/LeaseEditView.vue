<script setup lang="ts">
import { computed } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { getLease, leaseKeys, previewFirstInvoice } from '../api'
import LeaseEditForm from '../components/LeaseEditForm.vue'
import type { FirstInvoicePreviewInput } from '../types'

/**
 * Leasing → Leases → one lease → Edit. The form needs the lease and the
 * agency's first-payment rules before it can start.
 */
const props = defineProps<{ id: string }>()
const { t, locale } = useI18n()

// Read once per visit: a background reload must not change what edits are compared with.
const lease = useQuery({
  queryKey: computed(() => [...leaseKeys.detail(props.id), 'edit']),
  queryFn: ({ signal }) => getLease(props.id, signal),
  refetchOnWindowFocus: false,
  gcTime: 0,
})
const currency = computed(() => lease.data.value?.monthly_rent.currency ?? '')
const rulesInput = computed<FirstInvoicePreviewInput>(() => ({
  currency: currency.value,
  leaseType: 'residential',
}))
const rules = useQuery({
  queryKey: computed(() => leaseKeys.firstInvoice(rulesInput.value, locale.value)),
  queryFn: ({ signal }) => previewFirstInvoice(rulesInput.value, signal),
  enabled: computed(() => !!currency.value),
})
const failed = computed(() => lease.isError.value || rules.isError.value)

function retry() {
  if (lease.isError.value) void lease.refetch()
  else void rules.refetch()
}
</script>

<template>
  <div class="mx-auto grid w-full max-w-3xl gap-5 py-2">
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.leases.view', params: { id } }">
        <ArrowLeft />
        {{ lease.data.value?.lease_number ?? t('agency.nav.pages.leases') }}
      </RouterLink>
    </Button>

    <h1 class="text-2xl font-semibold tracking-tight">{{ t('leases.detail.edit.pageTitle') }}</h1>

    <Alert v-if="failed" variant="destructive" role="alert" data-testid="lease-edit-load-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t('leases.form.errors.load') }}
        <Button variant="outline" size="sm" @click="retry">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <LeaseEditForm
      v-else-if="lease.data.value && rules.data.value"
      :lease="lease.data.value"
      :rules="rules.data.value"
    />

    <div v-else class="grid gap-5" aria-busy="true">
      <Skeleton v-for="n in 3" :key="n" class="h-40 rounded-xl" />
    </div>
  </div>
</template>
