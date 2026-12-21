/**
 * Payment Center batches with a funding plan (GET/POST /payment-batches, GET /payment-batches/{id})
 * and the agency funds available for advances (GET /accounts/agency/funds).
 *
 * The API speaks minor units; amounts are converted here so components work in display units.
 */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import { fromMinorUnits, toMinorUnits } from '@/utils/currency'

export type DisbursementBatchStatus = 'awaiting_approval' | 'ready' | 'sending' | 'completed' | 'cancelled' | 'failed'
export type DisbursementBatchMethod = 'bank_transfer' | 'mobile_money' | 'cash' | 'check'

export interface DisbursementBatchRow {
  id: string
  ownerId: string
  ownerName: string
  /** The owner's title code; none for a company. */
  ownerSalutation?: string
  currency: string
  amount: number
  fromFunds: number
  advance: number
  method: string
  state: 'prepared' | 'failed'
  errorCode: string
  disbursementId: string | null
  disbursementStatus: string
  advanceId: string | null
  advanceStatus: string
  /** The account the payment goes to (a label, never an account number). */
  destinationLabel: string
}

export interface DisbursementBatch {
  id: string
  reference: string
  notes: string
  createdAt: string
  createdByName: string
  status: DisbursementBatchStatus
  hasIssues: boolean
  currency: string
  total: number
  fromFundsTotal: number
  advanceTotal: number
  rowsTotal: number
  rowsFailed: number
  rowsAwaitingApproval: number
  rowsAdvanceRejected: number
  rowsPaid: number
  rowsStopped: number
  rows: DisbursementBatchRow[]
}

export interface DisbursementBatchRowIssue {
  rowId: string
  ownerName: string
  ownerSalutation?: string
  code: string
}

/** The batch after an action, how many rows moved, and the rows that could not. */
export interface DisbursementBatchActionResult {
  batch: DisbursementBatch
  done: number
  notDone: DisbursementBatchRowIssue[]
}

export interface AgencyAdvanceFunds {
  currency: string
  agencyFunds: number
  advancesOutstanding: number
  approvedUnpaid: number
  available: number
  awaitingApproval: number
}

export interface NewDisbursementBatchRow {
  ownerId: string
  amount: number
  // The part of amount agreed as an agency advance (amount above the owner's available funds).
  advance: number
  method: DisbursementBatchMethod
}

type Raw = Record<string, unknown>

const str = (v: unknown): string => (typeof v === 'string' ? v : '')
const int = (v: unknown): number => (typeof v === 'number' ? v : 0)
const strOrNull = (v: unknown): string | null => (typeof v === 'string' && v !== '' ? v : null)

function toRow(raw: Raw): DisbursementBatchRow {
  const currency = str(raw.currency) || 'XOF'
  const money = (v: unknown) => fromMinorUnits(int(v), currency)
  return {
    id: str(raw.id),
    ownerId: str(raw.owner_id),
    ownerName: str(raw.owner_name),
    ownerSalutation: str(raw.owner_salutation) || undefined,
    currency,
    amount: money(raw.amount),
    fromFunds: money(raw.from_funds),
    advance: money(raw.advance),
    method: str(raw.method),
    state: raw.state === 'failed' ? 'failed' : 'prepared',
    errorCode: str(raw.error_code),
    disbursementId: strOrNull(raw.disbursement_id),
    disbursementStatus: str(raw.disbursement_status),
    advanceId: strOrNull(raw.advance_id),
    advanceStatus: str(raw.advance_status),
    destinationLabel: str(raw.destination_label),
  }
}

function toBatch(raw: Raw): DisbursementBatch {
  const currency = str(raw.currency) || 'XOF'
  const money = (v: unknown) => fromMinorUnits(int(v), currency)
  return {
    id: str(raw.id),
    reference: str(raw.reference),
    notes: str(raw.notes),
    createdAt: str(raw.created_at),
    createdByName: str(raw.created_by_name),
    status: (str(raw.status) || 'ready') as DisbursementBatchStatus,
    hasIssues: raw.has_issues === true,
    currency,
    total: money(raw.total),
    fromFundsTotal: money(raw.from_funds_total),
    advanceTotal: money(raw.advance_total),
    rowsTotal: int(raw.rows_total),
    rowsFailed: int(raw.rows_failed),
    rowsAwaitingApproval: int(raw.rows_awaiting_approval),
    rowsAdvanceRejected: int(raw.rows_advance_rejected),
    rowsPaid: int(raw.rows_paid),
    rowsStopped: int(raw.rows_stopped),
    rows: ((raw.rows as Raw[] | null) ?? []).map(toRow),
  }
}

function toActionResult(raw: Raw): DisbursementBatchActionResult {
  return {
    batch: toBatch((raw.batch as Raw | null) ?? {}),
    done: int(raw.done),
    notDone: ((raw.not_done as Raw[] | null) ?? []).map(r => ({ rowId: str(r.row_id), ownerName: str(r.owner_name), ownerSalutation: str(r.owner_salutation) || undefined, code: str(r.code) })),
  }
}

export const disbursementBatchesApi = {
  async list(): Promise<DisbursementBatch[]> {
    const response = await apiClient.get<ApiResponse<Raw[]>>('/payment-batches')
    return (handleApiResponse(response) ?? []).map(toBatch)
  },

  async get(id: string): Promise<DisbursementBatch> {
    const response = await apiClient.get<ApiResponse<Raw>>(`/payment-batches/${id}`)
    return toBatch(handleApiResponse(response))
  },

  async create(rows: NewDisbursementBatchRow[], currency: string, notes = ''): Promise<DisbursementBatch> {
    const response = await apiClient.post<ApiResponse<Raw>>('/payment-batches', {
      notes,
      rows: rows.map(r => ({
        owner_id: r.ownerId,
        amount: toMinorUnits(r.amount, currency),
        advance: toMinorUnits(r.advance, currency),
        method: r.method,
      })),
    })
    return toBatch(handleApiResponse(response))
  },

  /** Sends the batch's draft disbursements (or the chosen rows') for signature. */
  async requestSignatures(id: string, rowIds: string[] = []): Promise<DisbursementBatchActionResult> {
    const response = await apiClient.patch<ApiResponse<Raw>>(`/payment-batches/${id}`, { action: 'request_signature', row_ids: rowIds })
    return toActionResult(handleApiResponse(response))
  },

  /** Records the batch's signed payments as sent; each owner's advance leaves with their disbursement. */
  async markSent(id: string, reference: string, rowIds: string[] = []): Promise<DisbursementBatchActionResult> {
    const response = await apiClient.patch<ApiResponse<Raw>>(`/payment-batches/${id}`, { action: 'mark_sent', reference, row_ids: rowIds })
    return toActionResult(handleApiResponse(response))
  },

  async agencyFunds(): Promise<AgencyAdvanceFunds> {
    const response = await apiClient.get<ApiResponse<Raw>>('/accounts/agency/funds')
    const raw = handleApiResponse(response)
    const currency = str(raw.currency) || 'XOF'
    const money = (v: unknown) => fromMinorUnits(int(v), currency)
    return {
      currency,
      agencyFunds: money(raw.agency_funds),
      advancesOutstanding: money(raw.advances_outstanding),
      approvedUnpaid: money(raw.approved_unpaid),
      available: money(raw.available),
      awaitingApproval: money(raw.awaiting_approval),
    }
  },
}

export default disbursementBatchesApi
