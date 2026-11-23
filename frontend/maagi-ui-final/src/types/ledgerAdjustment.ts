/**
 * Ledger Adjustment DTOs — mirror the backend shape in
 * `internal/modules/financial/domain/ledger_adjustment.go` and
 * `internal/modules/financial/presentation/handlers/ledger_adjustment_handler.go`.
 *
 * The LedgerAdjustment is the approvable, reversible escape hatch for corrections
 * to the read-only `financial.ledger_entries` table. It carries a four-eyes rule:
 * the second approver MUST be a different user from the first approver.
 *
 * Lifecycle:
 *   draft → pending_approval → approved → posted → reversed
 *                            ↘ rejected
 */

import type { MoneyResponseDTO } from './expense'

export type AdjustmentStatus =
  | 'draft'
  | 'pending_approval'
  | 'approved'
  | 'rejected'
  | 'posted'
  | 'reversed'

/** Closed enum of allowed adjustment reasons — any other value is rejected by backend. */
export type AdjustmentReason =
  | 'data_entry_error'
  | 'legal_settlement'
  | 'migration_correction'
  | 'bank_reconciliation'
  | 'other'

/** Allowed ledger entry types the adjustment can represent. */
export type LedgerEntryType =
  | 'charge'
  | 'payment'
  | 'credit'
  | 'debit'
  | 'refund'
  | 'write_off'

/** Target or counterparty account types. */
export type AccountType = 'renter' | 'owner' | 'agency' | 'vendor'

export interface LedgerAdjustment {
  id: string
  tenant_id: string

  target_account_id: string
  target_account_type: AccountType

  counterparty_account_id?: string
  counterparty_account_type?: AccountType

  amount: MoneyResponseDTO
  entry_type: LedgerEntryType
  description: string
  reason: AdjustmentReason

  referenced_entry_id?: string
  supporting_document_ids: string[]
  supporting_doc_count: number

  status: AdjustmentStatus
  created_by: string

  approved_by?: string
  approved_at?: string

  second_approver_id?: string
  second_approved_at?: string

  rejected_by?: string
  rejected_at?: string
  rejection_reason?: string

  posted_at?: string
  posted_transaction_id?: string

  reversed_at?: string
  reversed_by?: string
  reverses_adjustment_id?: string

  created_at: string
  updated_at: string
}

/** POST /api/v1/ledger-adjustments */
export interface CreateLedgerAdjustmentRequest {
  target_account_id: string
  target_account_type: AccountType
  counterparty_account_id?: string
  counterparty_account_type?: AccountType
  amount: { amount: number; currency: string } // minor units
  entry_type: LedgerEntryType
  /** Must be at least 20 characters — backend enforces. */
  description: string
  reason: AdjustmentReason
  referenced_entry_id?: string
}

/** PATCH /api/v1/ledger-adjustments/:id — only draft adjustments can be updated. */
export interface UpdateLedgerAdjustmentRequest {
  description?: string
  amount?: { amount: number; currency: string }
}

/** POST /api/v1/ledger-adjustments/:id/reject */
export interface RejectLedgerAdjustmentRequest {
  /** Must be at least 10 characters — backend enforces. */
  reason: string
}

/** POST /api/v1/ledger-adjustments/:id/documents */
export interface AttachDocumentRequest {
  file_id: string
}

export interface LedgerAdjustmentListParams {
  status?: AdjustmentStatus
  reason?: AdjustmentReason
  target_account_type?: AccountType
  target_account_id?: string
  page?: number
  page_size?: number
}

export interface LedgerAdjustmentListResponse {
  items: LedgerAdjustment[]
  total: number
  page: number
  page_size: number
}
