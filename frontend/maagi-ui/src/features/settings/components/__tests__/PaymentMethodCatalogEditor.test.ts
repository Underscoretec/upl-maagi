import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// ---------------------------------------------------------------------------
// Mocks — declared with vi.hoisted so they're available inside the
// vi.mock factories below (hoisted above the imports by Vitest).
// ---------------------------------------------------------------------------

const { mockGet, mockReplace, mockGatewayList } = vi.hoisted(() => ({
  mockGet: vi.fn(),
  mockReplace: vi.fn(),
  mockGatewayList: vi.fn(),
}))

vi.mock('@/services/paymentMethodCatalogApi', () => ({
  paymentMethodCatalogApi: { get: mockGet, replace: mockReplace },
}))

// Every configuration write asks for a justification first; auto-confirm it here.
vi.mock('@/composables/useChangeReason', () => ({
  requestChangeReason: vi.fn().mockResolvedValue('Test justification'),
}))

// Connection status is best-effort; the editor calls paymentGatewayApi.list()
// after loading the catalog and tolerates a rejection. Default to an empty list.
vi.mock('@/services/paymentGatewayApi', () => ({
  paymentGatewayApi: { list: mockGatewayList },
}))

// A minimal stand-in for the real MAAGIApiError — only what the component
// relies on (message + code, and `instanceof` identity against this same
// mocked export).
vi.mock('@/services/apiClient', () => {
  class MAAGIApiError extends Error {
    code?: string
    constructor(opts: { message: string; code?: string }) {
      super(opts.message)
      this.code = opts.code
    }
  }
  return { MAAGIApiError }
})

// Small fixture of "real" translations so the error-code → message mapping
// logic (which compares the resolved string against the key to detect a
// miss) is meaningfully exercised, mirroring how vue-i18n itself falls back
// to returning the key verbatim for an unknown key. The settlement labels are
// included so the read-only Settlement column renders human text in assertions.
const TRANSLATIONS: Record<string, string> = {
  'paymentMethodCatalog.errors.TENANT_PAYMENT_METHOD_CATALOG_DUPLICATE_CODE': 'Duplicate payment method code.',
  'paymentMethodCatalog.errors.TENANT_PAYMENT_METHOD_CATALOG_EMPTY_CODE': 'A code is required.',
  'paymentMethodCatalog.save.error': 'Could not save. Please try again.',
  'paymentMethodCatalog.settlement.immediate': 'Immediate',
  'paymentMethodCatalog.settlement.pending': 'Pending clearance',
}

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => TRANSLATIONS[key] ?? key,
    locale: { value: 'en' },
  }),
}))

import PaymentMethodCatalogEditor from '../PaymentMethodCatalogEditor.vue'
import type { PaymentMethodCatalogEntry } from '@/services/paymentMethodCatalogApi'

/** Builds a MAAGIApiError (via the mocked apiClient module) with a given code, for rejection fixtures below. */
async function codedApiError(code: string, message: string) {
  const { MAAGIApiError } = await import('@/services/apiClient')
  return new MAAGIApiError({ message, code })
}

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

function catalog(): PaymentMethodCatalogEntry[] {
  return [
    { code: 'bank_transfer', label_en: 'Bank Transfer', label_fr: 'Virement', sort_order: 30, settles_async: true, requires_fields: [], enabled: true, source: 'default' },
    { code: 'cash', label_en: 'Cash', label_fr: 'Espèces', sort_order: 10, settles_async: false, requires_fields: [], enabled: true, source: 'default' },
    { code: 'wave', label_en: 'Wave', label_fr: 'Wave', sort_order: 20, settles_async: false, requires_fields: [], enabled: true, source: 'default' },
    { code: 'moov_money', label_en: 'Moov Money', label_fr: 'Moov Money', sort_order: 40, settles_async: false, requires_fields: [], enabled: false, source: 'override' },
  ]
}

async function mountEditor() {
  const wrapper = mount(PaymentMethodCatalogEditor)
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  vi.clearAllMocks()
  mockGet.mockResolvedValue(catalog())
  mockReplace.mockResolvedValue([])
  mockGatewayList.mockResolvedValue([])
})

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe('PaymentMethodCatalogEditor', () => {
  it('loads and renders rows sorted by sort_order', async () => {
    const wrapper = await mountEditor()
    expect(mockGet).toHaveBeenCalledTimes(1)

    const rows = wrapper.findAll('[data-testid^="pmc-row-"]')
    const codes = rows.map((r) => r.attributes('data-testid'))
    expect(codes).toEqual(['pmc-row-cash', 'pmc-row-wave', 'pmc-row-bank_transfer', 'pmc-row-moov_money'])
  })

  it('shows a read-only Settlement indicator derived from settles_async', async () => {
    const wrapper = await mountEditor()
    // Async-settling method (bank transfer) → pending clearance.
    expect(wrapper.find('[data-testid="pmc-settlement-bank_transfer"]').text()).toContain('Pending clearance')
    // Synchronous method (cash) → immediate.
    expect(wrapper.find('[data-testid="pmc-settlement-cash"]').text()).toContain('Immediate')
    // The indicator is display-only — not a control.
    expect(wrapper.find('[data-testid="pmc-settlement-bank_transfer"] button').exists()).toBe(false)
  })

  it('shows the soft-unavailable state on a TENANT_PAYMENT_METHOD_CATALOG_UNAVAILABLE error', async () => {
    mockGet.mockRejectedValue(await codedApiError('TENANT_PAYMENT_METHOD_CATALOG_UNAVAILABLE', 'unavailable'))

    const wrapper = await mountEditor()
    expect(wrapper.find('[data-testid="pmc-unavailable"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="pmc-save"]').exists()).toBe(false)
  })

  it('save payload omits pristine default rows and includes toggled/renamed defaults plus the pre-existing override', async () => {
    const wrapper = await mountEditor()

    // Toggle 'cash' off (pristine default → becomes a dirty override).
    await wrapper.find('[data-testid="pmc-toggle-cash"]').trigger('click')

    // Rename 'wave' via the ⋯ menu (single agency-language label) → dirty override.
    await wrapper.find('[data-testid="pmc-menu-wave"]').trigger('click')
    await wrapper.find('[data-testid="pmc-action-rename-wave"]').trigger('click')
    await wrapper.find('[data-testid="pmc-rename-wave"]').setValue('Wave Money')
    await wrapper.find('[data-testid="pmc-rename-save-wave"]').trigger('click')

    await wrapper.find('[data-testid="pmc-save"]').trigger('click')
    await flushPromises()

    expect(mockReplace).toHaveBeenCalledTimes(1)
    expect(mockReplace.mock.calls[0][1]).toBe('Test justification')
    const payload = mockReplace.mock.calls[0][0] as Array<{ code: string; enabled: boolean; label_en: string }>
    const byCode = Object.fromEntries(payload.map((p) => [p.code, p]))

    // bank_transfer was never touched — pristine default must NOT be in the payload.
    expect(byCode.bank_transfer).toBeUndefined()
    // cash toggled off → included, disabled.
    expect(byCode.cash).toBeDefined()
    expect(byCode.cash.enabled).toBe(false)
    // wave renamed → included with the new agency-language label.
    expect(byCode.wave).toBeDefined()
    expect(byCode.wave.label_en).toBe('Wave Money')
    // moov_money is a pre-existing override → always included (full-replace semantics).
    expect(byCode.moov_money).toBeDefined()
  })

  it('reset-to-inherited on an override row excludes it from the save payload', async () => {
    const wrapper = await mountEditor()

    // moov_money is a server override → the ⋯ menu offers Reset.
    await wrapper.find('[data-testid="pmc-menu-moov_money"]').trigger('click')
    await wrapper.find('[data-testid="pmc-action-reset-moov_money"]').trigger('click')

    await wrapper.find('[data-testid="pmc-save"]').trigger('click')
    await flushPromises()

    const payload = mockReplace.mock.calls[0][0] as Array<{ code: string }>
    expect(payload.some((p) => p.code === 'moov_money')).toBe(false)
  })

  it('adds a custom method and includes it in the payload; deleting it drops it', async () => {
    const wrapper = await mountEditor()

    // Add a custom method.
    await wrapper.find('[data-testid="pmc-add-button"]').trigger('click')
    await wrapper.find('[data-testid="pmc-add-name"]').setValue('Mobile Wallet')
    await wrapper.find('[data-testid="pmc-add-save"]').trigger('click')

    const addedRow = wrapper.find('[data-testid="pmc-row-mobile_wallet"]')
    expect(addedRow.exists()).toBe(true)

    // Delete it via the ⋯ menu (custom rows are deletable).
    await wrapper.find('[data-testid="pmc-menu-mobile_wallet"]').trigger('click')
    await wrapper.find('[data-testid="pmc-action-delete-mobile_wallet"]').trigger('click')

    await wrapper.find('[data-testid="pmc-save"]').trigger('click')
    await flushPromises()

    const payload = mockReplace.mock.calls[0][0] as Array<{ code: string }>
    expect(payload.some((p) => p.code === 'mobile_wallet')).toBe(false)
  })
})
