import { afterEach, describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises, enableAutoUnmount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '@/locales/enhanced/en/leases.json'

// Unmount each form after its test: a form left mounted re-renders after the
// test environment is torn down ("window is not defined").
enableAutoUnmount(afterEach)

const getFinancialEffective = vi.fn()
const getProspect = vi.fn()
const getProperty = vi.fn()
const getPropertyUnits = vi.fn()
const previewFirstInvoice = vi.fn()
const proformaGet = vi.fn()
const saveLeaseTerms = vi.fn()
const proformaTransition = vi.fn()
const getDraftLease = vi.fn()
const effective = vi.fn()
const getByProperty = vi.fn()

vi.mock('@/services/leaseDefaultsApi', () => ({
  leaseDefaultsApi: { getFinancialEffective: (...a: unknown[]) => getFinancialEffective(...a) },
}))
vi.mock('@/services/propertyApi', () => ({
  propertyApi: {
    getProperty: (...a: unknown[]) => getProperty(...a),
    getPropertyUnits: (...a: unknown[]) => getPropertyUnits(...a),
    getProperties: vi.fn().mockResolvedValue({ properties: [] }),
  },
}))
vi.mock('@/services/prospectApi', () => ({
  prospectApi: { getProspect: (...a: unknown[]) => getProspect(...a), listProspects: vi.fn() },
}))
vi.mock('@/services/commissionRuleApi', () => ({
  commissionRuleApi: { effective: (...a: unknown[]) => effective(...a) },
}))
vi.mock('@/services/engagementApi', () => ({
  engagementApi: { getByProperty: (...a: unknown[]) => getByProperty(...a) },
}))
vi.mock('@/services/configApi', () => ({
  configApi: { previewFirstInvoice: (...a: unknown[]) => previewFirstInvoice(...a) },
}))
vi.mock('@/services/proformaApi', () => ({
  proformaApi: {
    get: (...a: unknown[]) => proformaGet(...a),
    saveLeaseTerms: (...a: unknown[]) => saveLeaseTerms(...a),
    transition: (...a: unknown[]) => proformaTransition(...a),
    getDraftLease: (...a: unknown[]) => getDraftLease(...a),
  },
}))
vi.mock('../forms/LeasePartiesForm.vue', () => ({ default: { template: '<div />' } }))
vi.mock('../forms/LeaseTermsForm.vue', () => ({ default: { template: '<div />' } }))

import CreateLeaseForm from '../CreateLeaseForm.vue'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { leases: en, common: { cancel: 'Cancel' } } } })

function mountForm(props: Record<string, unknown> = {}) {
  return mount(CreateLeaseForm, {
    props: { mode: 'prospect', prospectId: 'pr1', propertyId: 'prop1', ...props },
    global: { plugins: [i18n] },
  })
}

describe('CreateLeaseForm (prospect)', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    effective.mockResolvedValue({ calcType: 'percentage', ratePercent: 10 })
    getByProperty.mockResolvedValue([])
    proformaGet.mockResolvedValue({ history: null })
    getFinancialEffective.mockResolvedValue({
      paymentProfile: {
        effective: { frequency: 'monthly', basis: 'advance', due_day: 5, grace_days: 5 },
        fieldOrigins: {},
      },
      firstPayment: { effective: { deposit_months: 2, prepaid_rent_months: 2 }, fieldOrigins: {} },
      feeCatalog: [],
    })
    getProspect.mockResolvedValue({ first_name: 'Amara', last_name: 'Kone', email: 'a@x.com', phone_number: '+225' })
    getProperty.mockResolvedValue({ id: 'prop1', title: 'IMMEUBLE KOFFI', address: 'Rue 1', city: 'Abidjan' })
    getPropertyUnits.mockResolvedValue([
      { id: 'uB', unitNumber: 'B', status: 'available', marketRent: { amount: 150000, currency: 'XOF' } },
      { id: 'uA', unitNumber: 'A', status: 'rented' },
    ])
    previewFirstInvoice.mockResolvedValue({
      totalMinor: 812500,
      lines: [{ code: 'deposit', description: 'Security deposit', quantity: 1, unitPriceMinor: 1, totalMinor: 300000 }],
    })
  })

  it('prefills the prospect and property, auto-selects the only eligible unit and seeds the rent', async () => {
    const w = mountForm()
    await flushPromises()
    expect(w.get('[data-testid="prospect-name"]').text()).toBe('Amara Kone')
    expect(w.get('[data-testid="property-name"]').text()).toBe('IMMEUBLE KOFFI – B') // property – unit
    expect(getProperty).toHaveBeenCalledWith('prop1')
    const select = w.get('[data-testid="unit-select"]').element as HTMLSelectElement
    expect(select.value).toBe('uB')
    expect(select.options).toHaveLength(2) // placeholder + the one available unit
    expect((w.get('#cl-rent').element as HTMLInputElement).value).toBe('150,000') // grouped in the UI language when not being edited
    expect(w.find('[data-testid="approval-box"]').text()).toContain('Matches the agency defaults')
  })

  it('flags changed terms as needing approval and disables legalization above the rent cap', async () => {
    const w = mountForm()
    await flushPromises()
    await w.get('#cl-rent').setValue('600000')
    expect(w.find('[data-testid="badge-rent"]').exists()).toBe(true)
    expect(w.get('[data-testid="approval-box"]').text()).toContain('Agency-owner approval required')
    const legal = w.findAll('button').find((b) => b.text() === 'Legalization')!
    expect(legal.attributes('disabled')).toBeDefined()
  })

  it('draft: saves the terms then issues the proforma on "Save & send"', async () => {
    saveLeaseTerms.mockResolvedValue({
      lease_id: 'l1',
      current: { id: 'pf1', version: 1, status: 'draft' },
      history: [{ id: 'pf1', version: 1, status: 'draft' }],
    })
    proformaTransition.mockResolvedValue({
      lease_id: 'l1',
      current: { id: 'pf1', version: 1, status: 'issued', valid_until: '2026-12-01T00:00:00Z' },
      history: [{ id: 'pf1', version: 1, status: 'issued', valid_until: '2026-12-01T00:00:00Z' }],
    })
    const w = mountForm()
    await flushPromises()
    expect(w.get('[data-testid="submit"]').text()).toContain('Generate proforma')
    await w.get('[data-testid="submit"]').trigger('click')
    await flushPromises()
    const request = saveLeaseTerms.mock.calls[0][1] as Record<string, any>
    expect(saveLeaseTerms.mock.calls[0][0]).toBe('pr1')
    expect(request).toMatchObject({
      prospectId: 'pr1',
      propertyId: 'prop1',
      unitId: 'uB',
      type: 'residential',
      rentAmount: 150000,
      compositionChoice: 'enregistrement',
    })
    expect(request.firstPayment).toEqual({ feeQuantities: { stamp_duty: 15 }, feeAmounts: {}, skip: false })
    expect(proformaTransition).toHaveBeenCalledWith('pr1', { action: 'issue' })
    // Issued: terms locked, banner shown, footer offers revise / accept.
    expect((w.get('[data-testid="terms-fieldset"]').element as HTMLFieldSetElement).disabled).toBe(true)
    expect(w.get('[data-testid="lock-banner"]').text()).toContain('Revise the terms to create v2')
    expect(w.get('[data-testid="secondary-action"]').text()).toBe('Revise terms')
    expect(w.get('[data-testid="submit"]').text()).toContain('Prospect accepted')
    expect(w.emitted('submit')).toBeUndefined()
  })

  it('agreed: hydrates from the saved draft and emits submit without a lease payload', async () => {
    proformaGet.mockResolvedValue({
      lease_id: 'l1',
      current: { id: 'pf1', version: 2, status: 'agreed', total_minor: 812500 },
      history: [{ id: 'pf1', version: 2, status: 'agreed', total_minor: 812500 }],
    })
    getDraftLease.mockResolvedValue({
      unit_id: 'uB',
      property_id: 'prop1',
      monthly_rent: { amount: 200000, currency: 'XOF' },
      security_deposit: { amount: 400000, currency: 'XOF' },
      start_date: '2026-12-01T00:00:00Z',
      end_date: '2027-11-30T00:00:00Z',
    })
    const w = mountForm()
    await flushPromises()
    expect(getDraftLease).toHaveBeenCalledWith('l1')
    expect(w.get('[data-testid="proforma-status"]').text()).toBe('Agreed')
    expect(w.get('[data-testid="lock-banner"]').text()).toContain('agreed')
    expect(w.findAll('[data-testid="version-row"]')).toHaveLength(1)
    const submit = w.get('[data-testid="submit"]')
    expect(submit.text()).toContain('Create lease')
    await submit.trigger('click')
    expect(w.emitted('submit')![0]).toEqual([undefined])
  })

  it('labels the start date "Effective date" and titles the form after the lease type', async () => {
    const w = mountForm()
    await flushPromises()
    expect(w.get('label[for="cl-start"]').text()).toContain('Effective date')
    expect(w.get('[data-testid="form-title"]').text()).toBe('Create Lease – Residential')
    await w.get('[data-testid="type-commercial"]').trigger('click')
    expect(w.get('[data-testid="form-title"]').text()).toBe('Create Lease – Commercial')
    // Commercial: payment schedule comes last.
    const sections = w.findAll('section').map((s) => s.attributes('data-testid'))
    expect(sections.at(-1)).toBe('section-payment')
  })

  it('renders the stepper from the data: parties and terms done, financials current', async () => {
    const w = mountForm()
    await flushPromises()
    const states = w.findAll('[data-testid="step"]').map((s) => s.attributes('data-state'))
    expect(states).toEqual(['done', 'done', 'active', 'upcoming', 'upcoming'])
    expect(w.findAll('[data-testid="step"]')[2].text()).toContain('Financials & Formalities')
  })

  it('falls back to the active rental engagement commission and does not send an override for it', async () => {
    effective.mockResolvedValue(null)
    getByProperty.mockResolvedValue([
      { engagement_type: 'rental', status: 'active', commission_type: 'percent', commission_rate: 10 },
    ])
    saveLeaseTerms.mockResolvedValue({ lease_id: 'l1', current: { id: 'pf1', version: 1, status: 'draft' }, history: [] })
    const w = mountForm()
    await flushPromises()
    expect((w.get('[data-testid="commission-value"]').element as HTMLInputElement).value).toBe('10')
    expect(w.find('[data-testid="commission-unset"]').exists()).toBe(false)
    await w.get('[data-testid="secondary-action"]').trigger('click')
    await flushPromises()
    expect(saveLeaseTerms.mock.calls[0][1].commissionOverride).toBeUndefined()
  })

  it('shows "not set" (not a silent 0%) when no rule and no engagement commission exist', async () => {
    effective.mockResolvedValue(null)
    const w = mountForm()
    await flushPromises()
    expect(w.get('[data-testid="commission-unset"]').text()).toContain('No agency commission configured')
  })

  it('custom advance rent of 0 is shown as waived and sent explicitly', async () => {
    saveLeaseTerms.mockResolvedValue({ lease_id: 'l1', current: { id: 'pf1', version: 1, status: 'draft' }, history: [] })
    const w = mountForm()
    await flushPromises()
    const advanceGroup = w.get('[aria-label="Advance rent"]')
    await advanceGroup.findAll('button').find((b) => b.text() === 'Custom')!.trigger('click')
    await w.get('[data-testid="advance-custom"]').setValue('0')
    expect(w.get('[data-testid="advance-total"]').text()).toBe('Waived')
    expect(w.get('[data-testid="line-waived"]').text()).toBe('Waived')
    await w.get('[data-testid="secondary-action"]').trigger('click')
    await flushPromises()
    const profile = saveLeaseTerms.mock.calls[0][1].settings.payment_profile
    expect(profile.first_payment.prepaid_rent_months).toBe(0)
  })

  it('uses the server approval evaluation of the saved draft instead of the client hint', async () => {
    proformaGet.mockResolvedValue({
      lease_id: 'l1',
      current: { id: 'pf1', version: 1, status: 'draft', lease_id: 'l1' },
      history: [{ id: 'pf1', version: 1, status: 'draft', lease_id: 'l1' }],
      approval: {
        required: true,
        mode: 'any_change',
        diff: [{ section: 'first_payment', code: 'security_deposit', label: 'Caution', default: 240000, proposed: 360000 }],
      },
    })
    getDraftLease.mockResolvedValue({
      unit_id: 'uB',
      property_id: 'prop1',
      monthly_rent: { amount: 150000, currency: 'XOF' },
      security_deposit: { amount: 300000, currency: 'XOF' },
      start_date: '2026-12-01T00:00:00Z',
      end_date: '2027-11-30T00:00:00Z',
    })
    const w = mountForm()
    await flushPromises()
    const box = w.get('[data-testid="approval-box"]')
    expect(box.attributes('data-source')).toBe('server')
    expect(box.text()).toContain('Agency-owner approval required')
    expect(w.get('[data-testid="approval-diff"]').text()).toContain('Caution')
    expect(w.find('[data-testid="badge-deposit"]').exists()).toBe(true)
    expect(w.find('[data-testid="badge-rent"]').exists()).toBe(false)
  })

  it('lists the tenant catalog fees and sends an edited factor as fee_amounts[code]', async () => {
    getFinancialEffective.mockResolvedValue({
      paymentProfile: { effective: { frequency: 'monthly', basis: 'advance', due_day: 5 }, fieldOrigins: {} },
      firstPayment: {
        effective: { deposit_months: 2, prepaid_rent_months: 2, fee_codes: ['agency_fee', 'key_money'] },
        fieldOrigins: {},
      },
      feeCatalog: [
        { code: 'agency_fee', translations: { en: 'Agency fee' }, defaultAmount: '10000', currency: 'XOF', defaultKind: 'percent_of_base' },
        { code: 'application_fee', translations: { en: 'Application fee' }, defaultAmount: '1000', currency: 'XOF', defaultKind: 'percent_of_monthly_rent' },
      ],
    })
    saveLeaseTerms.mockResolvedValue({ lease_id: 'l1', current: { id: 'pf1', version: 1, status: 'draft' }, history: [] })
    const w = mountForm()
    await flushPromises()
    expect(w.find('[data-testid="catalog-fee-agency_fee"]').exists()).toBe(true)
    expect(w.find('[data-testid="catalog-fee-application_fee"]').exists()).toBe(false) // not selected by the tenant
    expect(w.get('[data-testid="fee-amount-agency_fee"]').text()).toContain('150')
    await w.get('[data-testid="fee-factor-agency_fee"]').setValue('2')
    expect(w.find('[data-testid="badge-fee-agency_fee"]').exists()).toBe(true)
    await w.get('[data-testid="secondary-action"]').trigger('click')
    await flushPromises()
    expect(saveLeaseTerms.mock.calls[0][1].firstPayment.feeAmounts).toEqual({ agency_fee: 300000 })
  })
})
