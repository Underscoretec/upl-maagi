/**
 * Small CSV helpers for files the server builds (RFC 4180: quoted fields, "" for
 * a quote, line breaks allowed inside quotes). A quote in the middle of an
 * unquoted field is kept as a plain character, so a badly formed line cannot
 * swallow the lines after it.
 */

/** Rows of fields. A final empty line is not a row. */
export function parseCsv(text: string, delimiter = ','): string[][] {
  const rows: string[][] = []
  let row: string[] = []
  let field = ''
  let quoted = false
  for (let i = 0; i < text.length; i++) {
    const char = text[i]!
    if (quoted) {
      if (char === '"') {
        if (text[i + 1] === '"') {
          field += '"'
          i++
        } else quoted = false
      } else field += char
    } else if (char === '"' && field === '') quoted = true
    else if (char === delimiter) {
      row.push(field)
      field = ''
    } else if (char === '\n' || char === '\r') {
      if (char === '\r' && text[i + 1] === '\n') i++
      row.push(field)
      rows.push(row)
      row = []
      field = ''
    } else field += char
  }
  if (field !== '' || row.length > 0) {
    row.push(field)
    rows.push(row)
  }
  return rows
}

const quote = (value: string) => (/[",\r\n]/.test(value) ? `"${value.replace(/"/g, '""')}"` : value)

export const toCsv = (rows: readonly (readonly string[])[]) =>
  rows.map((row) => row.map(quote).join(',')).join('\n') + '\n'

/** A spreadsheet reads a cell that starts with one of these as a formula. */
const FORMULA_START = /^[=+\-@\t\r]/

/**
 * Stop free text from running as a formula when the file is opened in a
 * spreadsheet ("CSV injection"): a cell that starts with = + - @ (or a tab or
 * carriage return) gets a leading apostrophe, which spreadsheets do not show.
 */
export const neutralizeCell = (value: string) => (FORMULA_START.test(value) ? `'${value}` : value)

/**
 * The CSV with `columns` (named in the header row) made safe to open in a
 * spreadsheet. Other columns are untouched; a column that is not there is
 * ignored. Pass the columns that hold free text, not numbers or fixed codes.
 */
export function neutralizeCsvColumns(text: string, columns: readonly string[]): string {
  const rows = parseCsv(text)
  const header = rows[0]
  if (!header) return text
  const wanted = new Set(columns)
  const indexes = header.flatMap((name, index) => (wanted.has(name) ? [index] : []))
  if (indexes.length === 0) return toCsv(rows)
  return toCsv(
    rows.map((row, r) =>
      r === 0 ? row : row.map((cell, c) => (indexes.includes(c) ? neutralizeCell(cell) : cell)),
    ),
  )
}
