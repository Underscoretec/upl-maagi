import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const mocks = vi.hoisted(() => ({
  list: vi.fn(),
  create: vi.fn(),
  update: vi.fn(),
  softDelete: vi.fn(),
  listPayments: vi.fn(),
  getDetails: vi.fn(),
  history: vi.fn(),
  banks: vi.fn(),
  catalog: vi.fn(),
  schema: vi.fn(),
  tenant: vi.fn(),
  roles: [] as Array<{ name: string }>,
}))

vi.mock('@/services/paymentDestinationApi', () => ({
  paymentDestinationApi: { listForPayee: mocks.list, create: mocks.create, update: mocks.update, softDelete: mocks.softDelete, listPayments: mocks.listPayments, getDetails: mocks.getDetails, history: mocks.history },
}))
vi.mock('@/services/bankCatalogApi', () => ({ bankCatalogApi: { listBanks: mocks.banks } }))
vi.mock('@/services/paymentMethodCatalogApi', () => ({ paymentMethodCatalogApi: { get: mocks.catalog } }))
vi.mock('@/services/customizationsApi', () => ({ customizationsApi: { getUISchema: mocks.schema } }))
vi.mock('@/services/tenantApi', () => ({ tenantApi: { getCurrentTenant: mocks.tenant } }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { roles: mocks.roles } }) }))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key, te: () => true, locale: { value: 'fr' } }),
}))

import CollectionAccountsPanel from '../CollectionAccountsPanel.vue'

const AGENCY_ID = 'a7e1c2d4-0000-0000-0000-000000000001'

const bankSchema = {
  name: 'bank_account',
  empty: false,
  fields: [
    { key: 'account_name', input: 'text', required: true },
    { key: 'bank_code', input: 'text', required: true, validation: { pattern: '^[A-Z]{2}[0-9]{3}$' } },
    { key: 'branch_code', input: 'text', required: true },
    { key: 'account_number', input: 'text', required: true },
    { key: 'rib_key', input: 'text', required: true },
  ],
}

function account(overrides: Record<string, unknown> = {}) {
  return {
    id: 'acc-1', tenantId: AGENCY_ID, payeeType: 'agency', payeeId: AGENCY_ID,
    destinationKind: 'bank_transfer', displayLabel: 'Compte BNI', isPrimary: true,
    purposes: ['collection'], bankId: 'bank-bni', showOnDocuments: true, sortOrder: 0, notes: '',
    isVerified: false, verificationMethod: null, verifiedAt: null, active: true, createdAt: '', updatedAt: '',
    // As the API sends them: numbers masked.
    details: { bank_name: 'BNI', account_name: 'AGIRE GROUP', bank_code: 'CI092', branch_code: '01009', account_number: '••••0008', rib_key: '••' },
    numberChangedAt: null,
    ...overrides,
  }
}

async function mountPanel() {
  const wrapper = mount(CollectionAccountsPanel)
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  vi.clearAllMocks()
  mocks.roles.splice(0, mocks.roles.length, { name: 'agency_admin' })
  mocks.tenant.mockResolvedValue({ id: AGENCY_ID, name: 'AGIRE', company_info: { legal_name: 'AGIRE GROUP' } })
  mocks.list.mockResolvedValue([account()])
  mocks.banks.mockResolvedValue([{ id: 'bank-bni', short_name: 'BNI', full_name: "Banque Nationale d'Investissement", country: 'CI', active: true }])
  mocks.catalog.mockResolvedValue([
    { code: 'orange_money', label_en: 'Orange Money', label_fr: 'Orange Money', enabled: true },
    { code: 'cash', label_en: 'Cash', label_fr: 'Espèces', enabled: true },
  ])
  mocks.schema.mockResolvedValue(bankSchema)
  mocks.create.mockResolvedValue(account({ id: 'acc-2' }))
  mocks.softDelete.mockResolvedValue(undefined)
  mocks.getDetails.mockResolvedValue({ bank_name: 'BNI', account_name: 'AGIRE GROUP', bank_code: 'CI092', branch_code: '01009', account_number: '003395090008', rib_key: '74' })
  mocks.history.mockResolvedValue([])
})

describe('CollectionAccountsPanel', () => {
  it("lists the agency's collection accounts with masked numbers an admin can reveal", async () => {
    const wrapper = await mountPanel()

    expect(mocks.list).toHaveBeenCalledWith('agency', AGENCY_ID)
    const row = wrapper.get('[data-testid="collection-account-acc-1"]')
    expect(row.text()).toContain('Compte BNI')
    const summary = () => wrapper.get('[data-testid="collection-summary-acc-1"]').text()
    expect(summary()).toContain('••••0008')
    expect(summary()).not.toContain('003395090008')

    await wrapper.get('[data-testid="collection-reveal-acc-1"]').trigger('click')
    await flushPromises()
    expect(mocks.getDetails).toHaveBeenCalledWith('acc-1')
    expect(summary()).toContain('CI092 01009 003395090008 74')

    // Hidden again without asking the server.
    await wrapper.get('[data-testid="collection-reveal-acc-1"]').trigger('click')
    expect(summary()).toContain('••••0008')
    expect(mocks.getDetails).toHaveBeenCalledTimes(1)
  })

  it('says when the full number cannot be shown', async () => {
    mocks.getDetails.mockRejectedValue(new Error('500'))
    const wrapper = await mountPanel()
    await wrapper.get('[data-testid="collection-reveal-acc-1"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('paymentAccounts.reveal.failed')
    expect(wrapper.get('[data-testid="collection-summary-acc-1"]').text()).toContain('••••0008')
  })

  it('edits with the full numbers, loaded through the recorded read, and masks them again on cancel', async () => {
    const wrapper = await mountPanel()
    await wrapper.get('[data-testid="collection-edit-acc-1"]').trigger('click')
    await flushPromises()
    expect(mocks.getDetails).toHaveBeenCalledWith('acc-1')
    const numberInput = wrapper.findAll('[data-testid="collection-editor"] input').find(i => (i.element as HTMLInputElement).value === '003395090008')
    expect(numberInput).toBeTruthy()

    await wrapper.get('[data-testid="collection-cancel"]').trigger('click')
    expect(wrapper.get('[data-testid="collection-summary-acc-1"]').text()).toContain('••••0008')
  })

  it('shows the history of an account and warns of a recent number change', async () => {
    mocks.list.mockResolvedValue([account({ numberChangedAt: new Date(Date.now() - 2 * 86400000).toISOString() })])
    const wrapper = await mountPanel()
    expect(wrapper.find('[data-testid="account-number-changed"]').exists()).toBe(true)

    await wrapper.get('[data-testid="collection-history-toggle-acc-1"]').trigger('click')
    await flushPromises()
    expect(mocks.history).toHaveBeenCalledWith('acc-1')
    expect(wrapper.find('[data-testid="collection-history-acc-1"]').exists()).toBe(true)
  })

  it('adds a bank account as a collection account of the agency', async () => {
    mocks.list.mockResolvedValue([])
    const wrapper = await mountPanel()

    await wrapper.get('[data-testid="collection-add"]').trigger('click')
    await wrapper.get('#collection-label').setValue('Compte Orabank')
    await wrapper.get('#collection-bank').setValue('bank-bni')
    await wrapper.get('#collection-bank-bank_code').setValue('CI121')
    await wrapper.get('#collection-bank-branch_code').setValue('01301')
    await wrapper.get('#collection-bank-account_number').setValue('030416607001')
    await wrapper.get('#collection-bank-rib_key').setValue('71')
    await wrapper.get('[data-testid="collection-editor"]').trigger('submit')
    await flushPromises()

    expect(mocks.create).toHaveBeenCalledWith(expect.objectContaining({
      payeeType: 'agency',
      payeeId: AGENCY_ID,
      payeeName: 'AGIRE GROUP',
      destinationKind: 'bank_transfer',
      displayLabel: 'Compte Orabank',
      isPrimary: true,
      purposes: ['collection'],
      bankId: 'bank-bni',
      showOnDocuments: true,
      details: {
        account_name: 'AGIRE GROUP', bank_code: 'CI121', branch_code: '01301',
        account_number: '030416607001', rib_key: '71', bank_name: 'BNI',
      },
    }))
  })

  it('does not save an account with a missing or malformed RIB', async () => {
    mocks.list.mockResolvedValue([])
    const wrapper = await mountPanel()

    await wrapper.get('[data-testid="collection-add"]').trigger('click')
    await wrapper.get('#collection-label').setValue('Compte')
    await wrapper.get('#collection-bank').setValue('bank-bni')
    await wrapper.get('#collection-bank-bank_code').setValue('92')
    await wrapper.get('[data-testid="collection-editor"]').trigger('submit')
    await flushPromises()

    expect(mocks.create).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('country_forms.errors.invalid_format')
    expect(wrapper.text()).toContain('country_forms.errors.required')
  })

  it('is read-only for staff who are not agency administrators', async () => {
    mocks.roles.splice(0, mocks.roles.length, { name: 'finance_manager' })
    const wrapper = await mountPanel()

    expect(wrapper.find('[data-testid="collection-add"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="collection-edit-acc-1"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="collection-remove-acc-1"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="collection-reveal-acc-1"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('configuration.collectionAccounts.adminOnly')
  })

  it('asks for confirmation before removing an account', async () => {
    const wrapper = await mountPanel()
    const row = () => wrapper.get('[data-testid="collection-account-acc-1"]')

    await row().get('[data-testid="collection-remove-acc-1"]').trigger('click')
    expect(mocks.softDelete).not.toHaveBeenCalled()
    await row().get('[data-testid="collection-remove-confirm-acc-1"]').trigger('click')
    await flushPromises()

    expect(mocks.softDelete).toHaveBeenCalledWith('acc-1')
  })

  it("lists the payments an account received this month, with the total", async () => {
    mocks.listPayments.mockResolvedValue({
      account_id: 'acc-1', from: '2026-11-01', to: '2026-11-30', count: 2, pending_count: 1,
      total_received: [{ amount: 150000, currency: 'XOF' }],
      items: [
        { id: 'p1', payment_number: 'PAY-1', payment_date: '2026-11-05', amount: { amount: 150000, currency: 'XOF' }, method: 'bank_transfer', status: 'completed', invoice_number: 'AE0205.18/0061', payer_name: 'DIABATE Fousseni' },
        { id: 'p2', payment_number: 'PAY-2', payment_date: '2026-11-07', amount: { amount: 50000, currency: 'XOF' }, method: 'bank_transfer', status: 'pending' },
      ],
    })
    const wrapper = await mountPanel()

    await wrapper.get('[data-testid="collection-payments-toggle-acc-1"]').trigger('click')
    await flushPromises()

    const [id, from, to] = mocks.listPayments.mock.calls[0]
    expect(id).toBe('acc-1')
    expect(from).toMatch(/^\d{4}-\d{2}-01$/)
    expect(to.slice(0, 7)).toBe(from.slice(0, 7))
    const list = wrapper.get('[data-testid="collection-payments-acc-1"]')
    expect(list.get('[data-testid="collection-payment-p1"]').text()).toContain('AE0205.18/0061')
    expect(list.get('[data-testid="collection-payment-p1"]').text()).toContain('DIABATE Fousseni')
    expect(list.get('[data-testid="collection-payment-p2"]').text()).toContain('configuration.collectionAccounts.payments.awaitingClearance')
    expect(list.get('[data-testid="collection-payments-total"]').text()).toContain('configuration.collectionAccounts.payments.pending')
  })

  it('defaults a new account to the default of its own type', async () => {
    // A default bank account exists; a new Mobile Money number becomes the
    // Mobile Money default, a new bank account does not replace the bank default.
    const wrapper = await mountPanel()
    await wrapper.get('[data-testid="collection-add"]').trigger('click')
    const isDefault = () => (wrapper.findAll('[data-testid="collection-editor"] input[type="checkbox"]')[0].element as HTMLInputElement).checked
    expect(isDefault()).toBe(false)
    await wrapper.findAll('[role="radio"]')[1].trigger('click')
    expect(isDefault()).toBe(true)
  })
})
