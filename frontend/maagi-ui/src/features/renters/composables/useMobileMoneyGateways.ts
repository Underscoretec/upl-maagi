/**
 * Loads the tenant's enabled mobile-money providers for the renter portal
 * "Pay with mobile money" flow. There is no separate feature flag — the
 * action is gated purely on `providers.length > 0` (see CLAUDE-referenced
 * contract: GET /tenants/current/payment-gateways/enabled).
 */
import { ref, computed } from 'vue'
import paymentApi from '../services/paymentApi'

export function useMobileMoneyGateways() {
  const providers = ref<string[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const loaded = ref(false)

  /** True once at least one enabled provider has been loaded. */
  const isEnabled = computed(() => providers.value.length > 0)

  async function load(): Promise<void> {
    loading.value = true
    error.value = null
    try {
      providers.value = await paymentApi.getEnabledGateways()
    } catch (err: unknown) {
      // Fail closed: no providers means the action stays hidden rather than
      // erroring out the invoice list for an optional payment channel.
      console.warn('Failed to load enabled mobile-money gateways', err)
      providers.value = []
      error.value = err instanceof Error ? err.message : 'Failed to load mobile money providers'
    } finally {
      loading.value = false
      loaded.value = true
    }
  }

  return { providers, loading, error, loaded, isEnabled, load }
}
