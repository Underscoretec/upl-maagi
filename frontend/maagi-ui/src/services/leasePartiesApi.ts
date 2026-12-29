/**
 * Lease parties API: the people and renters attached to a lease (co-renters, occupants, guarantors,
 * authorized agents and so on). All JSON is snake_case, as returned by the backend.
 */
import { apiClient } from '@/services/apiClient'

export const LEASE_PARTY_ROLES = [
  'primary_renter',
  'co_renter',
  'occupant',
  'guarantor',
  'cosigner',
  'authorized_agent',
  'legal_representative',
  'authorized_signatory',
  'third_party_payer',
  'billing_contact',
] as const
export type LeasePartyRole = (typeof LEASE_PARTY_ROLES)[number]

/** Roles that must be an existing renter of the agency, never a named person. */
export const RENTER_ONLY_ROLES: readonly LeasePartyRole[] = ['primary_renter', 'co_renter']

export function isRenterOnlyRole(role: string): boolean {
  return (RENTER_ONLY_ROLES as readonly string[]).includes(role)
}

export interface LeaseParty {
  id: string
  lease_id: string
  renter_id?: string | null
  salutation?: string | null
  full_name?: string | null
  phone?: string | null
  email?: string | null
  role: LeasePartyRole
  responsible_share?: number | null
  is_active: boolean
  joined_at?: string | null
  has_signed: boolean
  signed_at?: string | null
  notes?: string | null
  renter_name?: string | null
  renter_code?: string | null
  renter_salutation?: string | null
}

export interface LeasePartyInput {
  role?: LeasePartyRole
  renter_id?: string
  salutation?: string
  full_name?: string
  phone?: string
  email?: string
  responsible_share?: number
  notes?: string
  has_signed?: boolean
}

const NIL_UUID = '00000000-0000-0000-0000-000000000000'

/** Normalises a party from the backend: a named person has no renter, whether the id is absent or the nil UUID. */
function normalize(p: LeaseParty): LeaseParty {
  return p.renter_id === NIL_UUID || p.renter_id === '' ? { ...p, renter_id: null } : p
}

const base = (leaseId: string) => `/leases/${leaseId}/parties`

export const leasePartiesApi = {
  async list(leaseId: string): Promise<LeaseParty[]> {
    const res = await apiClient.get(base(leaseId))
    return ((res.data?.data?.parties ?? []) as LeaseParty[]).map(normalize)
  },
  async create(leaseId: string, input: LeasePartyInput): Promise<LeaseParty> {
    const res = await apiClient.post(base(leaseId), input)
    return normalize(res.data?.data?.party as LeaseParty)
  },
  async update(leaseId: string, partyId: string, input: LeasePartyInput): Promise<LeaseParty> {
    const res = await apiClient.patch(`${base(leaseId)}/${partyId}`, input)
    return normalize(res.data?.data?.party as LeaseParty)
  },
  async remove(leaseId: string, partyId: string, reason?: string): Promise<void> {
    await apiClient.delete(`${base(leaseId)}/${partyId}`, reason ? { params: { reason } } : undefined)
  },
}
