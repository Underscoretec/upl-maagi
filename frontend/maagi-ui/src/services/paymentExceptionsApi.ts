/**
 * Payment Center "Approvals and exceptions" (GET /payment-exceptions, PATCH /payment-exceptions/{key}).
 *
 * The API speaks minor units; amounts are converted here so components work in display units.
 */
import { apiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import { fromMinorUnits } from '@/utils/currency'

export type PaymentExceptionKind =
  | 'advance_approval'
  | 'recovery_plan'
  | 'signature'
  | 'missing_bank'
  | 'failed_payment'
  | 'waiting_clearance'
  | 'owes_agency'
  | 'payout_held'
  | 'statement_line'

export const PAYMENT_EXCEPTION_KINDS: PaymentExceptionKind[] = [
  'advance_approval',
  'recovery_plan',
  'signature',
  'missing_bank',
  'failed_payment',
  'waiting_clearance',
  'owes_agency',
  'payout_held',
  'statement_line',
]

/** approval and exception items need someone; monitoring items are watched, not worked. */
export type PaymentExceptionGroup = 'approval' | 'exception' | 'monitoring'

export interface PaymentException {
  key: string
  kind: PaymentExceptionKind
  group: PaymentExceptionGroup
  entityId: string
  payeeType: string
  payeeId: string
  payeeName: string
  /** The payee's title code (an owner who is a person). */
  payeeSalutation?: string
  amount: number
  currency: string
  since: string | null
  reference: string
  batchId: string | null
  /** Why it is here: a failure reason, a recovery plan's instalment count, a statement line's review reason. */
  detail: string
  /** A statement line's text and the cost category the import suggested. */
  description: string
  category: string
  assigneeId: string | null
  assigneeName: string
  note: string
  noteBy: string
  noteAt: string | null
  resolution: '' | 'resolved' | 'dismissed'
  resolvedBy: string
  resolvedAt: string | null
}

export interface PaymentExceptionList {
  items: PaymentException[]
  counts: Partial<Record<PaymentExceptionKind, number>>
  groupCounts: Partial<Record<PaymentExceptionGroup, number>>
  total: number
  /** Items that need someone (approvals and exceptions). */
  actionTotal: number
  /** What owners owe the agency, display units. */
  owedTotal: number
  currency: string
  closedTotal: number
}

type Raw = Record<string, unknown>

const str = (v: unknown): string => (typeof v === 'string' ? v : '')
const int = (v: unknown): number => (typeof v === 'number' ? v : 0)
const strOrNull = (v: unknown): string | null => (typeof v === 'string' && v !== '' ? v : null)

function toItem(raw: Raw): PaymentException {
  const currency = str(raw.currency) || 'XOF'
  return {
    key: str(raw.key),
    kind: str(raw.kind) as PaymentExceptionKind,
    entityId: str(raw.entity_id),
    payeeType: str(raw.payee_type),
    payeeId: str(raw.payee_id),
    payeeName: str(raw.payee_name),
    payeeSalutation: str(raw.payee_salutation) || undefined,
    amount: fromMinorUnits(int(raw.amount), currency),
    currency,
    since: strOrNull(raw.since),
    reference: str(raw.reference),
    batchId: strOrNull(raw.batch_id),
    detail: str(raw.detail),
    description: str(raw.description),
    category: str(raw.category),
    assigneeId: strOrNull(raw.assignee_id),
    assigneeName: str(raw.assignee_name),
    note: str(raw.note),
    noteBy: str(raw.note_by),
    noteAt: strOrNull(raw.note_at),
    resolution: (str(raw.resolution) as PaymentException['resolution']),
    resolvedBy: str(raw.resolved_by),
    resolvedAt: strOrNull(raw.resolved_at),
    group: (str(raw.group) || 'monitoring') as PaymentExceptionGroup,
  }
}

function counts<K extends string>(raw: unknown): Partial<Record<K, number>> {
  const out: Partial<Record<K, number>> = {}
  for (const [k, v] of Object.entries((raw as Raw | null) ?? {})) out[k as K] = int(v)
  return out
}

async function act(key: string, body: Record<string, unknown>): Promise<void> {
  await apiClient.patch(`/payment-exceptions/${encodeURIComponent(key)}`, body)
}

export const paymentExceptionsApi = {
  /** The open queue, or with closed: true the resolved and dismissed items. */
  async list(filter: { mine?: boolean; kind?: PaymentExceptionKind; closed?: boolean } = {}): Promise<PaymentExceptionList> {
    const params: Record<string, string> = {}
    if (filter.mine) params.assignee = 'me'
    if (filter.kind) params.kind = filter.kind
    if (filter.closed) params.state = 'closed'
    const response = await apiClient.get<ApiResponse<Raw>>('/payment-exceptions', { params })
    const raw = handleApiResponse(response) ?? {}
    const currency = str(raw.currency) || 'XOF'
    return {
      items: ((raw.items as Raw[] | null) ?? []).map(toItem),
      counts: counts<PaymentExceptionKind>(raw.counts),
      groupCounts: counts<PaymentExceptionGroup>(raw.group_counts),
      total: int(raw.total),
      actionTotal: int(raw.action_total),
      owedTotal: fromMinorUnits(int(raw.owed_total), currency),
      currency,
      closedTotal: int(raw.closed_total),
    }
  },

  /** Gives the item to a team member (it appears in their My Work); null takes it back. */
  async assign(key: string, assigneeId: string | null): Promise<void> {
    await act(key, assigneeId ? { action: 'assign', assignee_id: assigneeId } : { action: 'unassign' })
  },

  /** Sets the item's note (empty clears it). */
  async note(key: string, note: string): Promise<void> {
    await act(key, { action: 'note', note })
  },

  /** Closes the item at its current amount; it opens again if the amount changes. */
  async resolve(key: string, how: 'resolve' | 'dismiss'): Promise<void> {
    await act(key, { action: how })
  },

  async reopen(key: string): Promise<void> {
    await act(key, { action: 'reopen' })
  },
}

export default paymentExceptionsApi
