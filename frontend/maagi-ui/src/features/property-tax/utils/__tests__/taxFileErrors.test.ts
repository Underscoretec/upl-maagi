import { describe, expect, it } from 'vitest'
import { KNOWN_TAX_FILE_ERRORS, taxFileErrorKey } from '../taxFileErrors'
import en from '@/locales/enhanced/en/tax.json'
import fr from '@/locales/enhanced/fr/tax.json'

const apiError = (code: string) => ({ response: { data: { code, message: code } } })

describe('taxFileErrorKey', () => {
  it('turns a known code into its sentence key', () => {
    expect(taxFileErrorKey(apiError('tax.assessment.already_recorded'))).toBe('tax.files.errors.tax_assessment_already_recorded')
    expect(taxFileErrorKey(apiError('tax.dossier.taxpayer_required'))).toBe('tax.files.errors.tax_dossier_taxpayer_required')
  })

  it('reads the code the API client keeps on its error object', () => {
    // The client turns a failed response into an error with code and details; the raw response is gone.
    const clientError = Object.assign(new Error('Notice already recorded'), { code: 'tax.assessment.already_recorded', details: {} })
    expect(taxFileErrorKey(clientError)).toBe('tax.files.errors.tax_assessment_already_recorded')
  })

  it('falls back to the generic sentence, never the code', () => {
    expect(taxFileErrorKey(apiError('tax.internal_error'))).toBe('tax.files.errors.generic')
    expect(taxFileErrorKey(new Error('network'))).toBe('tax.files.errors.generic')
  })

  it('has an English and a French sentence for every known code', () => {
    for (const code of KNOWN_TAX_FILE_ERRORS) {
      const key = code.replace(/\./g, '_')
      expect((en.files.errors as Record<string, string>)[key], code).toBeTruthy()
      expect((fr.files.errors as Record<string, string>)[key], code).toBeTruthy()
    }
    expect(taxFileErrorKey(apiError('tax.assessment.total_mismatch'))).toBe('tax.files.errors.tax_assessment_total_mismatch')
  })
})
