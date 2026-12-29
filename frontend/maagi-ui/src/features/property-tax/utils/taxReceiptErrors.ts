import { RECEIPT_ERROR_CODES } from './taxReceipts'
import { taxApiError } from './taxApiError'

type Translate = (key: string) => string
type Exists = (key: string) => boolean

/** The sentence for an error of the receipt endpoints; a generic one when the code is not known. Never the code itself. */
export function receiptErrorMessage(err: unknown, t: Translate, te: Exists): string {
  const { code } = taxApiError(err)
  const known = (RECEIPT_ERROR_CODES as readonly string[]).includes(code)
  const key = known ? `tax.receipts.errors.${code.replace(/\./g, '_')}` : ''
  if (!key || !te(key)) return t('tax.files.errors.generic')
  return t(key)
}
