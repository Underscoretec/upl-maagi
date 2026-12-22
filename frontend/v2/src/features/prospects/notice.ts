import { shallowRef } from 'vue'

/** What the prospect page confirms once after the form: "added" or "saved". */
export interface ProspectSavedNotice {
  id: string
  action: 'created' | 'updated' | 'applied' | 'leaseCreated'
}

/** Set by the form, taken by the prospect page. */
export const prospectSavedNotice = shallowRef<ProspectSavedNotice | null>(null)

/** Read and clear it when it is for this prospect, so the confirmation shows only once. */
export function takeProspectSavedNotice(id: string): ProspectSavedNotice | null {
  const notice = prospectSavedNotice.value
  if (!notice || notice.id !== id) return null
  prospectSavedNotice.value = null
  return notice
}
