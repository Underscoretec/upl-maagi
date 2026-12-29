import { advanceErrorCode } from '@/services/ownerAdvanceApi'

const KNOWN_CODES = [
  'advance_approval_required',
  'agency_funds_insufficient',
  'trust_funding_not_allowed',
  'invalid_funding_source',
  'invalid_recovery_start',
  'reason_too_short',
  'invalid_principal',
  'invalid_amount',
  'funds_check_unavailable',
  'advance_terms_locked',
  'advance_paid_with_tax_payment',
]

type Translate = (key: string) => string
type Exists = (key: string) => boolean

/** Maps a backend advance error to a localized, plain-language message. */
export function advanceErrorMessage(t: Translate, te: Exists, err: unknown): string {
  const code = advanceErrorCode(err)
  if (code && KNOWN_CODES.includes(code) && te(`owner.advances.errors.${code}`)) {
    return t(`owner.advances.errors.${code}`)
  }
  return t('owner.advances.errors.generic')
}
