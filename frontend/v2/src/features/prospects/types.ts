import type { Money } from '@/lib/format'

/** Every prospect status (rental/domain/prospect.go), in pipeline order. */
export const PROSPECT_STATUSES = [
  'prospect',
  'visiting',
  'applicant',
  'in_vetting',
  'approved',
  'lease_created',
  'payment_received',
  'pre_delivery',
  'delivering',
  'keys_handed_over',
  'renter',
  'former_renter',
  'rejected',
  'closed',
] as const
export type ProspectStatus = (typeof PROSPECT_STATUSES)[number]

/** Where a prospect came from (domain/prospect.go validSources). */
export const PROSPECT_SOURCES = [
  'walk_in',
  'website',
  'agent',
  'referral',
  'social_media',
  'advertisement',
  'unknown',
] as const
export type ProspectSource = (typeof PROSPECT_SOURCES)[number]

/** What the prospect is funnelled toward (prospect_engagement_type.go). */
export const ENGAGEMENT_TYPES = ['rental', 'sales', 'tax'] as const
export type ProspectEngagementType = (typeof ENGAGEMENT_TYPES)[number]

/** Title codes the backend accepts (shared/domain/salutation.go). */
export const SALUTATIONS = ['mr', 'mrs', 'miss', 'dr', 'me', 'pr'] as const
export type Salutation = (typeof SALUTATIONS)[number]

/** One status change of a prospect (prospect.go StatusTransition). */
export interface ApiStatusTransition {
  from_status: string | null
  to_status: string
  transition_at: string
  transition_by: string
  reason?: string
}

/** A prospect as GET /prospects and /prospects/:id send it; only what the screens use. */
export interface ApiProspect {
  id: string
  email: string
  first_name: string
  last_name: string
  phone_number: string
  salutation: string | null
  engagement_type?: string
  status: ProspectStatus | string
  status_history: ApiStatusTransition[] | null
  interested_properties: string[] | null
  desired_move_date?: string | null
  budget_range?: { min?: Money | null; max?: Money | null; currency?: string } | null
  source: string
  notes?: string
  lease_id?: string | null
  renter_profile_id?: string | null
  approved_at?: string | null
  rejected_at?: string | null
  created_at: string
  updated_at: string
}

/** A prospect with what its application filled in (same response). */
export type ApiProspectDetail = ApiProspect & ApiProspectApplication

/** GET /prospects → data (prospect_service.go ProspectsListResponse). */
export interface ApiProspectPage {
  prospects: ApiProspect[] | null
  total: number
  page: number
  page_size: number
}

export interface ProspectListFilters {
  page: number
  status?: ProspectStatus
  source?: ProspectSource
  /** An email or a phone number, or part of one. */
  search?: string
}

/** GET /prospects/:id/transitions → data. */
export interface ApiProspectTransitions {
  current_status: string
  workflow_type: string
  /** Action names: the next stage's action, the always-available exits, "reopen". */
  transitions: string[] | null
}

/** POST /prospects body (CreateProspectRequest), as the form sends it. */
export interface CreateProspectPayload {
  email: string
  first_name: string
  last_name: string
  phone_number: string
  salutation?: Salutation
  engagement_type: ProspectEngagementType
  interested_properties?: string[]
  desired_move_date?: string
  budget_range?: { min?: Money; max?: Money; currency: string }
  source: ProspectSource
  notes?: string
}

/** PUT /prospects/:id body (UpdateProspectRequest): the email can't change. */
export type UpdateProspectPayload = Omit<
  CreateProspectPayload,
  'email' | 'source' | 'salutation'
> & {
  /** "" clears it. */
  salutation: string
  interested_properties: string[]
  notes: string
}

/** Employment status codes (domain/prospect.go EmploymentInformation). */
export const EMPLOYMENT_STATUSES = [
  'employed',
  'self_employed',
  'unemployed',
  'student',
  'retired',
] as const
export type EmploymentStatus = (typeof EMPLOYMENT_STATUSES)[number]

/** Who a reference is to the applicant (the old app's list). */
export const REFERENCE_RELATIONSHIPS = [
  'former_landlord',
  'employer',
  'colleague',
  'friend',
  'family',
  'other',
] as const

/** Identity documents (domain PersonalInformation.IDType). */
export const ID_TYPES = ['national_id', 'passport', 'driver_license'] as const
export const MARITAL_STATUSES = ['single', 'married', 'divorced', 'widowed'] as const

export interface ApiContact {
  name: string
  phone_number: string
  email?: string
  relationship?: string
}

/** The application, as GET /prospects/:id sends it once submitted. */
export interface ApiProspectApplication {
  personal_info?: {
    date_of_birth?: string | null
    nationality?: string
    id_type?: string
    id_number?: string
    marital_status?: string
    number_of_children?: number
    previous_address?: { street?: string; city?: string; country?: string }
    emergency_contact?: ApiContact
  } | null
  employment_info?: {
    employment_status?: string
    employer_name?: string
    job_title?: string
    employer_contact?: ApiContact
    monthly_income?: Money | null
    income_verified?: boolean
    years_employed?: number
  } | null
  references?:
    | { name: string; relationship: string; phone: string; email?: string; years_known: number }[]
    | null
  consent_credit_check?: boolean
  application_submitted_at?: string | null
  vetting_started_at?: string | null
}

/** PATCH /prospects/:id { action: "submit_application", … } (SubmitApplicationRequest). */
export interface SubmitApplicationPayload {
  personal_info: {
    date_of_birth: string
    nationality?: string
    id_type?: string
    id_number?: string
    marital_status?: string
    number_of_children: number
    previous_address: { street: string; city: string; country: string }
    emergency_contact: ApiContact
  }
  employment_info: {
    employment_status: EmploymentStatus
    employer_name?: string
    job_title?: string
    employer_contact: ApiContact
    monthly_income?: Money
    income_verified: boolean
    years_employed: number
  }
  references: { name: string; relationship: string; phone: string; years_known: number }[]
  consent_credit_check: boolean
}

/** Vetting depth (domain/vetting_workflow.go VettingWorkflowType) offered to start one. */
export const VETTING_TYPES = ['basic', 'standard', 'comprehensive'] as const
export type VettingType = (typeof VETTING_TYPES)[number]

/** GET /prospects/:id/vetting-status → data (VettingStatusResponse). */
export interface ApiVettingStatus {
  prospect_id: string
  status: string
  overall_score: number
  pass_threshold: number
  completed_steps: number
  total_steps: number
  started_at?: string | null
  completed_at?: string | null
  passed: boolean
  failure_reasons?: string[] | null
}

/** What a visit needs: where, when, and a note. Times are the user's local time. */
export interface VisitInput {
  propertyIds: string[]
  title: string
  /** A calendar event type (viewing, interview, meeting…). */
  eventType: string
  /** "YYYY-MM-DD" */
  date: string
  allDay: boolean
  /** "HH:MM", ignored all day */
  start: string
  end: string
  location: string
  description: string
}

/** One difference between the agency's default terms and the proposed ones (minor units). */
export interface ApiProformaDiffLine {
  section: string
  code: string
  label: string
  default: number | null
  proposed: number | null
  detail?: string
}

export const PROFORMA_STATUSES = [
  'draft',
  'issued',
  'pending_approval',
  'agreed',
  'superseded',
  'expired',
  'withdrawn',
] as const
export type ProformaStatus = (typeof PROFORMA_STATUSES)[number]

/** One version of a prospect's proforma (rental/domain/prospect_proforma.go). */
export interface ApiProformaVersion {
  id: string
  lease_id: string
  version: number
  status: ProformaStatus
  issued_at?: string | null
  valid_until?: string | null
  extended_from?: string | null
  extend_reason?: string
  accepted_at?: string | null
  agreed_at?: string | null
  justification?: string
  approval?: {
    required: boolean
    decision?: 'approved' | 'rejected'
    decided_at?: string | null
    note?: string
    diff?: ApiProformaDiffLine[] | null
  } | null
  total_minor?: number | null
  currency?: string
  note?: string
  created_at: string
}

/** GET /prospects/:id/proforma → the current version, every version, and the live approval check. */
export interface ApiProforma {
  lease_id?: string | null
  validity_days: number
  approval?: { required: boolean; mode: string; diff?: ApiProformaDiffLine[] | null } | null
  current?: ApiProformaVersion | null
  history: ApiProformaVersion[]
}

export type ProformaAction = 'issue' | 'accept' | 'revise' | 'extend' | 'withdraw'
