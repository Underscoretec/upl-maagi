<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowLeft, CircleAlert } from '@lucide/vue'
import { useQueries, useQuery, useQueryClient } from '@tanstack/vue-query'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { getCurrentAgency } from '@/features/agency/api'
import { currentAgencyKey } from '@/features/agency/useAgencyCurrency'
import { useAuthStore } from '@/features/auth/store'
import { engagementKeys, listEngagementsOfProperty } from '@/features/engagements/api'
import { getProperty, propertyKeys } from '@/features/properties/api'
import type { ApiEngagement } from '@/features/engagements/types'
import { getLease, leaseKeys, previewFirstInvoice } from '@/features/leases/api'
import type { FirstInvoicePreviewInput } from '@/features/leases/types'
import { isApiError } from '@/lib/api'
import { getProforma, getProspect, proformaKey, prospectKeys } from '../api'
import ProspectLeaseForm from '../components/ProspectLeaseForm.vue'
import { prospectName } from '../display'
import { prospectSavedNotice } from '../notice'
import type { ApiProforma } from '../types'

/**
 * Leasing → Prospects → one prospect → Lease: the terms offered to an
 * approved prospect (the proforma), negotiated to agreement, then the lease.
 * Long, so a page of its own; it needs the prospect, the agency's currency
 * and first-payment rules, the proforma, its draft lease and the prospect's
 * rentable properties before the form can start.
 */
const props = defineProps<{ id: string }>()

const { t, te, locale } = useI18n()
const router = useRouter()
const queryClient = useQueryClient()
const auth = useAuthStore()
const canApprove = computed(() => auth.can('leases:approve_terms'))

const prospect = useQuery({
  queryKey: computed(() => prospectKeys.detail(props.id)),
  queryFn: ({ signal }) => getProspect(props.id, signal),
})
const agency = useQuery({
  queryKey: currentAgencyKey,
  queryFn: () => getCurrentAgency(),
  staleTime: Infinity,
})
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
const proforma = useQuery({
  queryKey: computed(() => proformaKey(props.id)),
  queryFn: ({ signal }) => getProforma(props.id, signal),
})
const leaseId = computed(
  () => proforma.data.value?.current?.lease_id || prospect.data.value?.lease_id || '',
)
const lease = useQuery({
  queryKey: computed(() => leaseKeys.detail(leaseId.value)),
  queryFn: ({ signal }) => getLease(leaseId.value, signal),
  enabled: computed(() => !!leaseId.value),
  // A cancelled or missing draft simply means a fresh offer.
  retry: false,
})

const propertyIds = computed(() => prospect.data.value?.interested_properties ?? [])
const engagementQueries = useQueries({
  queries: computed(() =>
    propertyIds.value.map((propertyId) => ({
      queryKey: engagementKeys.ofProperty(propertyId),
      queryFn: ({ signal }: { signal: AbortSignal }) =>
        listEngagementsOfProperty(propertyId, signal),
    })),
  ),
})
// The property's engagements come without its name and address: read them from the property.
const propertyQueries = useQueries({
  queries: computed(() =>
    propertyIds.value.map((propertyId) => ({
      queryKey: propertyKeys.detail(propertyId),
      queryFn: ({ signal }: { signal: AbortSignal }) => getProperty(propertyId, signal),
    })),
  ),
})
/** Where the prospect can be offered a lease: their properties the agency actively rents out. */
const options = computed<ApiEngagement[]>(() =>
  engagementQueries.value
    .flatMap((q) => q.data ?? [])
    .filter((e) => e.engagement_type === 'rental' && e.status === 'active')
    .map((e) => {
      const property = propertyQueries.value.find((q) => q.data?.id === e.property_id)?.data
      if (!property) return e
      return {
        ...e,
        property_title: e.property_title || property.title,
        property_neighborhood: e.property_neighborhood || property.neighborhood,
        property_city: e.property_city || property.city,
      }
    }),
)

const name = computed(() =>
  prospect.data.value ? prospectName(t, te, prospect.data.value, true) : '',
)

const firstLoad = computed(
  () =>
    prospect.isPending.value ||
    agency.isPending.value ||
    proforma.isPending.value ||
    (!!currency.value && rules.isPending.value) ||
    (!!leaseId.value && lease.isPending.value) ||
    engagementQueries.value.some((q) => q.isPending),
)
/**
 * Only the first load waits: once the form is up it stays, even when saving
 * the terms links a new draft lease that then loads (the form already holds them).
 */
const started = ref(false)
watch(
  firstLoad,
  (busy) => {
    if (!busy) started.value = true
  },
  { immediate: true },
)
const loading = computed(() => !started.value && firstLoad.value)
const loadErrorKey = computed(() => {
  const err = prospect.error.value
  if (prospect.isError.value && isApiError(err) && (err.status === 404 || err.status === 400))
    return 'prospects.errors.notFound'
  if (
    prospect.isError.value ||
    agency.isError.value ||
    proforma.isError.value ||
    rules.isError.value ||
    engagementQueries.value.some((q) => q.isError)
  )
    return 'prospects.errors.loadOne'
  if (agency.isSuccess.value && !currency.value) return 'leases.form.errors.noCurrency'
  return null
})
/** The lease already exists, or the prospect is not approved: nothing to negotiate here. */
const unavailableKey = computed(() => {
  const p = prospect.data.value
  if (!p) return null
  if (proforma.data.value?.current) return null
  if (p.status !== 'approved') return 'prospects.lease.notApproved'
  return null
})

function retry() {
  for (const q of [prospect, agency, proforma, rules]) if (q.isError.value) void q.refetch()
  for (const q of engagementQueries.value) if (q.isError) void q.refetch()
}

function onChanged(view: ApiProforma) {
  queryClient.setQueryData(proformaKey(props.id), view)
  // The prospect only (its proforma is nested under its key and is already fresh).
  void queryClient.invalidateQueries({ queryKey: prospectKeys.detail(props.id), exact: true })
}

async function onLeaseCreated() {
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: prospectKeys.all }),
    queryClient.invalidateQueries({ queryKey: leaseKeys.all }),
  ])
  prospectSavedNotice.value = { id: props.id, action: 'leaseCreated' }
  await router.push({ name: 'agency.prospects.view', params: { id: props.id } })
}
</script>

<template>
  <div class="mx-auto grid w-full max-w-6xl gap-5 py-2">
    <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
      <RouterLink :to="{ name: 'agency.prospects.view', params: { id } }">
        <ArrowLeft />
        {{ name || t('agency.nav.pages.prospects') }}
      </RouterLink>
    </Button>

    <header class="grid gap-1">
      <h1 class="text-2xl font-semibold tracking-tight">{{ t('prospects.lease.title') }}</h1>
      <p class="text-sm text-muted-foreground">
        {{ t('prospects.lease.description', { name }) }}
      </p>
    </header>

    <Alert v-if="loadErrorKey" variant="destructive" role="alert" data-testid="proforma-load-error">
      <CircleAlert />
      <AlertDescription class="flex flex-wrap items-center justify-between gap-3">
        {{ t(loadErrorKey) }}
        <Button variant="outline" size="sm" @click="retry">{{ t('common.retry') }}</Button>
      </AlertDescription>
    </Alert>

    <div v-else-if="loading" class="grid gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]" aria-busy="true">
      <div class="grid gap-5"><Skeleton v-for="n in 3" :key="n" class="h-48 rounded-xl" /></div>
      <Skeleton class="h-72 rounded-xl" />
    </div>

    <Alert v-else-if="unavailableKey" role="status" data-testid="proforma-unavailable">
      <AlertDescription>{{ t(unavailableKey) }}</AlertDescription>
    </Alert>

    <ProspectLeaseForm
      v-else-if="prospect.data.value && proforma.data.value && rules.data.value && currency"
      :prospect="prospect.data.value"
      :proforma="proforma.data.value"
      :lease="lease.data.value ?? null"
      :currency="currency"
      :rules="rules.data.value"
      :options="options"
      :can-approve="canApprove"
      @changed="onChanged"
      @lease-created="onLeaseCreated"
    />
  </div>
</template>
