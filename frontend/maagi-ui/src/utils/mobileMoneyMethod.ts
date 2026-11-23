/**
 * Provider-specific catalog codes (GET /payments/methods) that represent a
 * mobile-money rail. Used to gate mobile-money entries in payment-method
 * pickers on whether the tenant actually has a mobile-money gateway enabled
 * (see useMobileMoneyGateways) — independent of whether the country-level
 * catalog includes the code at all.
 *
 * Deliberately dependency-free (no i18n / store imports) so it can be pulled
 * into any component or test without dragging in the i18n plugin's module
 * graph — @/utils/paymentMethod.ts re-exports these for convenience but
 * itself imports @/plugins/i18n, which some component unit tests stub out.
 */
export const MOBILE_MONEY_METHOD_CODES: ReadonlySet<string> = new Set([
  'orange_money',
  'wave',
  'mtn_momo',
  'moov_money',
])

export function isMobileMoneyMethodCode(code: string | undefined | null): boolean {
  return !!code && MOBILE_MONEY_METHOD_CODES.has(code)
}
