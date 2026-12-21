/** Funding chips on Payables and History: where the money for a payment comes from. */
export type FundingKey =
  | 'owner_funds'
  | 'agency_funds'
  | 'deposit'
  | 'tax_withheld'
  | 'advance'
  | 'renter'
  | 'passthrough'

export const FUNDING_STYLE: Record<FundingKey, string> = {
  owner_funds: 'bg-emerald-50 text-emerald-800 ring-1 ring-inset ring-emerald-600/20',
  agency_funds: 'bg-violet-50 text-violet-800 ring-1 ring-inset ring-violet-600/20',
  deposit: 'bg-sky-50 text-sky-800 ring-1 ring-inset ring-sky-600/20',
  tax_withheld: 'bg-slate-100 text-slate-700 ring-1 ring-inset ring-slate-500/20',
  advance: 'bg-amber-50 text-amber-800 ring-1 ring-inset ring-amber-600/20',
  renter: 'bg-teal-50 text-teal-800 ring-1 ring-inset ring-teal-600/20',
  passthrough: 'bg-gray-100 text-gray-700 ring-1 ring-inset ring-gray-500/20',
}

/** The same sources as a dot beside plain text, for dense tables (one pill per row is the status). */
export const FUNDING_DOT: Record<FundingKey, string> = {
  owner_funds: 'bg-emerald-500',
  agency_funds: 'bg-violet-500',
  deposit: 'bg-sky-500',
  tax_withheld: 'bg-slate-400',
  advance: 'bg-amber-500',
  renter: 'bg-teal-500',
  passthrough: 'bg-gray-400',
}
