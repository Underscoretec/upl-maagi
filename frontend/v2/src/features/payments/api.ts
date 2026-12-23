import { api, isApiError } from '@/lib/api'
import type { ApiCollectionAccount, ApiPaymentMethod, RecordPaymentPayload } from './types'

export const paymentKeys = {
  methods: ['payments', 'methods'] as const,
  collectionAccounts: (agencyId: string) => ['payments', 'collection-accounts', agencyId] as const,
}

/** The payment methods of the agency's region, in the catalog's order. */
export async function listPaymentMethods(signal?: AbortSignal) {
  const data = await api.get<{ items: ApiPaymentMethod[] | null }>('/payments/methods', { signal })
  return [...(data.items ?? [])].sort((a, b) => a.sort_order - b.sort_order)
}

/** The agency's active collection accounts (where renters pay it). */
export async function listCollectionAccounts(agencyId: string, signal?: AbortSignal) {
  const data = await api.get<{ items: ApiCollectionAccount[] | null }>('/payment-destinations', {
    query: { payee_type: 'agency', payee_id: agencyId },
    signal,
  })
  return (data.items ?? []).filter((a) => a.active && (a.purposes ?? []).includes('collection'))
}

const BANK_METHODS = new Set(['bank_transfer', 'bank_deposit'])
const MOBILE_MONEY = new Set(['orange_money', 'wave', 'mtn_momo', 'moov_money'])

/**
 * Accounts that can have received a payment made with `method`, likeliest
 * first: transfers and deposits arrive in a bank account, Mobile Money on a
 * number (the operator's own first). Cash, cheques and cards have none.
 * (Same rule as the old app's useCollectionAccounts.)
 */
export function accountsForMethod(accounts: ApiCollectionAccount[], method: string) {
  if (BANK_METHODS.has(method)) {
    return accounts
      .filter((a) => a.kind === 'bank_transfer' || a.kind === 'wire_swift')
      .sort((a, b) => Number(b.is_primary) - Number(a.is_primary))
  }
  if (MOBILE_MONEY.has(method)) {
    const rank = (a: ApiCollectionAccount) =>
      (a.details?.provider === method ? 2 : 0) + (a.is_primary ? 1 : 0)
    return accounts.filter((a) => a.kind === 'mobile_money').sort((a, b) => rank(b) - rank(a))
  }
  return []
}

/** The account to preselect: the operator's own number, else the main bank account. */
export function defaultAccountForMethod(accounts: ApiCollectionAccount[], method: string) {
  const candidates = accountsForMethod(accounts, method)
  if (MOBILE_MONEY.has(method)) return candidates.find((a) => a.details?.provider === method)
  return candidates.find((a) => a.is_primary) ?? candidates[0]
}

/** Cheques ask for the bank and the cheque number. */
export const isCheque = (method: string) => method === 'check' || method === 'cheque'

/**
 * POST /payments/invoice-settlement → 201: the payment is applied to the
 * invoice (or the renter's open invoices), any excess becomes credit, and a
 * receipt is made when asked.
 */
export function recordPayment(payload: RecordPaymentPayload) {
  return api.post<{ payment_id?: string; pending_clearance?: boolean }>(
    '/payments/invoice-settlement',
    payload,
  )
}

/** PATCH /payments/invoice-settlement/:id: the money of a pending payment has arrived. */
export function clearPayment(paymentId: string) {
  return api.patch(`/payments/invoice-settlement/${encodeURIComponent(paymentId)}`, {
    action: 'clear',
  })
}

/** The reasons the server names when it refuses a payment (400). */
const REFUSALS: Record<string, string> = {
  invalid_collection_account: 'payments.errors.account',
  invoice_not_found: 'payments.errors.invoiceMissing',
  invoice_cancelled: 'payments.errors.invoiceCancelled',
  invoice_not_issued: 'payments.errors.invoiceDraft',
  currency_mismatch: 'payments.errors.currency',
}

export function recordPaymentErrorKey(error: unknown): string {
  if (isApiError(error)) {
    if (error.status === 403) return 'payments.errors.forbidden'
    if (error.code === 'network_error') return 'payments.errors.network'
    if (error.status === 400) return REFUSALS[error.code] ?? 'payments.errors.invalid'
    if (error.status === 409) return 'payments.errors.conflict'
  }
  return 'payments.errors.generic'
}
