/**
 * Owner-related types and interfaces
 */

export type OwnerType =
  | 'individual' | 'individual_enterprise' | 'company' | 'nonprofit' | 'public_body' | 'other_organization'
  | 'trust' | 'partnership' | 'joint_tenancy'
export type OwnerStatus = 'active' | 'inactive' | 'suspended'
export type VerificationStatus = 'pending' | 'verified' | 'rejected'

export interface Owner {
  id: string
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
  tenant_id: string
  version: number
  first_name?: string
  last_name?: string
  company_name?: string
  manager_name?: string
  salutation?: string | null
  manager_salutation?: string | null
  email: string
  phone?: string
  owner_type: OwnerType
  legal_form?: string | null
  owner_code?: string // Human-readable code (format: P-XXXXX)
  status: OwnerStatus
  verification_status: VerificationStatus

  // Financial fields (optional, populated from financial service)
  propertiesCount?: number
  properties_count?: number // Backend uses snake_case
  monthlyRevenue?: number
  paymentStatus?: 'pending' | 'processing' | 'completed' | 'overdue'
  paymentWave?: 1 | 2 // Payment wave assignment (11th or 20th)
  nextPaymentDate?: string
  outstandingBalance?: number
}

// Extended interface for Owner Selector with computed properties
export interface OwnerSelectorItem extends Owner {
  name: string // computed from first_name + last_name or company_name
  propertyCount: number
  monthlyRevenue: number
  alertCount: number
  issueCount: number
  rentedCount: number
  vacantCount: number
  lastActivity: Date
  isFavorite: boolean
  isRecent: boolean
  needsAttention: boolean
  isHighActivity: boolean
  isNew: boolean
}

export interface CreateOwnerData {
  first_name?: string
  last_name?: string
  company_name?: string
  manager_name?: string
  salutation?: string
  manager_salutation?: string
  email: string
  phone?: string
  owner_type: OwnerType
  legal_form?: string
}

export interface UpdateOwnerData extends Partial<CreateOwnerData> {
  status?: OwnerStatus
  verification_status?: VerificationStatus
}

export interface OwnerFilters {
  page?: number
  limit?: number
  search?: string
  owner_type?: OwnerType
  status?: OwnerStatus
  verification_status?: VerificationStatus
  sortBy?: 'name' | 'created_at' | 'updated_at' | 'email'
  sortOrder?: 'asc' | 'desc'
}

export interface OwnerListResponse {
  owners: Owner[]
  total: number
  page: number
  page_size: number
}