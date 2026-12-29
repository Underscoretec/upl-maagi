/**
 * Property declarations on the tax files (property tax redesign P1.3): GET/POST /tax/property-declarations,
 * GET/PATCH /tax/property-declarations/{id}, GET/POST /tax/declaration-campaigns. Amounts in minor units.
 */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

export type DeclarationKind = 'annual' | 'initial' | 'supplementary'
export type DeclarationStatus =
  | 'fiscal_review_scheduled'
  | 'declaration_required'
  | 'no_filing_required'
  | 'in_preparation'
  | 'awaiting_approval'
  | 'ready_for_submission'
  | 'submitted'
  | 'acknowledged'
  | 'cancelled'
export type DeadlineState = 'on_track' | 'past_internal_target' | 'legally_overdue'
export type DeclarationAction =
  | 'record_review'
  | 'prepare'
  | 'set_lease'
  | 'mark_ready'
  | 'record_approval'
  | 'set_owner_approval'
  | 'submit'
  | 'acknowledge'
  | 'set_statutory_due_date'
  | 'notes'
  | 'cancel'

export interface DeclarationTargets {
  review?: string
  preparation?: string
  approval?: string
  filing?: string
}

export interface DeclarationFormLease {
  lease_id: string
  lease_number?: string
  property_id: string
  unit?: string
  lease_type?: string
  renter_name: string
  start_date?: string
  end_date?: string
  months_in_year: number
  monthly_rent: number
  annual_rent: number
  included: boolean
  exclude_reason?: string
}

export interface DeclarationFormProperty {
  property_id: string
  title: string
  code?: string
  property_type?: string
  address?: string
  city?: string
  municipality?: string
  district?: string
  neighborhood?: string
  estate?: string
  lot_number?: string
  block?: string
  parcel?: string
  section?: string
  title_deed_number?: string
  land_registry_ref?: string
}

export interface DeclarationForm {
  reference_year: number
  currency: string
  taxpayer: {
    owner_id: string
    name: string
    salutation?: string
    owner_code?: string
    taxpayer_type?: string
    legal_form?: string
    has_account_number: boolean
    account_number_last4?: string
    phone?: string
    email?: string
    address?: string
    city?: string
  }
  asset_label: string
  cadastral_reference?: string
  properties: DeclarationFormProperty[]
  leases: DeclarationFormLease[]
}

export interface Declaration {
  id: string
  dossier_id: string
  taxable_asset_id: string
  taxpayer_profile_id?: string
  fiscal_year: number
  kind: DeclarationKind
  status: DeclarationStatus
  declaration_category: string
  owner: { id: string; name: string; salutation?: string; code?: string }
  asset_label: string
  asset_authority_reference?: string
  review_outcome?: 'declaration_required' | 'annual_review_only'
  review_note?: string
  reviewed_at?: string
  trigger?: string
  trigger_note?: string
  effective_date?: string
  discovery_date?: string
  statutory_due_date?: string
  internal_targets: DeclarationTargets
  next_target?: string
  deadline_state: DeadlineState
  requires_owner_approval: boolean
  approval_requested_at?: string
  approved_on?: string
  approval_note?: string
  approval_file_id?: string
  form?: DeclarationForm
  form_prepared_at?: string
  annual_rental_value: number
  currency: string
  fee: { scale: number; excl_vat: number; vat: number; total: number; policy: string }
  fee_charged_at?: string
  submitted_on?: string
  submission_method: 'paper' | 'online'
  submission_reference?: string
  acknowledged_on?: string
  acknowledgement_reference?: string
  acknowledgement_file_id?: string
  notes?: string
  cancelled_reason?: string
  actions: DeclarationAction[]
  created_at: string
  updated_at: string
}

export interface DeclarationList {
  declarations: Declaration[]
  counts: Partial<Record<DeclarationStatus, number>>
  /** Open declarations legally_overdue or past_internal_target, over the same filters. */
  attention: Partial<Record<'legally_overdue' | 'past_internal_target', number>>
}

export interface CampaignCategory {
  code: string
  statutory_due_date?: string
  window_start?: string
  annual_required: boolean
  tax_files: number
  with_declaration: number
}

export interface Campaigns {
  fiscal_year: number
  categories: CampaignCategory[]
  unclassified: number
}

export interface DeclarationQuery {
  fiscal_year?: number
  /** One status, or several separated by commas. */
  status?: string
  deadline_state?: string
  kind?: string
  declaration_category?: string
  owner_id?: string
  dossier_id?: string
  search?: string
  include_cancelled?: boolean
}

export interface CreateDeclaration {
  dossier_id: string
  kind: DeclarationKind
  requires_owner_approval: boolean
  trigger?: string
  trigger_note?: string
  effective_date?: string
  discovery_date?: string
  statutory_due_date?: string
  notes?: string
}

export interface UpdateDeclaration {
  action: DeclarationAction
  outcome?: 'declaration_required' | 'annual_review_only'
  note?: string
  date?: string
  reference?: string
  method?: 'paper' | 'online'
  file_id?: string
  approved?: boolean
  requires_owner_approval?: boolean
  lease_id?: string
  included?: boolean
  reason?: string
}

/** Fills the lists a Go nil slice sends as null. */
function normalize(d: Declaration): Declaration {
  const out = { ...d, actions: d.actions ?? [], internal_targets: d.internal_targets ?? {} }
  if (out.form) out.form = { ...out.form, properties: out.form.properties ?? [], leases: out.form.leases ?? [] }
  return out
}

export async function listDeclarations(q: DeclarationQuery): Promise<DeclarationList> {
  const response = await apiClient.get<ApiResponse<DeclarationList>>('/tax/property-declarations', {
    params: { ...q, search: q.search?.trim() || undefined, status: q.status || undefined, deadline_state: q.deadline_state || undefined, kind: q.kind || undefined, declaration_category: q.declaration_category || undefined }
  })
  const data = handleApiResponse(response)
  return { declarations: (data?.declarations ?? []).map(normalize), counts: data?.counts ?? {}, attention: data?.attention ?? {} }
}

export async function getDeclaration(id: string): Promise<Declaration> {
  const response = await apiClient.get<ApiResponse<Declaration>>(`/tax/property-declarations/${id}`)
  return normalize(handleApiResponse(response))
}

export async function createDeclaration(body: CreateDeclaration): Promise<Declaration> {
  const response = await apiClient.post<ApiResponse<Declaration>>('/tax/property-declarations', body)
  return normalize(handleApiResponse(response))
}

export async function updateDeclaration(id: string, body: UpdateDeclaration): Promise<Declaration> {
  const response = await apiClient.patch<ApiResponse<Declaration>>(`/tax/property-declarations/${id}`, body)
  return normalize(handleApiResponse(response))
}

export async function listCampaigns(fiscalYear: number): Promise<Campaigns> {
  const response = await apiClient.get<ApiResponse<Campaigns>>('/tax/declaration-campaigns', { params: { fiscal_year: fiscalYear } })
  const data = handleApiResponse(response)
  return { fiscal_year: data?.fiscal_year ?? fiscalYear, categories: data?.categories ?? [], unclassified: data?.unclassified ?? 0 }
}

export async function startCampaign(body: { fiscal_year: number; declaration_category: string; requires_owner_approval: boolean }): Promise<{ created: number; already_started: number }> {
  const response = await apiClient.post<ApiResponse<{ created: number; already_started: number }>>('/tax/declaration-campaigns', body)
  return handleApiResponse(response)
}
