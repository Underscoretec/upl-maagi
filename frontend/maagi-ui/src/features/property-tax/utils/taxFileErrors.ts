/**
 * Maps an API error from the tax file endpoints to a translation key under tax.files.errors.
 * The backend answers with a code; the screen shows a sentence, never the code.
 */
const KNOWN = new Set([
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
  'tax.obligations.taxpayer_type_required'
])

export function taxFileErrorCode(err: unknown): string {
  const data = (err as { response?: { data?: { code?: string; message?: string } } })?.response?.data
  return data?.code || data?.message || ''
}

/** The translation key for an error: its own sentence when known, a generic one otherwise. */
export function taxFileErrorKey(err: unknown): string {
  const code = taxFileErrorCode(err)
  return KNOWN.has(code) ? `tax.files.errors.${code.replace(/\./g, '_')}` : 'tax.files.errors.generic'
}
