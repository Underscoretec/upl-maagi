/**
 * Owner representatives API: the people who act for an owner (legal representative, authorized
 * signatory, main contact, payee). All JSON is snake_case, as returned by the backend.
 */
import { apiClient } from '@/services/apiClient'

export const REPRESENTATIVE_ROLES = ['legal_representative', 'authorized_signatory', 'contact', 'payee'] as const
export type RepresentativeRole = (typeof REPRESENTATIVE_ROLES)[number]
export type VerificationStatus = 'unverified' | 'verified' | 'rejected'

export interface OwnerRepresentative {
  id: string
  owner_id: string
  role: RepresentativeRole
  salutation?: string | null
  /** In which capacity the person acts: a code of the country pack's list (e.g. gerant). */
  capacity?: string | null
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

export interface RepresentativeInput {
  role?: RepresentativeRole
  salutation?: string
  /** A code of the country pack's list; '' clears it on update. */
  capacity?: string
  full_name?: string
  phone?: string
  email?: string
  is_primary?: boolean
  /** YYYY-MM-DD; '' clears on update. */
  effective_from?: string
  effective_to?: string
  notes?: string
}

const base = (ownerId: string) => `/owners/${ownerId}/representatives`

export const ownerRepresentativesApi = {
  async list(ownerId: string): Promise<OwnerRepresentative[]> {
    const res = await apiClient.get(base(ownerId))
    return (res.data?.data?.representatives ?? []) as OwnerRepresentative[]
  },
  async create(ownerId: string, input: RepresentativeInput): Promise<OwnerRepresentative> {
    const res = await apiClient.post(base(ownerId), input)
    return res.data?.data as OwnerRepresentative
  },
  async update(ownerId: string, id: string, input: RepresentativeInput): Promise<OwnerRepresentative> {
    const res = await apiClient.patch(`${base(ownerId)}/${id}`, input)
    return res.data?.data as OwnerRepresentative
  },
  async verify(ownerId: string, id: string): Promise<OwnerRepresentative> {
    const res = await apiClient.patch(`${base(ownerId)}/${id}`, { action: 'verify' })
    return res.data?.data as OwnerRepresentative
  },
  async reject(ownerId: string, id: string): Promise<OwnerRepresentative> {
    const res = await apiClient.patch(`${base(ownerId)}/${id}`, { action: 'reject' })
    return res.data?.data as OwnerRepresentative
  },
  async remove(ownerId: string, id: string): Promise<void> {
    await apiClient.delete(`${base(ownerId)}/${id}`)
  },
}
