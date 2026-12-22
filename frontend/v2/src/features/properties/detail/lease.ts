import type { Money } from '@/lib/format'
import { safeExternalUrl } from '../display'
import type { ApiLease } from './api'

/** LeaseTerms in rental/domain/lease.go: when rent falls due and what a late payment costs. */
export interface ApiLeaseTerms {
  /** Day of the month the rent is due. */
  payment_day?: number | null
  /** Days after the due day before late fees apply. */
  grace_period_days?: number | null
  /** Late fee, in percent. */
  late_fee_percentage?: number | null
}

export interface LeaseExtras {
  security_deposit?: Money | null
  contract_url?: string | null
  signed_contract_url?: string | null
  lease_terms?: ApiLeaseTerms | null
}

const isCount = (value: unknown): value is number =>
  typeof value === 'number' && Number.isFinite(value) && value >= 0

/** A deposit worth showing: a positive amount in a currency. */
export function leaseDeposit(lease: Pick<ApiLease, 'security_deposit'>): Money | null {
  const deposit = lease.security_deposit
  return deposit && isCount(deposit.amount) && deposit.amount > 0 && deposit.currency
    ? deposit
    : null
}

/**
 * The contract of a lease: the signed one when there is one. Only an https://
 * address becomes a link (the API sends addresses, and an address that is not
 * https, or a path the browser cannot open on its own, is never a link).
 * `onFile` says a contract exists even without a link.
 */
export function leaseContract(lease: Pick<ApiLease, 'contract_url' | 'signed_contract_url'>): {
  href: string | null
  signed: boolean
  onFile: boolean
} {
  const signedUrl = lease.signed_contract_url?.trim() || ''
  const plainUrl = lease.contract_url?.trim() || ''
  const signedHref = safeExternalUrl(signedUrl)
  const plainHref = safeExternalUrl(plainUrl)
  return {
    href: signedHref ?? plainHref,
    signed: !!signedUrl,
    onFile: !!(signedUrl || plainUrl),
  }
}

/** The payment terms that are set, for "Rent due on day 1 · 5 days' grace · 2% late fee". */
export function leasePaymentTerms(lease: Pick<ApiLease, 'lease_terms'>) {
  const terms = lease.lease_terms
  const day = terms?.payment_day
  const grace = terms?.grace_period_days
  const fee = terms?.late_fee_percentage
  return {
    day: isCount(day) && day >= 1 && day <= 31 ? day : null,
    grace: isCount(grace) && grace > 0 ? grace : null,
    lateFee: isCount(fee) && fee > 0 ? fee : null,
  }
}
