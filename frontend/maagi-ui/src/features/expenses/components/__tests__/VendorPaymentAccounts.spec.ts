/**
 * A vendor's payment accounts: listed primary first, added with the shared account form, made
 * primary, removed after a confirmation.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import VendorPaymentAccounts from '../VendorPaymentAccounts.vue'

const api = vi.hoisted(() => ({
  listForPayee: vi.fn(),
  create: vi.fn(),
  update: vi.fn(),
  softDelete: vi.fn(),
  getDetails: vi.fn(),
  history: vi.fn(),
}))
vi.mock('@/services/paymentDestinationApi', () => ({ paymentDestinationApi: api }))
const mockConfirm = vi.fn()
vi.mock('@/composables/useConfirmDialog', () => ({ confirmDialog: (...a: unknown[]) => mockConfirm(...a) }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ success: vi.fn(), error: vi.fn() }) }))

const FORM_STUB = {
  props: ['modelValue', 'valid', 'defaultPayeeName'],
  emits: ['update:modelValue', 'update:valid'],
  template: '<button data-testid="form-fill" @click="$emit(\'update:modelValue\', { ...modelValue, displayLabel: \'Orange Money · 07 00\' }); $emit(\'update:valid\', true)" />',
}

function mountIt() {
  return mount(VendorPaymentAccounts, {
    props: { vendorId: 'v1', vendorName: 'Ets Koné Plomberie' },
    global: { stubs: { DestinationKindForm: FORM_STUB } },
  })
}

describe('VendorPaymentAccounts', () => {
  beforeEach(() => {
    Object.values(api).forEach(f => f.mockReset())
    mockConfirm.mockReset()
    api.listForPayee.mockResolvedValue([
      { id: 'a1', destinationKind: 'bank_transfer', displayLabel: 'SGBCI 4417', isPrimary: false },
      { id: 'a2', destinationKind: 'mobile_money', displayLabel: 'Orange Money', isPrimary: true },
    ])
  })

  it("lists the vendor's accounts, primary first", async () => {
    const w = mountIt()
    await flushPromises()
    expect(api.listForPayee).toHaveBeenCalledWith('vendor', 'v1')
    const rows = w.findAll('li[data-testid^="vendor-account-"]').map(r => r.attributes('data-testid'))
    expect(rows).toEqual(['vendor-account-a2', 'vendor-account-a1'])
    expect(w.find('[data-testid="vendor-account-primary-a1"]').exists()).toBe(true)
  })

  it('says when there is no account yet', async () => {
    api.listForPayee.mockResolvedValue([])
    const w = mountIt()
    await flushPromises()
    expect(w.find('[data-testid="vendor-accounts-empty"]').exists()).toBe(true)
  })

  it('adds an account for the vendor', async () => {
    api.create.mockResolvedValue({})
    const w = mountIt()
    await flushPromises()
    await w.find('[data-testid="vendor-account-add"]').trigger('click')
    expect(w.find('[data-testid="vendor-account-save"]').attributes('disabled')).toBeDefined()
    await w.find('[data-testid="form-fill"]').trigger('click')
    await w.find('[data-testid="vendor-account-save"]').trigger('click')
    await flushPromises()
    expect(api.create).toHaveBeenCalledWith(expect.objectContaining({
      payeeType: 'vendor', payeeId: 'v1', payeeName: 'Ets Koné Plomberie', displayLabel: 'Orange Money · 07 00',
    }))
    expect(api.listForPayee).toHaveBeenCalledTimes(2)
  })

  it('makes an account primary and removes one only once confirmed', async () => {
    api.update.mockResolvedValue({})
    const w = mountIt()
    await flushPromises()
    await w.find('[data-testid="vendor-account-primary-a1"]').trigger('click')
    await flushPromises()
    expect(api.update).toHaveBeenCalledWith('a1', { isPrimary: true })

    mockConfirm.mockResolvedValue(false)
    await w.find('[data-testid="vendor-account-remove-a1"]').trigger('click')
    await flushPromises()
    expect(api.softDelete).not.toHaveBeenCalled()
    mockConfirm.mockResolvedValue(true)
    await w.find('[data-testid="vendor-account-remove-a1"]').trigger('click')
    await flushPromises()
    expect(api.softDelete).toHaveBeenCalledWith('a1')
  })

  it('shows numbers masked, in full on demand, warns of a recent change and shows the history', async () => {
    api.listForPayee.mockResolvedValue([
      { id: 'a1', destinationKind: 'bank_transfer', displayLabel: 'SGBCI 4417', isPrimary: true,
        details: { account_number: '••••4417' }, numberChangedAt: new Date(Date.now() - 5 * 86400000).toISOString() },
    ])
    api.getDetails.mockResolvedValue({ account_number: '003300014417' })
    api.history.mockResolvedValue([])
    const w = mountIt()
    await flushPromises()

    expect(w.get('[data-testid="vendor-account-number-a1"]').text()).toBe('••••4417')
    expect(w.find('[data-testid="account-number-changed"]').exists()).toBe(true)

    await w.get('[data-testid="vendor-account-reveal-a1"]').trigger('click')
    await flushPromises()
    expect(api.getDetails).toHaveBeenCalledWith('a1')
    expect(w.get('[data-testid="vendor-account-number-a1"]').text()).toBe('003300014417')
    await w.get('[data-testid="vendor-account-reveal-a1"]').trigger('click')
    expect(w.get('[data-testid="vendor-account-number-a1"]').text()).toBe('••••4417')

    await w.get('[data-testid="vendor-account-history-a1"]').trigger('click')
    await flushPromises()
    expect(api.history).toHaveBeenCalledWith('a1')
    expect(w.find('[data-testid="account-history"]').exists()).toBe(true)
  })
})
