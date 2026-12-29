/**
 * The tax status register (property tax redesign P0.5a): one row per tax file of a fiscal year, read from the
 * records. Amounts are in minor units of the row's currency. The spreadsheet export uses the same rows and totals.
 */
import type { XlsxCell, XlsxSheet } from '@/utils/xlsx'

export const REGISTER_FLAGS = [
  'overdue',
  'shortfall',
  'no_notice',
  'lines_to_complete',
  'receipts_missing',
  'statement_file_missing',
  'differences',
  'statement_to_request',
  'taxpayer_account_missing',
  'credits_held'
] as const
export type RegisterFlag = (typeof REGISTER_FLAGS)[number]

/** The flag filters, missing_documents grouping the documents a tax file lacks. */
export const REGISTER_FILTERS = ['overdue', 'shortfall', 'missing_documents', 'differences', 'taxpayer_account_missing'] as const
export type RegisterFilter = (typeof REGISTER_FILTERS)[number] | ''

export type DelayReason =
  | 'no_notice'
  | 'reserve_short'
  | 'owner_paid_receipt_awaited'
  | 'plan_not_approved'
  | 'no_plan'
  | 'arrears'
  | 'paid_not_booked'

/** Flags that need the agency's attention, shown red; the others amber. */
export const URGENT_FLAGS: RegisterFlag[] = ['overdue', 'shortfall', 'taxpayer_account_missing']

export interface RegisterRow {
  dossier_id: string
  owner: { id: string; name: string; salutation?: string; code: string }
  taxpayer_profile_id?: string
  taxpayer_type: string
  asset_label: string
  asset_authority_reference: string
  properties: { id: string; title: string; code: string }[]
  accounting_post: string
  article_number: string
  currency: string
  assessed: number
  notice_count: number
  previous_assessed: number | null
  gap: number | null
  /** The amount communicated to the owner before the notice. */
  estimated?: number
  paid: {
    total: number
    from_reserve: number
    advance: number
    by_owner: number
    opening: number
    credits_withholding: number
    credits_relief: number
  }
  obligations: number
  remaining: number
  arrears: number
  next_due_date?: string
  next_due_amount: number
  overdue_amount: number
  planned: number
  reserve_available: number
  shortfall: number
  documents: {
    notice: 'held' | 'to_complete' | 'missing'
    /** A notice was imported and not yet checked against the paper notice. */
    notice_imported?: boolean
    statement: 'held' | 'file_missing' | 'to_request'
    last_statement_at?: string
    receipts_missing: number
  }
  open_differences: number
  flags: RegisterFlag[]
  reasons: DelayReason[]
  owner_note: string
  /** The next catch-up payment when an instalment was missed or arrears are owed (P0.4g). */
  catch_up?: { behind: boolean; next_date?: string; next_amount: number; due_now: number; arrears_covered: number }
}

export interface RegisterTotals {
  accounting_post: string
  rows: number
  assessed: number
  paid: number
  credits: number
  remaining: number
  arrears: number
  overdue_amount: number
  reserve_available: number
  shortfall: number
}

export interface Register {
  fiscal_year: number
  currency: string
  rows: RegisterRow[]
  totals_by_accounting_post: RegisterTotals[]
  totals: RegisterTotals
}

/** Normalises a register read from the API (null lists become empty). */
export function normalizeRegister(r: Partial<Register> | null | undefined, year: number): Register {
  const empty: RegisterTotals = {
    accounting_post: '', rows: 0, assessed: 0, paid: 0, credits: 0, remaining: 0, arrears: 0, overdue_amount: 0,
    reserve_available: 0, shortfall: 0
  }
  return {
    fiscal_year: r?.fiscal_year ?? year,
    currency: r?.currency ?? '',
    rows: (r?.rows ?? []).map((row) => ({
      ...row,
      properties: row.properties ?? [],
      flags: row.flags ?? [],
      reasons: row.reasons ?? []
    })),
    totals_by_accounting_post: r?.totals_by_accounting_post ?? [],
    totals: r?.totals ?? empty
  }
}

/** The properties of a row as one line: titles with their codes. */
export const propertiesLabel = (row: RegisterRow): string =>
  row.properties.length === 0
    ? row.asset_label
    : row.properties.map((p) => (p.code ? `${p.title} (${p.code})` : p.title)).join(', ')

type Translate = (key: string, params?: Record<string, unknown>) => string

/** Amounts in major units for the spreadsheet (the register carries minor units; XOF has none). */
export type ToMajor = (minor: number, currency: string) => number

/**
 * The register as a spreadsheet: the rows with the owner code, the property codes and the article number (to
 * compare with the agency's own sheet), then the totals per accounting post.
 */
export function registerSheets(reg: Register, t: Translate, toMajor: ToMajor): XlsxSheet[] {
  const k = (key: string) => t(`tax.register.columns.${key}`)
  const money = (v: number | null, currency: string): XlsxCell => (v === null ? '' : toMajor(v, currency))
  const header = [
    k('ownerCode'), k('owner'), k('properties'), k('asset'), k('accountingPost'), k('articleNumber'),
    k('previousAssessed'), k('assessed'), k('gap'), k('paid'), k('fromReserve'), k('advance'), k('byOwner'),
    k('opening'), k('creditsWithholding'), k('creditsRelief'), k('remaining'), k('arrears'), k('nextDueDate'),
    k('nextDueAmount'), k('overdue'), k('reserve'), k('shortfall'), k('notice'), k('statement'), k('receiptsMissing'),
    k('flags'), k('reasons'), k('ownerNote'), k('currency')
  ]
  const rows: XlsxCell[][] = [header]
  for (const r of reg.rows) {
    rows.push([
      r.owner.code, r.owner.name, propertiesLabel(r), r.asset_label, r.accounting_post, r.article_number,
      money(r.previous_assessed, r.currency), money(r.assessed, r.currency), money(r.gap, r.currency),
      money(r.paid.total, r.currency), money(r.paid.from_reserve, r.currency), money(r.paid.advance, r.currency),
      money(r.paid.by_owner, r.currency), money(r.paid.opening, r.currency), money(r.paid.credits_withholding, r.currency),
      money(r.paid.credits_relief, r.currency), money(r.remaining, r.currency), money(r.arrears, r.currency),
      r.next_due_date ? r.next_due_date.slice(0, 10) : '', money(r.next_due_amount, r.currency),
      money(r.overdue_amount, r.currency), money(r.reserve_available, r.currency), money(r.shortfall, r.currency),
      t(`tax.register.documents.notice.${r.documents.notice}`), t(`tax.register.documents.statement.${r.documents.statement}`),
      r.documents.receipts_missing, r.flags.map((f) => t(`tax.register.flags.${f}`)).join(', '),
      r.reasons.map((x) => t(`tax.register.reasons.${x}`)).join(', '), r.owner_note, r.currency
    ])
  }
  const cur = reg.currency
  const totals: XlsxCell[][] = [[
    k('accountingPost'), k('files'), k('assessed'), k('paid'), k('credits'), k('remaining'), k('arrears'), k('overdue'),
    k('reserve'), k('shortfall')
  ]]
  for (const tt of [...reg.totals_by_accounting_post, { ...reg.totals, accounting_post: t('tax.register.allPosts') }]) {
    totals.push([
      tt.accounting_post || t('tax.register.noPost'), tt.rows, money(tt.assessed, cur), money(tt.paid, cur),
      money(tt.credits, cur), money(tt.remaining, cur), money(tt.arrears, cur), money(tt.overdue_amount, cur),
      money(tt.reserve_available, cur), money(tt.shortfall, cur)
    ])
  }
  return [
    { name: t('tax.register.sheetRows', { year: reg.fiscal_year }), rows },
    { name: t('tax.register.sheetTotals'), rows: totals }
  ]
}
