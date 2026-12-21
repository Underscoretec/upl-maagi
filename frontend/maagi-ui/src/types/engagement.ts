import type { BaseFilters } from '@/types/api'

export type EngagementType = 'rental' | 'sales' | 'tax'
export type EngagementStatus = 'draft' | 'scheduled' | 'active' | 'paused' | 'closed'
export type CommissionType = 'percent' | 'fixed' | 'tiered'
export type CommissionTierMode = 'flat_by_band' | 'progressive'

/** One band of a tiered commission. `up_to` is an inclusive upper bound (major units); null = the last, open-ended band. */
export interface CommissionTier {
  up_to: number | null
  rate: number
}

/** Commission terms as stored on an engagement (and as sent on create/update). */
export interface CommissionTerms {
  commission_type?: CommissionType
  /** Percent, 0-100. */
  commission_rate?: number
  /** Fixed fee in major units (per month / per sale / per year by service). */
  commission_amount?: number
  commission_tiers?: CommissionTier[] | null
  commission_tier_mode?: CommissionTierMode
}

export interface Engagement extends CommissionTerms {
  id: string
  reference?: string
  tenant_id: string
  property_id: string
  owner_id: string
  engagement_type: EngagementType
  status: EngagementStatus
  start_date?: string
  end_date?: string
  metadata?: Record<string, unknown>
  notes?: string
  property_title?: string
  property_neighborhood?: string
  property_district?: string
  property_city?: string
  owner_name?: string
  owner_salutation?: string | null
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
}

export interface CreateEngagementRequest extends CommissionTerms {
  property_id: string
  owner_id?: string
  engagement_type: EngagementType
  start_date?: string
  end_date?: string
  metadata?: Record<string, unknown>
  notes?: string
}

export interface UpdateEngagementRequest extends CommissionTerms {
  start_date?: string
  /** null clears the end date (open-ended again). */
  end_date?: string | null
  /** RFC3339 date the new commission rate applies from; earlier periods keep the previous rate. */
  commission_effective_from?: string
  metadata?: Record<string, unknown>
  notes?: string
}

/** A property with all its engagements (current first, then history). */
export interface PropertyEngagements {
  property_id: string
  property_title?: string
  property_neighborhood?: string
  property_district?: string
  property_city?: string
  owner_id?: string
  owner_name?: string
  owner_salutation?: string | null
  /** Current leases with their own commission rate (wins over the engagement's). */
  lease_overrides: number
  engagements: Engagement[]
}

export interface PropertyEngagementsResponse {
  items: PropertyEngagements[]
  /** Properties matching the filters. */
  total: number
  /** Engagements within those properties that match the filters. */
  matching_engagements: number
  page: number
  page_size: number
}

export interface PropertyEngagementsFilters {
  q?: string
  owner_id?: string
  property_id?: string
  type?: EngagementType
  status?: EngagementStatus
  expiring?: boolean
  without_active_rental?: boolean
  page?: number
  page_size?: number
}

export interface EngagementFilters extends BaseFilters {
  status?: EngagementStatus
  engagement_type?: EngagementType
  property_id?: string
  owner_id?: string
  expiring?: boolean
}

export interface EngagementListFilters {
  search?: string
  status?: EngagementStatus
  engagement_type?: EngagementType
  property_id?: string
  owner_id?: string
  expiring?: boolean
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
  preset?: string
}

export interface EngagementListResponse {
  engagements: Engagement[]
  total: number
  offset: number
  limit: number
}

export interface EngagementStatistics {
  total: number
  by_status: Record<string, number>
  by_type: Record<string, number>
  by_type_and_status: Record<string, Record<string, number>>
  expiring_soon: number
  properties_without_active_rental?: number
  drafts_count: number
}
