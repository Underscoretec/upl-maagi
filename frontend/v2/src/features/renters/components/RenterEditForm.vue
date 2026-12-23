<script setup lang="ts">
import { computed, ref } from 'vue'
import { CircleAlert } from '@lucide/vue'
import { useQueryClient } from '@tanstack/vue-query'
import { useForm } from 'vee-validate'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

import ConfirmLeaveDialog from '@/components/ConfirmLeaveDialog.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { useLeaveGuard } from '@/composables/useLeaveGuard'
import { useToast } from '@/composables/useToast'
import { agencyFigures, useCurrentAgency } from '@/features/agency/useAgencyCurrency'
import { toTypedSchema } from '@/lib/zodSchema'
import { renterKeys } from '../api'
import { useRenterCategories, useUiSchema } from '../composables/useCountryForms'
import { asksPostalAddress, visibleOptions } from '../countryForms'
import { changedKeys, EDIT_STEPS, editValues, saveStep, type EditStep } from '../edit'
import { renterErrorKey } from '../errors'
import { renterEditSchema } from '../schemas'
import { isPersonType, type ApiRenter, type ApiRenterIdentity } from '../types'
import RenterEditFields from './RenterEditFields.vue'

const props = defineProps<{ renter: ApiRenter; identity?: ApiRenterIdentity | null }>()

const { t, locale } = useI18n()
const router = useRouter()
const toast = useToast()
const queryClient = useQueryClient()
const agency = useCurrentAgency()
const figures = computed(() => agencyFigures(agency.data.value))
const currency = computed(() => props.renter.monthly_income?.currency || figures.value.currency)

const categories = useRenterCategories()
const business = useUiSchema('business_registration')
const tax = useUiSchema('party_tax_identity')
const postal = useUiSchema('postal_address')

const initial = editValues(props.renter, props.identity)
/** What the server has: a step that saved is not sent again on retry. */
const saved = ref({ ...initial })

const { handleSubmit, values, isSubmitting } = useForm({
  validationSchema: computed(() =>
    toTypedSchema(
      renterEditSchema({
        hadEmail: !!initial.email,
        values: initial,
        taxPattern: tax.data.value?.fields?.find((field) => field.key === 'tax_number')?.validation
          ?.pattern,
      }),
    ),
  ),
  initialValues: initial,
  keepValuesOnUnmount: true,
})
const individual = computed(() => isPersonType(values.renter_type))
const asksAddress = computed(() => asksPostalAddress(postal.data.value, individual.value))
const dirty = computed(() => changedKeys(values as typeof initial, saved.value).length > 0)
const guard = useLeaveGuard(computed(() => dirty.value && !isSubmitting.value))

const failure = ref<{ step: EditStep; key: string } | null>(null)
const notKept = ref<string[]>([])
const toDetail = () => ({
  name: 'agency.renters.detail',
  params: { locale: locale.value, id: props.renter.id },
})

const submit = handleSubmit(async (form) => {
  failure.value = null
  notKept.value = []
  const changed = new Set(changedKeys(form, saved.value))
  for (const step of Object.keys(EDIT_STEPS) as EditStep[]) {
    const keys = EDIT_STEPS[step].filter((key) => changed.has(key))
    if (!keys.length) continue
    try {
      const ignored = await saveStep(step, props.renter, form, changed, {
        currency: currency.value,
        country: figures.value.country,
      })
      notKept.value.push(...ignored)
      for (const key of keys) {
        if (!ignored.includes(key)) saved.value = { ...saved.value, [key]: form[key] }
      }
    } catch (error) {
      failure.value = { step, key: renterErrorKey(error, 'save') }
      break
    }
  }
  await queryClient.invalidateQueries({ queryKey: renterKeys.all })
  if (failure.value || notKept.value.length) {
    window.scrollTo({ top: 0, behavior: 'smooth' })
    return
  }
  guard.release()
  if (changed.size) toast.success(t('renters.edit.done'))
  await router.push(toDetail())
})
</script>

<template>
  <form class="grid gap-5" novalidate data-testid="renter-form" @submit="submit">
    <Alert v-if="failure" variant="destructive" role="alert" data-testid="renter-form-error">
      <CircleAlert />
      <AlertDescription>
        {{ t(`renters.edit.failed.${failure.step}`) }} {{ t(failure.key) }}
      </AlertDescription>
    </Alert>
    <Alert v-if="notKept.length" variant="destructive" role="alert" data-testid="renter-not-kept">
      <CircleAlert />
      <AlertDescription>
        {{
          t('renters.edit.notKept', {
            fields: notKept.map((key) => t(`renters.edit.fieldNames.${key}`)).join(', '),
          })
        }}
      </AlertDescription>
    </Alert>

    <RenterEditFields
      :individual="individual"
      :categories="categories"
      :legal-forms="visibleOptions(business.data.value, 'legal_form')"
      :asks-address="asksAddress"
      :country="figures.country"
      :saved-legal-form="initial.legal_form"
      :currency="currency"
      :masked-number="identity?.government_id || renter.id_number_masked"
      :saved-relationship="initial.emergency_relationship"
    />

    <div class="flex justify-end gap-2">
      <Button as-child variant="outline" shape="pill">
        <RouterLink :to="toDetail()">{{ t('common.cancel') }}</RouterLink>
      </Button>
      <Button type="submit" shape="pill" :disabled="isSubmitting" data-testid="renter-form-submit">
        <Spinner v-if="isSubmitting" />
        {{ t('renters.edit.save') }}
      </Button>
    </div>
  </form>
  <ConfirmLeaveDialog :open="guard.open.value" @stay="guard.stay" @leave="guard.leave" />
</template>
