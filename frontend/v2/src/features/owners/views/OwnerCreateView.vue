<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef } from 'vue'
import { ArrowLeft, ArrowRight, CircleAlert, Save } from '@lucide/vue'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import ProgressSteps from '@/components/ProgressSteps.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import OwnerContactFields from '../create/components/OwnerContactFields.vue'
import OwnerDocumentsStep from '../create/components/OwnerDocumentsStep.vue'
import OwnerDraftBanner from '../create/components/OwnerDraftBanner.vue'
import OwnerNameFields from '../create/components/OwnerNameFields.vue'
import OwnerPortalPanel from '../create/components/OwnerPortalPanel.vue'
import OwnerPreviewPanel from '../create/components/OwnerPreviewPanel.vue'
import OwnerReviewStep from '../create/components/OwnerReviewStep.vue'
import OwnerTypePicker from '../create/components/OwnerTypePicker.vue'
import { useCreateOwner } from '../create/composables/useCreateOwner'
import { useOwnerCountryLists } from '../create/composables/useOwnerCountryLists'
import { useOwnerDraft } from '../create/composables/useOwnerDraft'
import { useOwnerDuplicates } from '../create/composables/useOwnerDuplicates'
import { EMPTY_WIZARD, ownerWizardSchema, type OwnerWizardInput } from '../create/schema'
import {
  STEP_FIELDS,
  WIZARD_STEPS,
  clearedOnTypeChange,
  detailsLostOnTypeChange,
  type LostGroup,
  type WizardStep,
} from '../create/wizard'
import { ownerDisplayName } from '../display'
import { ownerErrorTarget } from '../payload'
import { invitationOutcome, type CreateOwnerBankAccountPayload } from '../types'

/**
 * Portfolio → Owners → New owner, in three steps as maagi-ui's wizard: who the
 * owner is and how to reach them, documents and tax, then review with payout
 * accounts and portal access. Creates the owner and opens its page.
 */
const { t } = useI18n()
const router = useRouter()
const toast = useToast()
const { taxPattern } = useOwnerCountryLists()

const { values, handleSubmit, validateField, setValues, setFieldError, resetForm, meta } = useForm({
  validationSchema: toTypedSchema(ownerWizardSchema(() => ({ taxPattern: taxPattern.value }))),
  initialValues: { ...EMPTY_WIZARD },
  keepValuesOnUnmount: true,
})

const step = ref<WizardStep>('details')
const index = computed(() => WIZARD_STEPS.indexOf(step.value))
const steps = computed(() => WIZARD_STEPS.map((id) => ({ id, label: t(`owners.wizard.steps.${id}`) })))
const accounts = ref<CreateOwnerBankAccountPayload[]>([])
const errorKey = ref<string | null>(null)
const formEl = useTemplateRef<HTMLFormElement>('formEl')

const { create, pending } = useCreateOwner()
const done = ref(false)
const guard = useLeaveGuard(computed(() => (meta.value.dirty || accounts.value.length > 0) && !pending.value && !done.value))

const { emailMatches, phoneMatches } = useOwnerDuplicates(
  computed(() => values.email ?? ''),
  computed(() => values.phone ?? ''),
)

// ---- Steps ----------------------------------------------------------------------------
async function focusFirstError() {
  await nextTick()
  formEl.value?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()
}
function goTo(next: WizardStep) {
  step.value = next
  window.scrollTo({ top: 0, behavior: 'smooth' })
}
async function onContinue() {
  const results = await Promise.all(STEP_FIELDS[step.value].map((field) => validateField(field)))
  if (results.some((result) => !result.valid)) return focusFirstError()
  goTo(WIZARD_STEPS[index.value + 1] ?? 'review')
}
const stepOf = (field: string) =>
  WIZARD_STEPS.find((id) => (STEP_FIELDS[id] as string[]).includes(field)) ?? 'details'

// ---- Owner type: warn before dropping typed details ---------------------------------
const proposedType = ref<string | null>(null)
const lost = ref<LostGroup[]>([])
function onSelectType(type: string) {
  lost.value = detailsLostOnTypeChange(values as OwnerWizardInput, type)
  if (lost.value.length) proposedType.value = type
  else applyType(type)
}
function applyType(type: string) {
  setValues({ ...clearedOnTypeChange(values.owner_type ?? '', type), owner_type: type }, false)
  proposedType.value = null
}
const lostText = computed(() => lost.value.map((group) => t(`owners.wizard.lost.${group}`)).join(', '))

// ---- Draft ------------------------------------------------------------------------------
const draft = useOwnerDraft()
function onSaveDraft() {
  if (draft.save(values as OwnerWizardInput, step.value)) toast.success(t('owners.wizard.draft.saved'))
  else toast.error(t('owners.wizard.draft.saveFailed'))
}
function onResume() {
  const resumed = draft.resume()
  if (!resumed) return
  resetForm({ values: resumed.form })
  step.value = resumed.step
}

// ---- Create -------------------------------------------------------------------------------
const onSubmit = handleSubmit(
  async (form) => {
    errorKey.value = null
    try {
      const { owner, warnings } = await create(form, accounts.value)
      done.value = true
      draft.discard()
      guard.release()
      const name = ownerDisplayName(owner)
      const invitation = invitationOutcome(owner)
      const created = owner.owner_code
        ? t('owners.created.withCode', { name, code: owner.owner_code })
        : t('owners.created.plain', { name })
      if (invitation === 'failed') {
        toast.warning(`${created} ${t('owners.created.invitationFailed')} ${t('owners.created.inviteLater')}`)
      } else {
        toast.success(invitation === 'sent' ? `${created} ${t('owners.created.invitationSent')}` : created)
      }
      warnings.forEach((warning) => toast.warning(t(warning.key, warning.params ?? {})))
      await router.push({ name: 'agency.owners.detail', params: { id: owner.id } })
    } catch (error) {
      const target: { field?: string; key: string } = isApiError(error)
        ? ownerErrorTarget(error.status, error.code, error.details)
        : { key: 'owners.form.errors.generic' }
      if (target.field) {
        // Back to the field's step first: an error set on a field off screen is lost.
        goTo(stepOf(target.field))
        await nextTick()
        setFieldError(target.field as keyof OwnerWizardInput, target.key)
        void focusFirstError()
      } else errorKey.value = target.key
    }
  },
  ({ errors }) => {
    const first = WIZARD_STEPS.find((id) => (STEP_FIELDS[id] as string[]).some((f) => errors[f as keyof typeof errors]))
    goTo(first ?? 'details')
    void focusFirstError()
  },
)
function onPrimary() {
  if (step.value === 'review') void onSubmit()
  else void onContinue()
}
</script>

<template>
  <div class="mx-auto grid w-full max-w-6xl gap-5 py-2">
    <header class="flex flex-wrap items-end justify-between gap-3">
      <div class="grid gap-3">
        <Button variant="ghost" size="sm" class="-ml-2 w-fit text-muted-foreground" as-child>
          <RouterLink :to="{ name: 'agency.owners' }">
            <ArrowLeft />
            {{ t('agency.nav.pages.owners') }}
          </RouterLink>
        </Button>
        <div class="grid gap-1">
          <h1 class="text-2xl font-semibold tracking-tight">{{ t('owners.create.title') }}</h1>
          <p class="text-sm text-muted-foreground">{{ t('owners.create.description') }}</p>
        </div>
      </div>
      <Button type="button" variant="outline" data-testid="owner-save-draft" @click="onSaveDraft">
        <Save aria-hidden="true" />
        {{ t('owners.wizard.draft.save') }}
      </Button>
    </header>

    <OwnerDraftBanner
      v-if="draft.existing.value"
      :saved-at="draft.existing.value.savedAt"
      @resume="onResume"
      @discard="draft.discard"
    />

    <div class="rounded-xl border bg-card p-3">
      <ProgressSteps :label="t('owners.wizard.progress')" :current="index" :steps="steps" />
    </div>

    <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-form-error">
      <CircleAlert />
      <AlertDescription>{{ t(errorKey) }}</AlertDescription>
    </Alert>

    <form ref="formEl" novalidate data-testid="owner-form" @submit.prevent="onPrimary">
      <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,7fr)_minmax(0,3fr)]">
        <div class="grid min-w-0 gap-5" data-testid="owner-wizard-step" :data-step="step">
          <template v-if="step === 'details'">
            <OwnerTypePicker :model-value="values.owner_type ?? ''" @select="onSelectType" />
            <OwnerNameFields />
            <OwnerContactFields :email-matches="emailMatches" :phone-matches="phoneMatches" />
          </template>
          <OwnerDocumentsStep v-else-if="step === 'documents'" />
          <OwnerReviewStep v-else v-model:accounts="accounts" @edit="goTo" />
        </div>
        <div :class="step !== 'review' && 'hidden lg:block'">
          <OwnerPreviewPanel v-if="step !== 'review'" :step="step" :accounts="accounts.length" />
          <OwnerPortalPanel v-else />
        </div>
      </div>

      <div
        class="sticky bottom-0 z-20 mt-6 flex items-center justify-between gap-3 border-t bg-background/95 py-3 backdrop-blur"
        data-testid="owner-wizard-footer"
      >
        <Button variant="outline" as-child>
          <RouterLink :to="{ name: 'agency.owners' }">{{ t('owners.create.cancel') }}</RouterLink>
        </Button>
        <div class="flex items-center gap-2">
          <Button type="button"
            v-if="index > 0"
            variant="outline"
            data-testid="owner-wizard-back"
            @click="goTo(WIZARD_STEPS[index - 1] ?? 'details')"
          >
            {{ t('owners.wizard.back') }}
          </Button>
          <Button v-if="step !== 'review'" type="submit" data-testid="owner-wizard-continue">
            {{ t('owners.wizard.continue') }}
            <ArrowRight aria-hidden="true" />
          </Button>
          <Button v-else type="submit" :disabled="pending" data-testid="owner-form-submit">
            <Spinner v-if="pending" />
            {{
              t(
                pending
                  ? 'owners.create.submitting'
                  : values.send_invitation
                    ? 'owners.wizard.createAndInvite'
                    : 'owners.wizard.create',
              )
            }}
          </Button>
        </div>
      </div>
    </form>

    <ConfirmActionDialog
      :open="!!proposedType"
      :title="t('owners.wizard.lost.title')"
      :description="t('owners.wizard.lost.body', { details: lostText })"
      :confirm-label="t('owners.wizard.lost.confirm')"
      destructive
      @confirm="proposedType && applyType(proposedType)"
      @cancel="proposedType = null"
    />
    <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
  </div>
</template>
