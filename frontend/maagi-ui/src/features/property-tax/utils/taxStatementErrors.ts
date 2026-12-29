import { AMOUNT_COLUMNS, KNOWN_STATEMENT_ERRORS } from './taxStatements'
import { taxApiError } from './taxApiError'

type Translate = (key: string, params?: Record<string, unknown>) => string
type Exists = (key: string) => boolean

/** The sentence for an error of the statement or payment endpoints; a generic one when the code is not known. */
export function statementErrorMessage(err: unknown, t: Translate, te: Exists, formatMinor: (minor: number) => string = String): string {
  const { code, details } = taxApiError(err)
  const key = code ? `tax.statements.errors.${code.replace(/\./g, '_')}` : ''
  if (!key || !te(key)) return t('tax.files.errors.generic')
  const params: Record<string, unknown> = {}
  if (typeof details.position === 'number') params.position = details.position
  if (typeof details.held === 'number') params.held = formatMinor(details.held)
  const cols = details.columns
  if (Array.isArray(cols)) {
    params.columns = cols
      .filter((c): c is string => typeof c === 'string' && (AMOUNT_COLUMNS as readonly string[]).includes(c))
      .map((c) => t(`tax.statements.columns.${c}`))
      .join(', ')
  }
  return t(key, params)
}

export { KNOWN_STATEMENT_ERRORS }
