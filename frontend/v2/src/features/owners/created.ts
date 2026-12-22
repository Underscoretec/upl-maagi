import { shallowRef } from 'vue'

import type { ApiOwner, InvitationOutcome } from './types'

/** What the owners list confirms once after a form: "Awa Koné was added / updated". */
export interface OwnerNotice {
  action: 'created' | 'updated'
  owner: ApiOwner
  /** After a create with an invitation: sent, or created but not sent. */
  invitation?: InvitationOutcome | null
}

/** Set by the new and edit pages, taken by the list. */
export const ownerNotice = shallowRef<OwnerNotice | null>(null)

/** Read and clear it, so the confirmation shows only once. */
export function takeOwnerNotice(): OwnerNotice | null {
  const notice = ownerNotice.value
  ownerNotice.value = null
  return notice
}
