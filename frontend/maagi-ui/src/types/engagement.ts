import type { BaseFilters } from '@/types/api'

export type EngagementType = 'rental' | 'sales' | 'tax'
export type EngagementStatus = 'draft' | 'active' | 'paused' | 'closed'

export interface Engagement {
  id: string
  tenant_id: string
  property_id: string
  owner_id: string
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
  /** RFC3339 date the new commission rate applies from; earlier periods keep the previous rate. */
  commission_effective_from?: string
  metadata?: Record<string, unknown>
  notes?: string
}

export interface EngagementFilters extends BaseFilters {
  status?: EngagementStatus
  engagement_type?: EngagementType
  property_id?: string
  owner_id?: string
}

export interface EngagementListFilters {
  search?: string
  status?: EngagementStatus
  engagement_type?: EngagementType
  property_id?: string
  owner_id?: string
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
  drafts_count: number
}
