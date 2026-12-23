import { api } from '@/lib/api'
import type { LeaseFormValues } from './schema'

/**
 * What POST /leases cannot carry: the other people on the lease and the portal
 * invitation. The lease exists by now, so a failure is reported, not thrown.
 */
export async function addLeaseExtras(leaseId: string, values: LeaseFormValues) {
  const path = `/leases/${encodeURIComponent(leaseId)}`
  let failed = 0
  // One at a time: each call saves the whole lease again.
  for (const party of values.parties) {
    try {
      await api.post(`${path}/parties`, { renter_id: party.renter_id, role: party.role })
    } catch {
      failed++
    }
  }
  if (values.send_portal_invite && !values.save_draft) {
    try {
      await api.patch(path, { send_portal_invite: true })
    } catch {
      failed++
    }
  }
  return failed
}
