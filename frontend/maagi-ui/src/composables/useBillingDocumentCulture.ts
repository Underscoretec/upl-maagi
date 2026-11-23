import { ref, computed } from 'vue'
import { renterDocumentCultureApi, type RenterDocumentCulture } from '@/services/renterDocumentCultureApi'

// useBillingDocumentCulture exposes the tenant's renter document culture
// (notice-first vs invoice-first) so the single billing-document surface
// (nav item + list page) can present itself as "Rent Notices" or "Invoices".
//
// The culture is tenant-wide and changes rarely, so it is fetched ONCE and
// shared across all consumers via a module-level cached promise (the nav and
// the Invoice list both call this without triggering duplicate requests).
// Defaults to notice_first (the backend L0 default) until resolved and on any
// error — fail-safe, never blocks rendering.

const culture = ref<RenterDocumentCulture>('notice_first')
let loadPromise: Promise<void> | null = null

function ensureLoaded(): Promise<void> {
  if (!loadPromise) {
    loadPromise = renterDocumentCultureApi
      .get()
      .then((r) => {
        culture.value = r.culture
      })
      .catch(() => {
        // Keep the notice_first default; do not surface an error to the UI.
        culture.value = 'notice_first'
      })
  }
  return loadPromise
}

export function useBillingDocumentCulture() {
  // Kick off the shared fetch on first use.
  void ensureLoaded()

  const isInvoiceFirst = computed(() => culture.value === 'invoice_first')

  // i18n key for the billing-document surface label — both keys already exist
  // (navigation.invoices / navigation.rentNotices).
  const billingDocLabelKey = computed(() =>
    isInvoiceFirst.value ? 'navigation.invoices' : 'navigation.rentNotices',
  )

  return { culture, isInvoiceFirst, billingDocLabelKey, reload: ensureLoaded }
}
