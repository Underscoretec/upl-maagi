/**
 * Prospect proforma lifecycle (draft -> issued -> agreed), backed by
 * /prospects/:id/proforma and /prospects/:id/lease-terms. Wire types stay snake_case.
 */
import { apiClient, handleApiResponse } from './apiClient'
import { buildCreateLeasePayload } from './leaseApi'
import type { ApiResponse } from '@/types/api'
import type { CreateLeaseRequest } from '@/types/lease'

export type ProformaStatus =
  | 'draft'
  | 'issued'
  | 'pending_approval'
  | 'agreed'
  | 'superseded'
  | 'expired'
  | 'withdrawn'

export type ProformaAction = 'issue' | 'accept' | 'revise' | 'extend' | 'withdraw'

export interface ProformaSnapshotLine {
  code: string
  description: string
  kind: string
  quantity: number
  unit_price_minor: number
  total_minor: number
  /** Catalog labels by locale (absent for deposit, advance rent and custom lines). */
  translations?: Record<string, string>
}

export interface ProformaSnapshot {
  currency: string
  lease_type: string
  monthly_rent_minor: number
  lines: ProformaSnapshotLine[] | null
  total_minor: number
}

/** One line of the difference between the default and the proposed terms (amounts in minor units). */
export interface ProformaApprovalDiffLine {
  section: string
  /** Line code: security_deposit, prepaid_rent_month_N, fee:<code>, custom_fee_N, rent, recurring_fee, agency_commission... */
  code: string
  label: string
  default?: number | null
  proposed?: number | null
  /** Free text, e.g. the commission override. */
  detail?: string
}

/** Server evaluation of whether the terms need agency-owner approval. */
export interface ProformaApprovalEvaluation {
  required: boolean
  /** approvals.lease_terms.mode (off | any_change ...). */
  mode?: string
  diff?: ProformaApprovalDiffLine[] | null
}

export interface ProformaApproval {
  required: boolean
  diff?: ProformaApprovalDiffLine[] | null
  decision?: string
  decided_by?: string
  decided_at?: string
  note?: string
}

export interface Proforma {
  id: string
  prospect_id: string
  lease_id: string
  version: number
  status: ProformaStatus
  issued_at?: string
  valid_until?: string
  extended_from?: string
  extend_reason?: string
  accepted_at?: string
  agreed_at?: string
  justification?: string
  approval?: ProformaApproval
  snapshot?: ProformaSnapshot
  total_minor?: number
  currency?: string
  note?: string
  created_at: string
  updated_at: string
}

export interface ProformaState {
  lease_id?: string
  /** leasing.proforma_validity_days: validity of a sent proforma; an unsent draft lapses after as many idle days. */
  validity_days?: number
  current?: Proforma | null
  /** Approval evaluation of the draft lease; absent once a version is locked. */
  approval?: ProformaApprovalEvaluation | null
  /** Newest first; may arrive as null from the API. */
  history: Proforma[] | null
}

export interface ProformaPatch {
  action: ProformaAction
  valid_until?: string
  reason?: string
  justification?: string
}

const base = (prospectId: string) => `/prospects/${prospectId}`

export const proformaApi = {
  async get(prospectId: string): Promise<ProformaState> {
    const resp = await apiClient.get<ApiResponse<ProformaState>>(`${base(prospectId)}/proforma`)
    return handleApiResponse(resp)
  },

  /** Create (first save) or update the prospect's draft lease; same body as the create-lease payload. */
  async saveLeaseTerms(prospectId: string, request: CreateLeaseRequest): Promise<ProformaState> {
    const resp = await apiClient.put<ApiResponse<ProformaState>>(
      `${base(prospectId)}/lease-terms`,
      buildCreateLeasePayload(request),
    )
    return handleApiResponse(resp)
  },

  async transition(prospectId: string, patch: ProformaPatch): Promise<ProformaState> {
    // Undefined optionals are dropped so the body only carries what the action needs.
    const body: Record<string, unknown> = { action: patch.action }
    if (patch.valid_until) body.valid_until = patch.valid_until
    if (patch.reason) body.reason = patch.reason
    if (patch.justification) body.justification = patch.justification
    const resp = await apiClient.patch<ApiResponse<ProformaState>>(
      `${base(prospectId)}/proforma`,
      body,
    )
    return handleApiResponse(resp)
  },

  /** Raw (snake_case) draft lease, used to hydrate the form. */
  async getDraftLease(leaseId: string): Promise<Record<string, unknown>> {
    const resp = await apiClient.get<ApiResponse<Record<string, unknown>>>(`/leases/${leaseId}`)
    const data = handleApiResponse(resp) as Record<string, unknown>
    return (data.lease as Record<string, unknown> | undefined) ?? data
  },
}
