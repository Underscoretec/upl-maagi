import { describe, it, expect } from 'vitest'
import {
  bpsToPercent,
  errorCodeOf,
  feeAmount,
  fiscalErrorKey,
  formatPercentFromBps,
  calendarCategoryLabel,
  categoriesInForce,
  groupRatesByTaxpayer,
  packLabel,
  sortOwnersByForgone,
  subcategoriesOf,
  summarizeReport,
  type DeclarationFeesReport,
  type FeeOwner
} from '../fiscal'

const xof = (amount: number) => ({ amount, currency: 'XOF' })
const fee = (incl: number) => ({ excl_vat: xof(incl), vat: xof(0), incl_vat: xof(incl) })

describe('fiscalErrorKey', () => {
  it('maps a known code to its specific sentence', () => {
    expect(fiscalErrorKey({ code: 'tax.classification.incompatible_with_legal_identity' })).toBe(
      'tax.fiscal.errors.incompatibleWithLegalIdentity'
    )
    expect(fiscalErrorKey({ code: 'tax.declaration_fee.policy_not_allowed' })).toBe(
      'tax.fiscal.errors.feePolicyNotAllowed'
    )
  })

  it('reads the code from a raw axios error too', () => {
    const err = { response: { data: { code: 'tax.taxpayer.invalid_subcategory' } } }
    expect(errorCodeOf(err)).toBe('tax.taxpayer.invalid_subcategory')
    expect(fiscalErrorKey(err)).toBe('tax.fiscal.errors.invalidSubcategory')
  })

  it('falls back to the generic sentence for unknown codes, network errors and junk', () => {
    expect(fiscalErrorKey({ code: 'tax.something.new' })).toBe('tax.fiscal.errors.generic')
    expect(fiscalErrorKey(new Error('Network down'))).toBe('tax.fiscal.errors.generic')
    expect(fiscalErrorKey(null)).toBe('tax.fiscal.errors.generic')
    expect(fiscalErrorKey(undefined)).toBe('tax.fiscal.errors.generic')
  })
})

describe('bps to percent', () => {
  it('divides by 100', () => {
    expect(bpsToPercent(1100)).toBe(11)
    expect(bpsToPercent(20)).toBe(0.2)
    expect(bpsToPercent(0)).toBe(0)
    expect(bpsToPercent(null)).toBe(0)
  })

  it('formats with the locale', () => {
    expect(formatPercentFromBps(1100, 'en')).toBe('11 %')
    expect(formatPercentFromBps(20, 'en')).toBe('0.2 %')
    expect(formatPercentFromBps(20, 'fr')).toContain('0,2')
  })
})

describe('taxpayer categories from the pack', () => {
  const ci = [
    { code: 'individual', labels: { en: 'Individual', fr: 'Particulier' } },
    {
      code: 'large_enterprise',
      labels: { en: 'Large enterprise' },
      subcategories: [{ code: 'services', labels: { en: 'Services', fr: 'Services' } }]
    }
  ]
  const other = [{ code: 'resident', labels: { en: 'Resident' } }]

  it('picks the categories of the year, else the newest earlier year, else the oldest', () => {
    const sets = [
      { fiscal_year: 2025, taxpayer_categories: other },
      { fiscal_year: 2027, taxpayer_categories: ci },
      { fiscal_year: 2028, taxpayer_categories: [] }
    ]
    expect(categoriesInForce(sets, 2027)).toBe(ci)
    expect(categoriesInForce(sets, 2029)).toBe(ci)
    expect(categoriesInForce(sets, 2026)).toBe(other)
    expect(categoriesInForce(sets, 2020)).toBe(other)
    expect(categoriesInForce(null, 2027)).toEqual([])
  })

  it("lists a category's subcategories, none for an unknown category", () => {
    expect(subcategoriesOf(ci, 'large_enterprise').map((s) => s.code)).toEqual(['services'])
    expect(subcategoriesOf(ci, 'individual')).toEqual([])
    expect(subcategoriesOf(ci, null)).toEqual([])
  })

  it('names a calendar category from the pack: its category, else the subcategories that file in it', () => {
    const cats = [
      { code: 'legal_entity', labels: { en: 'Company', fr: 'Société' } },
      { code: 'large_enterprise', labels: { en: 'Large enterprise' }, subcategories: [{ code: 'industrial', labels: { en: 'Industrial' }, declaration_category: 'dge_dme_industrial' }] },
      { code: 'medium_enterprise', labels: { en: 'Medium enterprise' }, subcategories: [{ code: 'industrial', labels: { en: 'Industrial' }, declaration_category: 'dge_dme_industrial' }] }
    ]
    expect(calendarCategoryLabel(cats, 'legal_entity', 'fr')).toBe('Société')
    expect(calendarCategoryLabel(cats, 'dge_dme_industrial', 'en')).toBe('Large enterprise / Medium enterprise - Industrial')
    expect(calendarCategoryLabel(cats, 'banks', 'en')).toBe('banks')
  })

  it("labels in the user's language, else English, else the code", () => {
    expect(packLabel(ci[0].labels, 'fr-FR', 'individual')).toBe('Particulier')
    expect(packLabel(ci[1].labels, 'fr', 'large_enterprise')).toBe('Large enterprise')
    expect(packLabel(null, 'fr', 'resident')).toBe('resident')
  })
})

describe('report totals', () => {
  const owners: FeeOwner[] = [
    {
      owner_id: 'a',
      owner_name: 'Alpha',
      properties: [{ property_id: 'p1' }, { property_id: 'p2' }],
      totals: { annual_rental_value: xof(1000), scale_fee: fee(100), charged_fee: fee(60), forgone: fee(40) }
    },
    {
      owner_id: 'b',
      owner_name: 'Bravo',
      properties: null,
      totals: { annual_rental_value: xof(500), scale_fee: fee(50), charged_fee: fee(50), forgone: fee(0) }
    },
    {
      owner_id: 'c',
      owner_name: 'Charlie',
      properties: [{ property_id: 'p3' }],
      totals: { annual_rental_value: xof(200), scale_fee: fee(30), charged_fee: fee(0), forgone: fee(30) }
    }
  ]

  it('adds the owners up when the server sent no totals', () => {
    const s = summarizeReport({ fiscal_year: 2026, currency: 'XOF', owners })
    expect(s).toEqual({
      rentalValue: 1700,
      scaleFee: 180,
      chargedFee: 110,
      forgone: 70,
      ownerCount: 3,
      propertyCount: 3,
      ownersWithForgone: 2
    })
  })

  it('prefers the server totals', () => {
    const report: DeclarationFeesReport = {
      fiscal_year: 2026,
      currency: 'XOF',
      owners,
      totals: { annual_rental_value: xof(9), scale_fee: fee(8), charged_fee: fee(7), forgone: fee(1) }
    }
    const s = summarizeReport(report)
    expect(s.forgone).toBe(1)
    expect(s.rentalValue).toBe(9)
    expect(s.ownerCount).toBe(3)
  })

  it('copes with a null owner list and no report', () => {
    expect(summarizeReport({ fiscal_year: 2026, currency: 'XOF', owners: null }).ownerCount).toBe(0)
    expect(summarizeReport(null).forgone).toBe(0)
    // A paged report counts every owner, not just the page.
    const paged = summarizeReport({ fiscal_year: 2026, currency: 'XOF', owners: [], owner_count: 40, property_count: 55, owners_with_forgone: 12 })
    expect([paged.ownerCount, paged.propertyCount, paged.ownersWithForgone]).toEqual([40, 55, 12])
    expect(feeAmount(undefined)).toBe(0)
  })

  it('lists the owners with the most forgone fee first', () => {
    expect(sortOwnersByForgone(owners).map((o) => o.owner_id)).toEqual(['a', 'c', 'b'])
    expect(sortOwnersByForgone(null)).toEqual([])
  })
})

describe('groupRatesByTaxpayer', () => {
  it("groups by taxpayer category in the pack's order, taxes in the rule set's order", () => {
    const groups = groupRatesByTaxpayer([
      { category: 'tvha', taxpayer_type: 'legal_entity', rate_bps: 20, base: 'market_value' },
      { category: 'irf', taxpayer_type: 'legal_entity', rate_bps: 400, base: 'annual_rental_value' },
      { category: 'ipf', taxpayer_type: 'individual', rate_bps: 900, base: 'annual_rental_value' },
      { category: 'ipf', taxpayer_type: 'legal_entity', rate_bps: 1100, base: 'annual_rental_value' }
    ], ['individual', 'legal_entity'], ['irf', 'ipf', 'tvha'])
    expect(groups.map((g) => g.taxpayerType)).toEqual(['individual', 'legal_entity'])
    expect(groups[1].rates.map((r) => r.category)).toEqual(['irf', 'ipf', 'tvha'])
    expect(groupRatesByTaxpayer(null)).toEqual([])
  })
})
