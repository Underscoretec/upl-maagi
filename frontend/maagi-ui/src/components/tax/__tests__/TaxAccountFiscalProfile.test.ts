import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/tax.json'

const patch = vi.fn()
vi.mock('@/services/apiClient', () => ({
  apiClient: { patch: (...a: unknown[]) => patch(...a) },
  handleApiResponse: (r: { data: { data: unknown } }) => r.data.data
}))
// The year's rule set carries the country's taxpayer categories (country pack).
let ruleSets: unknown[] = []
vi.mock('@/services/propertyTaxApi', () => ({ default: { listTaxRuleSets: () => Promise.resolve(ruleSets) } }))
const year = new Date().getFullYear()
const ciCategories = [
  { code: 'individual', labels: { en: 'Individual', fr: 'Particulier' } },
  { code: 'legal_entity', labels: { en: 'Company (legal entity)', fr: 'Société (personne morale)' } },
  {
    code: 'large_enterprise',
    labels: { en: 'Large enterprise' },
    subcategories: [
      { code: 'industrial', labels: { en: 'Industrial' } },
      { code: 'services', labels: { en: 'Services' } }
    ]
  }
]

vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success: vi.fn(), error: vi.fn() }) }))
vi.mock('@/features/property-tax/composables/useTaxPermissions', async () => {
  const { computed } = await import('vue')
  return { useTaxPermissions: () => ({ canManageTax: computed(() => true), canViewTax: computed(() => true) }) }
})

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { tax: en, common: { edit: 'Edit', save: 'Save', saving: 'Saving', cancel: 'Cancel' } } }
})

const account = {
  id: 'acc-1',
  owner_id: 'o-1',
  taxpayer_type: 'legal_entity',
  declaration_fee_policy: null,
  origin: 'import'
} as never

async function mountEditing() {
  const { default: C } = await import('../TaxAccountFiscalProfile.vue')
  const w = mount(C, { props: { account }, global: { plugins: [i18n] } })
  await flushPromises()
  await w.get('[data-testid="fiscal-edit"]').trigger('click')
  return w
}

describe('TaxAccountFiscalProfile', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    ruleSets = [{ id: `ci-${year}`, fiscal_year: year, taxpayer_categories: ciCategories }]
  })

  it('shows the category, the agency-default fee and the origin as plain words', async () => {
    const { default: C } = await import('../TaxAccountFiscalProfile.vue')
    const w = mount(C, { props: { account }, global: { plugins: [i18n] } })
    await flushPromises()
    expect(w.get('[data-testid="fiscal-taxpayer-type"]').text()).toBe('Company (legal entity)')
    expect(w.get('[data-testid="fiscal-fee-policy"]').text()).toBe('Agency default')
    expect(w.get('[data-testid="fiscal-origin"]').text()).toBe('Created by an import')
    expect(w.find('[data-testid="fiscal-sector"]').exists()).toBe(false)
  })

  it('sends only the snake_case fiscal fields and shows a sentence, never the code, on a known error', async () => {
    patch.mockRejectedValue({ code: 'tax.classification.incompatible_with_legal_identity', message: 'raw backend text' })
    const w = await mountEditing()
    await w.get('[data-testid="fiscal-type-select"]').setValue('individual')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(patch).toHaveBeenCalledWith('/tax/accounts/acc-1', {
      taxpayer_type: 'individual',
      declaration_fee_policy: 'inherit',
      taxpayer_subcategory: ''
    })
    const text = w.get('[data-testid="fiscal-error"]').text()
    expect(text).toBe(en.fiscal.errors.incompatibleWithLegalIdentity)
    expect(text).not.toContain('tax.')
    expect(text).not.toContain('raw backend text')
  })

  it('uses the generic sentence for an unknown error and asks for the discount percentage', async () => {
    patch.mockRejectedValue({ code: 'SOMETHING_ELSE' })
    const w = await mountEditing()
    await w.get('[data-testid="fiscal-policy-select"]').setValue('discount')
    await w.get('[data-testid="fiscal-discount-input"]').setValue('25')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(patch.mock.calls[0][1]).toMatchObject({ declaration_fee_policy: 'discount', declaration_fee_discount_percent: 25 })
    expect(w.get('[data-testid="fiscal-error"]').text()).toBe(en.fiscal.errors.generic)
  })

  it("offers the country's categories and a category's subcategories, from the pack", async () => {
    patch.mockResolvedValue({ data: { data: { ...(account as object), taxpayer_type: 'large_enterprise', taxpayer_subcategory: 'services' } } })
    const w = await mountEditing()
    const options = w.findAll('[data-testid^="fiscal-type-option-"]').map((o) => o.text())
    expect(options).toEqual(['Individual', 'Company (legal entity)', 'Large enterprise'])
    expect(w.find('[data-testid="fiscal-sector-select"]').exists()).toBe(false)
    await w.get('[data-testid="fiscal-type-select"]').setValue('large_enterprise')
    const subs = w.get('[data-testid="fiscal-sector-select"]').findAll('option').map((o) => o.text())
    expect(subs).toEqual([en.fiscal.profile.subcategoryNone, 'Industrial', 'Services'])
    await w.get('[data-testid="fiscal-sector-select"]').setValue('services')
    await w.get('form').trigger('submit')
    await flushPromises()
    expect(patch.mock.calls[0][1]).toMatchObject({ taxpayer_type: 'large_enterprise', taxpayer_subcategory: 'services' })
  })

  it("shows another country's categories with no code change", async () => {
    ruleSets = [{ id: `xx-${year}`, fiscal_year: year, taxpayer_categories: [{ code: 'resident', labels: { en: 'Resident' } }] }]
    const w = await mountEditing()
    expect(w.findAll('[data-testid^="fiscal-type-option-"]').map((o) => o.text())).toEqual(['Resident'])
  })
})
