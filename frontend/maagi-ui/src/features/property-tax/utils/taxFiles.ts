/**
 * Yearly tax files (property tax P0.2): types of the /tax/fiscal-years, /tax/dossiers, /tax/notices
 * and /tax/obligations responses, and the small rules the screens share. Amounts are minor units.
 */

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
  outstanding: Money
  notice_count: number
  overdue_count: number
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

export interface DgiNotice {
  id: string
  dossier_id: string
  notice_number: string
  status: 'recorded' | 'cancelled'
  issue_date: string
  due_date?: string
  /** One amount per tax of the year (a rule set category such as irf) or penalties. */
  lines: { component: string; amount: Money }[]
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
}

export interface TaxFileDetail extends TaxFile {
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
  notices: DgiNotice[]
  obligations: Instalment[]
  /** Credits that reduce what remains to pay (renter withholding). */
  credits?: TaxFileCredit[]
}

export interface TaxFileCredit {
  id: string
  source: string
  source_id: string
  amount: Money
  components: string[]
  description: string
  created_at: string
}

export interface NoticeComponent {
  code: string
  /** The tax's short name (empty for penalties, which the screens label themselves). */
  label?: string
  /** The tax's full name per language, from the country pack. */
  labels?: Record<string, string> | null
}

export interface RecordNoticeInput {
  dossier_id: string
  notice_number: string
  issue_date: string // ISO timestamp
  due_date?: string
  lines: { component: string; amount: number }[]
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

/** Sum of the amounts the user typed, in minor units; negative or missing values count as zero. */
export function noticeTotal(amounts: Record<string, number | null | undefined>): number {
  return Object.values(amounts).reduce<number>((sum, v) => sum + (typeof v === 'number' && Number.isFinite(v) && v > 0 ? v : 0), 0)
}

/** The lines to send: one per component with a positive amount, in the components' order. */
export function noticeLines(components: NoticeComponent[], amounts: Record<string, number | null | undefined>): { component: string; amount: number }[] {
  return components
    .map((c) => ({ component: c.code, amount: amounts[c.code] }))
    .filter((l): l is { component: string; amount: number } => typeof l.amount === 'number' && Number.isFinite(l.amount) && l.amount > 0)
}

/** Tone of a status chip. */
export function instalmentTone(status: InstalmentStatus): 'green' | 'amber' | 'red' | 'gray' | 'blue' {
  switch (status) {
    case 'paid':
      return 'green'
    case 'partial':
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
