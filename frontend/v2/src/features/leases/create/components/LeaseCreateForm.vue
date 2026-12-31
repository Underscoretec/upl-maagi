<script setup lang="ts">
import { computed, ref, shallowRef, nextTick, useTemplateRef, watch } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/features/auth/store'
import { useRoute, useRouter } from 'vue-router'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import FormSection from '@/components/FormSection.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { todayUtc } from '@/features/engagements/display'
import { agencyFigures, useCurrentAgency } from '@/features/agency/useAgencyCurrency'
import { propertyKeys } from '@/features/properties/api'
import { toTypedSchema } from '@/lib/zodSchema'
import {
  createLease,
  createLeaseRenter,
  createRenterErrorKey,
  createLeaseErrorKey,
  createLeaseRefusedField,
  leaseKeys,
} from '../../api'
import { leaseCreatedNotice } from '../../created'
import { leaseRelease } from '../../release'
import type { ApiFirstInvoicePreview } from '../../types'
import { useFirstInvoicePreview } from '../composables/useFirstInvoicePreview'
import {
  emptyLeaseForm,
  leaseFormSchema,
  toCreateLeasePayload,
  type AgencyTerms,
  type FirstPaymentDefaults,
} from '../schema'
import { addLeaseExtras } from '../afterCreate'
import LeaseAdditionalTerms from './LeaseAdditionalTerms.vue'
import LeaseExtraTerms from './LeaseExtraTerms.vue'
import { isRenterId } from '@/features/renters/api'
import { useUiSchema } from '@/features/renters/composables/useCountryForms'
import { asksPostalAddress } from '@/features/renters/countryForms'
import { isPersonType } from '@/features/renters/types'
import LeaseFirstInvoicePreview from './LeaseFirstInvoicePreview.vue'
import LeaseRenterField from './LeaseRenterField.vue'
import { useRenterTaxNumberRule } from '../composables/useRenterTaxNumberRule'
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
  /** The agency's payment terms, for the terms the form leaves as they are. */
  terms?: AgencyTerms
}>()
const defaults: FirstPaymentDefaults = {
  depositMonths: props.rules.deposit_months,
  prepaidMonths: props.rules.prepaid_months,
}

const { t } = useI18n()
const router = useRouter()
const toast = useToast()
const route = useRoute()
const queryClient = useQueryClient()
const auth = useAuthStore()
const allowNewRenter = leaseRelease.newRenterInline && auth.can('renters:create')
/** A renter already saved by an attempt whose lease then failed: never saved twice. */
const savedRenter = shallowRef<{ email: string; id: string } | null>(null)

const today = todayUtc()
// Read through a getter: the form's values (the start date) come after useForm.
const startDay = ref('')
const renterTaxNumber = useRenterTaxNumberRule(startDay)
const agency = useCurrentAgency()
const postalSchema = useUiSchema('postal_address')
const renterAsksAddress = (renterType: string) =>
  asksPostalAddress(postalSchema.data.value, isPersonType(renterType))

const { handleSubmit, values, meta, isSubmitting, setFieldError } = useForm({
  validationSchema: toTypedSchema(
    leaseFormSchema({
      currency: props.currency,
      defaultDepositMonths: defaults.depositMonths,
      today,
      renterTaxNumber: () => renterTaxNumber.value,
      renterAsksAddress,
    }),
  ),
  initialValues: {
    ...emptyLeaseForm(),
    renter_id: isRenterId(route.query.renterId) ? route.query.renterId : '',
    deposit_months: String(defaults.depositMonths),
    prepaid_months: String(defaults.prepaidMonths),
  },
  // The lists and the new-renter inputs unmount as choices change: keep what was entered.
  keepValuesOnUnmount: true,
})

watch(
  () => values.start_date,
  (day) => (startDay.value = day ?? ''),
  { immediate: true },
)

const errorKey = ref<string | null>(null)

// --- what is wrong, and where ----------------------------------------------------
const form = useTemplateRef<HTMLFormElement>('form')
const moreOpen = ref(false)
const problems = shallowRef<{ label: string; message: string; item: HTMLElement }[]>([])

/** Reads the fields showing a message, so the top of the form can name them. */
async function listProblems() {
  await nextTick()
  const items = form.value?.querySelectorAll<HTMLElement>('[data-slot="form-item"]') ?? []
  problems.value = [...items].flatMap((item) => {
    const message = item.querySelector(':scope > [data-slot="form-message"]')?.textContent?.trim()
    const label = item.querySelector('[data-slot="form-label"]')?.textContent?.replace('*', '')
    return message ? [{ label: label?.trim() ?? '', message, item }] : []
  })
}

async function goTo(item: HTMLElement) {
  if (item.closest('[data-slot="collapsible-content"]')) moreOpen.value = true
  await nextTick()
  item.scrollIntoView?.({ behavior: 'smooth', block: 'center' })
  item.querySelector<HTMLElement>('input, button, textarea')?.focus({ preventScroll: true })
}
const guard = useLeaveGuard(computed(() => meta.value.dirty && !isSubmitting.value))

// --- the live first-payment preview ------------------------------------------------
const { preview, waitingForRent, feeRules, feeNames } = useFirstInvoicePreview(
  values,
  props.currency,
  props.rules,
)

const submit = handleSubmit(
  async (formValues) => {
    errorKey.value = null
    problems.value = []
    const fail = (key: string) => {
      errorKey.value = key
      window.scrollTo({ top: 0, behavior: 'smooth' })
    }
    const payload = toCreateLeasePayload(formValues, props.currency, {
      ...defaults,
      terms: props.terms,
      renterAddress: {
        asks: renterAsksAddress,
        country: agencyFigures(agency.data.value).country,
      },
    })
    const { new_renter: newRenter, ...body } = payload
    if (newRenter) {
      if (savedRenter.value?.email !== newRenter.email) {
        try {
          const id = await createLeaseRenter(newRenter)
          savedRenter.value = { email: newRenter.email, id }
        } catch (error) {
          return fail(createRenterErrorKey(error))
        }
        await queryClient.invalidateQueries({ queryKey: ['renters'] })
      }
      body.renter_id = savedRenter.value.id
    }
    let lease
    try {
      lease = await createLease(body)
    } catch (error) {
      const field = createLeaseRefusedField(error)
      if (!field) return fail(createLeaseErrorKey(error))
      setFieldError(field, `leases.form.refused.${field}`)
      await listProblems()
      const first = problems.value[0]
      // A field not on screen (a draft has no renter): say it at the top.
      if (!first) return fail(`leases.form.refused.${field}`)
      return goTo(first.item)
    }
    guard.release()
    const missed = await addLeaseExtras(lease.id, formValues)
    if (missed) toast.warning(t('leases.form.extrasFailed'))
    // The unit is now reserved and the renter has a lease: their lists reload.
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: leaseKeys.all }),
      queryClient.invalidateQueries({ queryKey: propertyKeys.all }),
      queryClient.invalidateQueries({ queryKey: ['renters'] }),
    ])
    leaseCreatedNotice.value = { id: lease.id, leaseNumber: lease.lease_number }
    await router.push({ name: 'agency.leases.view', params: { id: lease.id } })
  },
  async () => {
    errorKey.value = null
    await listProblems()
    if (problems.value[0]) await goTo(problems.value[0].item)
  },
)
</script>

<template>
  <div class="grid gap-5">
    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="lease-form-error">
      <CircleAlert />
      <AlertDescription>
        {{ t(errorKey) }}
        <p v-if="savedRenter">{{ t('leases.form.renterSaved') }}</p>
      </AlertDescription>
    </Alert>

    <Alert
      v-if="problems.length"
      variant="destructive"
      role="alert"
      data-testid="lease-form-problems"
    >
      <CircleAlert />
      <AlertDescription>
        <p>{{ t('leases.form.problems') }}</p>
        <ul class="grid justify-items-start gap-1">
          <li v-for="(problem, i) in problems" :key="i">
            <Button
              type="button"
              variant="link"
              class="h-auto p-0 text-left whitespace-normal text-destructive"
              @click="goTo(problem.item)"
            >
              {{ problem.label ? `${problem.label}: ` : '' }}{{ problem.message }}
            </Button>
          </li>
        </ul>
      </AlertDescription>
    </Alert>

    <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
      <form
        ref="form"
        class="grid min-w-0 gap-5"
        novalidate
        data-testid="lease-form"
        @submit="submit"
      >
        <FormSection
          :title="t('leases.form.sections.property')"
          :description="t('leases.form.propertyDescription')"
        >
          <LeaseUnitField
            :preset-property-id="
              isRenterId(route.query.propertyId) ? route.query.propertyId : undefined
            "
          />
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

        <LeaseExtraTerms :currency="currency" />

        <LeaseAdditionalTerms v-model:open="moreOpen" :currency="currency" />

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
        :frequency="values.payment_frequency === 'default' ? undefined : values.payment_frequency"
        :due-day="values.due_day ? Number(values.due_day) : undefined"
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
