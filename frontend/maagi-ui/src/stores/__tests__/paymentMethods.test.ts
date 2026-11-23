import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

// ---------------------------------------------------------------------------
// Mock the API client before importing the store.
// Use vi.hoisted so variables referenced inside the vi.mock factory are available
// at the time the mock is applied (which happens before module imports due to
// Vitest's hoisting behaviour).
// ---------------------------------------------------------------------------

const { mockGet } = vi.hoisted(() => ({ mockGet: vi.fn() }))

vi.mock('@/services/apiClient', () => ({
  apiClient: { get: mockGet },
  handleApiResponse: (response: { data?: { success: boolean; data: unknown; message?: string } }) => {
    if (response?.data?.success) {
      return response.data.data
    }
    throw new Error(response?.data?.message ?? 'API request failed')
  },
}))

// Import after mocking
import { usePaymentMethodsStore } from '../paymentMethods'
import type { PaymentMethodDescriptor } from '@/types/payments'

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

const CATALOG_ITEMS: PaymentMethodDescriptor[] = [
  {
    code: 'cash',
    label_en: 'Cash',
    label_fr: 'Espèces',
    sort_order: 10,
    settles_async: false,
    requires_fields: [],
  },
  {
    code: 'bank_transfer',
    label_en: 'Bank Transfer',
    label_fr: 'Virement Bancaire',
    sort_order: 20,
    settles_async: true,
    requires_fields: [],
  },
  {
    code: 'bank_deposit',
    label_en: 'Bank Deposit',
    label_fr: 'Versement Bancaire',
    sort_order: 30,
    settles_async: true,
    requires_fields: [],
  },
  {
    code: 'moov_money',
    label_en: 'Moov Money',
    label_fr: 'Moov Money',
    sort_order: 60,
    settles_async: false,
    requires_fields: [],
  },
]

function makeSuccessResponse(items: PaymentMethodDescriptor[]) {
  return { data: { success: true, data: { items } } }
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe('paymentMethods store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
  })

  describe('initial state', () => {
    it('starts empty and unloaded', () => {
      const store = usePaymentMethodsStore()

      expect(store.methods).toEqual([])
      expect(store.loaded).toBe(false)
      expect(store.loading).toBe(false)
      expect(store.error).toBeNull()
    })
  })

  describe('load()', () => {
    it('fetches the catalog and hydrates state', async () => {
      mockGet.mockResolvedValue(makeSuccessResponse(CATALOG_ITEMS))

      const store = usePaymentMethodsStore()
      await store.load()

      expect(mockGet).toHaveBeenCalledWith('/payments/methods')
      expect(store.methods).toEqual(CATALOG_ITEMS)
      expect(store.loaded).toBe(true)
      expect(store.loading).toBe(false)
      expect(store.error).toBeNull()
    })

    it('is idempotent — second call does not re-fetch', async () => {
      mockGet.mockResolvedValue(makeSuccessResponse(CATALOG_ITEMS))

      const store = usePaymentMethodsStore()
      await store.load()
      await store.load()

      expect(mockGet).toHaveBeenCalledTimes(1)
    })

    it('handles API error by setting error and leaving loaded=false', async () => {
      mockGet.mockRejectedValue(new Error('Network Error'))

      const store = usePaymentMethodsStore()
      await store.load()

      expect(store.loaded).toBe(false)
      expect(store.loading).toBe(false)
      expect(store.error).toBe('Network Error')
      expect(store.methods).toEqual([])
    })

    it('sets loading to true during the fetch, then false after', async () => {
      let resolveGet!: (val: unknown) => void
      mockGet.mockReturnValue(new Promise((res) => { resolveGet = res }))

      const store = usePaymentMethodsStore()
      const promise = store.load()

      expect(store.loading).toBe(true)

      resolveGet(makeSuccessResponse(CATALOG_ITEMS))
      await promise

      expect(store.loading).toBe(false)
    })
  })

  describe('options getter', () => {
    it('options("en") returns code+label_en pairs sorted by sort_order', async () => {
      // Deliberately provide items out of sort_order to verify client-side sorting
      const scrambled = [CATALOG_ITEMS[2], CATALOG_ITEMS[0], CATALOG_ITEMS[1], CATALOG_ITEMS[3]]
      mockGet.mockResolvedValue(makeSuccessResponse(scrambled))

      const store = usePaymentMethodsStore()
      await store.load()

      const result = store.options('en')

      expect(result).toEqual([
        { value: 'cash', label: 'Cash' },
        { value: 'bank_transfer', label: 'Bank Transfer' },
        { value: 'bank_deposit', label: 'Bank Deposit' },
        { value: 'moov_money', label: 'Moov Money' },
      ])
    })

    it('options("fr") returns code+label_fr pairs', async () => {
      mockGet.mockResolvedValue(makeSuccessResponse(CATALOG_ITEMS))

      const store = usePaymentMethodsStore()
      await store.load()

      const result = store.options('fr')

      expect(result).toEqual([
        { value: 'cash', label: 'Espèces' },
        { value: 'bank_transfer', label: 'Virement Bancaire' },
        { value: 'bank_deposit', label: 'Versement Bancaire' },
        { value: 'moov_money', label: 'Moov Money' },
      ])
    })

    it('returns an empty array before load is called', () => {
      const store = usePaymentMethodsStore()

      expect(store.options('en')).toEqual([])
    })
  })
})
