/**
 * New Disbursement: payee, then amount and account, then review. Every payee type says where the
 * money comes from: owners their Available (more with an agency advance, as a one-owner batch),
 * vendors approved bills (the amount is their total), anyone else an amount.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import RecordDisbursementModal from '../RecordDisbursementModal.vue'
import type { PaymentDestination } from '@/services/paymentDestinationApi'

const mockCreate = vi.fn()
const mockDisbursementsStore = { create: mockCreate, error: null as string | null }
vi.mock('@/stores/disbursements', () => ({ useDisbursementsStore: () => mockDisbursementsStore }))

const accountsByPayee = new Map<string, PaymentDestination[]>()
const mockDestinationsStore = {
  error: null as string | null,
  fetchForPayee: vi.fn().mockResolvedValue(undefined),
  getForPayee: vi.fn((type: string, id: string) => accountsByPayee.get(`${type}:${id}`) ?? []),
  create: vi.fn().mockResolvedValue(null),
}
vi.mock('@/stores/paymentDestinations', () => ({ usePaymentDestinationsStore: () => mockDestinationsStore }))

const mockFundsList = vi.fn()
const mockSheet = vi.fn()
vi.mock('@/services/ownerFundsApi', () => ({
  ownerFundsApi: { list: (...a: unknown[]) => mockFundsList(...a), sheet: (...a: unknown[]) => mockSheet(...a) },
}))
const mockBatchCreate = vi.fn()
const mockAgencyFunds = vi.fn()
vi.mock('@/services/disbursementBatchesApi', () => ({
  disbursementBatchesApi: {
    create: (...a: unknown[]) => mockBatchCreate(...a),
    agencyFunds: (...a: unknown[]) => mockAgencyFunds(...a),
  },
}))
const mockListExpenses = vi.fn()
vi.mock('@/features/expenses/services/expenseApi', () => ({
  expensesApiClient: { listExpenses: (...a: unknown[]) => mockListExpenses(...a) },
}))
const mockListVendors = vi.fn()
vi.mock('@/features/expenses/services/vendorApi', () => ({
  vendorsApiClient: { listVendors: (...a: unknown[]) => mockListVendors(...a) },
}))
vi.mock('@/services/renterService', () => ({
  renterService: { getRenters: vi.fn().mockResolvedValue({ renters: [{ id: 'r1', first_name: 'Mariam', last_name: 'Touré' }] }) },
}))

function owner(id: string, name: string, available: number, status = 'ready', balance = available) {
  return { ownerId: id, ownerName: name, ownerCode: '', currency: 'XOF', propertyCount: 1, available, balance, deferred: 0, inProgress: 0, notCleared: 0, status }
}
function bill(id: string, vendorId: string, amount: number, extra: Record<string, unknown> = {}) {
  return {
    id, vendor_id: vendorId, vendor_name: 'Ets Koné Plomberie', reference: id.toUpperCase(), description: 'Leak repair',
    bearer_type: 'owner', total_amount: { amount, amount_major: amount, currency: 'XOF' }, ...extra,
  }
}
function account(id: string, kind: string, primary = false): PaymentDestination {
  return { id, destinationKind: kind, displayLabel: `Account ${id}`, isPrimary: primary, isVerified: true } as unknown as PaymentDestination
}

function mountModal(props: Record<string, unknown> = {}) {
  return mount(RecordDisbursementModal, {
    props: { modelValue: true, ...props },
    global: {
      plugins: [createPinia()],
      stubs: { Teleport: true, RouterLink: { template: '<a><slot /></a>' }, DestinationKindForm: { template: '<div />' } },
    },
  })
}

const find = (w: VueWrapper, id: string) => w.find(`[data-testid="${id}"]`)
const enabled = (w: VueWrapper, id: string) => find(w, id).exists() && find(w, id).attributes('disabled') === undefined
async function click(w: VueWrapper, id: string) {
  await find(w, id).trigger('click')
  await flushPromises()
}

describe('RecordDisbursementModal', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockCreate.mockReset().mockResolvedValue({ id: 'd1' })
    mockDisbursementsStore.error = null
    accountsByPayee.clear()
    mockFundsList.mockReset().mockResolvedValue({ owners: [owner('o1', 'Christelle Adjo', 120000), owner('o3', 'Akpes Nia', 0, 'owes_agency', -230000)] })
    mockSheet.mockReset().mockRejectedValue(new Error('unreachable'))
    mockBatchCreate.mockReset()
    mockAgencyFunds.mockReset().mockResolvedValue({ available: 500000 })
    mockListExpenses.mockReset().mockResolvedValue({ expenses: [
      bill('bil-1', 'v1', 85000),
      bill('bil-2', 'v1', 240000),
      bill('bil-3', 'v2', 96000, { vendor_name: 'Bamba Électricité' }),
      bill('bil-4', 'v1', 50000, { payment_in_progress: { disbursement_id: 'dx', disbursement_status: 'draft' } }),
    ], has_more: false })
    mockListVendors.mockReset().mockResolvedValue({ vendors: [
      { id: 'v1', display_name: 'Ets Koné Plomberie' },
      { id: 'v2', display_name: 'Bamba Électricité' },
      { id: 'v3', display_name: 'Akwaba Peinture' },
    ], has_more: false })
  })

  it('opens on the payee step with owners and what each has available', async () => {
    const w = mountModal()
    await flushPromises()
    expect(find(w, 'payee-type-owner').attributes('aria-pressed')).toBe('true')
    expect(find(w, 'payee-option-o1').text()).toContain('Christelle Adjo')
    // An owner who owes the agency is listed but can't be chosen.
    await click(w, 'payee-option-o3')
    expect(enabled(w, 'disbursement-continue')).toBe(false)
    await click(w, 'payee-option-o1')
    expect(enabled(w, 'disbursement-continue')).toBe(true)
  })

  it('pays an owner what they have available into their primary account', async () => {
    accountsByPayee.set('owner:o1', [account('a1', 'bank_transfer'), account('a2', 'mobile_money', true)])
    const w = mountModal()
    await flushPromises()
    await click(w, 'payee-option-o1')
    await click(w, 'disbursement-continue')
    expect(find(w, 'disbursement-owner-funds').exists()).toBe(true)
    expect((find(w, 'disbursement-amount').element as HTMLInputElement).value).toBe('120000')
    expect(find(w, 'destination-option-a2').attributes('aria-checked')).toBe('true')
    await click(w, 'disbursement-continue')
    expect(find(w, 'review-destination').text()).toBe('Account a2')
    await click(w, 'disbursement-submit')
    expect(mockCreate).toHaveBeenCalledWith(expect.objectContaining({
      payeeType: 'owner', payeeId: 'o1', amount: { amount: 120000, currency: 'XOF' }, method: 'mobile_money', destinationId: 'a2',
    }))
    expect(w.emitted('created')).toBeTruthy()
  })

  it('warns, without blocking, when the chosen account number changed recently', async () => {
    const recent = new Date(Date.now() - 2 * 86400000).toISOString()
    accountsByPayee.set('owner:o1', [
      { ...account('a1', 'bank_transfer', true), details: { account_number: '••••1234' }, numberChangedAt: recent } as PaymentDestination,
      { ...account('a2', 'mobile_money'), numberChangedAt: null } as PaymentDestination,
    ])
    const w = mountModal()
    await flushPromises()
    await click(w, 'payee-option-o1')
    await click(w, 'disbursement-continue')
    expect(find(w, 'destination-option-a1').text()).toContain('••••1234')
    expect(w.findAll('[data-testid="account-number-changed"]')).toHaveLength(1)
    await click(w, 'disbursement-continue')
    expect(find(w, 'review-destination').find('[data-testid="account-number-changed"]').exists()).toBe(true)
    await click(w, 'disbursement-submit')
    expect(mockCreate).toHaveBeenCalledWith(expect.objectContaining({ destinationId: 'a1' }))
  })

  it('with more than available and an advance, prepares a one-owner batch', async () => {
    mockBatchCreate.mockResolvedValue({ id: 'b9' })
    const w = mountModal({ prefill: { payeeType: 'owner', payeeId: 'o1' } })
    await flushPromises()
    await find(w, 'disbursement-amount').setValue(170000)
    await flushPromises()
    expect(find(w, 'disbursement-shortfall').exists()).toBe(true)
    expect(enabled(w, 'disbursement-continue')).toBe(false)
    await find(w, 'shortfall-advance').setValue(true)
    await click(w, 'disbursement-continue')
    await click(w, 'disbursement-submit')
    expect(mockCreate).not.toHaveBeenCalled()
    expect(mockBatchCreate).toHaveBeenCalledWith([{ ownerId: 'o1', amount: 170000, advance: 50000, method: 'cash' }], 'XOF', '')
    expect(w.emitted('batchCreated')?.[0]?.[0]).toMatchObject({ id: 'b9' })
  })

  it('lists every vendor: those with nothing approved to pay come last, with a way to record a bill', async () => {
    const w = mountModal()
    await flushPromises()
    await click(w, 'payee-type-vendor')
    const ids = w.findAll('[data-testid^="payee-option-"]').map(o => o.attributes('data-testid'))
    expect(ids).toEqual(['payee-option-v1', 'payee-option-v2', 'payee-option-v3'])
    expect(find(w, 'payee-option-v3').attributes('aria-disabled')).toBe('true')
    expect(find(w, 'payee-action-v3').exists()).toBe(true)
    expect(find(w, 'payee-action-v1').exists()).toBe(false)
    await click(w, 'payee-option-v3')
    expect(find(w, 'disbursement-continue').attributes('disabled')).toBeDefined()
  })

  it('reads every page of approved bills', async () => {
    mockListExpenses.mockReset()
      .mockResolvedValueOnce({ expenses: [bill('bil-1', 'v1', 85000)], has_more: true })
      .mockResolvedValueOnce({ expenses: [bill('bil-9', 'v3', 10000)], has_more: false })
    const w = mountModal()
    await flushPromises()
    await click(w, 'payee-type-vendor')
    expect(mockListExpenses).toHaveBeenCalledWith({ status: 'approved' }, 2, 100)
    expect(find(w, 'payee-option-v3').attributes('aria-disabled')).toBeUndefined()
  })

  it('says so when the agency has no vendor yet', async () => {
    mockListExpenses.mockReset().mockResolvedValue({ expenses: [], has_more: false })
    mockListVendors.mockReset().mockResolvedValue({ vendors: [], has_more: false })
    const w = mountModal()
    await flushPromises()
    await click(w, 'payee-type-vendor')
    expect(find(w, 'payee-empty').exists()).toBe(true)
    expect(find(w, 'payee-empty-add-vendor').exists()).toBe(true)
  })

  it('lists vendors with bills to pay, and pays the bills chosen', async () => {
    const w = mountModal()
    await flushPromises()
    await click(w, 'payee-type-vendor')
    // A bill already being paid is left out of the vendor's total.
    expect(find(w, 'payee-option-v1').text()).toContain('325')
    await click(w, 'payee-option-v1')
    await click(w, 'disbursement-continue')
    expect(find(w, 'bill-option-bil-4').exists()).toBe(false)
    expect(find(w, 'disbursement-bills-total').exists()).toBe(true)
    // No account yet: said so, and paid by hand meanwhile.
    expect(find(w, 'vendor-no-account').exists()).toBe(true)
    await find(w, 'bill-option-bil-2').trigger('change')
    await click(w, 'disbursement-continue')
    expect(find(w, 'review-amount').text()).toContain('85')
    await click(w, 'disbursement-submit')
    expect(mockCreate).toHaveBeenCalledWith(expect.objectContaining({
      payeeType: 'vendor', payeeId: 'v1', amount: { amount: 85000, currency: 'XOF' }, billIds: ['bil-1'], method: 'cash', destinationId: null,
    }))
  })

  it('opens on a bill from Payables', async () => {
    accountsByPayee.set('vendor:v1', [account('va', 'mobile_money', true)])
    const w = mountModal({ prefill: { payeeType: 'vendor', payeeId: 'v1', billIds: ['bil-2'] } })
    await flushPromises()
    expect(find(w, 'bill-option-bil-2').element).toHaveProperty('checked', true)
    expect(find(w, 'bill-option-bil-1').element).toHaveProperty('checked', false)
    expect(find(w, 'destination-option-va').attributes('aria-checked')).toBe('true')
  })

  it('pays the tax authority an amount, with one id for the payee', async () => {
    const w = mountModal()
    await flushPromises()
    await click(w, 'payee-type-tax_authority')
    expect(enabled(w, 'disbursement-continue')).toBe(true)
    await click(w, 'disbursement-continue')
    expect(find(w, 'disbursement-funding-note').exists()).toBe(true)
    await find(w, 'disbursement-amount').setValue(312000)
    await click(w, 'method-check')
    await click(w, 'disbursement-continue')
    await click(w, 'disbursement-submit')
    const input = mockCreate.mock.calls[0][0]
    expect(input).toMatchObject({ payeeType: 'tax_authority', amount: { amount: 312000, currency: 'XOF' }, method: 'check' })
    expect(input.payeeId).toMatch(/^[0-9a-f-]{36}$/)
  })

  it('needs a reason to pay anyone else', async () => {
    const w = mountModal()
    await flushPromises()
    await click(w, 'payee-type-other')
    await find(w, 'payee-free-name').setValue('Cabinet Yao')
    await click(w, 'disbursement-continue')
    await find(w, 'disbursement-amount').setValue(185000)
    expect(enabled(w, 'disbursement-continue')).toBe(false)
    await find(w, 'disbursement-reason').setValue('Bailiff fees')
    expect(enabled(w, 'disbursement-continue')).toBe(true)
  })

  it('shows a refused payment as a sentence', async () => {
    mockCreate.mockResolvedValue(null)
    mockDisbursementsStore.error = 'BILL_PAYMENT_IN_PROGRESS'
    const w = mountModal({ prefill: { payeeType: 'vendor', payeeId: 'v1' } })
    await flushPromises()
    await click(w, 'disbursement-continue')
    await click(w, 'disbursement-submit')
    // A sentence (here the test locale's fallback), never the code.
    expect(find(w, 'disbursement-error').exists()).toBe(true)
    expect(find(w, 'disbursement-error').text()).not.toContain('BILL_PAYMENT_IN_PROGRESS')
    expect(w.emitted('created')).toBeFalsy()
  })
})
