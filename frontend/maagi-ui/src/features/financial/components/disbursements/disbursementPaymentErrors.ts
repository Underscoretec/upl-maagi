/**
 * Error-code mapping for the disbursement payments endpoints.
 *
 * The backend returns stable codes; the UI localizes them under
 * `paymentCenter.errors.<CODE>` (never shows the raw code).
 */
export const DISBURSEMENT_PAYMENT_ERROR_CODES = [
  'DISBURSEMENT_NOT_PAYABLE',
  'DISBURSEMENT_HAS_PAYMENTS',
  'PAYMENT_EXCEEDS_REMAINING',
  'INVALID_PAYMENT_AMOUNT',
  'PAYMENT_CURRENCY_MISMATCH',
  'PAYMENT_CHANNEL_REQUIRED',
  'INVALID_RECIPIENT_TYPE',
  'INVALID_CHANNEL',
  'CHANNEL_VALIDATION_UNAVAILABLE',
  'INVALID_PAID_AT',
] as const

export type DisbursementPaymentErrorCode = (typeof DISBURSEMENT_PAYMENT_ERROR_CODES)[number]

/** Returns the i18n key for a thrown API error; unknown codes fall back to the generic message. */
export function paymentErrorKey(err: unknown): string {
  const code = err && typeof err === 'object' ? (err as { code?: unknown }).code : undefined
  if (typeof code === 'string' && (DISBURSEMENT_PAYMENT_ERROR_CODES as readonly string[]).includes(code)) {
    return `paymentCenter.errors.${code}`
  }
  return 'paymentCenter.errors.unknown'
}
