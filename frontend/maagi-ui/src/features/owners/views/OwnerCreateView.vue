<template>
  <div class="owner-wizard min-h-screen bg-gray-50">
    <div class="mx-auto w-full max-w-[1400px] px-4 pb-8 pt-6 sm:px-6">
      <!-- Header -->
      <div class="mb-5 flex flex-wrap items-center justify-between gap-3">
        <div class="flex min-w-0 items-center gap-3">
          <router-link :to="{ name: 'owners-list' }" class="text-gray-400 hover:text-gray-600" :aria-label="t('owner.create.wizard.backToOwners')">
            <ArrowLeftIcon class="h-6 w-6" />
          </router-link>
          <h1 class="truncate text-2xl font-bold text-gray-900">{{ t('owner.create.title') }}</h1>
        </div>
        <button type="button" class="btn-outline gap-2" data-testid="owner-save-draft" @click="onSaveDraft">
          <DocumentArrowDownIcon class="h-4 w-4" aria-hidden="true" />
          {{ t('owner.create.wizard.saveDraft') }}
        </button>
      </div>

      <!-- A saved draft is waiting -->
      <div
        v-if="existingDraft"
        class="mb-5 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-primary-100 bg-primary-50 p-4"
        role="status"
        data-testid="owner-draft-banner"
      >
        <div>
          <p class="text-sm font-semibold text-primary-900">{{ t('owner.create.wizard.draft.title') }}</p>
          <p class="text-sm text-primary-800">{{ t('owner.create.wizard.draft.body', { when: draftWhen }) }}</p>
        </div>
        <div class="flex gap-2">
          <button type="button" class="btn-outline" data-testid="owner-draft-discard" @click="discardDraft">{{ t('owner.create.wizard.draft.discard') }}</button>
          <button type="button" class="btn-primary" data-testid="owner-draft-resume" @click="onResumeDraft">{{ t('owner.create.wizard.draft.resume') }}</button>
        </div>
      </div>

      <OwnerWizardStepper :steps="stepLabels" :current="step" class="mb-6" />

      <form novalidate @submit.prevent="onPrimary">
        <div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,7fr)_minmax(0,3fr)]">
          <!-- Form card -->
          <div class="rounded-xl border border-gray-200 bg-white p-5 shadow-sm sm:p-7" data-testid="owner-wizard-card">
            <OwnerIdentityStep
              v-if="step === 0"
              v-model:form="form"
              :errors="errors"
              :category-options="categoryOptions"
              :email-matches="emailMatches"
              :phone-matches="phoneMatches"
              @change-type="onChangeType"
              @phone-validity="(field, valid) => (phoneValid[field] = valid)"
            />
            <OwnerTaxStep
              v-else-if="step === 1"
              v-model:form="form"
              :owner-name="ownerName"
              :representative-name="representativeName"
              :category-label="categoryLabel"
            />
            <OwnerReviewStep v-else v-model:form="form" :owner-name="ownerName" :category-options="categoryOptions" @edit="goTo" />

            <p v-if="submitError" class="mt-6 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700" role="alert" data-testid="owner-submit-error">
              {{ submitError }}
            </p>
          </div>

          <!-- Contextual panel: hidden on tablets for the preview; the access panel of the last step always shows -->
          <div :class="step < 2 ? 'hidden lg:block' : ''">
            <OwnerPreviewPanel v-if="step < 2" :form="form" :step="step" :category-options="categoryOptions" />
            <OwnerPortalPanel v-else v-model:form="form" :recipient-error="errors.email" />
          </div>
        </div>

        <!-- Sticky footer -->
        <div class="sticky bottom-0 z-20 -mx-4 mt-6 border-t border-gray-200 bg-white/95 px-4 py-3 backdrop-blur sm:-mx-6 sm:px-6" data-testid="owner-wizard-footer">
          <div class="mx-auto flex max-w-[1400px] items-center justify-between gap-3">
            <button type="button" class="btn-outline" data-testid="owner-wizard-cancel" @click="onCancel">{{ t('owner.cancel') }}</button>
            <div class="flex items-center gap-3">
              <button v-if="step > 0" type="button" class="btn-outline" data-testid="owner-wizard-back" @click="goBack">
                {{ t('owner.create.wizard.back') }}
              </button>
              <button v-if="step < lastStep" type="submit" class="btn-primary gap-2" data-testid="owner-wizard-continue">
                {{ t('owner.create.wizard.continue') }}
                <ArrowRightIcon class="h-4 w-4" aria-hidden="true" />
              </button>
              <button v-else type="submit" class="btn-primary" :disabled="isSubmitting" data-testid="owner-wizard-submit">
                {{ isSubmitting ? t('owner.create.submitting') : form.sendInvitation ? t('owner.create.wizard.createAndInvite') : t('owner.create.wizard.createOwner') }}
              </button>
            </div>
          </div>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, reactive, ref, toRef } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowLeftIcon, ArrowRightIcon, DocumentArrowDownIcon } from '@heroicons/vue/24/outline'
import { usePartyCategories } from '@/composables/usePartyCategories'
import { useTaxNumberField } from '@/composables/useTaxNumberField'
import { confirmDialog } from '@/composables/useConfirmDialog'
import { useToast } from '@/composables/useToast'
import { useOwnerStore } from '@/stores/owner'
import { ownerService } from '@/services/ownerService'
import { apiErrorMessage } from '@/utils/apiErrorMessage'
import { formatTimestamp } from '@/utils/date'
import OwnerWizardStepper from '../components/create/OwnerWizardStepper.vue'
import OwnerIdentityStep from '../components/create/OwnerIdentityStep.vue'
import OwnerTaxStep from '../components/create/OwnerTaxStep.vue'
import OwnerReviewStep from '../components/create/OwnerReviewStep.vue'
import OwnerPreviewPanel from '../components/create/OwnerPreviewPanel.vue'
import OwnerPortalPanel from '../components/create/OwnerPortalPanel.vue'
import { useOwnerCreateDraft, WIZARD_STEPS } from '../composables/useOwnerCreateDraft'
import { useOwnerDuplicates } from '../composables/useOwnerDuplicates'
import { useOwnerWizardLabels } from '../composables/useOwnerWizardLabels'
import { useOwnerCategoryChange } from '../composables/useOwnerCategoryChange'
import {
  buildCreateRequest,
  buildSuccessionBody,
  categoryKind,
  ownerDisplayName,
  payoutAccountBody,
  representativeDisplayName,
} from '../utils/ownerWizard'

const { t } = useI18n()
const router = useRouter()
const toast = useToast()
const ownerStore = useOwnerStore()
const taxNumberField = useTaxNumberField()

const { form, step, existingDraft, hasUnsavedChanges, saveDraft, resumeDraft, discardDraft } = useOwnerCreateDraft()
const { options: categoryOptions } = usePartyCategories('owner', toRef(form, 'ownerType'))
const { categoryLabel } = useOwnerWizardLabels(toRef(() => form), categoryOptions)
const { emailMatches, phoneMatches } = useOwnerDuplicates(
  toRef(form, 'email'),
  toRef(form, 'phone'),
)

const lastStep = WIZARD_STEPS - 1
const errors = ref<Record<string, string>>({})
const submitError = ref('')
const isSubmitting = ref(false)
const phoneValid = reactive({ phone: true, secondaryPhone: true })

const stepLabels = computed(() => [
  t('owner.create.wizard.steps.details'),
  t('owner.create.wizard.steps.documents'),
  t('owner.create.wizard.steps.review'),
])
const ownerName = computed(() => ownerDisplayName(form, t))
const representativeName = computed(() => representativeDisplayName(form, t))
const draftWhen = computed(() => (existingDraft.value ? formatTimestamp(existingDraft.value.savedAt) : ''))

// ---------------------------------------------------------------------------------------------
// Validation
// ---------------------------------------------------------------------------------------------

function validateStep(index: number): Record<string, string> {
  const found: Record<string, string> = {}
  if (index === 0) {
    const kind = categoryKind(form.ownerType)
    if (!form.ownerType) found.ownerType = t('owner.create.errors.ownerTypeRequired')
    if (kind === 'person') {
      if (!form.firstName.trim()) found.firstName = t('owner.create.errors.firstNameRequired')
      if (!form.lastName.trim()) found.lastName = t('owner.create.errors.lastNameRequired')
    } else {
      if (!form.companyName.trim()) {
        found.companyName = t(kind === 'estate' ? 'owner.create.wizard.errors.estateLabelRequired' : 'owner.create.wizard.errors.registeredNameRequired')
      }
      if (!form.managerName.trim()) found.managerName = t('owner.create.wizard.errors.representativeRequired')
    }
    if (!form.email.trim()) found.email = t('owner.create.errors.emailRequired')
    else if (!/\S+@\S+\.\S+/.test(form.email)) found.email = t('owner.create.errors.emailInvalid')
    if (!phoneValid.phone || !phoneValid.secondaryPhone) found.phone = t('owner.create.wizard.errors.phoneInvalid')
  }
  if (index === 1 && !taxNumberField.isValid(form.taxId)) found.taxId = t('errors.api.invalid_tax_number')
  return found
}

async function focusFirstError() {
  await nextTick()
  document.querySelector<HTMLElement>('[aria-invalid="true"], .input-error')?.focus()
}

function scrollTop() {
  nextTick(() => window.scrollTo({ top: 0, behavior: 'smooth' }))
}

// ---------------------------------------------------------------------------------------------
// Navigation
// ---------------------------------------------------------------------------------------------

function goBack() {
  errors.value = {}
  step.value = Math.max(step.value - 1, 0)
  scrollTop()
}

function goTo(target: number) {
  errors.value = {}
  step.value = Math.min(Math.max(target, 0), lastStep)
  scrollTop()
}

function onPrimary() {
  if (step.value < lastStep) {
    errors.value = validateStep(step.value)
    if (Object.keys(errors.value).length) {
      focusFirstError()
      return
    }
    goTo(step.value + 1)
    return
  }
  submit()
}

const { changeType: onChangeType } = useOwnerCategoryChange(form, () => {
  errors.value = {}
})

// ---------------------------------------------------------------------------------------------
// Drafts and leaving
// ---------------------------------------------------------------------------------------------

function onSaveDraft() {
  if (saveDraft()) toast.success(t('owner.create.wizard.draft.saved'))
  else toast.error(t('owner.create.wizard.draft.saveFailed'))
}

function onResumeDraft() {
  resumeDraft()
}

async function onCancel() {
  if (!hasUnsavedChanges.value) {
    router.push({ name: 'owners-list' })
    return
  }
  // Save it as a draft, or throw the changes away, or keep editing.
  const save = await confirmDialog({
    title: t('owner.create.wizard.cancel.title'),
    message: t('owner.create.wizard.cancel.message'),
    confirmLabel: t('owner.create.wizard.saveDraft'),
    cancelLabel: t('owner.create.wizard.cancel.moreOptions'),
  })
  if (save) {
    if (saveDraft()) {
      toast.success(t('owner.create.wizard.draft.saved'))
      router.push({ name: 'owners-list' })
    } else {
      toast.error(t('owner.create.wizard.draft.saveFailed'))
    }
    return
  }
  const discard = await confirmDialog({
    title: t('owner.create.wizard.cancel.title'),
    message: t('owner.create.wizard.cancel.discardMessage'),
    confirmLabel: t('owner.create.wizard.cancel.discard'),
    cancelLabel: t('owner.create.wizard.cancel.keep'),
    tone: 'danger',
  })
  if (discard) router.push({ name: 'owners-list' })
}

// ---------------------------------------------------------------------------------------------
// Submit
// ---------------------------------------------------------------------------------------------

async function submit() {
  for (const index of [0, 1]) {
    const found = validateStep(index)
    if (Object.keys(found).length) {
      errors.value = found
      goTo(index)
      focusFirstError()
      return
    }
  }
  errors.value = {}
  isSubmitting.value = true
  submitError.value = ''

  let ownerId = ''
  try {
    const owner = await ownerStore.createOwner(buildCreateRequest(form))
    ownerId = (owner as { id?: string } | undefined)?.id ?? ''
  } catch (err) {
    submitError.value = apiErrorMessage(err, t, 'owner.create.errors.submitFailed')
    isSubmitting.value = false
    return
  }

  // The owner exists: what follows is best effort and never creates a second owner on a retry.
  const warnings: string[] = []
  const succession = buildSuccessionBody(form)
  if (ownerId && succession) {
    try {
      await ownerService.saveSuccession(ownerId, succession)
    } catch {
      warnings.push(t('owner.create.wizard.errors.successionFailed'))
    }
  }
  let failedAccounts = 0
  if (ownerId) {
    for (const account of form.bankAccounts) {
      try {
        await ownerService.createBankAccount(ownerId, payoutAccountBody(account))
      } catch {
        failedAccounts++
      }
    }
  }
  if (failedAccounts) warnings.push(t('owner.create.wizard.errors.bankPartial', { count: failedAccounts }))

  discardDraft()
  isSubmitting.value = false

  toast.success(t(form.sendInvitation ? 'owner.create.wizard.createdInvited' : 'owner.create.wizard.created'))
  warnings.forEach((w) => toast.warning(w))
  router.push(ownerId ? { name: 'owners-detail', params: { id: ownerId } } : { name: 'owners-list' })
}
</script>

<style>
/* Controls of the owner wizard: 44px high, with a visible chevron on selects. */
.owner-wizard .input {
  min-height: 2.75rem;
}
.owner-wizard .phone-input__box {
  min-height: 2.75rem;
}
.owner-wizard select.input {
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 20 20' fill='%236b7280'%3E%3Cpath fill-rule='evenodd' d='M5.23 7.21a.75.75 0 011.06.02L10 11.17l3.71-3.94a.75.75 0 111.08 1.04l-4.25 4.5a.75.75 0 01-1.08 0l-4.25-4.5a.75.75 0 01.02-1.06z' clip-rule='evenodd'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 0.75rem center;
  background-size: 1.1rem;
  padding-right: 2.25rem;
}
.owner-wizard .btn-primary,
.owner-wizard .btn-outline {
  min-height: 2.5rem;
}
</style>
