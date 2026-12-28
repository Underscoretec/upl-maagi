<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQuery } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import FormSection from '@/components/FormSection.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import type { ApiEngagement } from '@/features/engagements/types'
import { todayUtc } from '@/features/engagements/display'
import LeaseAdditionalTerms from '@/features/leases/create/components/LeaseAdditionalTerms.vue'
import LeaseExtraTerms from '@/features/leases/create/components/LeaseExtraTerms.vue'
import LeaseFirstInvoicePreview from '@/features/leases/create/components/LeaseFirstInvoicePreview.vue'
import LeaseTermsSections from '@/features/leases/create/components/LeaseTermsSections.vue'
import LeaseUnitField from '@/features/leases/create/components/LeaseUnitField.vue'
import { useFirstInvoicePreview } from '@/features/leases/create/composables/useFirstInvoicePreview'
import {
  agencyTermsFrom,
  defaultEndDate,
  emptyLeaseForm,
  keepSavedTerms,
  leaseDateLimits,
  leaseFormSchema,
  leaseToFormValues,
  toCreateLeasePayload,
  type FirstPaymentDefaults,
  type LeaseFormValues,
} from '@/features/leases/create/schema'
import { getFinancialDefaults, leaseKeys } from '@/features/leases/api'
import type { ApiFirstInvoicePreview, ApiLease } from '@/features/leases/types'
import { toTypedSchema } from '@/lib/zodSchema'
import { actOnProforma, prospectErrorKey, saveLeaseTerms } from '../api'
import { toDay } from '../display'
import type { ApiProforma, ApiProspectDetail, ProformaStatus } from '../types'
import ProformaPanel from './ProformaPanel.vue'
import { useToast } from '@/composables/useToast'

/**
 * The terms offered to an approved prospect, as on New Lease but without the
 * renter (linked when the prospect becomes one): where, when, the rent and
 * the fees, with the first payment previewed live. Editable while the
 * proforma is a draft (or closed, which starts the next version); once sent
 * it is locked until revised. The panel beside it carries the next steps.
 */
const props = defineProps<{
  prospect: ApiProspectDetail
  proforma: ApiProforma
  /** The draft lease holding the saved terms, if any. */
  lease: ApiLease | null
  currency: string
  rules: ApiFirstInvoicePreview
  /** Active rental engagements of the prospect's properties. */
  options: ApiEngagement[]
  canApprove: boolean
}>()
const emit = defineEmits<{ changed: [ApiProforma]; leaseCreated: [] }>()

const { t } = useI18n()
const today = todayUtc()
const defaults: FirstPaymentDefaults = {
  depositMonths: props.rules.deposit_months,
  prepaidMonths: props.rules.prepaid_months,
}

/** The agency's payment terms, for the terms the offer leaves as they are. */
const financial = useQuery({
  queryKey: leaseKeys.financialDefaults(),
  queryFn: ({ signal }) => getFinancialDefaults(signal),
})

/** A fresh offer starts from what the prospect asked for. */
function startingValues(): LeaseFormValues {
  if (props.lease) return leaseToFormValues(props.lease, props.currency, defaults)
  const desired = toDay(props.prospect.desired_move_date)
  const start = desired && desired >= leaseDateLimits(today).earliestStart ? desired : ''
  const only = props.options.length === 1 ? props.options[0] : undefined
  return {
    ...emptyLeaseForm(),
    engagement_id: only?.id ?? '',
    property_id: only?.property_id ?? '',
    start_date: start,
    // A lease usually runs a year (as New Lease suggests once a start is picked).
    end_date: start ? defaultEndDate(start) : '',
    deposit_months: String(defaults.depositMonths),
    prepaid_months: String(defaults.prepaidMonths),
  }
}

const { handleSubmit, values, meta, isSubmitting, resetForm } = useForm({
  validationSchema: toTypedSchema(
    leaseFormSchema({
      currency: props.currency,
      defaultDepositMonths: defaults.depositMonths,
      today,
      requireRenter: false,
    }),
  ),
  initialValues: startingValues(),
  keepValuesOnUnmount: true,
})

const OPEN_FOR_EDIT: (ProformaStatus | null)[] = [
  null,
  'draft',
  'superseded',
  'expired',
  'withdrawn',
]
const editable = computed(() => OPEN_FOR_EDIT.includes(props.proforma.current?.status ?? null))

const moreOpen = ref(false)
const errorKey = ref<string | null>(null)
const saved = ref(false)
const guard = useLeaveGuard(
  computed(() => editable.value && meta.value.dirty && !isSubmitting.value),
)

const { preview, waitingForRent, feeRules, feeNames } = useFirstInvoicePreview(
  values,
  props.currency,
  props.rules,
)

/** Save the terms, then send them to the prospect when asked. */
function save(send: boolean) {
  return handleSubmit(
    async (v) => {
      errorKey.value = null
      saved.value = false
      let view: ApiProforma
      const terms = agencyTermsFrom(financial.data.value)
      const payload = toCreateLeasePayload(v, props.currency, { ...defaults, terms }, false)
      try {
        view = await saveLeaseTerms(
          props.prospect.id,
          props.lease ? keepSavedTerms(payload, v, props.currency, props.lease) : payload,
        )
      } catch (error) {
        errorKey.value = prospectErrorKey(error)
        window.scrollTo({ top: 0, behavior: 'smooth' })
        return
      }
      resetForm({ values: v })
      emit('changed', view)
      if (!send) {
        saved.value = true
        return
      }
      try {
        emit('changed', await actOnProforma(props.prospect.id, 'issue'))
      } catch (error) {
        errorKey.value = prospectErrorKey(error)
        window.scrollTo({ top: 0, behavior: 'smooth' })
      }
      // A refused field may sit in the closed section: show it.
    },
    () => (moreOpen.value = true),
  )()
}

function onLeaseCreated() {
  guard.release()
  emit('leaseCreated')
}

useToast().follow(
  () => saved.value && !meta.value.dirty && !errorKey.value,
  () => ({ message: t('prospects.proforma.saved'), testId: 'proforma-saved' }),
  () => (saved.value = false),
)
</script>

<template>
  <div class="grid gap-5">
    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="proforma-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_22rem]">
      <form class="grid min-w-0 gap-5" novalidate data-testid="proforma-form" @submit.prevent>
        <fieldset :disabled="!editable || isSubmitting" class="grid min-w-0 gap-5">
          <legend class="sr-only">{{ t('prospects.lease.title') }}</legend>
          <FormSection
            :title="t('leases.form.sections.property')"
            :description="t('prospects.lease.propertyDescription')"
          >
            <LeaseUnitField :options="options" />
          </FormSection>

          <LeaseTermsSections
            :currency="currency"
            :defaults="defaults"
            :fee-rules="feeRules"
            :fee-names="feeNames"
          />

          <!-- No rent withholding in an offer: it is set on the lease. -->
          <LeaseExtraTerms :currency="currency" no-withholding :commission-kept="!!props.lease" />

          <LeaseAdditionalTerms v-model:open="moreOpen" :currency="currency" />
        </fieldset>

        <div v-if="editable" class="flex flex-wrap items-center justify-end gap-2">
          <Button variant="outline" class="rounded-full" as-child>
            <RouterLink :to="{ name: 'agency.prospects.view', params: { id: prospect.id } }">
              {{ t('common.cancel') }}
            </RouterLink>
          </Button>
          <Button
            type="button"
            variant="outline"
            class="rounded-full"
            :disabled="isSubmitting"
            data-testid="proforma-save"
            @click="save(false)"
          >
            {{ t('prospects.proforma.actions.save') }}
          </Button>
          <Button
            type="button"
            class="rounded-full"
            :disabled="isSubmitting"
            data-testid="proforma-send"
            @click="save(true)"
          >
            <Spinner v-if="isSubmitting" />
            {{ t('prospects.proforma.actions.send') }}
          </Button>
        </div>
        <p v-else class="text-sm text-muted-foreground" data-testid="proforma-locked">
          {{ t('prospects.proforma.locked') }}
        </p>
      </form>

      <div class="grid gap-5 lg:sticky lg:top-4">
        <ProformaPanel
          :prospect-id="prospect.id"
          :proforma="proforma"
          :currency="currency"
          :can-approve="canApprove"
          :can-create-lease="prospect.status === 'approved'"
          :dirty="editable && meta.dirty"
          @changed="emit('changed', $event)"
          @lease-created="onLeaseCreated"
        />
        <LeaseFirstInvoicePreview
          :frequency="values.payment_frequency === 'default' ? undefined : values.payment_frequency"
          :due-day="values.due_day ? Number(values.due_day) : undefined"
          :preview="waitingForRent ? rules : preview.data.value"
          :waiting-for-rent="waitingForRent"
          :loading="preview.isPending.value"
          :error="preview.isError.value"
          :updating="preview.isFetching.value"
          @retry="preview.refetch()"
        />
      </div>
    </div>

    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
