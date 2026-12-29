import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useLegalForms } from '@/composables/useLegalForms'
import { useLegalFormSubcategories } from '@/composables/useLegalFormSubcategories'
import type { PartyCategoryOption } from '@/composables/usePartyCategories'
import type { OwnerWizardForm } from '../utils/ownerWizard'

/** Display labels of the form's category, legal form and kind (all from the country pack). */
export function useOwnerWizardLabels(form: MaybeRefOrGetter<OwnerWizardForm>, categoryOptions: MaybeRefOrGetter<PartyCategoryOption[]>) {
  const legalForm = computed(() => toValue(form).legalForm)
  const { labelFor: legalFormLabelFor } = useLegalForms(legalForm)
  const { options: kindOptions, labelFor: kindLabelFor } = useLegalFormSubcategories(legalForm)

  const categoryLabel = computed(
    () => toValue(categoryOptions).find((o) => o.value === toValue(form).ownerType)?.label ?? '',
  )
  const legalFormLabel = computed(() => legalFormLabelFor(toValue(form).legalForm))
  /** Whether the country names kinds for this legal form (the SCI type field is shown). */
  const kindAsked = computed(() => !!toValue(form).legalForm && kindOptions.value.length > 0)
  const kindLabel = computed(() => kindLabelFor(toValue(form).taxpayerSubcategory))

  return { categoryLabel, legalFormLabel, kindAsked, kindLabel }
}
