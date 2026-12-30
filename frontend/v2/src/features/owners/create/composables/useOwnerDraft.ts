import { computed, shallowRef } from 'vue'

import { useAuthStore } from '@/features/auth/store'
import { EMPTY_WIZARD, type OwnerWizardInput } from '../schema'
import { WIZARD_STEPS, type WizardStep } from '../wizard'

/**
 * "Save draft" (maagi-ui's owner wizard): the unfinished owner kept on this
 * device, one per agency and user, to resume later. Unlike maagi-ui, identity,
 * tax and account numbers are never written to the browser's storage: they
 * are typed again after resuming.
 */
export interface OwnerDraft {
  version: 1
  savedAt: string
  step: WizardStep
  form: Partial<OwnerWizardInput>
}

/** Never stored: identity and tax numbers (payout accounts are not part of the form). */
const SECRET_FIELDS = ['national_id', 'passport_number', 'tax_id'] as const

export function draftKey(agencyId?: string | null, userId?: string | null) {
  return `maagi:owner-create-draft:${agencyId || 'no-agency'}:${userId || 'no-user'}`
}

export function readDraft(key: string): OwnerDraft | null {
  try {
    const raw = localStorage.getItem(key)
    if (!raw) return null
    const draft = JSON.parse(raw) as OwnerDraft
    if (draft?.version !== 1 || typeof draft.form !== 'object' || !draft.form) return null
    return { ...draft, step: WIZARD_STEPS.includes(draft.step) ? draft.step : 'details' }
  } catch {
    return null
  }
}

export function useOwnerDraft() {
  const auth = useAuthStore()
  const key = computed(() => draftKey(auth.user?.agencyId, auth.user?.id))
  const existing = shallowRef<OwnerDraft | null>(readDraft(key.value))

  /** Keep the form on this device; false when the browser refused (full or private). */
  function save(form: OwnerWizardInput, step: WizardStep) {
    const kept: Partial<OwnerWizardInput> = { ...form }
    for (const field of SECRET_FIELDS) delete kept[field]
    const draft: OwnerDraft = { version: 1, savedAt: new Date().toISOString(), step, form: kept }
    try {
      localStorage.setItem(key.value, JSON.stringify(draft))
      return true
    } catch {
      return false
    }
  }

  /** The form to resume from: the draft over an empty form, so new fields have values. */
  function resume() {
    const draft = existing.value
    existing.value = null
    return draft ? { form: { ...EMPTY_WIZARD, ...draft.form }, step: draft.step } : null
  }

  function discard() {
    existing.value = null
    try {
      localStorage.removeItem(key.value)
    } catch {
      // Nothing to remove.
    }
  }

  return { existing, save, resume, discard }
}
