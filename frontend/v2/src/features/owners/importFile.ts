import { parseCsv, toCsv } from '@/lib/csv'

/**
 * Importing owners from a CSV file: what the app checks before it sends the
 * file, and how it reads the server's answer. The server is the authority (it
 * has its own column aliases, skips a title line, finds the delimiter); the
 * checks here only stop a file that cannot work, and warn about what looks
 * wrong. They never block on column names.
 */

/** The direct import runs inside one request: keep the file modest. */
export const OWNER_IMPORT_MAX_BYTES = 10 * 1024 * 1024
/** Owners in one file. A bigger list is split, which keeps the request short and the report readable. */
export const OWNER_IMPORT_MAX_ROWS = 5000

/**
 * The columns POST /imports/owners reads (backend: owners_properties_handler_v2_owners.go).
 * The server's own template (GET /imports/templates/owners/download) has
 * `address`, `city`, `province` and `postal_code`, which this route does NOT
 * read, so the app offers its own template with the columns that are used.
 */
export const OWNER_IMPORT_TEMPLATE_HEADERS = [
  'owner_type',
  'first_name',
  'last_name',
  'company_name',
  'manager_name',
  'email',
  'phone',
  'secondary_phone',
  'address_street',
  'address_city',
  'address_postal_code',
  'address_country',
  'salutation',
  'manager_salutation',
  'tax_id',
  'passport_number',
  'national_id',
] as const

/** Two invented rows (an individual, a company) that show how to fill the file. */
const TEMPLATE_ROWS: string[][] = [
  [
    'individual',
    'Awa',
    'Koné',
    '',
    '',
    'awa.kone@example.com',
    '+225 07 00 00 00 00',
    '',
    'Rue des Jardins',
    'Abidjan',
    '',
    'CI',
    'mrs',
    '',
    '',
    '',
    '',
  ],
  [
    'company',
    '',
    '',
    'Baobab Immobilier',
    'Yao Kouadio',
    'contact@baobab.example',
    '+225 05 00 00 00 00',
    '',
    'Boulevard Latrille',
    'Abidjan',
    '',
    'CI',
    '',
    'mr',
    '',
    '',
    '',
  ],
]

/** The template file's text. */
export const ownerImportTemplate = () =>
  toCsv([[...OWNER_IMPORT_TEMPLATE_HEADERS], ...TEMPLATE_ROWS])

/** The server's header rule: lower case, no accents, spaces and hyphens become "_". */
export function normalizeHeader(header: string): string {
  return header
    .trim()
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/[-\s]/g, '_')
}

/** Column names the owners import is known to read (the server may know more aliases). */
const READ_COLUMNS = new Set([
  'first_name', 'firstname', 'last_name', 'lastname', 'owner_type', 'ownertype',
  'company_name', 'companyname', 'manager_name', 'managername', 'email', 'mail', 'courriel',
  'phone', 'secondary_phone', 'secondaryphone', 'address_street', 'addressstreet',
  'address_city', 'addresscity', 'address_postal_code', 'addresspostalcode',
  'address_country', 'addresscountry', 'passport_number', 'passportnumber', 'national_id',
  'nationalid', 'tax_id', 'taxid', 'salutation', 'manager_salutation', 'owner_salutation',
  'owner_manager_salutation', 'nom_et_prenoms', 'contact', 'telephone', 'tel', 'code', 'n', 'n°',
]) // prettier-ignore

const isRead = (name: string) =>
  READ_COLUMNS.has(name) ||
  name.startsWith('owner_') ||
  name === 'legacy_owner_id' ||
  /cni|passeport|attestation/.test(name)

export type FileProblem = 'notCsv' | 'empty' | 'tooLarge'

/** A file that cannot be sent: not a .csv, nothing in it, or too big. */
export function checkImportFile(file: { name: string; size: number }): FileProblem | null {
  if (!/\.csv$/i.test(file.name.trim())) return 'notCsv'
  if (file.size === 0) return 'empty'
  if (file.size > OWNER_IMPORT_MAX_BYTES) return 'tooLarge'
  return null
}

/** One column of the file, as the review table shows it. */
export interface PreviewColumn {
  /** The header as typed in the file (cut short when very long). */
  label: string
  /** The import may not read this column. */
  unread: boolean
  /** This is the email column: an empty cell in it is flagged. */
  isEmail: boolean
}

export interface ImportPreview {
  /** Owners in the file (rows under the header that are not empty). */
  rows: number
  /** Columns the app does not know the import to read: they may be ignored. */
  unread: string[]
  /** No email column (and no French "Nom et prénoms" file): every row will probably fail. */
  noEmail: boolean
  /** noRows: nothing to import; notText: not a text file; tooManyRows: over the limit. */
  problem: 'noRows' | 'notText' | 'tooManyRows' | null
  /** The columns the review table shows (at most PREVIEW_MAX_COLUMNS). */
  columns: PreviewColumn[]
  /** Columns left out of the review table. */
  hiddenColumns: number
  /** The first rows, one cell per shown column (each cut to PREVIEW_MAX_CELL characters). */
  sample: string[][]
}

/** The most a preview lists, so a file with hundreds of columns stays readable. */
const MAX_UNREAD_SHOWN = 12
/** Rows, columns and cell length of the review table. */
export const PREVIEW_SAMPLE_ROWS = 5
export const PREVIEW_MAX_COLUMNS = 20
export const PREVIEW_MAX_CELL = 80
const PREVIEW_MAX_LABEL = 40

const cut = (value: string, max: number) =>
  value.length > max ? `${value.slice(0, max - 1)}…` : value

const blocked = (problem: NonNullable<ImportPreview['problem']>, rows = 0): ImportPreview => ({
  rows,
  unread: [],
  noEmail: false,
  problem,
  columns: [],
  hiddenColumns: 0,
  sample: [],
})

/** A quick look at the file's text: its header, how many owners it holds, and its first rows. */
export function previewOwnerImport(text: string): ImportPreview {
  // A NUL character means a binary file (a spreadsheet saved as .csv, an image renamed).
  if (text.includes('\u0000')) return blocked('notText')
  const clean = text.replace(/^\uFEFF/, '')
  const firstLine = clean.split(/\r?\n/, 1)[0] ?? ''
  const delimiter = firstLine.split(';').length > firstLine.split(',').length ? ';' : ','
  const rows = parseCsv(clean, delimiter).filter((row) => row.some((cell) => cell.trim() !== ''))
  // The server skips a title line: the header is the first line with several columns.
  const headerIndex = rows.findIndex((row) => row.filter((cell) => cell.trim() !== '').length >= 2)
  const owners = rows.length - headerIndex - 1
  if (headerIndex < 0 || owners < 1) return blocked('noRows')
  if (owners > OWNER_IMPORT_MAX_ROWS) return blocked('tooManyRows', owners)

  const rawHeader = rows[headerIndex]!
  const normalized = rawHeader.map(normalizeHeader)
  const header = normalized.filter(Boolean)
  const emailColumns = ['email', 'mail', 'courriel', 'owner_email']
  const hasEmail = header.some((name) => emailColumns.includes(name))
  const french = header.includes('nom_et_prenoms')

  // Columns with a name, in file order; the table shows the first few.
  const named = normalized.flatMap((name, index) => (name ? [index] : []))
  const shown = named.slice(0, PREVIEW_MAX_COLUMNS)
  return {
    rows: owners,
    unread: [...new Set(header.filter((name) => !isRead(name)))].slice(0, MAX_UNREAD_SHOWN),
    noEmail: !hasEmail && !french,
    problem: null,
    columns: shown.map((index) => ({
      label: cut(rawHeader[index]!.trim(), PREVIEW_MAX_LABEL),
      unread: !isRead(normalized[index]!),
      isEmail: emailColumns.includes(normalized[index]!),
    })),
    hiddenColumns: named.length - shown.length,
    sample: rows
      .slice(headerIndex + 1, headerIndex + 1 + PREVIEW_SAMPLE_ROWS)
      .map((row) => shown.map((index) => cut((row[index] ?? '').trim(), PREVIEW_MAX_CELL))),
  }
}

/** The server's answer, reduced to what the screen shows. The server's own wording never reaches it. */
export interface ImportResult {
  created: number
  /** Rows left out as duplicates (only some files report them). */
  skipped: number
  /** Rows that could not be imported. */
  failed: number
  /** Rows that were imported with a remark (e.g. an unknown title). */
  warned: number
  /** Rows in the file, when the server says. */
  total: number | null
  /** Row numbers (1 = first owner under the header) of the rows that failed. */
  failedRows: number[]
}

const count = (value: unknown): number =>
  typeof value === 'number' && Number.isInteger(value) && value >= 0 && value <= 10_000_000
    ? value
    : 0

/** "row 12: …" → 12. Only the number is kept: the rest is the server's text. */
function rowsOf(lines: unknown): number[] {
  if (!Array.isArray(lines)) return []
  const rows = new Set<number>()
  for (const line of lines) {
    const match = typeof line === 'string' ? /^\s*row\s+(\d{1,9})\b/i.exec(line) : null
    if (match) rows.add(Number(match[1]))
  }
  return [...rows].sort((a, b) => a - b)
}

/** Read the answer of POST /imports/owners, whichever of its two shapes it has. */
export function readImportResult(data: unknown): ImportResult {
  const d = (typeof data === 'object' && data !== null ? data : {}) as Record<string, unknown>
  const errors = Array.isArray(d.errors) ? d.errors : []
  const failedRows = rowsOf(errors)
  // One line per failed row, or the count the server gives; an error line without a row number still counts.
  const failed = Math.max(
    count(d.failed),
    failedRows.length,
    errors.length > 0 && failedRows.length === 0 ? errors.length : 0,
  )
  return {
    created: count(d.created),
    skipped: count(d.skipped),
    failed,
    warned: rowsOf(d.warnings).length || (Array.isArray(d.warnings) ? d.warnings.length : 0),
    total: typeof d.total_rows === 'number' ? count(d.total_rows) : null,
    failedRows,
  }
}
