/**
 * Owner succession API: the case opened when an owner has died or an estate is the owner, and whether
 * payouts are held while it (or the legal representative) is unverified. JSON is snake_case.
 */
import { apiClient } from '@/services/apiClient'

export type SuccessionStatus = 'pending' | 'verified' | 'disputed'
export type PayoutHoldReason = '' | 'succession_not_verified' | 'representative_not_verified'
export type SuccessionAction = 'verify' | 'dispute' | 'reopen'

export interface SuccessionCase {
  id: string
  owner_id: string
  deceased_salutation?: string | null
  deceased_name?: string | null
  death_date?: string | null
  reported_on?: string | null
  status: SuccessionStatus
  heir_count?: number | null
  notes?: string | null
  status_changed_at?: string | null
}

export interface OwnerSuccession {
  case: SuccessionCase | null
  payout_held: boolean
  payout_hold_reason: PayoutHoldReason
}

export interface SuccessionInput {
  deceased_salutation?: string
  deceased_name?: string
  /** YYYY-MM-DD */
  death_date?: string
  reported_on?: string
  /** 0 clears */
  heir_count?: number
  notes?: string
}

const url = (ownerId: string) => `/owners/${ownerId}/succession`

export const ownerSuccessionApi = {
  async get(ownerId: string): Promise<OwnerSuccession> {
    const res = await apiClient.get(url(ownerId))
    const data = res.data?.data ?? {}
    return {
      case: data.case ?? null,
      payout_held: !!data.payout_held,
      payout_hold_reason: (data.payout_hold_reason ?? '') as PayoutHoldReason,
    }
  },
  async save(ownerId: string, input: SuccessionInput): Promise<SuccessionCase> {
    const res = await apiClient.put(url(ownerId), input)
    return res.data?.data as SuccessionCase
  },
  async act(ownerId: string, action: SuccessionAction): Promise<SuccessionCase> {
    const res = await apiClient.patch(url(ownerId), { action })
    return res.data?.data as SuccessionCase
  },
  /** Record the owner as an estate: the backend opens a pending case. */
  async confirmAsSuccession(ownerId: string): Promise<void> {
    await apiClient.patch(`/owners/${ownerId}`, { owner_type: 'succession' })
  },
}
