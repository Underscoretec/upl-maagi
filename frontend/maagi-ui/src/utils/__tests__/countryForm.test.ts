import { describe, expect, it } from 'vitest'
import type { UISchema } from '@/services/customizationsApi'
import { countryFormPayload, isFieldVisible, serverFieldErrors, validateCountryForm, visibleFields } from '../countryForm'

// The Côte d'Ivoire legal details rules: IDU, or RCCM + DFE + NCC.
const legal: UISchema = {
  name: 'business_registration',
  empty: false,
  fields: [
    { key: 'legal_form', input: 'select', required: true, options: [{ value: 'sarl' }, { value: 'sa' }] },
    { key: 'share_capital', input: 'number', required: false, validation: { min: 0 } },
    { key: 'identification', input: 'select', required: true, options: [{ value: 'idu' }, { value: 'separate' }] },
    { key: 'idu', input: 'text', required: true, appliesWhen: { identification: 'idu' }, validation: { pattern: '^CI-[A-Z]{3}-[0-9]{4}-[A-Z]-[0-9]{4}$' } },
    { key: 'rccm', input: 'text', required: true, appliesWhen: { identification: 'separate' } },
    { key: 'ncc', input: 'text', required: true, appliesWhen: { identification: 'separate' }, validation: { pattern: '^[0-9]{7} ?[A-Z]$' } },
    { key: 'country', input: 'readonly_country', required: true },
  ],
}

describe('countryForm', () => {
  it('shows a conditional field only while its controlling field matches', () => {
    expect(isFieldVisible(legal.fields[3], { identification: 'idu' })).toBe(true)
    expect(isFieldVisible(legal.fields[3], { identification: 'separate' })).toBe(false)
    expect(visibleFields(legal, {}).map((f) => f.key)).toEqual(['legal_form', 'share_capital', 'identification'])
  })

  it('requires only the visible fields', () => {
    expect(validateCountryForm(legal, { legal_form: 'sarl', identification: 'separate', rccm: 'CI-ABJ-2005-B-3439' }))
      .toEqual({ ncc: 'required' })
    expect(validateCountryForm(legal, { legal_form: 'sarl', identification: 'idu', idu: 'CI-ABJ-2005-B-3439' })).toEqual({})
  })

  it('returns the server error codes', () => {
    expect(validateCountryForm(legal, {
      legal_form: 'llc', share_capital: '-1', identification: 'separate', rccm: 'x', ncc: '0532236',
    })).toEqual({ legal_form: 'invalid_option', share_capital: 'out_of_range', ncc: 'invalid_format' })
    expect(validateCountryForm(legal, { legal_form: 'sarl', share_capital: 'abc', identification: 'idu', idu: 'CI-ABJ-2005-B-3439' }))
      .toEqual({ share_capital: 'invalid_type' })
  })

  it('submits visible, trimmed values with numbers as numbers', () => {
    expect(countryFormPayload(legal, {
      legal_form: 'sarl', share_capital: '1 000 000', identification: 'idu',
      idu: ' CI-ABJ-2005-B-3439 ', rccm: 'hidden', ncc: '', other: 'x',
    })).toEqual({ legal_form: 'sarl', share_capital: 1000000, identification: 'idu', idu: 'CI-ABJ-2005-B-3439' })
  })

  it('reads server field errors from the error details or the whole body', () => {
    const fields = [{ field: 'rccm', code: 'invalid_format' }]
    expect(serverFieldErrors({ fields })).toEqual({ rccm: 'invalid_format' })
    expect(serverFieldErrors({ code: 'legal_details_invalid', details: { fields } })).toEqual({ rccm: 'invalid_format' })
    expect(serverFieldErrors(undefined)).toEqual({})
  })
})
