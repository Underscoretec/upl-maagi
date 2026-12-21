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
  if (code === 'invalid_incurred_date') return 'finance.create.errors.date'
  if (status === 400 || status === 422 || code === 'validation_failed') {
    return 'finance.create.errors.validation'
  }
  return 'finance.create.errors.generic'
}
