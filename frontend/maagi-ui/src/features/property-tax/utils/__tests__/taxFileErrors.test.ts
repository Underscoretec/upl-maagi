import { describe, expect, it } from 'vitest'
import { taxFileErrorKey } from '../taxFileErrors'

const apiError = (code: string) => ({ response: { data: { code, message: code } } })

describe('taxFileErrorKey', () => {
  it('turns a known code into its sentence key', () => {
    expect(taxFileErrorKey(apiError('tax.assessment.already_recorded'))).toBe('tax.files.errors.tax_assessment_already_recorded')
    expect(taxFileErrorKey(apiError('tax.dossier.taxpayer_required'))).toBe('tax.files.errors.tax_dossier_taxpayer_required')
  })

  it('falls back to the generic sentence, never the code', () => {
    expect(taxFileErrorKey(apiError('tax.internal_error'))).toBe('tax.files.errors.generic')
    expect(taxFileErrorKey(new Error('network'))).toBe('tax.files.errors.generic')
  })
})
