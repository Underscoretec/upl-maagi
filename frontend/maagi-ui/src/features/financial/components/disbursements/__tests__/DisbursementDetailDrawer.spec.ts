import { describe, it, expect, vi, beforeEach } from 'vitest'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enPaymentCenter from '@/locales/enhanced/en/paymentCenter.json'
import enDisbursement from '@/locales/enhanced/en/disbursement.json'
import type { Disbursement } from '@/services/disbursementApi'

const destinations = vi.hoisted(() => ({ getById: vi.fn(), history: vi.fn() }))
vi.mock('@/services/paymentDestinationApi', () => ({ paymentDestinationApi: destinations }))

let current: Disbursement | null = null
let storeError: string | null = null
vi.mock('@/stores/disbursements', () => ({
  useDisbursementsStore: () => ({
    get currentDisbursement() { return current },
    get error() { return storeError },
    loading: false,
    fetchById: vi.fn(),
  }),
}))

function disbursement(over: Partial<Disbursement> = {}): Disbursement {
  return {
    id: 'd1', tenantId: 't', payeeType: 'owner', payeeId: 'owner-1', payeeSnapshot: { name: 'Akpes Niagne' },
    amount: { amount: 90000, currency: 'XOF' }, method: 'mobile_money', destinationId: null, destinationSnapshot: null,
    referencePeriodStart: null, referencePeriodEnd: null, linkedArtefactType: 'import_job', linkedArtefactId: 'job-123456789',
    status: 'confirmed', notes: '', pendingSignatureAt: null, depositedAt: '2026-09-03T10:00:00Z', depositDocumentId: null,
    confirmedAt: '2026-09-05T10:00:00Z', confirmationDocumentId: null, validatedAt: '2026-09-06T10:00:00Z', validatedBy: null,
    cancelledAt: null, cancelReason: null, failedAt: null, failureReason: null, createdAt: '2026-09-01T10:00:00Z', updatedAt: '',
    funding: { source: 'owner_funds', advance: 50000, advanceStatus: 'disbursed', batchId: 'b1', batchReference: 'B20260903-01' },
    depositReference: 'MM-0903-778', confirmationReference: 'ORANGE-445566',
    ledgerEntries: [
      { accountType: 'owner', entryType: 'payment', category: 'owner_period_payout', agencyBucket: '', amount: 90000, currency: 'XOF', occurredAt: '2026-09-03T10:00:00Z' },
      { accountType: 'agency', entryType: 'payment', category: 'owner_period_payout', agencyBucket: 'cash', amount: -90000, currency: 'XOF', occurredAt: '2026-09-03T10:00:00Z' },
      { accountType: 'agency', entryType: 'credit', category: 'other_thing', agencyBucket: 'commission', amount: 5000, currency: 'XOF', occurredAt: '2026-09-03T10:00:00Z' },
    ],
    ownerStatement: { id: 'st-9', statementNumber: 'REL-2026-09', periodStart: '2026-09-01T00:00:00Z', periodEnd: '2026-09-30T23:59:59Z', status: 'sent' },
    ...over,
  }
}

async function mountDrawer() {
  const { default: Drawer } = await import('../DisbursementDetailDrawer.vue')
  const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { paymentCenter: enPaymentCenter, disbursement: enDisbursement } } })
  const wrapper = mount(Drawer, {
    props: { modelValue: true, disbursementId: 'd1' },
    global: {
      plugins: [i18n],
      stubs: { Teleport: true, Transition: { template: '<div><slot /></div>' }, RouterLink: RouterLinkStub, DisbursementPaymentsSection: true, DisbursementTransitionMenu: true },
    },
  })
  await flushPromises()
  return wrapper
}

describe('DisbursementDetailDrawer (History detail)', () => {
  beforeEach(() => {
    current = disbursement()
    storeError = null
  })

  it('shows how the payment was funded, its proof, statement and ledger entries', async () => {
    const wrapper = await mountDrawer()
    const funding = wrapper.find('[data-testid="disbursement-detail-funding"]').text()
    expect(funding).toContain("Owner's funds")
    expect(funding).toMatch(/50.000.+advance · Advance paid/)
    expect(funding).toContain('Batch B20260903-01')

    const proof = wrapper.find('[data-testid="disbursement-detail-proof"]').text()
    expect(proof).toContain('MM-0903-778')
    expect(proof).toContain('ORANGE-445566')

    expect(wrapper.find('[data-testid="disbursement-detail-statement"]').text()).toContain('REL-2026-09')
    expect(wrapper.find('[data-testid="disbursement-detail-statement"] a').text()).toBe('REL-2026-09')

    const owner = wrapper.find('[data-testid="ledger-entry-0"]').text()
    expect(owner).toContain("Owner's account")
    expect(owner).toContain('Disbursement to the owner')
    const cash = wrapper.findAll('[data-testid="ledger-entry-1"] td')
    expect(cash[1].text()).toContain('Agency account · cash held')
    expect(cash[2].text()).toMatch(/90.000/) // a negative payment is money out
    expect(cash[3].text()).toBe('')
    const credit = wrapper.findAll('[data-testid="ledger-entry-2"] td')
    expect(credit[1].text()).toContain('Payment') // unknown category: a plain label
    expect(credit[2].text()).toBe('')
    expect(credit[3].text()).toMatch(/5.000/)
  })

  it('lists the tax instalments a payment to the tax authority pays', async () => {
    const alloc = (id: string, status: string) => ({
      id, disbursement_id: 'd1', dossier_id: 'f1', installment_id: `i-${id}`, owner_id: 'o1', owner_name: 'Adjo Christelle',
      owner_salutation: '', asset_label: 'Villa A', fiscal_year: 2026, instalment_number: 2, due_date: '2026-12-31T00:00:00Z',
      accounting_post: '', amount: 100000, from_reserve: 100000, advance: 0, currency: 'XOF', status, receipt_status: 'missing', created_at: '',
    })
    current = disbursement({
      payeeType: 'tax_authority', status: 'draft', taxAllocations: [alloc('a1', 'planned'), alloc('a2', 'released')] as never,
    })
    const wrapper = await mountDrawer()
    const section = wrapper.find('[data-testid="disbursement-tax-allocations"]')
    expect(section.exists()).toBe(true)
    expect(section.text()).toContain('Adjo Christelle')
    expect(section.text()).toContain('Villa A')
    expect(wrapper.find('[data-testid="tax-allocation-status-a1"]').text()).toBe('Planned')
    expect(wrapper.find('[data-testid="tax-allocation-status-a2"]').text()).toBe('Released')
    // A released part is not in the total: one planned part of 100 000.
    expect(wrapper.find('[data-testid="tax-allocations-total"]').text()).toMatch(/100.000/)
  })

  it('shows no tax section for other payees', async () => {
    const wrapper = await mountDrawer()
    expect(wrapper.find('[data-testid="disbursement-tax-allocations"]').exists()).toBe(false)
  })

  it('shows no internal ids', async () => {
    const wrapper = await mountDrawer()
    const text = wrapper.text()
    expect(text).not.toContain('import_job')
    expect(text).not.toContain('job-1234')
    expect(text).not.toMatch(/\bd1\b/)
  })

  it('leaves out sections it has nothing for', async () => {
    current = disbursement({ funding: null, depositReference: '', confirmationReference: '', ledgerEntries: [], ownerStatement: null })
    const wrapper = await mountDrawer()
    for (const id of ['funding', 'proof', 'statement', 'ledger']) {
      expect(wrapper.find(`[data-testid="disbursement-detail-${id}"]`).exists(), id).toBe(false)
    }
  })

  it('warns before sending when the account number changed recently, and only then', async () => {
    destinations.getById.mockResolvedValue({ id: 'acc-1', displayLabel: 'SGBCI', numberChangedAt: new Date(Date.now() - 86400000).toISOString() })
    current = disbursement({ status: 'pending_signature', destinationId: 'acc-1', destinationSnapshot: { label: 'SGBCI', number_tail: '••••1234' } })
    let wrapper = await mountDrawer()
    expect(destinations.getById).toHaveBeenCalledWith('acc-1')
    expect(wrapper.find('[data-testid="account-number-changed"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="disbursement-detail-destination"]').text()).toContain('••••1234')

    // Once sent, the snapshot is what counts: no lookup, no warning.
    destinations.getById.mockClear()
    current = disbursement({ status: 'confirmed', destinationId: 'acc-1' })
    wrapper = await mountDrawer()
    expect(destinations.getById).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="account-number-changed"]').exists()).toBe(false)
  })
})
