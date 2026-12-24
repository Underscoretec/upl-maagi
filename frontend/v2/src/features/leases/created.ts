import { shallowRef } from 'vue'

/** What the lease page confirms once after New Lease: "L-0012 was created as a draft". */
export interface LeaseCreatedNotice {
  id: string
  leaseNumber: string
  /** Other renters (co-renter, guarantor…) that could not be added to it. */
  partiesFailed?: number
}

/** Set by the form, taken by the lease page. */
export const leaseCreatedNotice = shallowRef<LeaseCreatedNotice | null>(null)

/** Read and clear it when it is for this lease, so the confirmation shows only once. */
export function takeLeaseCreatedNotice(id: string): LeaseCreatedNotice | null {
  const notice = leaseCreatedNotice.value
  if (!notice || notice.id !== id) return null
  leaseCreatedNotice.value = null
  return notice
}
