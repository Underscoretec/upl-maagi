/**
 * State of the owner creation wizard: the form, the current step and the browser draft. The draft is
 * scoped to the agency and the signed-in user, so two people sharing a browser never see each other's.
 */
import { computed, reactive, ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import {
  clearDraft,
  createEmptyForm,
  draftStorageKey,
  formFromDraft,
  isFormDirty,
  readDraft,
  sanitizeForDraft,
  writeDraft,
  type OwnerDraft,
  type OwnerWizardForm,
} from '../utils/ownerWizard'

export const WIZARD_STEPS = 3

export function useOwnerCreateDraft() {
  const auth = useAuthStore()
  const form = reactive<OwnerWizardForm>(createEmptyForm())
  const step = ref(0)
  const key = computed(() => draftStorageKey(auth.tenantId, auth.user?.id))
  const existingDraft = ref<OwnerDraft | null>(readDraft(key.value))
  // What was last saved (or the empty start): the form is "unsaved" when it differs.
  const baseline = ref(JSON.stringify(sanitizeForDraft(createEmptyForm())))

  const hasUnsavedChanges = computed(
    () => isFormDirty(form) && JSON.stringify(sanitizeForDraft(form)) !== baseline.value,
  )

  function saveDraft(): boolean {
    const ok = writeDraft(key.value, form, step.value)
    if (ok) {
      baseline.value = JSON.stringify(sanitizeForDraft(form))
      existingDraft.value = readDraft(key.value)
    }
    return ok
  }

  /** Load the stored draft into the form and go to the step it was saved on. */
  function resumeDraft(): boolean {
    const draft = existingDraft.value ?? readDraft(key.value)
    if (!draft) return false
    Object.assign(form, formFromDraft(draft))
    step.value = Math.min(Math.max(draft.step || 0, 0), WIZARD_STEPS - 1)
    baseline.value = JSON.stringify(sanitizeForDraft(form))
    existingDraft.value = null
    return true
  }

  /** Throw the stored draft away (the form keeps what it holds). */
  function discardDraft(): void {
    clearDraft(key.value)
    existingDraft.value = null
  }

  function resetForm(): void {
    Object.assign(form, createEmptyForm())
    step.value = 0
    baseline.value = JSON.stringify(sanitizeForDraft(form))
  }

  return { form, step, existingDraft, hasUnsavedChanges, saveDraft, resumeDraft, discardDraft, resetForm }
}
