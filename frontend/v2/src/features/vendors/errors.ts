import { isApiError } from '@/lib/api'

/** The words for a list that did not load. */
export function vendorListErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'vendors.list.errors.generic'
  if (error.code === 'network_error') return 'vendors.list.errors.network'
  if (error.status === 403) return 'vendors.list.errors.forbidden'
  if (error.status === 429) return 'vendors.list.errors.rateLimited'
  return 'vendors.list.errors.generic'
}

/** The words for a vendor the server did not create. */
export function vendorCreateErrorKey(error: unknown): string {
  if (!isApiError(error)) return 'vendors.form.errors.generic'
  if (error.code === 'network_error') return 'vendors.form.errors.network'
  if (error.status === 403) return 'vendors.form.errors.forbidden'
  if (error.status === 409) return 'vendors.form.errors.conflict'
  if (error.status === 400 || error.status === 422) return 'vendors.form.errors.validation'
  if (error.status === 429) return 'vendors.list.errors.rateLimited'
  return 'vendors.form.errors.generic'
}

/** The words for a vendor, its balance or its expenses that did not load. */
export function vendorLoadErrorKey(
  error: unknown,
  what: 'vendor' | 'account' | 'expenses' | 'aging',
) {
  if (isApiError(error)) {
    if (error.code === 'network_error') return 'vendors.detail.errors.network'
    if (error.status === 403) return 'vendors.detail.errors.forbidden'
    if (error.status === 404 && what === 'vendor') return 'vendors.detail.errors.notFound'
    if (error.status === 404 && what === 'account') return 'vendors.detail.errors.noAccount'
    if (error.status === 429) return 'vendors.list.errors.rateLimited'
  }
  return `vendors.detail.errors.${what}`
}

/** Asking again cannot help with a refusal or something that is not there. */
export const canRetry = (error: unknown) =>
  !isApiError(error) || (error.status !== 403 && error.status !== 404)

/** The words for something done to a payment account that failed, or a list that did not load. */
export function accountErrorKey(error: unknown, what: 'load' | 'primary' | 'remove' | 'number') {
  if (isApiError(error)) {
    if (error.code === 'network_error') return 'vendors.detail.errors.network'
    if (error.status === 403) return 'vendors.detail.errors.forbidden'
    if (error.status === 404 && what !== 'load') return 'vendors.accounts.errors.gone'
  }
  return `vendors.accounts.errors.${what}`
}
