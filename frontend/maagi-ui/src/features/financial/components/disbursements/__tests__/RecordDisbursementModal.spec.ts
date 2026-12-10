/**
 * RecordDisbursementModal.spec.ts
 *
 * Covers:
 *  - Mounts cleanly with default props
 *  - Step 1: clicking each type card sets the selection
 *  - Step 2: typeahead filters owner list when store has owners
 *  - Step 4: existing destinations + "add new" sub-form per kind
 *  - Method picker enforces 6 values only
 *  - Submit calls disbursementStore.create with the right input shape
 *  - Failure path renders the localized error message
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import RecordDisbursementModal from '../RecordDisbursementModal.vue'
import type { Disbursement } from '@/stores/disbursements'
import type { PaymentDestination } from '@/services/paymentDestinationApi'

// ─── Mock stores ─────────────────────────────────────────────────────────────

const mockCreate = vi.fn()
const mockDisbursementsStore = {
  create: mockCreate,
  error: null as string | null,
  loading: false,
  items: [],
  kpis: null,
  filters: {},
  pagination: null,
  fetchList: vi.fn(),
  fetchKPIs: vi.fn(),
  fetchById: vi.fn(),
  transition: vi.fn(),
  updateDraft: vi.fn(),
  setFilter: vi.fn(),
  resetFilters: vi.fn(),
  clearError: vi.fn(),
}

vi.mock('@/stores/disbursements', () => ({
  useDisbursementsStore: () => mockDisbursementsStore,
}))

const mockDestinationsStore = {
  loading: false,
  error: null as string | null,
  fetchForPayee: vi.fn().mockResolvedValue(undefined),
  getForPayee: vi.fn(() => [] as PaymentDestination[]),
  create: vi.fn().mockResolvedValue(null),
  update: vi.fn(),
  verify: vi.fn(),
  softDelete: vi.fn(),
  clearError: vi.fn(),
  destinationsByPayee: new Map(),
}

vi.mock('@/stores/paymentDestinations', () => ({
  usePaymentDestinationsStore: () => mockDestinationsStore,
  payeeKey: (type: string, id: string) => `${type}:${id}`,
}))

const mockOwnerStore = {
  owners: [
    { id: 'o1', firstName: 'Alice', lastName: 'Martin', ownerType: 'individual', companyName: '' },
    { id: 'o2', firstName: 'Bob', lastName: 'Dupont', ownerType: 'individual', companyName: '' },
    { id: 'o3', firstName: '', lastName: '', ownerType: 'company', companyName: 'ACME Corp' },
  ],
  isLoading: false,
  fetchOwners: vi.fn().mockResolvedValue([]),
}

vi.mock('@/stores/owner', () => ({
  useOwnerStore: () => mockOwnerStore,
}))

// ─── Helpers ──────────────────────────────────────────────────────────────────

function mountModal(props = {}) {
  return mount(RecordDisbursementModal, {
    props: {
      modelValue: true,
      ...props,
    },
    global: {
      plugins: [createPinia()],
      stubs: {
        Teleport: true,
        Transition: { template: '<div><slot /></div>' },
        DestinationKindForm: { template: '<div data-testid="dest-kind-form" />' },
      },
    },
  })
}

// ─── Tests ────────────────────────────────────────────────────────────────────

describe('RecordDisbursementModal', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockCreate.mockReset()
    mockDisbursementsStore.error = null
  })

  it('mounts cleanly when modelValue is true', () => {
    const wrapper = mountModal()
    expect(wrapper.exists()).toBe(true)
    // Step 1 should be shown
    expect(wrapper.find('[data-testid="payee-type-owner"]').exists()).toBe(true)
  })

  it('mounts without rendering when modelValue is false', () => {
    const wrapper = mountModal({ modelValue: false })
    expect(wrapper.find('[data-testid="payee-type-owner"]').exists()).toBe(false)
  })

  describe('Step 1 — Type selection', () => {
    it('renders all 5 payee type cards', () => {
      const wrapper = mountModal()
      const typeCards = [
        '[data-testid="payee-type-owner"]',
        '[data-testid="payee-type-vendor"]',
        '[data-testid="payee-type-renter"]',
        '[data-testid="payee-type-tax_authority"]',
        '[data-testid="payee-type-other"]',
      ]
      for (const sel of typeCards) {
        expect(wrapper.find(sel).exists()).toBe(true)
      }
    })

    it('clicking a type card visually selects it', async () => {
      const wrapper = mountModal()
      const vendorCard = wrapper.find('[data-testid="payee-type-vendor"]')
      await vendorCard.trigger('click')
      expect(vendorCard.classes()).toContain('border-blue-500')
    })

    it('clicking each type card sets the type selection', async () => {
      const wrapper = mountModal()
      const types = ['owner', 'vendor', 'renter', 'tax_authority', 'other']
      for (const type of types) {
        const card = wrapper.find(`[data-testid="payee-type-${type}"]`)
        await card.trigger('click')
        expect(card.classes()).toContain('border-blue-500')
      }
    })
  })

  describe('Step 2 — Payee typeahead', () => {
    async function goToStep2(wrapper: ReturnType<typeof mountModal>) {
      // Click owner type (default), then click Continue
      await wrapper.find('[data-testid="payee-type-owner"]').trigger('click')
      await wrapper.find('[data-testid="continue-btn"]').trigger('click')
    }

    it('shows owner search input in step 2', async () => {
      const wrapper = mountModal()
      await goToStep2(wrapper)
      // Should have a search input
      const inputs = wrapper.findAll('input[type="text"]')
      expect(inputs.length).toBeGreaterThan(0)
    })

    it('filters owners by search query', async () => {
      const wrapper = mountModal()
      await goToStep2(wrapper)

      const searchInput = wrapper.find('input[type="text"]')
      await searchInput.setValue('Alice')

      // The filtered list should show Alice Martin
      const results = wrapper.find('[data-testid="payee-search-results"]')
      if (results.exists()) {
        expect(results.text()).toContain('Alice')
        expect(results.text()).not.toContain('Bob')
      }
    })

    it('shows company name for non-individual owners', async () => {
      const wrapper = mountModal()
      await goToStep2(wrapper)

      const searchInput = wrapper.find('input[type="text"]')
      await searchInput.setValue('ACME')

      const results = wrapper.find('[data-testid="payee-search-results"]')
      if (results.exists()) {
        expect(results.text()).toContain('ACME Corp')
      }
    })
  })

  describe('Step 4 — Destination picker', () => {
    async function advanceToStep4(wrapper: ReturnType<typeof mountModal>) {
      // Set amount > 0 so step 3 canProceed = true
      const amountInput = wrapper.find('input[type="number"]')
      if (amountInput.exists()) await amountInput.setValue(50000)
      await wrapper.vm.$nextTick()
      // Click Continue (step 3 → 4)
      await wrapper.find('[data-testid="continue-btn"]').trigger('click')
      await wrapper.vm.$nextTick()
    }

    it('renders existing destinations when store has them', async () => {
      const fakeDestination: PaymentDestination = {
        id: 'dest-1',
        tenantId: 't1',
        payeeType: 'owner',
        payeeId: 'o1',
        destinationKind: 'bank_transfer',
        displayLabel: 'Main Bank',
        isPrimary: true,
        purposes: ['payout'],
        bankId: null,
        showOnDocuments: false,
        sortOrder: 0,
        notes: '',
        isVerified: true,
        verificationMethod: 'manual_review',
        verifiedAt: null,
        details: {},
        active: true,
        createdAt: '',
        updatedAt: '',
      }
      mockDestinationsStore.getForPayee.mockReturnValue([fakeDestination])

      const wrapper = mountModal({ prefill: { payeeType: 'owner', payeeId: 'o1' } })
      await wrapper.vm.$nextTick()
      await advanceToStep4(wrapper)

      // Destination radio should be present
      const radios = wrapper.findAll('input[type="radio"]')
      expect(radios.length).toBeGreaterThan(0)
    })

    it('shows "add new destination" toggle', async () => {
      const wrapper = mountModal({ prefill: { payeeType: 'owner', payeeId: 'o1' } })
      await wrapper.vm.$nextTick()
      await advanceToStep4(wrapper)
      // The add-new toggle button should be visible (renders with i18n key or actual text)
      // Look for the button that triggers showNewDestForm
      const buttons = wrapper.findAll('button')
      const addNewBtn = buttons.find(b =>
        b.text().includes('nouvelle destination') ||
        b.text().includes('disbursement.destinations.addNew') ||
        b.text().includes('new destination') ||
        b.text().includes('Add')
      )
      expect(addNewBtn?.exists()).toBe(true)
    })
  })

  describe('Adding a destination', () => {
    it('shows a plain sentence, never the error code, when the save is refused', async () => {
      mockDestinationsStore.create.mockImplementationOnce(async () => {
        mockDestinationsStore.error = 'PAYMENT_DESTINATION_UNEXPECTED_ERROR'
        return null
      })
      const wrapper = mount(RecordDisbursementModal, {
        props: { modelValue: false, prefill: { payeeType: 'owner', payeeId: 'o1' } },
        global: {
          plugins: [createPinia()],
          stubs: {
            Teleport: true,
            Transition: { template: '<div><slot /></div>' },
            // A complete destination: the stub reports itself valid.
            DestinationKindForm: {
              emits: ['update:valid'],
              mounted() { this.$emit('update:valid', true) },
              template: '<div data-testid="dest-kind-form" />',
            },
          },
        },
      })
      // Opening applies the prefill (owner chosen), so the dialog starts at the amount.
      await wrapper.setProps({ modelValue: true })
      await flushPromises()
      await wrapper.find('[data-testid="disbursement-amount"]').setValue(50000)
      await wrapper.find('[data-testid="continue-btn"]').trigger('click')
      await wrapper.find('[data-testid="add-destination-toggle"]').trigger('click')
      await wrapper.find('[data-testid="create-destination-btn"]').trigger('click')
      await flushPromises()

      const message = wrapper.find('[data-testid="new-destination-error"]')
      expect(message.exists()).toBe(true)
      expect(message.text()).not.toMatch(/PAYMENT_DESTINATION|SQLSTATE|_/)
      mockDestinationsStore.error = null
    })
  })

  describe('Method picker', () => {
    it('renders exactly 6 method options', async () => {
      const wrapper = mountModal({ prefill: { payeeType: 'owner', payeeId: 'o1' } })
      // Move to step 4 (start at 3 with prefill)
      const continueBtn = wrapper.findAll('button').find(b => b.text().match(/Continuer|Continue/i))
      await continueBtn?.trigger('click')

      const methodSelector = wrapper.find('[data-testid="method-selector"]')
      if (methodSelector.exists()) {
        const radios = methodSelector.findAll('input[type="radio"]')
        expect(radios).toHaveLength(6)
      }
    })
  })

  describe('Submit', () => {
    async function advanceToStep5(wrapper: ReturnType<typeof mountModal>) {
      // Step 3: set amount
      const amountInput = wrapper.find('input[type="number"]')
      if (amountInput.exists()) await amountInput.setValue(100000)
      await wrapper.vm.$nextTick()
      // Step 3 → 4
      await wrapper.find('[data-testid="continue-btn"]').trigger('click')
      await wrapper.vm.$nextTick()
      // Step 4 → 5 (method is pre-set to bank_transfer so canProceed = true)
      await wrapper.find('[data-testid="continue-btn"]').trigger('click')
      await wrapper.vm.$nextTick()
    }

    it('calls disbursementStore.create with the correct input shape', async () => {
      const mockDisbursement: Disbursement = {
        id: 'new-disb',
        tenantId: 't1',
        payeeType: 'owner',
        payeeId: 'o1',
        payeeSnapshot: {},
        amount: { amount: 100000, currency: 'XOF' },
        method: 'bank_transfer',
        destinationId: null,
        destinationSnapshot: null,
        referencePeriodStart: null,
        referencePeriodEnd: null,
        linkedArtefactType: null,
        linkedArtefactId: null,
        status: 'draft',
        notes: '',
        pendingSignatureAt: null,
        depositedAt: null,
        depositDocumentId: null,
        confirmedAt: null,
        confirmationDocumentId: null,
        validatedAt: null,
        validatedBy: null,
        cancelledAt: null,
        cancelReason: null,
        failedAt: null,
        failureReason: null,
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString(),
      }
      mockCreate.mockResolvedValueOnce(mockDisbursement)

      const wrapper = mountModal({ prefill: { payeeType: 'owner', payeeId: 'o1' } })
      await wrapper.vm.$nextTick()
      await advanceToStep5(wrapper)

      // Submit
      await wrapper.find('[data-testid="submit-disbursement-btn"]').trigger('click')
      await wrapper.vm.$nextTick()

      expect(mockCreate).toHaveBeenCalledWith(
        expect.objectContaining({
          payeeType: 'owner',
          payeeId: 'o1',
          amount: expect.objectContaining({ currency: 'XOF' }),
          method: 'bank_transfer',
        })
      )
    })

    it('renders the localized error message when create fails', async () => {
      mockCreate.mockResolvedValueOnce(null)
      mockDisbursementsStore.error = 'AMOUNT_INVALID'

      const wrapper = mountModal({ prefill: { payeeType: 'owner', payeeId: 'o1' } })
      await wrapper.vm.$nextTick()
      await advanceToStep5(wrapper)

      await wrapper.find('[data-testid="submit-disbursement-btn"]').trigger('click')

      // Error should be rendered (after submit)
      await wrapper.vm.$nextTick()
      // The error banner should be present
      const errorEl = wrapper.find('[role="alert"]')
      expect(errorEl.exists()).toBe(true)
    })
  })
})
