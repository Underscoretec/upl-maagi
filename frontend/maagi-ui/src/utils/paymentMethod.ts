import type { ComposerTranslation } from 'vue-i18n'
import { i18n } from '@/plugins/i18n'
import { usePaymentMethodsStore } from '@/stores/paymentMethods'

// Re-exported here for backward-compatible import paths; the canonical
// definition lives in ./mobileMoneyMethod (deliberately dependency-free —
// see that file for why).
export { MOBILE_MONEY_METHOD_CODES, isMobileMoneyMethodCode } from './mobileMoneyMethod'

/**
 * Maps a snake_case payment method code to a human-readable label.
 *
 * Resolution order:
 *   1. Catalog-first: if the store is loaded, use the authoritative label.
 *   2. i18n fallback: covers legacy data or cases where the store hasn't loaded.
 *   3. Title-case fallback: unknown codes are title-cased gracefully.
 *
 * Brand names (Orange Money, MTN MoMo, Wave, Moov Money) are preserved across
 * locales; generic methods use i18n keys under `renter.payment.methods.*`.
 */
export function formatPaymentMethod(method: string | undefined, t: ComposerTranslation): string {
  if (!method) return '-'

  // Catalog-first: if the store is loaded, use its labels (single source of truth)
  const store = usePaymentMethodsStore()
  if (store.loaded) {
    const descriptor = store.methods.find((m) => m.code === method)
    if (descriptor) {
      // Read locale from the live i18n instance — useI18n() only works
      // inside a Vue setup() context, but this util is called from event
      // mappers and render computeds. The instance's locale ref is the
      // same source of truth either way.
      const currentLocale = String(i18n.global.locale.value || 'en')
      return currentLocale === 'fr' ? descriptor.label_fr : descriptor.label_en
    }
  }

  // Fallback: existing i18n keys (covers legacy data + cases where the store hasn't loaded)
  const methodMap: Record<string, string> = {
    bank_transfer: t('renter.payment.methods.bankTransfer', 'Bank Transfer'),
    bank_deposit: t('renter.payment.methods.bankDeposit', 'Bank Deposit'),
    orange_money: t('renter.payment.methods.orangeMoney', 'Orange Money'),
    wave: t('renter.payment.methods.wave', 'Wave'),
    mtn_momo: t('renter.payment.methods.mtnMomo', 'MTN MoMo'),
    moov_money: t('renter.payment.methods.moovMoney', 'Moov Money'),
    pispi: t('renter.payment.methods.pispi', 'PI-SPI'),
    cash: t('renter.payment.methods.cash', 'Cash'),
    check: t('renter.payment.methods.check', 'Check'),
    card: t('renter.payment.methods.card', 'Card'),
    crypto: t('renter.payment.methods.crypto', 'Crypto'),
    other: t('renter.payment.methods.other', 'Other'),
  }
  return methodMap[method] ?? method.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())
}
