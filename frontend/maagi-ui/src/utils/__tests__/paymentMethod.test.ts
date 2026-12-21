import { describe, it, expect, vi, beforeEach } from 'vitest'

// ---------------------------------------------------------------------------
// Mock dependencies before any imports
// ---------------------------------------------------------------------------

// We need the store mock to be configurable per test, so use vi.hoisted
const { mockStoreLoaded, mockStoreMethods } = vi.hoisted(() => ({
  mockStoreLoaded: { value: false },
  mockStoreMethods: { value: [] as Array<{ code: string; label_en: string; label_fr: string; sort_order: number; requires_fields: unknown[] }> },
}))

vi.mock('@/stores/paymentMethods', () => ({
  usePaymentMethodsStore: () => ({
    get loaded() { return mockStoreLoaded.value },
    get methods() { return mockStoreMethods.value },
  }),
}))

// Mock useI18n so we can control the locale
let mockLocaleValue = 'en'

// formatPaymentMethod reads the locale from the live i18n instance
vi.mock('@/plugins/i18n', () => ({
  i18n: {
    global: {
      locale: { get value() { return mockLocaleValue } },
    },
  },
}))

// Import after mocking
import { formatPaymentMethod } from '../paymentMethod'
import type { ComposerTranslation } from 'vue-i18n'

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

/**
 * A minimal ComposerTranslation stub: returns the fallback when provided,
 * otherwise returns the i18n-key-derived human label via the i18n fallback map.
 */
const makeT = (locale: 'en' | 'fr'): ComposerTranslation => {
  // This mirrors what the real t() does with the keys used in formatPaymentMethod.
  const enMap: Record<string, string> = {
    'renter.payment.methods.bankTransfer': 'Bank Transfer',
    'renter.payment.methods.bankDeposit': 'Bank Deposit',
    'renter.payment.methods.orangeMoney': 'Orange Money',
    'renter.payment.methods.wave': 'Wave',
    'renter.payment.methods.mtnMomo': 'MTN MoMo',
    'renter.payment.methods.moovMoney': 'Moov Money',
    'renter.payment.methods.cash': 'Cash',
    'renter.payment.methods.check': 'Check',
    'renter.payment.methods.card': 'Card',
    'renter.payment.methods.crypto': 'Crypto',
    'renter.payment.methods.other': 'Other',
  }
  const frMap: Record<string, string> = {
    'renter.payment.methods.bankTransfer': 'Virement Bancaire',
    'renter.payment.methods.bankDeposit': 'Versement Bancaire',
    'renter.payment.methods.orangeMoney': 'Orange Money',
    'renter.payment.methods.wave': 'Wave',
    'renter.payment.methods.mtnMomo': 'MTN MoMo',
    'renter.payment.methods.moovMoney': 'Moov Money',
    'renter.payment.methods.cash': 'Espèces',
    'renter.payment.methods.check': 'Chèque',
    'renter.payment.methods.card': 'Carte',
    'renter.payment.methods.crypto': 'Crypto',
    'renter.payment.methods.other': 'Autre',
  }
  const map = locale === 'fr' ? frMap : enMap
  return ((key: string, fallback?: string) => map[key] ?? fallback ?? key) as unknown as ComposerTranslation
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

describe('formatPaymentMethod', () => {
  beforeEach(() => {
    // Reset store mock state
    mockStoreLoaded.value = false
    mockStoreMethods.value = []
    // Reset locale to EN
    mockLocaleValue = 'en'
  })

  it('returns "-" for undefined input', () => {
    const t = makeT('en')
    expect(formatPaymentMethod(undefined, t)).toBe('-')
  })

  describe('catalog-loaded path', () => {
    beforeEach(() => {
      mockStoreLoaded.value = true
      mockStoreMethods.value = [
        { code: 'bank_deposit', label_en: 'Bank Deposit', label_fr: 'Versement Bancaire', sort_order: 30, requires_fields: [] },
        { code: 'moov_money', label_en: 'Moov Money', label_fr: 'Moov Money', sort_order: 60, requires_fields: [] },
      ]
    })

    it('returns the store label_en for a known code (en)', () => {
      mockLocaleValue = 'en'
      const t = makeT('en')
      expect(formatPaymentMethod('bank_deposit', t)).toBe('Bank Deposit')
    })

    it('returns the store label_fr for a known code (fr)', () => {
      mockLocaleValue = 'fr'
      const t = makeT('fr')
      expect(formatPaymentMethod('bank_deposit', t)).toBe('Versement Bancaire')
    })

    it('returns the store label for moov_money (en)', () => {
      mockLocaleValue = 'en'
      const t = makeT('en')
      expect(formatPaymentMethod('moov_money', t)).toBe('Moov Money')
    })

    it('returns the store label for moov_money (fr)', () => {
      mockLocaleValue = 'fr'
      const t = makeT('fr')
      expect(formatPaymentMethod('moov_money', t)).toBe('Moov Money')
    })
  })

  describe('catalog-not-loaded path (i18n fallback)', () => {
    beforeEach(() => {
      mockStoreLoaded.value = false
      mockStoreMethods.value = []
    })

    it('falls back to i18n key for a known method', () => {
      mockLocaleValue = 'en'
      const t = makeT('en')
      expect(formatPaymentMethod('bank_transfer', t)).toBe('Bank Transfer')
    })

    it('bank_deposit i18n fallback returns "Bank Deposit" (en)', () => {
      mockLocaleValue = 'en'
      const t = makeT('en')
      expect(formatPaymentMethod('bank_deposit', t)).toBe('Bank Deposit')
    })

    it('bank_deposit i18n fallback returns "Versement Bancaire" (fr)', () => {
      mockLocaleValue = 'fr'
      const t = makeT('fr')
      expect(formatPaymentMethod('bank_deposit', t)).toBe('Versement Bancaire')
    })

    it('moov_money returns "Moov Money" in en via i18n fallback', () => {
      mockLocaleValue = 'en'
      const t = makeT('en')
      expect(formatPaymentMethod('moov_money', t)).toBe('Moov Money')
    })

    it('moov_money returns "Moov Money" in fr via i18n fallback', () => {
      mockLocaleValue = 'fr'
      const t = makeT('fr')
      expect(formatPaymentMethod('moov_money', t)).toBe('Moov Money')
    })
  })

  describe('unknown code', () => {
    it('returns title-cased fallback for an unknown code', () => {
      mockStoreLoaded.value = false
      const t = makeT('en')
      expect(formatPaymentMethod('widget_money', t)).toBe('Widget Money')
    })

    it('returns title-cased fallback even when store is loaded but code is absent', () => {
      mockStoreLoaded.value = true
      mockStoreMethods.value = [
        { code: 'cash', label_en: 'Cash', label_fr: 'Espèces', sort_order: 10, requires_fields: [] },
      ]
      const t = makeT('en')
      expect(formatPaymentMethod('widget_money', t)).toBe('Widget Money')
    })
  })
})
