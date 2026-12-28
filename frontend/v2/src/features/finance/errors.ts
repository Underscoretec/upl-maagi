import { isApiError } from '@/lib/api'

/** The words for a failed create: by what the backend refused, never its English text. */
export function createExpenseErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'finance.create.errors.generic'
  const { status, code } = error
  if (code === 'network_error') return 'finance.create.errors.network'
  if (status === 403) return 'finance.create.errors.forbidden'
  if (status === 429) return 'finance.create.errors.rate_limited'
  if (code === 'vendor_not_found') return 'finance.create.errors.vendor'
  if (code === 'purpose_bearer_mismatch' || code === 'funded_by_not_owner_share') {
    return 'finance.create.errors.purpose'
  }
  if (code === 'invalid_channel' || code === 'channel_validation_unavailable') {
    return 'finance.create.errors.channel'
  }
  if (code === 'invalid_recipient_type' || code === 'recipient_type_required') {
    return 'finance.create.errors.recipient'
  }
  if (code === 'invalid_incurred_date') return 'finance.create.errors.date'
  if (status === 400 || status === 422 || code === 'validation_failed') {
    return 'finance.create.errors.validation'
  }
  return 'finance.create.errors.generic'
}

/** The words for a list or figures that did not load. */
export function expenseListErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'finance.list.errors.generic'
  if (error.code === 'network_error') return 'finance.list.errors.network'
  if (error.status === 403) return 'finance.list.errors.forbidden'
  if (error.status === 429) return 'finance.list.errors.rate_limited'
  return 'finance.list.errors.generic'
}

/** Already gone (deleted elsewhere): the same outcome as deleting it. */
export const isExpenseGone = (error: unknown) => isApiError(error) && error.status === 404

/** The words for a delete the server refused. */
export function expenseDeleteErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'finance.list.delete.errors.generic'
  const { status, code } = error
  if (code === 'network_error') return 'finance.list.delete.errors.network'
  if (status === 403) return 'finance.list.delete.errors.forbidden'
  if (status === 429) return 'finance.list.delete.errors.rate_limited'
  if (status === 409 || code === 'expense_not_deletable' || code === 'invalid_status_transition') {
    return 'finance.list.delete.errors.notDraft'
  }
  return 'finance.list.delete.errors.generic'
}

/** The words for an expense that did not load. */
export function expenseLoadErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'finance.detail.errors.load'
  if (error.status === 404) return 'finance.detail.errors.notFound'
  if (error.status === 403) return 'finance.detail.errors.forbidden'
  if (error.code === 'network_error') return 'finance.detail.errors.network'
  if (error.status === 429) return 'finance.detail.errors.rateLimited'
  return 'finance.detail.errors.load'
}

/** The words for a state change the server refused. */
export function expenseActionErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'finance.detail.errors.action'
  const { status, code } = error
  if (code === 'network_error') return 'finance.detail.errors.network'
  if (status === 403) return 'finance.detail.errors.actionForbidden'
  if (status === 404) return 'finance.detail.errors.notFound'
  if (status === 429) return 'finance.detail.errors.rateLimited'
  if (code === 'expense_payment_in_progress') return 'finance.detail.errors.paymentInProgress'
  if (status === 409 || code === 'invalid_status_transition') return 'finance.detail.errors.changed'
  if (status === 400 || status === 422) return 'finance.detail.errors.refused'
  return 'finance.detail.errors.action'
}
