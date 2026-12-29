/**
 * Yearly tax files (property tax P0.2): types of the /tax/fiscal-years, /tax/dossiers, /tax/notices
 * and /tax/obligations responses, and the small rules the screens share. Amounts are minor units.
 */
import type { TaxPaymentAllocation } from '@/services/taxPaymentApi'
import type { OutsidePayment } from './taxOutsidePayments'

export interface Money {
  amount: number
  currency: string
}

export interface FiscalYear {
  id: string
  country_code: string
  fiscal_year: number
  rule_set_id: string
  status: 'open' | 'closing' | 'closed'
  opened_at: string
  closed_at?: string
  dossier_count: number
  unverified_rates: boolean
  /** Properties under an active tax engagement for the year (open years). */
  eligible_properties?: number
  /** Eligible properties without the year's tax file; opening the year again creates them. */
  missing_files?: MissingTaxFile[]
}

export interface MissingTaxFile {
  property_id: string
  property_name: string
  property_code?: string
  owner: TaxFileParty
}

export interface OpenFiscalYearResult {
  fiscal_year: FiscalYear
  created: boolean
  dossiers_created: number
  profiles_created: number
  assets_created: number
  skipped: { engagement_id: string; property_id: string; owner_id: string; reason: string }[]
}

export interface TaxFileParty {
  owner_id: string
  name: string
  salutation: string
  code?: string
}

export interface TaxFileTotals {
  assessed: Money
  obligations: Money
  paid: Money
  carried_forward: Money
  /** Credits on the owner's tax (verified renter withholding); outstanding is net of them. */
  credits?: Money
  /** Credits not applied: the notice has no line linked to the taxes they reduce. */
  credits_held?: Money
  outstanding: Money
  notice_count: number
  overdue_count: number
  /** Notices recorded by their total whose lines are still to enter. */
  lines_to_complete_count?: number
  next_due_date?: string
}

export interface TaxFile {
  id: string
  fiscal_year_id: string
  taxable_asset: { id: string; label: string; kind?: string; authority_reference: string }
  property?: { id?: string; title: string; code?: string }
  taxpayer: TaxFileParty
  taxpayer_type?: string
  engagement_id?: string
  status: 'open' | 'closed'
  mutation_status: string
  origin: string
  currency: string
  totals: TaxFileTotals
  created_at: string
}

/**
 * One line of a notice. A line entered as printed carries the tax authority's nature code and label, and
 * the base and rate when entered; component is the tax of the year the country pack links the code to,
 * absent when the pack does not link it (unmapped). Older lines have a component and no nature code.
 */
export interface NoticeLine {
  component?: string
  nature_code?: string
  nature_label?: string
  base?: Money
  rate_bps?: number
  amount: Money
  unmapped?: boolean
}

export interface DgiNotice {
  id: string
  dossier_id: string
  notice_number: string
  article_number?: string
  /** The tax authority's accounting post the notice is paid at (as printed). */
  accounting_post?: string
  status: 'recorded' | 'cancelled'
  /** to_complete: recorded by its total alone, lines still to enter. */
  lines_status?: 'complete' | 'to_complete'
  /** The instalment terms printed on the notice (P0.2e); empty for a notice recorded before. */
  instalment_terms?: string
  unmapped_lines?: number
  issue_date: string
  due_date?: string
  lines: NoticeLine[]
  total: Money
  document_url?: string
  notes?: string
  source: 'manual' | 'import'
  verification: 'recorded' | 'imported_unverified'
  created_at: string
}

export type InstalmentStatus = 'pending' | 'due' | 'paid' | 'partial' | 'overdue' | 'waived' | 'cancelled'

export interface Instalment {
  id: string
  dossier_id: string
  notice_id?: string
  /** A penalty added by a DGI account statement is an instalment of kind penalty. */
  kind?: 'instalment' | 'penalty'
  number: number
  quarter?: number
  due_date: string
  status: InstalmentStatus
  amount: Money
  paid: Money
  outstanding: Money
  payment_date?: string
  source?: string
  asset_label: string
  taxpayer: TaxFileParty
  /** Part of a payment not yet sent (reserve figures, when the API sends them). */
  allocated?: Money
  payable?: Money
}

/** One set of instalment terms of the year (country pack): its due dates and the share of each, in percent. */
export interface InstalmentTermsOption {
  terms: string
  dates: string[]
  percentages: number[]
}

/**
 * The year's instalment terms as the agency chooses among them: one per distinct schedule (two categories with
 * the same dates and shares show once), keeping the preferred terms when they are one of a pair.
 */
export function distinctTermsOptions(options: InstalmentTermsOption[], preferred = ''): InstalmentTermsOption[] {
  const bySchedule = new Map<string, InstalmentTermsOption>()
  for (const o of options) {
    const key = `${o.dates.join(',')}|${o.percentages.join(',')}`
    const seen = bySchedule.get(key)
    if (!seen || o.terms === preferred) bySchedule.set(key, o)
  }
  return [...bySchedule.values()]
}

/** The option of the given terms, if the year has them. */
export function termsOptionFor(options: InstalmentTermsOption[], terms: string): InstalmentTermsOption | undefined {
  return options.find((o) => o.terms === terms)
}

export interface TaxFileDetail extends TaxFile {
  /** The instalment terms a notice of the year may print (P0.2e), and those the taxpayer's category gives. */
  instalment_terms_options?: InstalmentTermsOption[]
  default_instalment_terms?: string
  /** The agency's note for the owner (P0.5a): why a payment is late, what the agency is doing. */
  owner_note?: string
  owner_note_updated_at?: string
  /** The amount communicated to the owner before the notice, last year's tax, the agency's internal note (P0.4e). */
  estimated_total?: number
  previous_year_total?: number
  internal_note?: string
  fiscal_year: number
  country_code: string
  rule_set_id: string
  fiscal_year_status: string
  current_owner_id: string
  registered_taxpayer_owner_id: string
  funding_party_owner_id: string
  taxpayer_profile_id?: string
  properties: { id: string; title: string; code?: string }[]
  /** The lines a notice of the year may carry: the year's taxes from the country pack, then penalties. */
  components: NoticeComponent[]
  /** The tax authority's notice line codes the year's country pack knows. */
  nature_codes?: NatureCode[]
  notices: DgiNotice[]
  obligations: Instalment[]
  /** Credits that reduce what remains to pay (renter withholding). */
  credits?: TaxFileCredit[]
  /** Payments of the file's instalments to the tax authority, newest first (released ones included). */
  payments?: TaxPaymentAllocation[]
  /** Payments written outside the Payment Center: by the owner, from a DGI account statement, paid to date. */
  outside_payments?: OutsidePayment[]
  /** The accounting post of the file's notice. */
  accounting_post?: string
  /** What to pay at each coming due date to catch up (P0.4g): arrears read live, a plan's arrears left out. */
  catch_up?: TaxFileCatchUp
}

export interface TaxFileCatchUp {
  owed: number
  overdue: number
  arrears: number
  drafts: number
  remaining: number
  coming: { date: string; instalment: number; catch_up: number }[]
  due_now: number
  next_date?: string
  next_amount: number
  behind: boolean
  arrears_total: number
  arrears_covered: number
  currency: string
}

export interface TaxFileCredit {
  id: string
  source: string
  source_id: string
  amount: Money
  components: string[]
  /** Not applied: the notice has no line linked to the taxes this credit reduces. */
  held?: boolean
  description: string
  created_at: string
}

/** A nature code of the tax authority known to the country pack. */
export interface NatureCode {
  code: string
  /** The nature as printed on the notice. */
  label: string
  labels?: Record<string, string> | null
  /** The tax of the year it is linked to; absent when no tax of the pack fits. */
  component?: string
}

export interface NoticeComponent {
  code: string
  /** The tax's short name (empty for penalties, which the screens label themselves). */
  label?: string
  /** The tax's full name per language, from the country pack. */
  labels?: Record<string, string> | null
}

export interface NoticeLineInput {
  nature_code?: string
  nature_label?: string
  base?: number
  rate_bps?: number
  component?: string
  amount: number
}

export interface RecordNoticeInput {
  dossier_id: string
  notice_number: string
  article_number?: string
  accounting_post?: string
  /** The instalment terms printed on the notice (one of the tax file's instalment_terms_options). */
  instalment_terms?: string
  issue_date: string // ISO timestamp
  due_date?: string
  lines: NoticeLineInput[]
  /** Record the notice by its total alone (no lines); it is flagged until its lines are entered. */
  total_only?: boolean
  total?: number
  currency?: string
  document_url?: string
  notes?: string
}

export interface RecordNoticeResult {
  notice: DgiNotice
  obligations: Instalment[]
  warnings: string[]
}

export interface Paged<T> {
  items: T[]
  total: number
  page: number
  page_size: number
  has_next: boolean
}

/** The notice still in force on a tax file (a file holds one at a time), if any. */
export function activeNotice(notices: DgiNotice[] | null | undefined): DgiNotice | undefined {
  return (notices ?? []).find((n) => n.status === 'recorded')
}

/** Instalments that still count: cancelled and waived ones are kept for history only. */
export function liveInstalments(list: Instalment[] | null | undefined): Instalment[] {
  return (list ?? []).filter((i) => i.status !== 'cancelled' && i.status !== 'waived')
}

/** A line of the notice form, as the user types it. Amounts in minor units; the rate in percent. */
export interface NoticeLineDraft {
  nature_code: string
  nature_label: string
  base: number | null
  /** Rate in percent as printed (1 for 1 %). */
  rate: number | null
  amount: number | null
  /** True once the user typed the amount: it is no longer recomputed from base and rate. */
  amount_edited: boolean
}

export function emptyNoticeLine(): NoticeLineDraft {
  return { nature_code: '', nature_label: '', base: null, rate: null, amount: null, amount_edited: false }
}

function positive(v: number | null | undefined): v is number {
  return typeof v === 'number' && Number.isFinite(v) && v > 0
}

/** Percent as printed to basis points (1 % = 100). */
export function rateToBps(rate: number | null | undefined): number | undefined {
  if (typeof rate !== 'number' || !Number.isFinite(rate) || rate < 0) return undefined
  return Math.round(rate * 100)
}

/** The amount a base and a rate give, rounded to the minor unit; null when either is missing. */
export function amountFromBase(base: number | null | undefined, rate: number | null | undefined): number | null {
  const bps = rateToBps(rate)
  if (!positive(base) || bps === undefined) return null
  return Math.round((base * bps) / 10000)
}

/** Sum of the line amounts the user typed, in minor units; negative or missing values count as zero. */
export function noticeTotal(lines: Array<{ amount: number | null | undefined }>): number {
  return lines.reduce<number>((sum, l) => sum + (positive(l.amount) ? l.amount : 0), 0)
}

/** The lines to send: those with an amount, each with its nature code and label, base and rate when typed. */
export function noticeLines(lines: NoticeLineDraft[]): NoticeLineInput[] {
  return lines
    .filter((l) => positive(l.amount) && l.nature_code.trim() !== '')
    .map((l) => {
      const out: NoticeLineInput = { nature_code: l.nature_code.trim(), amount: l.amount as number }
      if (l.nature_label.trim()) out.nature_label = l.nature_label.trim()
      if (positive(l.base)) out.base = l.base
      const bps = rateToBps(l.rate)
      if (bps !== undefined && l.rate !== null) out.rate_bps = bps
      return out
    })
}

/** A line is incomplete when it has an amount but no nature code, or a code but no amount. */
export function incompleteLines(lines: NoticeLineDraft[]): number {
  return lines.filter((l) => positive(l.amount) !== (l.nature_code.trim() !== '')).length
}

/** The nature code the pack knows, if any. */
export function findNatureCode(codes: NatureCode[] | null | undefined, code: string): NatureCode | undefined {
  const c = code.trim()
  return c ? (codes ?? []).find((n) => n.code === c) : undefined
}

/** The article number without its spaces; null when it is not made of digits. */
export function normalizeArticleNumber(raw: string): string | null {
  const v = raw.replace(/\s+/g, '')
  return v === '' || /^[0-9]{1,30}$/.test(v) ? v : null
}

/** The rate of a line in percent, for display (100 basis points = 1). */
export function rateFromBps(bps: number | undefined): number | undefined {
  return typeof bps === 'number' ? bps / 100 : undefined
}

/** Tone of a status chip. */
export function instalmentTone(status: InstalmentStatus): 'green' | 'amber' | 'red' | 'gray' | 'blue' | 'violet' {
  switch (status) {
    case 'paid':
      return 'green'
    case 'partial':
      return 'violet'
    case 'due':
      return 'amber'
    case 'overdue':
      return 'red'
    case 'cancelled':
    case 'waived':
      return 'gray'
    default:
      return 'blue'
  }
}

/** The fiscal years worth offering: those opened, plus the current and next years so they can be opened. */
export function selectableYears(opened: FiscalYear[] | null | undefined, now = new Date()): number[] {
  const y = now.getFullYear()
  const set = new Set<number>([y, y + 1, ...(opened ?? []).map((f) => f.fiscal_year)])
  return [...set].sort((a, b) => b - a)
}
