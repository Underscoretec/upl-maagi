<script setup lang="ts">
import { computed, nextTick, ref, useTemplateRef } from 'vue'
import { CircleAlert, Info } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmActionDialog from '@/components/ConfirmActionDialog.vue'
import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import CopyChip from '@/components/CopyChip.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { isApiError } from '@/lib/api'
import { toTypedSchema } from '@/lib/zodSchema'
import { ownerKeys, saveOwnerSuccession, updateOwner } from '../api'
import OwnerContactFields from '../create/components/OwnerContactFields.vue'
import OwnerDocumentsStep from '../create/components/OwnerDocumentsStep.vue'
import OwnerNameFields from '../create/components/OwnerNameFields.vue'
import OwnerPreviewPanel from '../create/components/OwnerPreviewPanel.vue'
import OwnerTypePicker from '../create/components/OwnerTypePicker.vue'
import { useOwnerCountryLists } from '../create/composables/useOwnerCountryLists'
import {
  hasLegacyAddressOnly,
  ownerToWizardValues,
  successionUpdate,
  toOwnerUpdate,
  type OwnerEditContext,
} from '../create/edit'
import { ownerWizardSchema, type OwnerWizardInput } from '../create/schema'
import { clearedOnTypeChange, detailsLostOnTypeChange, type LostGroup } from '../create/wizard'
import { ownerDisplayName } from '../display'
import { ownerErrorTarget } from '../payload'
import type { ApiOwnerDetail } from '../types'
import OwnerStatusSection from './OwnerStatusSection.vue'

/**
 * The edit page for one loaded owner, with the wizard's fields on one page as
 * maagi-ui's OwnerEditView: PUT /owners/{id} with only what changed (and the
 * estate's deceased on its case), then the owner's page.
 */
const props = defineProps<{ owner: ApiOwnerDetail; context: OwnerEditContext }>()

const { t } = useI18n()
const router = useRouter()
const toast = useToast()
const queryClient = useQueryClient()
const { taxPattern, capacities, asksPostalAddress } = useOwnerCountryLists()

const initial = ownerToWizardValues(props.owner, props.context)
const { values, handleSubmit, isSubmitting, meta, setValues, setFieldError } = useForm({
  validationSchema: toTypedSchema(ownerWizardSchema(() => ({ taxPattern: taxPattern.value }))),
  initialValues: initial,
  keepValuesOnUnmount: true,
})

const guard = useLeaveGuard(computed(() => meta.value.dirty && !isSubmitting.value))
const errorKey = ref<string | null>(null)
const formEl = useTemplateRef<HTMLFormElement>('formEl')
const name = computed(() => ownerDisplayName(props.owner))
const legacyAddress = hasLegacyAddressOnly(props.owner)
const currentTax = computed(() => {
  const tax = props.owner.tax_id || ''
  return tax ? tax.slice(-4) : ''
})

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

// ---- Save -------------------------------------------------------------------------------
async function toOwnerPage() {
  await router.push({ name: 'agency.owners.detail', params: { id: props.owner.id } })
}
async function focusFirstError() {
  await nextTick()
  formEl.value?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus()
}

const onSubmit = handleSubmit(
  async (form) => {
    errorKey.value = null
    const body = toOwnerUpdate({
      form,
      initial,
      owner: props.owner,
      capacityAvailable: capacities.value.length > 0,
      asksPostalAddress: asksPostalAddress.value,
    })
    const deceased = successionUpdate(form, initial)
    // Nothing changed: no request, just back to the owner.
    if (!Object.keys(body).length && !deceased) {
      guard.release()
      return toOwnerPage()
    }
    try {
      const owner = Object.keys(body).length ? await updateOwner(props.owner.id, body) : props.owner
      if (deceased) {
        try {
          await saveOwnerSuccession(props.owner.id, deceased)
        } catch {
          toast.warning(t('owners.wizard.errors.successionFailed'))
        }
      }
      guard.release()
      queryClient.setQueryData(ownerKeys.detail(owner.id), owner)
      await queryClient.invalidateQueries({ queryKey: ownerKeys.all })
      toast.success(t('owners.edit.saved', { name: ownerDisplayName(owner) }))
      await toOwnerPage()
    } catch (error) {
      const target: { field?: string; key: string } = isApiError(error)
        ? ownerErrorTarget(error.status, error.code, error.details)
        : { key: 'owners.form.errors.generic' }
      if (target.field) {
        setFieldError(target.field as keyof OwnerWizardInput, target.key)
        void focusFirstError()
      } else errorKey.value = target.key
    }
  },
  () => void focusFirstError(),
)
</script>

<template>
  <header class="grid gap-1">
    <div class="flex flex-wrap items-center gap-2">
      <h1 class="text-2xl font-semibold tracking-tight">{{ t('owners.edit.title') }}</h1>
      <CopyChip v-if="owner.owner_code" :value="owner.owner_code" />
    </div>
    <p class="text-sm text-muted-foreground">{{ t('owners.edit.description', { name }) }}</p>
  </header>

  <Alert v-if="errorKey" variant="destructive" role="alert" data-testid="owner-form-error">
    <CircleAlert />
    <AlertDescription>{{ t(errorKey) }}</AlertDescription>
  </Alert>

  <form ref="formEl" novalidate data-testid="owner-form" @submit.prevent="onSubmit">
    <div class="grid items-start gap-5 lg:grid-cols-[minmax(0,7fr)_minmax(0,3fr)]">
      <div class="grid min-w-0 gap-5">
        <OwnerTypePicker :model-value="values.owner_type ?? ''" @select="onSelectType" />
        <OwnerNameFields />
        <Alert v-if="legacyAddress" data-testid="owner-legacy-address">
          <Info />
          <AlertDescription>{{ t('owners.edit.legacyAddress') }}</AlertDescription>
        </Alert>
        <OwnerContactFields :allow-later="false" />
        <OwnerDocumentsStep editing :current-tax="currentTax" />
        <OwnerStatusSection />
      </div>
      <div class="hidden lg:sticky lg:top-6 lg:block">
        <OwnerPreviewPanel step="details" :accounts="0" editing />
      </div>
    </div>

    <div
      class="sticky bottom-0 z-20 mt-6 flex items-center justify-end gap-2 border-t bg-background/95 py-3 backdrop-blur"
    >
      <Button variant="outline" as-child>
        <RouterLink :to="{ name: 'agency.owners.detail', params: { id: owner.id } }">
          {{ t('owners.edit.cancel') }}
        </RouterLink>
      </Button>
      <Button type="submit" :disabled="isSubmitting" data-testid="owner-form-submit">
        <Spinner v-if="isSubmitting" />
        {{ t(isSubmitting ? 'owners.edit.submitting' : 'owners.edit.submit') }}
      </Button>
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
</template>
