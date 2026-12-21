/**
 * Renter and Applicant Types
 *
 * Types for managing renters throughout their lifecycle:
 * screening, onboarding, active tenancy, and offboarding
 */

export type RenterLifecycleStage =
  | 'screening'
  | 'onboarding'
  | 'active'
  | 'offboarding'
  | 'alumni'

export type RenterStatus =
  | 'upcoming'
  | 'active'
  | 'inactive'
  | 'pending'
  | 'suspended'
  | 'former'
  | 'blacklisted'
  | 'evicted'

export type ApplicationStatus =
  | 'draft'
  | 'submitted'
  | 'under_review'
  | 'background_check'
  | 'approved'
  | 'rejected'
  | 'withdrawn'

export type PaymentStatus =
  | 'current'
  | 'late'
  | 'overdue'
  | 'paid_ahead'

export type LeaseStatus =
  | 'active'
  | 'expiring_soon'
  | 'expired'
  | 'month_to_month'
  | 'terminated'

export type RenterPriority =
  | 'high'
  | 'medium'
  | 'low'

export type InvitationStatus =
  | 'none'
  | 'pending'
  | 'accepted'
  | 'expired'
  | 'cancelled'

export interface RenterProperty {
  id: string
  title: string
  address?: string
  unit?: string
}

export interface RenterApplication {
  id: string
  status: ApplicationStatus
  submittedAt?: string
  reviewedAt?: string
  reviewedBy?: string
  creditScore?: number
  applicationScore?: number
  backgroundCheckStatus?: string
  notes?: string
}

export interface RenterLease {
  id: string
  status: LeaseStatus
  startDate: string
  endDate: string
  monthlyRent: number
  securityDeposit?: number
  renewalOptions?: string
}

export interface Renter {
  id: string
  name: string
  // Title code (mr, mrs, miss, dr, me, pr), null when none
  salutation?: string | null
  email: string
  phone?: string
  secondaryPhone?: string
  renter_code?: string

  // Lifecycle
  lifecycle_stage: RenterLifecycleStage
  status: RenterStatus

  // Invitation tracking
  invitation_status: InvitationStatus
  has_linked_user: boolean

  // Associated data
  property?: RenterProperty
  application?: RenterApplication
  lease?: RenterLease

  // Financial
  monthly_rent?: number
  payment_status?: PaymentStatus
  balance?: number
  security_deposit?: number

  // Screening
  credit_score?: number
  application_score?: number
  application_status?: ApplicationStatus
  background_check_status?: string

  // Documents and onboarding
  documents_collected?: number
  documents_required?: number
  documents_verified?: boolean
  move_in_date?: string
  lease_signed?: boolean

  // Active tenancy
  lease_end_date?: string

  // Offboarding
  move_out_date?: string
  final_inspection_completed?: boolean

  // Flags and alerts
  alert_count?: number
  issue_count?: number
  priority?: RenterPriority
  tags?: string[]

  // Metadata
  createdAt: string
  updatedAt: string
  lastContactAt?: string
  assignedTo?: string
  notes?: string
}

export interface RenterFilters {
  lifecycle_stage?: string
  application_status?: string
  payment_status?: string
  lease_status?: string
  priority?: string
  search?: string
  property_id?: string
  assigned_to?: string
}

export interface RenterQuickFilters {
  urgent: boolean
  needs_attention: boolean
  recent: boolean
}

export interface RenterStats {
  screening: number
  onboarding: number
  active: number
  offboarding: number
  total: number
}

export interface RenterContextAction {
  id: string
  label: string
  icon?: string
  action: string
  variant?: 'default' | 'danger' | 'success'
}
