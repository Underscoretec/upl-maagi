export type ProspectStatus =
  | 'prospect'
  | 'applicant'
  | 'in_vetting'
  | 'approved'
  | 'renter'
  | 'former_renter'
  | 'rejected'

export type ProspectSource =
  | 'website'
  | 'agent'
  | 'referral'
  | 'walk_in'
  | 'social_media'
  | 'advertisement'
  | 'unknown'

export interface Money {
  amount: number
  currency: string
}

export interface BudgetRange {
  min: Money
  max: Money
  currency: string
}

export interface StatusTransition {
  from_status: ProspectStatus | null
  to_status: ProspectStatus
  transition_at: string
  transition_by: string
  reason?: string
}

export interface EmploymentInfo {
  employer_name: string
  job_title: string
  employment_length_years?: number
  annual_income?: number
  supervisor_contact?: string
  employment_status: string
}

export interface Reference {
  name: string
  relation: string
  phone: string
  email?: string
}

export interface ApplicationData {
  employment_info: EmploymentInfo
  references: Reference[]
  documents?: Array<{
    type: string
    file_id: string
  }>
  consent_credit_check: boolean
  consent_background_check: boolean
  consent_employment_verification: boolean
}

export interface VettingStep {
  step_name: string
  status: 'pending' | 'in_progress' | 'completed' | 'failed'
  result?: 'pass' | 'fail'
  score?: number
  notes?: string
  completed_at?: string
}

export interface VettingStatus {
  prospect_id: string
  status: 'pending' | 'in_progress' | 'completed'
  overall_score?: number
  pass_threshold?: number
  passed?: boolean
  steps: VettingStep[]
  completed_at?: string
}

/** Prospect engagement dimension — mirrors backend domain.ProspectEngagementType. */
export type ProspectEngagementType = 'rental' | 'sales' | 'tax'

export interface Prospect {
  id: string
  tenant_id: string
  email: string
  first_name: string
  last_name: string
  phone_number?: string
  // Title code (mr, mrs, miss, dr, me, pr), null when none
  salutation?: string | null
  status: ProspectStatus
  status_history: StatusTransition[]
  source: ProspectSource
  engagement_type?: ProspectEngagementType
  interested_properties?: string[]
  desired_move_date?: string
  budget_range?: BudgetRange
  notes?: string
  tags?: string[]
  application_data?: ApplicationData
  application_submitted_at?: string
  application_submitted_by?: string
  approved_at?: string
  approved_by?: string
  rejected_at?: string
  rejected_by?: string
  rejection_reason?: string
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
}

export interface CreateProspectRequest {
  email: string
  first_name: string
  last_name: string
  phone_number: string
  // Title code (mr, mrs, miss, dr, me, pr); omitted when none
  salutation?: string
  source: ProspectSource
  engagement_type?: ProspectEngagementType
  interested_properties?: string[]
  desired_move_date?: string
  budget_range?: BudgetRange
  notes?: string
  tags?: string[]
}

export interface UpdateProspectRequest {
  // Title code; omitted = unchanged, '' clears
  salutation?: string
  first_name?: string
  last_name?: string
  phone_number?: string
  engagement_type?: ProspectEngagementType
  interested_properties?: string[]
  desired_move_date?: string
  budget_range?: BudgetRange
  notes?: string
  tags?: string[]
}

export interface Address {
  street: string
  city: string
  country: string
}

export interface EmergencyContact {
  name: string
  phone_number: string
}

export interface PersonalInfo {
  date_of_birth: string
  number_of_children: number
  previous_address: Address
  emergency_contact: EmergencyContact
}

export interface EmployerContact {
  name: string
  phone_number: string
}

export interface EmploymentInfoSubmission {
  employment_status: string
  employer_contact: EmployerContact
  income_verified: boolean
  years_employed: number
}

export interface ReferenceSubmission {
  name: string
  relationship: string
  phone: string
  years_known: number
}

export interface SubmitApplicationRequest {
  personal_info: PersonalInfo
  employment_info: EmploymentInfoSubmission
  references?: ReferenceSubmission[]
  consent_credit_check: boolean
}

export interface ApproveProspectRequest {
  reason?: string
}

export interface RejectProspectRequest {
  reason: string
}

export interface ProspectListResponse {
  success: boolean
  data: {
    prospects: Prospect[]
    total: number
    page: number
    limit: number
  }
}

export interface ProspectResponse {
  success: boolean
  message?: string
  data: {
    prospect: Prospect
  }
}

export interface VettingStatusResponse {
  success: boolean
  data: VettingStatus
}
