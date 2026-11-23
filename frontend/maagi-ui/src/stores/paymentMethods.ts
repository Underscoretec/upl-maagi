import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { apiClient, handleApiResponse } from '@/services/apiClient'
import type { PaymentMethodDescriptor } from '@/types/payments'

/**
 * Pinia store for the payment method catalog.
 *
 * Fetches GET /api/v1/payments/methods once and caches the result.
 * The backend filters the list based on the caller's tenant RegulatoryProfile,
 * so callers never need to filter themselves.
 *
 * SSR-safe: no auto-fetch on store init. Call `load()` from component onMounted.
 */
export const usePaymentMethodsStore = defineStore('paymentMethods', () => {
  // ---------------------------------------------------------------------------
  // State
  // ---------------------------------------------------------------------------

  const methods = ref<PaymentMethodDescriptor[]>([])
  const loaded = ref(false)
  const loading = ref(false)
  const error = ref<string | null>(null)

  // ---------------------------------------------------------------------------
  // Actions
  // ---------------------------------------------------------------------------

  /**
   * Load the payment method catalog from the API.
   * Idempotent: returns early if already loaded, so callers can call this
   * freely from multiple components without triggering extra requests.
   */
  async function load(): Promise<void> {
    if (loaded.value) return

    loading.value = true
    error.value = null

    try {
      const response = await apiClient.get('/payments/methods')
      const data = handleApiResponse(response) as { items?: PaymentMethodDescriptor[] } | PaymentMethodDescriptor[]
      const items: PaymentMethodDescriptor[] = (data as { items?: PaymentMethodDescriptor[] })?.items ?? []
      methods.value = items
      loaded.value = true
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to load payment methods'
      loaded.value = false
    } finally {
      loading.value = false
    }
  }

  // ---------------------------------------------------------------------------
  // Getters
  // ---------------------------------------------------------------------------

  /**
   * Returns the catalog as dropdown option pairs sorted by sort_order.
   * The backend already sorts; the client-side sort is defensive.
   *
   * @param locale - 'en' | 'fr'
   */
  const options = computed(() => {
    return (locale: 'en' | 'fr') =>
      [...methods.value]
        .sort((a, b) => a.sort_order - b.sort_order)
        .map((m) => ({
          value: m.code,
          label: locale === 'fr' ? m.label_fr : m.label_en,
        }))
  })

  // ---------------------------------------------------------------------------
  // Return
  // ---------------------------------------------------------------------------

  return {
    methods,
    loaded,
    loading,
    error,
    load,
    options,
  }
})
