import { computed } from 'vue'
import { useFormValues } from 'vee-validate'

import { EMPTY_WIZARD, type OwnerWizardInput } from '../schema'

/** The wizard's current values (inside its form), every field present. */
export function useWizardValues() {
  const raw = useFormValues<OwnerWizardInput>()
  return computed<OwnerWizardInput>(() => ({ ...EMPTY_WIZARD, ...raw.value }))
}
