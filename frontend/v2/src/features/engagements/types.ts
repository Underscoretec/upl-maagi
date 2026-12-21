/**
 * Engagements (engagement module): a management mandate between the agency and
 * a property's owner for one service. Shapes checked against the Go code
 * (engagement/application/services/engagement_service.go), not only the
 * OpenAPI file; snake_case as sent.
 */

/** EngagementType in engagement/domain/engagement_type.go. */
export const ENGAGEMENT_TYPES = ['rental', 'sales', 'tax'] as const
export type EngagementType = (typeof ENGAGEMENT_TYPES)[number]

/** EngagementStatus in engagement/domain/engagement_status.go, in lifecycle order. */
export const ENGAGEMENT_STATUSES = ['draft', 'scheduled', 'active', 'paused', 'closed'] as const
export type EngagementStatus = (typeof ENGAGEMENT_STATUSES)[number]

/** engagement/domain/engagement_commission.go. */
export const COMMISSION_TYPES = ['percent', 'fixed', 'tiered'] as const
export type CommissionType = (typeof COMMISSION_TYPES)[number]

export const TIER_MODES = ['flat_by_band', 'progressive'] as const
export type TierMode = (typeof TIER_MODES)[number]

/**
 * One band of a tiered commission. Amounts are in MAJOR units of the agency's
 * currency (the engagement API never uses minor units): XOF has none, so
 * they are the same there.
 */
export interface CommissionBand {
  /** Inclusive upper bound of the monthly rent (or sale price); null for the last band. */
  up_to: number | null
  /** Percent, 0–100. */
  rate: number
}

/** EngagementResponse. Dates are RFC 3339 timestamps at midnight UTC. */
export interface ApiEngagement {
  id: string
  /** The agency's reference, e.g. ENG-0012. */
  reference?: string
  property_id: string
  owner_id: string
  engagement_type: EngagementType | string
  status: EngagementStatus | string
  start_date?: string | null
  end_date?: string | null
  /** Percent, for commission_type percent (or no type: percent is the default). */
  commission_rate?: number | null
  commission_type?: CommissionType | string
  /** Major units per period (month for rental, sale for sales, year for tax). */
  commission_amount?: number | null
  commission_tiers?: CommissionBand[] | null
  commission_tier_mode?: TierMode | string
  notes?: string
  /** Filled by GET (a JOIN), not by create, update or actions. */
  property_title?: string
  property_neighborhood?: string
  property_district?: string
  property_city?: string
  owner_name?: string
  owner_salutation?: string
  created_at: string
  updated_at: string
}

/** The commission fields of a create or update body. */
export interface CommissionPayload {
  commission_type: CommissionType
  commission_rate?: number
  commission_amount?: number
  commission_tiers?: CommissionBand[]
  commission_tier_mode?: TierMode
}

/**
 * POST /engagements. The owner comes from the property when left out. Dates
 * are Go time.Time: a full timestamp, not a bare YYYY-MM-DD.
 */
export interface CreateEngagementPayload extends CommissionPayload {
  property_id: string
  engagement_type: EngagementType
  start_date: string
  end_date?: string
  notes?: string
}

/**
 * PATCH /engagements/{id} without `action`: only the fields sent change.
 * `end_date: null` makes the engagement open-ended again.
 */
export interface UpdateEngagementPayload extends Partial<CommissionPayload> {
  start_date?: string
  end_date?: string | null
  /** A commission change on a running engagement applies from this day. */
  commission_effective_from?: string
  notes?: string
}

/** The list's filters, kept in the URL. */
export interface EngagementListFilters {
  page: number
  type?: EngagementType
  status?: EngagementStatus
  /** Active engagements ending within 30 days. */
  expiring?: boolean
  /** Property title, owner name or reference. */
  search?: string
}

/** GET /engagements/statistics → data (EngagementStatisticsResponse). */
export interface ApiEngagementStatistics {
  total: number
  by_status: Partial<Record<string, number>>
  by_type: Partial<Record<string, number>>
  by_type_and_status: Partial<Record<string, Partial<Record<string, number>>>>
  /** Active engagements ending within 30 days. */
  expiring_soon: number
  drafts_count: number
  properties_without_active_rental: number
}
