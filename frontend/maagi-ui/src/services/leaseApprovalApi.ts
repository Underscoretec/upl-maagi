/**
 * Agency-owner approval of proforma terms that differ from the agency defaults.
 * Reads GET /prospects/:id/proforma and decides with
 * PATCH /prospects/:id/proforma/versions/:version. Wire types stay snake_case.
 */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'

export type ApprovalSection = 'first_payment' | 'each_period' | 'commission' | string

export interface ApprovalDiffLine {
  section: ApprovalSection
  code: string
  label: string
  /** Minor units; null when the line does not exist in the default document. */
  default: number | null
  /** Minor units; null when the line is dropped in the proposal. */
  proposed: number | null
  detail?: string
}

export interface VersionApproval {
  required: boolean
  decision?: 'approved' | 'rejected' | string
  decided_by?: string
  decided_at?: string
  note?: string
  diff?: ApprovalDiffLine[] | null
}

export interface ApprovalSnapshotLine {
  code: string
  description: string
  kind: string
  quantity: number
  unit_price_minor: number
  total_minor: number
  /** Catalog labels by locale (absent for deposit, advance rent and custom lines). */
  translations?: Record<string, string>
}

export interface ApprovalVersion {
  id: string
  prospect_id: string
  lease_id?: string
  version: number
  status: string
  number?: string
  issued_at?: string
  valid_until?: string
  accepted_at?: string
  agreed_at?: string
  justification?: string
  note?: string
  approval?: VersionApproval
  snapshot?: {
    currency: string
    monthly_rent_minor: number
    total_minor: number
    lines: ApprovalSnapshotLine[] | null
  }
  total_minor?: number
  currency?: string
  created_by?: string
}

export interface ApprovalProformaState {
  lease_id?: string
  current?: ApprovalVersion | null
  history: ApprovalVersion[] | null
}

export interface ApprovalDecision {
  decision: 'approved' | 'rejected'
  note?: string
}

export class LeaseApprovalError extends Error {
  constructor(public code: string, message: string, public status: number) {
    super(message)
    this.name = 'LeaseApprovalError'
  }
}

function toError(err: unknown, fallback: string): LeaseApprovalError {
  const e = err as {
    response?: { status?: number; data?: { code?: string; error?: { code?: string }; message?: string } }
    message?: string
  }
  const body = e?.response?.data ?? {}
  const status = e?.response?.status ?? 0
  const code = body.code ?? body.error?.code ?? (status === 403 ? 'FORBIDDEN' : fallback)
  return new LeaseApprovalError(code, body.message ?? e?.message ?? 'Unknown error', status)
}

export const leaseApprovalApi = {
  async getProforma(prospectId: string): Promise<ApprovalProformaState> {
    try {
      const resp = await apiClient.get<ApiResponse<ApprovalProformaState>>(`/prospects/${prospectId}/proforma`)
      return handleApiResponse(resp)
    } catch (err) {
      throw toError(err, 'APPROVAL_LOAD_FAILED')
    }
  },

  async decide(prospectId: string, version: number, d: ApprovalDecision): Promise<ApprovalProformaState> {
    try {
      const approval: Record<string, string> = { decision: d.decision }
      if (d.note?.trim()) approval.note = d.note.trim()
      const resp = await apiClient.patch<ApiResponse<ApprovalProformaState>>(
        `/prospects/${prospectId}/proforma/versions/${version}`,
        { approval },
      )
      return handleApiResponse(resp)
    } catch (err) {
      throw toError(err, 'APPROVAL_DECISION_FAILED')
    }
  },

  /** Best-effort context reads; each returns null when unavailable. */
  async getProspect(prospectId: string): Promise<Record<string, any> | null> {
    try {
      const resp = await apiClient.get<ApiResponse<Record<string, any>>>(`/prospects/${prospectId}`)
      const d = handleApiResponse(resp) as Record<string, any>
      return (d.prospect as Record<string, any> | undefined) ?? d
    } catch {
      return null
    }
  },

  async getLease(leaseId: string): Promise<Record<string, any> | null> {
    try {
      const resp = await apiClient.get<ApiResponse<Record<string, any>>>(`/leases/${leaseId}`)
      const d = handleApiResponse(resp) as Record<string, any>
      return (d.lease as Record<string, any> | undefined) ?? d
    } catch {
      return null
    }
  },

  async getUserName(userId: string): Promise<string | null> {
    try {
      const resp = await apiClient.get<ApiResponse<Record<string, any>>>(`/users/${userId}`)
      const d = handleApiResponse(resp) as Record<string, any>
      const u = (d.user as Record<string, any> | undefined) ?? d
      const name = [u.first_name, u.last_name].filter(Boolean).join(' ').trim()
      return name || (u.email as string) || null
    } catch {
      return null
    }
  },
}
