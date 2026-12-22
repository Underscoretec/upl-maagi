<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import FormSection from '@/components/FormSection.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { todayUtc } from '@/features/engagements/display'
import { propertyKeys } from '@/features/properties/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { createLease, createLeaseErrorKey, leaseKeys } from '../../api'
import { leaseCreatedNotice } from '../../created'
import { leaseRelease } from '../../release'
import type { ApiFirstInvoicePreview } from '../../types'
import { useFirstInvoicePreview } from '../composables/useFirstInvoicePreview'
import {
  emptyLeaseForm,
  leaseFormSchema,
  toCreateLeasePayload,
  type FirstPaymentDefaults,
} from '../schema'
import LeaseFirstInvoicePreview from './LeaseFirstInvoicePreview.vue'
import LeaseRenterField from './LeaseRenterField.vue'
import LeaseTermsSections from './LeaseTermsSections.vue'
import LeaseUnitField from './LeaseUnitField.vue'

/**
 * New Lease: where, who, when, the rent and what the renter pays first. The
 * lease is created as a draft; signing, the first payment and activation
 * follow on its page. The first payment is previewed live from the agency's
 * rules as the form changes.
 */
const props = defineProps<{
  currency: string
  /** The agency's rules with no rent yet: the defaults, the billing rhythm, the catalog fees. */
  rules: ApiFirstInvoicePreview
}>()
const defaults: FirstPaymentDefaults = {
  depositMonths: props.rules.deposit_months,
  prepaidMonths: props.rules.prepaid_months,
}

const { t } = useI18n()
const router = useRouter()
const queryClient = useQueryClient()
const allowNewRenter = leaseRelease.newRenterInline

const today = todayUtc()

const { handleSubmit, values, meta, isSubmitting } = useForm({
  validationSchema: toTypedSchema(
    leaseFormSchema({
      currency: props.currency,
      defaultDepositMonths: defaults.depositMonths,
      today,
    }),
  ),
  initialValues: {
    ...emptyLeaseForm(),
    deposit_months: String(defaults.depositMonths),
    prepaid_months: String(defaults.prepaidMonths),
  },
  // The lists and the new-renter inputs unmount as choices change: keep what was entered.
  keepValuesOnUnmount: true,
})

const errorKey = ref<string | null>(null)
const guard = useLeaveGuard(computed(() => meta.value.dirty && !isSubmitting.value))

// --- the live first-payment preview ------------------------------------------------
const { preview, waitingForRent, feeRules, feeNames } = useFirstInvoicePreview(
  values,
  props.currency,
  props.rules,
)

const submit = handleSubmit(async (formValues) => {
  errorKey.value = null
  let lease
  try {
    lease = await createLease(toCreateLeasePayload(formValues, props.currency, defaults))
  } catch (error) {
    errorKey.value = createLeaseErrorKey(error)
    window.scrollTo({ top: 0, behavior: 'smooth' })
    return
  }
  guard.release()
  // The unit is now reserved and the renter has a lease: their lists reload.
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: leaseKeys.all }),
    queryClient.invalidateQueries({ queryKey: propertyKeys.all }),
    queryClient.invalidateQueries({ queryKey: ['renters'] }),
  ])
  leaseCreatedNotice.value = { id: lease.id, leaseNumber: lease.lease_number }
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
        <FormSection
          :title="t('leases.form.sections.property')"
          :description="t('leases.form.propertyDescription')"
        >
          <LeaseUnitField />
        </FormSection>

        <FormSection :title="t('leases.form.sections.renter')">
          <LeaseRenterField :allow-new="allowNewRenter" />
        </FormSection>

        <LeaseTermsSections
          :currency="currency"
          :defaults="defaults"
          :fee-rules="feeRules"
          :fee-names="feeNames"
        />

        <div class="flex flex-wrap items-center justify-end gap-2">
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
            {{ t('leases.form.submit') }}
          </Button>
        </div>
      </form>

      <LeaseFirstInvoicePreview
        :preview="waitingForRent ? rules : preview.data.value"
        :waiting-for-rent="waitingForRent"
        :loading="preview.isPending.value"
        :error="preview.isError.value"
        :updating="preview.isFetching.value"
        @retry="preview.refetch()"
      />
    </div>

    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
