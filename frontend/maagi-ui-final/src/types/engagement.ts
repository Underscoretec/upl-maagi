/**
 * Engagement module types.
 * Aligned with backend /api/v1/engagements and engagement-module-design.md.
 */

export type EngagementType = 'rental' | 'sales' | 'tax'
export type EngagementStatus = 'draft' | 'active' | 'paused' | 'closed'

export interface Engagement {
  id: string
  tenant_id: string
  property_id: string
  /** Optional: backend allows engagement without owner (e.g. tax). */
  owner_id?: string
  engagement_type: EngagementType
  status: EngagementStatus
  start_date?: string
  end_date?: string
  commission_rate?: number
  metadata?: Record<string, unknown>
  notes?: string
  property_title?: string
  property_neighborhood?: string
  property_district?: string
  property_city?: string
  owner_name?: string
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
}

export interface CreateEngagementRequest {
  property_id: string
  owner_id?: string
  engagement_type: EngagementType
  start_date?: string
  end_date?: string
  commission_rate?: number
  metadata?: Record<string, unknown>
  notes?: string
}

export interface UpdateEngagementRequest {
  start_date?: string
  end_date?: string
  commission_rate?: number
  metadata?: Record<string, unknown>
  /** Backend: PATCH /api/v1/engagements/:id accepts notes. */
  notes?: string
}

export interface EngagementFilters {
  page?: number
  limit?: number
  offset?: number
  status?: EngagementStatus
  engagement_type?: EngagementType
  property_id?: string
  owner_id?: string
  search?: string
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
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
  drafts_count: number
}
