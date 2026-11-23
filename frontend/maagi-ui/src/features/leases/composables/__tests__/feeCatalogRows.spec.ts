import { describe, it, expect } from 'vitest'
import type { EffectiveFee } from '@/services/leaseDefaultsApi'
import { buildCatalogFeeRows, isCodeOffered, rowAmount, rowFactor } from '../feeCatalogRows'

const fee = (code: string, defaultKind: string, defaultAmount: string, en = code): EffectiveFee =>
  ({
    code,
    translations: { en, fr: `${en} (fr)` },
    defaultAmount,
    currency: 'XOF',
    defaultKind,
    origin: 'inherited',
  }) as unknown as EffectiveFee

const catalog = [
  fee('agency_fee', 'percent_of_base', '10000', 'Agency fee'),
  fee('application_fee', 'percent_of_monthly_rent', '1000', 'Application fee'),
  fee('notary_fee', 'fixed', '30000', 'Notary fee'),
  fee('stamp_duty', 'fixed_per_unit', '500'),
  fee('key_money', 'operator_input', '0'),
  fee('recurring_fees', 'fixed_per_prepaid_month', '0'),
  fee('registration_fee', 'percent_of_base', '250'),
]

const rule = (code: string, appliesHere = true) =>
  ({ code, appliesHere, operatorInput: false, base: 'monthly_rent' }) as never

describe('buildCatalogFeeRows', () => {
  it('offers applicable fees outside the default selection as optional rows', () => {
    const rows = buildCatalogFeeRows({
      catalog,
      selectedCodes: ['agency_fee', 'stamp_duty', 'key_money', 'recurring_fees'],
      rules: [rule('agency_fee'), rule('application_fee'), rule('notary_fee', false)],
      locale: 'en',
      currency: 'XOF',
    })
    expect(rows.map((r) => [r.code, !!r.optional])).toEqual([
      ['agency_fee', false],
      ['application_fee', true], // applies to this lease, not selected by default
    ]) // notary_fee: does not apply here
  })

  it('does not offer optional rows before the preview rules are known', () => {
    const rows = buildCatalogFeeRows({
      catalog,
      selectedCodes: ['agency_fee'],
      locale: 'en',
      currency: 'XOF',
    })
    expect(rows.map((r) => r.code)).toEqual(['agency_fee'])
  })

  it('lists only the selected generic fees, in the active locale', () => {
    const rows = buildCatalogFeeRows({
      catalog,
      selectedCodes: ['agency_fee', 'stamp_duty', 'key_money', 'recurring_fees', 'registration_fee'],
      locale: 'fr',
      currency: 'XOF',
    })
    expect(rows).toEqual([
      { code: 'agency_fee', label: 'Agency fee (fr)', mode: 'multiple', defaultFactor: 1 },
    ])
  })

  it('maps percent / fixed kinds to a % row and a flat-amount row', () => {
    const rows = buildCatalogFeeRows({
      catalog,
      selectedCodes: ['application_fee', 'notary_fee'],
      locale: 'en',
      currency: 'XOF',
    })
    expect(rows.map((r) => [r.code, r.mode, r.defaultFactor])).toEqual([
      ['application_fee', 'percent', 10],
      ['notary_fee', 'amount', 30000],
    ])
  })

  it('drops fees whose rule does not apply in this lease context and shows nothing when the selection is unknown', () => {
    const rules = [{ code: 'application_fee', appliesHere: false, operatorInput: false }] as never
    expect(
      buildCatalogFeeRows({ catalog, selectedCodes: ['application_fee'], rules, locale: 'en', currency: 'XOF' }),
    ).toEqual([])
    expect(buildCatalogFeeRows({ catalog, selectedCodes: null, locale: 'en', currency: 'XOF' })).toEqual([])
  })
})

describe('row factor and amount', () => {
  const row = { code: 'agency_fee', label: 'x', mode: 'multiple' as const, defaultFactor: 1 }
  it('computes the default amount from the rent', () => {
    expect(rowAmount(row, undefined, 120000)).toBe(120000)
  })
  it('uses an override in the row unit and re-expresses a hydrated flat amount as a factor', () => {
    expect(rowAmount(row, { mode: 'multiple', value: 1.5 }, 100000)).toBe(150000)
    expect(rowFactor(row, { mode: 'amount', value: 150000 }, 100000)).toBe(1.5)
  })
})

describe('isCodeOffered', () => {
  it('is permissive when the selection is unknown', () => {
    expect(isCodeOffered('key_money', null)).toBe(true)
    expect(isCodeOffered('key_money', [])).toBe(true)
    expect(isCodeOffered('key_money', ['agency_fee'])).toBe(false)
    expect(isCodeOffered('key_money', ['key_money'])).toBe(true)
  })
})
