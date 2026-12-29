/**
 * Renter representatives API: the people who act for a renter (legal representative, authorized
 * signatory, main contact). A natural person has no legal representative. All JSON is snake_case.
 */
import { apiClient } from '@/services/apiClient'
import type { VerificationStatus } from '@/services/ownerRepresentativesApi'

export const RENTER_REPRESENTATIVE_ROLES = ['legal_representative', 'authorized_signatory', 'contact'] as const
export type RenterRepresentativeRole = (typeof RENTER_REPRESENTATIVE_ROLES)[number]

export interface RenterRepresentative {
  id: string
  renter_id: string
  role: RenterRepresentativeRole
  salutation?: string | null
  full_name: string
  phone?: string | null
  email?: string | null
  is_primary: boolean
  effective_from?: string | null
  effective_to?: string | null
  verification_status: VerificationStatus
  notes?: string | null
  created_at?: string
  updated_at?: string
}

export interface RenterRepresentativeInput {
  role?: RenterRepresentativeRole
  salutation?: string
  full_name?: string
  phone?: string
  email?: string
  is_primary?: boolean
  /** YYYY-MM-DD; '' clears on update. */
  effective_from?: string
  effective_to?: string
  notes?: string
}

const base = (renterId: string) => `/renters/${renterId}/representatives`

export const renterRepresentativesApi = {
  async list(renterId: string): Promise<RenterRepresentative[]> {
    const res = await apiClient.get(base(renterId))
    return (res.data?.data?.representatives ?? []) as RenterRepresentative[]
  },
  async create(renterId: string, input: RenterRepresentativeInput): Promise<RenterRepresentative> {
    const res = await apiClient.post(base(renterId), input)
    return res.data?.data as RenterRepresentative
  },
  async update(renterId: string, id: string, input: RenterRepresentativeInput): Promise<RenterRepresentative> {
    const res = await apiClient.patch(`${base(renterId)}/${id}`, input)
    return res.data?.data as RenterRepresentative
  },
  async verify(renterId: string, id: string): Promise<RenterRepresentative> {
    const res = await apiClient.patch(`${base(renterId)}/${id}`, { action: 'verify' })
    return res.data?.data as RenterRepresentative
  },
  async reject(renterId: string, id: string): Promise<RenterRepresentative> {
    const res = await apiClient.patch(`${base(renterId)}/${id}`, { action: 'reject' })
    return res.data?.data as RenterRepresentative
  },
  async remove(renterId: string, id: string): Promise<void> {
    await apiClient.delete(`${base(renterId)}/${id}`)
  },
}
