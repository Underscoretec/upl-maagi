import { parseCsv } from '@/lib/csv'

/** A quick look at a CSV before it is sent. The server decides what it accepts. */
export interface CsvPreview {
  /** Rows under the header that are not empty. */
  rows: number
  columns: string[]
  hiddenColumns: number
  /** The first rows, one cell per shown column. */
  sample: string[][]
  /** noRows: only a header; notText: not a text file. */
  problem: 'noRows' | 'notText' | null
}

const SAMPLE_ROWS = 5
const MAX_COLUMNS = 20
const MAX_CELL = 80

const cut = (value: string) =>
  value.length > MAX_CELL ? `${value.slice(0, MAX_CELL - 1)}…` : value

export function previewCsv(text: string): CsvPreview {
  const nothing = { rows: 0, columns: [], hiddenColumns: 0, sample: [] }
  // A NUL character means a binary file renamed to .csv.
  if (text.includes('\u0000')) return { ...nothing, problem: 'notText' }
  const clean = text.replace(/^\uFEFF/, '')
  const firstLine = clean.split(/\r?\n/, 1)[0] ?? ''
  const delimiter = firstLine.split(';').length > firstLine.split(',').length ? ';' : ','
  const rows = parseCsv(clean, delimiter).filter((row) => row.some((cell) => cell.trim() !== ''))
  const [header, ...body] = rows
  if (!header || body.length === 0) return { ...nothing, problem: 'noRows' }
  const columns = header.slice(0, MAX_COLUMNS).map(cut)
  return {
    rows: body.length,
    columns,
    hiddenColumns: header.length - columns.length,
    sample: body.slice(0, SAMPLE_ROWS).map((row) => columns.map((_, i) => cut(row[i] ?? ''))),
    problem: null,
  }
}
