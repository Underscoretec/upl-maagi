import { shallowRef } from 'vue'

/**
 * What the engagements list confirms once after the form: "ENG-0012 was
 * created / saved / activated / scheduled", or that it was saved but could
 * not be activated (`errorKey` says why).
 */
export interface EngagementNotice {
  action: 'created' | 'updated' | 'activate' | 'scheduled' | 'notActivated'
  reference: string
  errorKey?: string
}

/** Set by the form, taken by the list. */
export const engagementNotice = shallowRef<EngagementNotice | null>(null)

/** Read and clear it, so the confirmation shows only once. */
export function takeEngagementNotice(): EngagementNotice | null {
  const notice = engagementNotice.value
  engagementNotice.value = null
  return notice
}
