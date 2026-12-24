<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref } from 'vue'
import { ArrowLeft, ArrowRight, Check, CircleAlert } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import FormSection from '@/components/FormSection.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Spinner } from '@/components/ui/spinner'
import { Stepper, StepperItem, StepperTitle, StepperTrigger } from '@/components/ui/stepper'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { todayUtc } from '@/features/engagements/display'
import { toTypedSchema } from '@/lib/zodSchema'
import { useEditLease } from '../composables/useLeaseActions'
import LeaseAdditionalTerms from '../create/components/LeaseAdditionalTerms.vue'
import LeaseExtraTerms from '../create/components/LeaseExtraTerms.vue'
import LeaseFirstInvoicePreview from '../create/components/LeaseFirstInvoicePreview.vue'
import LeaseTermsSections from '../create/components/LeaseTermsSections.vue'
import LeaseEditReview from './LeaseEditReview.vue'
import { useFirstInvoicePreview } from '../create/composables/useFirstInvoicePreview'
import {
  leaseFormSchema,
  leaseToFormValues,
  type FirstPaymentDefaults,
  type LeaseFormValues,
} from '../create/schema'
import { leaseStatusLabel, leaseUnitLine } from '../display'
import { editErrorKey, leaseChanges } from '../edit'
import type { ApiFirstInvoicePreview, ApiLease } from '../types'

/**
 * Edit Lease, in the old app's steps: parties, basic info, terms, fees,
 * review. The fields are New Lease's; where and who cannot be changed.
 */
const props = defineProps<{ lease: ApiLease; rules: ApiFirstInvoicePreview }>()

const { t, te } = useI18n()
const router = useRouter()
const edit = useEditLease()
const currency = props.lease.monthly_rent.currency
const defaults: FirstPaymentDefaults = {
  depositMonths: props.rules.deposit_months,
  prepaidMonths: props.rules.prepaid_months,
}
const before = leaseToFormValues(props.lease, currency, defaults)

const { handleSubmit, validate, values, meta, isSubmitting } = useForm({
  validationSchema: toTypedSchema(
    leaseFormSchema({
      currency,
      defaultDepositMonths: defaults.depositMonths,
      today: todayUtc(),
      requireRenter: false,
      saved: { start_date: before.start_date, end_date: before.end_date },
    }),
  ),
  initialValues: { ...before },
  keepValuesOnUnmount: true,
})
const { preview, waitingForRent, feeRules, feeNames } = useFirstInvoicePreview(
  values,
  currency,
  props.rules,
)

/** What an edit cannot change, shown where the old app shows it. */
const renter = computed(() => props.lease.renter_name || props.lease.renter_code || '—')
const fixed = computed(() => [
  {
    id: 'property',
    label: t('leases.detail.edit.property'),
    value: props.lease.property_name || t('leases.table.untitledProperty'),
  },
  { id: 'unit', label: t('leases.detail.edit.unit'), value: leaseUnitLine(props.lease, t) || '—' },
  {
    id: 'status',
    label: t('leases.detail.edit.status'),
    value: leaseStatusLabel(t, te, props.lease.status),
  },
])

const moreOpen = ref(true)
const errorKey = ref<string | null>(null)
const done = ref(false)
const guard = useLeaveGuard(computed(() => meta.value.dirty && !isSubmitting.value && !done.value))
const back = { name: 'agency.leases.view', params: { id: props.lease.id } }

// --- the steps ---------------------------------------------------------------------
const STEPS = ['parties', 'basics', 'terms', 'fees', 'review'] as const
type Step = (typeof STEPS)[number]
/** The fields each step shows, by the start of their name. */
const STEP_FIELDS: Partial<Record<Step, string[]>> = {
  basics: [
    'start_date',
    'end_date',
    'lease_type',
    'composition',
    'monthly_',
    'deposit_',
    'prepaid_',
  ],
  terms: [
    'payment_frequency',
    'billing_basis',
    'due_day',
    'grace_days',
    'special_conditions',
    'notice_days',
    'rent_increase',
    'late_fee_amount',
    'utilities',
    'pet',
    'parking_spaces',
  ],
  fees: ['recurring_fees', 'one_time_fees', 'fee_'],
}
const step = ref<Step>('parties')
const number = computed(() => STEPS.indexOf(step.value))
const top = ref<HTMLElement | null>(null)

/** The first step, up to `limit`, holding a field with a message. */
async function firstWrong(limit: number) {
  const names = Object.keys((await validate()).errors)
  return STEPS.slice(0, limit).find((id) =>
    STEP_FIELDS[id]?.some((start) => names.some((name) => name.startsWith(start))),
  )
}

/** Back is always open; going on stops at a step with something to correct. */
async function goTo(target: Step) {
  const to = STEPS.indexOf(target)
  // Parties has nothing to fill in.
  const wrong = to > number.value && to > 1 ? await firstWrong(to) : undefined
  step.value = wrong ?? target
  await nextTick()
  if (wrong) {
    const messages = document.querySelectorAll<HTMLElement>('[data-slot="form-message"]')
    ;[...messages]
      .find((m) => m.textContent?.trim())
      ?.scrollIntoView?.({ behavior: 'smooth', block: 'center' })
  } else top.value?.scrollIntoView?.({ block: 'start' })
}
const next = () => goTo(STEPS[number.value + 1] ?? 'review')
const previous = () => goTo(STEPS[number.value - 1] ?? 'parties')

// --- saving ------------------------------------------------------------------------
let alive = true
onBeforeUnmount(() => (alive = false))

const save = handleSubmit(
  async (formValues) => {
    errorKey.value = null
    const changes = leaseChanges(before, formValues, props.lease, currency, defaults)
    if (Object.keys(changes).length) {
      try {
        await edit.mutateAsync({ leaseId: props.lease.id, changes })
      } catch (error) {
        errorKey.value = editErrorKey(error)
        window.scrollTo({ top: 0, behavior: 'smooth' })
        return
      }
    }
    done.value = true
    guard.release()
    // The user may have left while it saved: don't pull them back.
    if (alive) await router.push(back)
  },
  async () => {
    step.value = (await firstWrong(STEPS.length - 1)) ?? step.value
  },
)
/** Enter on an earlier step goes on; only Review saves. */
const submit = () => (step.value === 'review' ? save() : next())
</script>

<template>
  <div ref="top" class="grid gap-6">
    <nav :aria-label="t('leases.detail.edit.stepsLabel')">
      <Stepper
        :model-value="number + 1"
        :linear="false"
        class="flex w-full items-start gap-0"
        @update:model-value="(n) => n && goTo(STEPS[n - 1]!)"
      >
        <StepperItem
          v-for="(id, index) in STEPS"
          :key="id"
          :step="index + 1"
          class="relative flex-1 flex-col"
        >
          <span
            v-if="index"
            class="absolute top-5 right-[calc(50%+1.25rem)] h-0.5 w-[calc(100%-2.5rem)]"
            :class="index <= number ? 'bg-primary' : 'bg-border'"
            aria-hidden="true"
          />
          <StepperTrigger :data-testid="`lease-edit-step-${id}`">
            <span
              class="flex size-8 items-center justify-center rounded-full border-2 bg-background text-sm font-medium"
              :class="[
                index < number && 'border-primary bg-primary text-primary-foreground',
                index === number && 'border-primary text-primary',
              ]"
            >
              <Check v-if="index < number" class="size-4" aria-hidden="true" />
              <template v-else>{{ index + 1 }}</template>
            </span>
            <StepperTitle
              class="text-xs sm:text-sm"
              :class="index === number ? 'text-primary' : 'font-normal text-muted-foreground'"
            >
              {{ t(`leases.detail.edit.steps.${id}`) }}
            </StepperTitle>
          </StepperTrigger>
        </StepperItem>
      </Stepper>
    </nav>

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="lease-edit-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <form
      class="grid min-w-0 gap-5"
      novalidate
      data-testid="lease-edit-form"
      :data-step="step"
      @submit.prevent="submit"
    >
      <FormSection
        v-show="step === 'parties'"
        :title="t('leases.detail.edit.steps.parties')"
        :description="t('leases.detail.edit.partiesHint')"
      >
        <div class="grid gap-2" data-testid="lease-edit-renter">
          <Label for="lease-edit-renter">{{ t('leases.detail.edit.renter') }}</Label>
          <Input id="lease-edit-renter" :model-value="renter" readonly class="bg-muted/50" />
          <p class="text-sm text-muted-foreground">{{ t('leases.detail.edit.renterFixed') }}</p>
        </div>
      </FormSection>

      <FormSection
        v-show="step === 'basics'"
        :title="t('leases.form.sections.property')"
        :description="t('leases.detail.edit.fixed')"
      >
        <div class="grid gap-4 sm:grid-cols-3" data-testid="lease-edit-fixed">
          <div v-for="item in fixed" :key="item.id" class="grid gap-2">
            <Label :for="`lease-edit-${item.id}`">{{ item.label }}</Label>
            <Input
              :id="`lease-edit-${item.id}`"
              :model-value="item.value"
              readonly
              class="bg-muted/50"
            />
          </div>
        </div>
      </FormSection>

      <!-- Every step stays mounted: what was typed and its messages are kept. -->
      <div v-show="step === 'basics' || step === 'fees'" class="grid gap-5">
        <LeaseTermsSections
          :currency="currency"
          :defaults="defaults"
          :fee-rules="feeRules"
          :fee-names="feeNames"
          :show="step === 'fees' ? ['fees'] : ['term', 'rent']"
        />
      </div>
      <div v-show="step === 'terms'" class="grid gap-5">
        <!-- Commission and withholding have their own cards on the lease page. -->
        <LeaseExtraTerms :currency="currency" no-withholding no-commission />
        <LeaseAdditionalTerms v-model:open="moreOpen" :currency="currency" />
      </div>

      <template v-if="step === 'review'">
        <Alert v-if="lease.signed_date" role="status">
          <CircleAlert />
          <AlertDescription>{{ t('leases.detail.edit.signedDescription') }}</AlertDescription>
        </Alert>
        <LeaseEditReview
          :before="before"
          :values="values as LeaseFormValues"
          :currency="currency"
          @edit="goTo"
        />
        <LeaseFirstInvoicePreview
          :preview="waitingForRent ? rules : preview.data.value"
          :waiting-for-rent="waitingForRent"
          :loading="preview.isPending.value"
          :error="preview.isError.value"
          :updating="preview.isFetching.value"
          @retry="preview.refetch()"
        />
      </template>

      <div class="flex flex-wrap items-center justify-between gap-2 border-t pt-4">
        <Button
          v-if="number"
          type="button"
          variant="outline"
          data-testid="lease-edit-back"
          @click="previous"
        >
          <ArrowLeft />
          {{ t('leases.detail.edit.back') }}
        </Button>
        <div class="ml-auto flex gap-2">
          <Button variant="ghost" as-child>
            <RouterLink :to="back">{{ t('common.cancel') }}</RouterLink>
          </Button>
          <Button
            v-if="step !== 'review'"
            type="button"
            data-testid="lease-edit-next"
            @click="next"
          >
            {{ t('leases.detail.edit.next') }}
            <ArrowRight />
          </Button>
          <Button
            v-else
            type="submit"
            :disabled="!meta.dirty || isSubmitting"
            data-testid="lease-edit-submit"
          >
            <Spinner v-if="isSubmitting" />
            {{ t('leases.detail.edit.submit') }}
          </Button>
        </div>
      </div>
    </form>

    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
