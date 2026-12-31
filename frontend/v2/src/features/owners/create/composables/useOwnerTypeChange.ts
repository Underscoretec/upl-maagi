import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import type { OwnerWizardInput } from '../schema'
import { clearedOnTypeChange, detailsLostOnTypeChange, type LostGroup } from '../wizard'

/**
 * Picking another owner type: asks first when details already typed would be
 * dropped (the confirmation opens while `proposedType` is set), then clears the
 * fields the new type does not use.
 */
export function useOwnerTypeChange(
  values: Partial<OwnerWizardInput>,
  setValues: (fields: Partial<OwnerWizardInput>, validate: boolean) => void,
) {
  const { t } = useI18n()
  const proposedType = ref<string | null>(null)
  const lost = ref<LostGroup[]>([])
  const lostText = computed(() =>
    lost.value.map((group) => t(`owners.wizard.lost.${group}`)).join(', '),
  )

  function applyType(type: string) {
    setValues({ ...clearedOnTypeChange(values.owner_type ?? '', type), owner_type: type }, false)
    proposedType.value = null
  }
  function onSelectType(type: string) {
    lost.value = detailsLostOnTypeChange(values as OwnerWizardInput, type)
    if (lost.value.length) proposedType.value = type
    else applyType(type)
  }

  return { proposedType, lostText, onSelectType, applyType }
}
