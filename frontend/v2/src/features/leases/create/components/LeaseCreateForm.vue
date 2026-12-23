<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQuery, useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { todayUtc } from '@/features/engagements/display'
import type { ApiEngagement } from '@/features/engagements/types'
import { propertyKeys } from '@/features/properties/api'
import { toTypedSchema } from '@/lib/zodSchema'
import {
  addLeaseParty,
  createLease,
  createLeaseErrorKey,
  getEffectiveCommission,
  leaseKeys,
} from '../../api'
import { leaseCreatedNotice } from '../../created'
import type { ApiRenterOption } from '../../types'
import {
  directLeaseSchema,
  emptyDirectLease,
  resolveDefaultCommission,
  toDirectLeasePayload,
  type DirectLeaseDefaults,
} from '../direct'
import LeaseAdditionalTermsSection from './direct/LeaseAdditionalTermsSection.vue'
import LeaseChargesSection from './direct/LeaseChargesSection.vue'
import LeaseDirectSummary from './direct/LeaseDirectSummary.vue'
import LeaseFinancialSection from './direct/LeaseFinancialSection.vue'
import LeasePartiesSection from './direct/LeasePartiesSection.vue'
import LeasePaymentTermsSection from './direct/LeasePaymentTermsSection.vue'
import LeaseTypeTermsSection from './direct/LeaseTypeTermsSection.vue'

/**
 * New Lease (the old app's direct lease): parties and property, type and
 * term, payment terms, rent, deposit and commission, charges and fees, and
 * optional terms. It is created as a draft with no first invoice: billing
 * starts with the first rent period. The contract, signing and activation
 * follow on the lease's page.
 */
const props = defineProps<{
  currency: string
  defaults: DirectLeaseDefaults
}>()

const { t } = useI18n()
const router = useRouter()
const queryClient = useQueryClient()
const today = todayUtc()

const { handleSubmit, values, meta, isSubmitting } = useForm({
  validationSchema: toTypedSchema(directLeaseSchema({ currency: props.currency, today })),
  initialValues: emptyDirectLease(today, props.defaults),
  // Sections fold and pickers unmount as choices change: keep what was entered.
  keepValuesOnUnmount: true,
})

const errorKey = ref<string | null>(null)
const guard = useLeaveGuard(computed(() => meta.value.dirty && !isSubmitting.value))

const renter = ref<ApiRenterOption | null>(null)
const engagement = ref<ApiEngagement | null>(null)
const renterType = computed(() => {
  if (values.as_draft) return undefined
  if (values.renter_mode === 'new') return values.new_renter?.renter_type
  if (values.renter_mode === 'existing') return renter.value?.renter_type
  return undefined
})

// --- the commission billing would apply: an authored rule, else the engagement's ---------
const chain = computed(() => ({
  propertyId: values.property_id ?? '',
  unitId: values.unit_id || undefined,
  engagementId: values.engagement_id || undefined,
}))
const rule = useQuery({
  queryKey: computed(() => leaseKeys.commission(chain.value)),
  queryFn: ({ signal }) => getEffectiveCommission(chain.value, signal),
  enabled: computed(() => !!chain.value.propertyId),
  retry: false,
})
const defaultCommission = computed(() => {
  if (!chain.value.propertyId || !engagement.value) return undefined
  if (rule.isPending.value) return undefined
  return resolveDefaultCommission(rule.data.value ?? null, engagement.value, props.currency)
})

const submit = handleSubmit(async (formValues) => {
  errorKey.value = null
  const { payload, parties } = toDirectLeasePayload(formValues, {
    currency: props.currency,
    defaultCommission: defaultCommission.value ?? null,
    defaultGraceDays: props.defaults.graceDays,
    labels: {
      fee: t('leases.form.recurringFees.fee'),
      discount: t('leases.form.recurringFees.discount'),
    },
  })
  let lease
  try {
    lease = await createLease(payload)
  } catch (error) {
    errorKey.value = createLeaseErrorKey(error)
    window.scrollTo({ top: 0, behavior: 'smooth' })
    return
  }
  // The other renters go on once the lease exists (POST /leases/:id/parties).
  const added = await Promise.allSettled(parties.map((party) => addLeaseParty(lease.id, party)))
  const partiesFailed = added.filter((r) => r.status === 'rejected').length
  guard.release()
  // The unit is now reserved and the renter has a lease: their lists reload.
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: leaseKeys.all }),
    queryClient.invalidateQueries({ queryKey: propertyKeys.all }),
    queryClient.invalidateQueries({ queryKey: ['renters'] }),
  ])
  leaseCreatedNotice.value = { id: lease.id, leaseNumber: lease.lease_number, partiesFailed }
  await router.push({ name: 'agency.leases.view', params: { id: lease.id } })
})
</script>

<template>
  <div class="grid gap-5">
    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="lease-form-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
      <form class="grid min-w-0 gap-5" novalidate data-testid="lease-form" @submit="submit">
        <LeasePartiesSection v-model:renter="renter" v-model:engagement="engagement" />
        <LeaseTypeTermsSection :renter-type="renterType" />
        <LeasePaymentTermsSection
          v-if="values.lease_type !== 'commercial'"
          :default-grace-days="defaults.graceDays"
        />
        <LeaseFinancialSection
          :currency="currency"
          :default-deposit-months="defaults.depositMonths"
          :default-custody="defaults.custody"
          :default-commission="defaultCommission"
        />
        <LeaseChargesSection :currency="currency" />
        <LeasePaymentTermsSection
          v-if="values.lease_type === 'commercial'"
          :default-grace-days="defaults.graceDays"
        />
        <LeaseAdditionalTermsSection :currency="currency" />

        <div class="flex flex-wrap items-center justify-end gap-3">
          <p class="mr-auto text-xs text-muted-foreground">{{ t('leases.form.footer') }}</p>
          <Button variant="outline" class="rounded-full" as-child>
            <RouterLink :to="{ name: 'agency.leases' }">{{ t('leases.form.cancel') }}</RouterLink>
          </Button>
          <Button
            type="submit"
            class="rounded-full"
            :disabled="isSubmitting"
            data-testid="lease-form-submit"
          >
            <Spinner v-if="isSubmitting" />
            {{ t('leases.form.submitDirect') }}
          </Button>
        </div>
      </form>

      <LeaseDirectSummary
        :values="values"
        :currency="currency"
        :default-deposit-months="defaults.depositMonths"
        :default-commission="defaultCommission"
      />
    </div>

    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
