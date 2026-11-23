/**
 * Ledger Adjustment API service — thin wrapper around `/api/v1/ledger-adjustments/*`.
 *
 * Backend routes (see internal/modules/financial/presentation/routes/financial_routes.go):
 *   GET    /ledger-adjustments                  List with filters
 *   GET    /ledger-adjustments/pending          Pending-approval queue
 *   POST   /ledger-adjustments                  Create draft
 *   GET    /ledger-adjustments/:id              Detail
 *   PATCH  /ledger-adjustments/:id              Update (draft only)
 *   POST   /ledger-adjustments/:id/submit       draft → pending_approval
 *   POST   /ledger-adjustments/:id/approve      pending_approval → approved (first approver)
 *   POST   /ledger-adjustments/:id/second-approve approved stays, records second approver
 *   POST   /ledger-adjustments/:id/reject       pending_approval → rejected
 *   POST   /ledger-adjustments/:id/post         approved → posted (writes ledger entry)
 *   POST   /ledger-adjustments/:id/reverse      posted → reversed (writes mirror entry)
 *   POST   /ledger-adjustments/:id/documents    attach a supporting doc by file_id
 *
 * Four-eyes: `second-approve` is rejected if called by the same user that did the
 * first `approve`. The UI disables the button for that user with a tooltip.
 */

import { apiClient } from './apiClient'
import type {
  LedgerAdjustment,
  CreateLedgerAdjustmentRequest,
  UpdateLedgerAdjustmentRequest,
  RejectLedgerAdjustmentRequest,
  AttachDocumentRequest,
  LedgerAdjustmentListParams,
  LedgerAdjustmentListResponse,
} from '@/types/ledgerAdjustment'

function unwrap<T>(response: { data: { data?: T } & T }): T {
  if (response.data && typeof response.data === 'object' && 'data' in response.data && response.data.data !== undefined) {
    return response.data.data as T
  }
  return response.data as T
}

function buildParams(params: Record<string, unknown>): string {
  const qs = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== '') qs.set(k, String(v))
  }
  return qs.toString()
}

async function list(
  params: LedgerAdjustmentListParams = {},
): Promise<LedgerAdjustmentListResponse> {
  const qs = buildParams({
    status: params.status,
    reason: params.reason,
    target_account_type: params.target_account_type,
    target_account_id: params.target_account_id,
    page: params.page ?? 1,
    page_size: params.page_size ?? 20,
  })
  const response = await apiClient.get(`/ledger-adjustments?${qs}`)
  const raw = unwrap<LedgerAdjustmentListResponse | LedgerAdjustment[]>(response)

  if (Array.isArray(raw)) {
    return { items: raw, total: raw.length, page: 1, page_size: raw.length }
  }
  return raw
}

async function listPending(): Promise<LedgerAdjustment[]> {
  const response = await apiClient.get('/ledger-adjustments/pending')
  const raw = unwrap<{ items?: LedgerAdjustment[] } | LedgerAdjustment[]>(response)
  if (Array.isArray(raw)) return raw
  return raw.items ?? []
}

async function getOne(id: string): Promise<LedgerAdjustment> {
  const response = await apiClient.get(`/ledger-adjustments/${id}`)
  return unwrap<LedgerAdjustment>(response)
}

async function create(
  body: CreateLedgerAdjustmentRequest,
): Promise<LedgerAdjustment> {
  const response = await apiClient.post('/ledger-adjustments', body)
  return unwrap<LedgerAdjustment>(response)
}

async function update(
  id: string,
  body: UpdateLedgerAdjustmentRequest,
): Promise<LedgerAdjustment> {
  const response = await apiClient.patch(`/ledger-adjustments/${id}`, body)
  return unwrap<LedgerAdjustment>(response)
}

async function submit(id: string): Promise<LedgerAdjustment> {
  const response = await apiClient.post(`/ledger-adjustments/${id}/submit`)
  return unwrap<LedgerAdjustment>(response)
}

async function approve(id: string): Promise<LedgerAdjustment> {
  const response = await apiClient.post(`/ledger-adjustments/${id}/approve`)
  return unwrap<LedgerAdjustment>(response)
}

async function secondApprove(id: string): Promise<LedgerAdjustment> {
  const response = await apiClient.post(`/ledger-adjustments/${id}/second-approve`)
  return unwrap<LedgerAdjustment>(response)
}

async function reject(
  id: string,
  body: RejectLedgerAdjustmentRequest,
): Promise<LedgerAdjustment> {
  const response = await apiClient.post(`/ledger-adjustments/${id}/reject`, body)
  return unwrap<LedgerAdjustment>(response)
}

async function post(id: string): Promise<LedgerAdjustment> {
  const response = await apiClient.post(`/ledger-adjustments/${id}/post`)
  return unwrap<LedgerAdjustment>(response)
}

async function reverse(id: string): Promise<LedgerAdjustment> {
  const response = await apiClient.post(`/ledger-adjustments/${id}/reverse`)
  return unwrap<LedgerAdjustment>(response)
}

async function attachDocument(
  id: string,
  body: AttachDocumentRequest,
): Promise<LedgerAdjustment> {
  const response = await apiClient.post(`/ledger-adjustments/${id}/documents`, body)
  return unwrap<LedgerAdjustment>(response)
}

export const ledgerAdjustmentApi = {
  list,
  listPending,
  getOne,
  create,
  update,
  submit,
  approve,
  secondApprove,
  reject,
  post,
  reverse,
  attachDocument,
}
