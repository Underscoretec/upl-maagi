import { taxApiError } from './taxApiError'

/**
 * Maps an API error from the tax file endpoints to a translation key under tax.files.errors.
 * The backend answers with a code; the screen shows a sentence, never the code.
 */
export const KNOWN_TAX_FILE_ERRORS = new Set([
  'tax.rule_set.not_found',
  'tax.fiscal_year.closed',
  'tax.country_unknown',
  'tax.dossier.not_found',
  'tax.dossier.closed',
  'tax.dossier.taxpayer_required',
  'tax.assessment.already_recorded',
  'tax.assessment.not_found',
  'tax.assessment.notice_number_required',
  'tax.assessment.issue_date_required',
  'tax.invalid_amount',
  'tax.assessment.unknown_component',
  'tax.assessment.duplicate_component',
  'tax.assessment.invalid_article_number',
  'tax.assessment.line_identity_required',
  'tax.assessment.invalid_nature_code',
  'tax.assessment.nature_label_required',
  'tax.assessment.total_mismatch',
  'tax.assessment.total_only_with_lines',
  'tax.assessment.lines_already_complete',
  'tax.assessment.invalid_instalment_terms',
  'tax.assessment.instalments_in_use',
  'tax.obligations.taxpayer_type_required'
])

/**
 * The error's code. The API client turns a failed response into an error carrying code and details; a raw
 * response may still be attached. taxApiError reads both, so the screen finds the code either way.
 */
export function taxFileErrorCode(err: unknown): string {
  return taxApiError(err).code
}

/** The translation key for an error: its own sentence when known, a generic one otherwise. */
export function taxFileErrorKey(err: unknown): string {
  const code = taxFileErrorCode(err)
  return KNOWN_TAX_FILE_ERRORS.has(code) ? `tax.files.errors.${code.replace(/\./g, '_')}` : 'tax.files.errors.generic'
}
