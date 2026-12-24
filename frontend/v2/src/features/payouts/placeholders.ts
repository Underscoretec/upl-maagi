/**
 * NOT FROM THE API. The mockup shows each Funds KPI's change vs last month,
 * but GET /accounts/owners/funds returns today's totals only (no previous
 * period). Until the backend sends it, the cards show these static values,
 * as agreed with the product owner. Replace with the API's figures (and
 * delete this file) once they exist.
 */
export const FUNDS_KPI_TREND_PLACEHOLDER = {
  available: 10.1,
  inProgress: 5.2,
  notCleared: -3.58,
  owed: 2,
} as const
