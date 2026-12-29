/**
 * DGI account statement (fiche de compte), typed by hand: types of /tax/account-statements, the rules of the
 * entry grid (rows against the total row printed) and how a recorded row's outcome is shown.
 * Amounts are minor units on the wire; the grid keeps them in minor units too.
 */

/** The nine amount columns of a row and of the total row, in the order of the paper statement. */
export const AMOUNT_COLUMNS = [
  'amount_issued',
  'amount_enforced',
  'penalties',
  'relief',
  'allowances',
  'transfers',
  'paid',
  'payment_in_progress',
  'remaining'
] as const
export type AmountColumn = (typeof AMOUNT_COLUMNS)[number]
export type StatementAmounts = Record<AmountColumn, number>

export type StatementStatus = 'draft' | 'recorded'
export type RowMatch = 'article' | 'year_and_asset' | 'created' | 'unmatched'

export interface StatementDifference {
  code: string
  dgi_amount: number
  maagi_amount: number
}

export interface StatementRow extends StatementAmounts {
  id?: string
  position: number
  article_number: string
  cadastral_reference: string
  accounting_post: string
  accounting_post_name: string
  fiscal_year: number
  // What recording did (recorded statements only).
  dossier_id?: string
  match?: RowMatch
  opening_payment?: number
  withholding_pending?: number
  penalty_recorded?: number
  relief_recorded?: number
  differences?: StatementDifference[] | null
  /** How the row's differences were resolved (P0.5a). */
  resolution?: StatementRowResolution | null
}

/** Outcomes of a resolved difference. */
export const RESOLUTION_OUTCOMES = ['dgi_corrected', 'receipt_given_to_office', 'maagi_corrected', 'other'] as const
export type ResolutionOutcome = (typeof RESOLUTION_OUTCOMES)[number]

export interface StatementRowResolution {
  outcome: ResolutionOutcome
  note: string
  resolved_by: string
  resolved_at: string
}

/** A recorded row with a difference not yet resolved. */
export const hasOpenDifference = (row: StatementRow): boolean => (row.differences?.length ?? 0) > 0 && !row.resolution

export interface Statement {
  id: string
  taxpayer_profile_id: string
  owner_id: string
  owner_name?: string
  account_number: string
  statement_at: string
  tax_label: string
  file_id?: string | null
  /** The statement's file is not attached; a recorded statement stays flagged until it is. */
  file_missing?: boolean
  status: StatementStatus
  currency: string
  total: StatementAmounts
  row_count: number
  difference_count: number
  rows: StatementRow[]
  /** Part 2 and Parts 3 and 4 of a statement downloaded from the DGI (P0.5d). */
  payments?: StatementPayment[] | null
  withholdings?: StatementWithholding[] | null
  /** The content was read from the statement's PDF; taxpayer_name is the name it prints. */
  read_from_file?: boolean
  taxpayer_name?: string
  /** What the reader noticed (only on the read_file answer). */
  read_issues?: string[] | null
  created_at: string
  recorded_at?: string | null
}

/** A Part 2 line: one payment per notice as the DGI booked it. */
export interface StatementPayment {
  id: string
  position: number
  article_number: string
  payment_reference: string
  payment_mode: string
  ordered_on?: string | null
  settled_on?: string | null
  receipt_number: string
  amount: number
  in_progress: number
  /** existing (MAAGI holds the receipt), recorded (written as a dated payment), opening (already counted), unmatched. */
  match?: 'existing' | 'recorded' | 'opening' | 'unmatched' | ''
  dossier_id?: string | null
  payment_id?: string | null
  differences?: StatementDifference[] | null
}

/** A Part 3 (applied to a notice) or Part 4 (not yet applied) line: tax withheld at source by a renter. */
export interface StatementWithholding {
  id: string
  part: 3 | 4
  position: number
  article_number: string
  code: string
  accounting_post: string
  payer_account_number: string
  payer_name: string
  kind: string
  payment_reference: string
  receipt_number: string
  dated_on?: string | null
  initial_amount: number
  applied_amount: number
  remaining_amount: number
}

/** What the reader of a downloaded statement may notice. */
export const READ_ISSUES = ['rows_total_mismatch', 'payments_total_mismatch', 'row_inconsistent', 'no_rows', 'date_unreadable', 'total_unreadable'] as const

export interface StatementDraftBody {
  taxpayer_profile_id?: string
  owner_id?: string
  account_number: string
  statement_at: string
  tax_label: string
  file_id?: string
  currency: string
  total: StatementAmounts
  rows: StatementRowInput[]
}

export type StatementRowInput = Pick<
  StatementRow,
  'position' | 'article_number' | 'cadastral_reference' | 'accounting_post' | 'accounting_post_name' | 'fiscal_year'
> &
  StatementAmounts

/** A row of the grid as typed. The year is empty until typed. */
export interface GridRow extends StatementAmounts {
  key: number
  article_number: string
  cadastral_reference: string
  accounting_post: string
  accounting_post_name: string
  fiscal_year: number | null
}

export function zeroAmounts(): StatementAmounts {
  return Object.fromEntries(AMOUNT_COLUMNS.map((c) => [c, 0])) as StatementAmounts
}

let rowKey = 0
export function emptyGridRow(): GridRow {
  return { key: ++rowKey, article_number: '', cadastral_reference: '', accounting_post: '', accounting_post_name: '', fiscal_year: null, ...zeroAmounts() }
}

/** A stored row as a grid row (null lists and missing amounts become empty values). */
export function toGridRow(r: StatementRow): GridRow {
  const g = emptyGridRow()
  g.article_number = r.article_number ?? ''
  g.cadastral_reference = r.cadastral_reference ?? ''
  g.accounting_post = r.accounting_post ?? ''
  g.accounting_post_name = r.accounting_post_name ?? ''
  g.fiscal_year = r.fiscal_year || null
  for (const c of AMOUNT_COLUMNS) g[c] = r[c] ?? 0
  return g
}

/** Each column summed over the rows. */
export function sumRows(rows: StatementAmounts[]): StatementAmounts {
  const out = zeroAmounts()
  for (const r of rows) for (const c of AMOUNT_COLUMNS) out[c] += r[c] || 0
  return out
}

export interface ColumnGap {
  column: AmountColumn
  /** The rows' sum less the total typed (minor units; positive when the rows add up to more). */
  difference: number
}

/** The columns where the rows do not add up to the total row typed, empty when they all do. */
export function totalGaps(rows: StatementAmounts[], total: StatementAmounts): ColumnGap[] {
  const sums = sumRows(rows)
  return AMOUNT_COLUMNS.filter((c) => sums[c] !== (total[c] || 0)).map((c) => ({ column: c, difference: sums[c] - (total[c] || 0) }))
}

/** The year is typed as a four-digit year the API accepts (2000 to 2200). */
export function validYear(y: number | null | undefined): y is number {
  return typeof y === 'number' && Number.isInteger(y) && y >= 2000 && y <= 2200
}

/** Rows with no year are incomplete; blank rows (nothing typed) are left out of the body. */
export function isBlankRow(r: GridRow): boolean {
  return (
    !r.article_number.trim() &&
    !r.cadastral_reference.trim() &&
    !r.accounting_post.trim() &&
    !r.accounting_post_name.trim() &&
    r.fiscal_year === null &&
    AMOUNT_COLUMNS.every((c) => !r[c])
  )
}

export function gridRowsValid(rows: GridRow[]): boolean {
  const used = rows.filter((r) => !isBlankRow(r))
  return used.length > 0 && used.every((r) => validYear(r.fiscal_year))
}

/** The rows to send, positioned 1.. in grid order. */
export function rowsBody(rows: GridRow[]): StatementRowInput[] {
  return rows
    .filter((r) => !isBlankRow(r))
    .map((r, i) => ({
      position: i + 1,
      article_number: r.article_number.replace(/\s+/g, ''),
      cadastral_reference: r.cadastral_reference.trim(),
      accounting_post: r.accounting_post.trim(),
      accounting_post_name: r.accounting_post_name.trim(),
      fiscal_year: r.fiscal_year as number,
      ...Object.fromEntries(AMOUNT_COLUMNS.map((c) => [c, r[c] || 0]))
    })) as StatementRowInput[]
}

/** The date-time field's local value (YYYY-MM-DDTHH:mm) as an instant; the stored instant as a local value. */
export function localInputToIso(v: string): string {
  const d = new Date(v)
  return Number.isNaN(d.getTime()) ? '' : d.toISOString()
}
export function isoToLocalInput(iso: string | null | undefined): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}`
}

export interface OutcomeView {
  /** Translation key under tax.statements.outcome. */
  key: RowMatch
  tone: 'success' | 'info' | 'warning' | 'danger'
}

/** How a recorded row is badged: matched by notice number, by year and property, a past year created, or not matched. */
export function rowOutcome(match: string | undefined): OutcomeView | null {
  switch (match) {
    case 'article':
      return { key: 'article', tone: 'success' }
    case 'year_and_asset':
      return { key: 'year_and_asset', tone: 'info' }
    case 'created':
      return { key: 'created', tone: 'warning' }
    case 'unmatched':
      return { key: 'unmatched', tone: 'danger' }
    default:
      return null
  }
}

export const KNOWN_DIFFERENCES = [
  'paid_in_maagi_not_booked',
  'remaining_gap',
  'issued_mismatch',
  'penalties_lower',
  'relief_lower',
  'unmatched',
  'unapplied_payment',
  'taxpayer_type_required',
  'relief_not_recorded',
  'no_calendar',
  'row_inconsistent',
  'payment_amount_mismatch'
] as const

/** Differences that carry two amounts worth showing (the others are a plain sentence). */
const AMOUNT_DIFFERENCES = new Set(['paid_in_maagi_not_booked', 'remaining_gap', 'issued_mismatch', 'penalties_lower', 'relief_lower', 'row_inconsistent', 'payment_amount_mismatch'])

export function differenceShowsAmounts(code: string, d?: Pick<StatementDifference, 'dgi_amount' | 'maagi_amount'>): boolean {
  return AMOUNT_DIFFERENCES.has(code) && d !== undefined
}

/** Translation key of a difference: its own sentence when known, a generic one otherwise. */
export function differenceKey(code: string): string {
  return (KNOWN_DIFFERENCES as readonly string[]).includes(code) ? `tax.statements.diff.${code}` : 'tax.statements.diff.other'
}

/** What recording wrote for a row, as [translation key, amount] pairs for the amounts above zero. */
export function recordedEffects(r: StatementRow): { key: string; amount: number }[] {
  const out: { key: string; amount: number }[] = []
  if ((r.opening_payment ?? 0) > 0) out.push({ key: 'openingPayment', amount: r.opening_payment as number })
  if ((r.withholding_pending ?? 0) > 0) out.push({ key: 'withholdingPending', amount: r.withholding_pending as number })
  if ((r.penalty_recorded ?? 0) > 0) out.push({ key: 'penaltyRecorded', amount: r.penalty_recorded as number })
  if ((r.relief_recorded ?? 0) > 0) out.push({ key: 'reliefRecorded', amount: r.relief_recorded as number })
  if ((r.payment_in_progress ?? 0) > 0) out.push({ key: 'paymentInProgress', amount: r.payment_in_progress })
  return out
}

/** Differences of a row, never null. */
export function rowDifferences(r: StatementRow): StatementDifference[] {
  return r.differences ?? []
}

/** Fills a typed amount: a major-unit text to minor units; empty, negative or unreadable is zero. */
export function parseMinor(text: string, toMinor: (major: number) => number): number {
  const n = parseFloat(text.replace(/\s+/g, '').replace(',', '.'))
  return Number.isFinite(n) && n > 0 ? toMinor(n) : 0
}

/** Statement API error codes the screens give a sentence to. */
export const KNOWN_STATEMENT_ERRORS = [
  'tax.statement.not_found',
  'tax.statement.already_recorded',
  'tax.statement.total_mismatch',
  'tax.statement.other_taxpayer',
  'tax.statement.no_rows',
  'tax.statement.invalid_row',
  'tax.statement.duplicate_position',
  'tax.statement.taxpayer_required',
  'tax.statement.date_required',
  'tax.statement.file_missing',
  'tax.statement.not_recorded',
  'tax.statement.row_not_found',
  'tax.statement.no_difference',
  'tax.statement.difference_resolved',
  'tax.statement.invalid_outcome',
  'tax.statement.invalid_payment',
  'tax.statement.invalid_withholding',
  'tax.statement.unreadable',
  'tax.statement.reading_unavailable',
  'tax.statement.account_number_mismatch'
] as const
