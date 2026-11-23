/**
 * Payment Destinations Pinia Store
 *
 * Caches destination lists keyed by `${payeeType}:${payeeId}` so multiple
 * payees' destination lists can be held without collision.
 *
 * Actions never re-throw — errors are surfaced via error.value (with the
 * backend error code when present) so Wave 2 can map to i18n keys.
 *
 * Pattern follows: frontend/maagi-ui/src/stores/ownerFinancial.ts
 */

import { defineStore } from 'pinia'
import { ref } from 'vue'
import { paymentDestinationApi } from '@/services/paymentDestinationApi'
import type {
  PaymentDestination,
  CreatePaymentDestinationInput,
  UpdatePaymentDestinationInput,
} from '@/services/paymentDestinationApi'
import type { DisbursementPayeeType } from '@/services/disbursementApi'

export type { PaymentDestination }

// ─── Key helper ──────────────────────────────────────────────────────────────

function payeeKey(payeeType: DisbursementPayeeType, payeeId: string): string {
  return `${payeeType}:${payeeId}`
}

// ─── Store ───────────────────────────────────────────────────────────────────

export const usePaymentDestinationsStore = defineStore('paymentDestinations', () => {
  // ─── State ─────────────────────────────────────────────────────────────────

  /**
   * Cached destination lists keyed by `${payeeType}:${payeeId}`.
   * Use Map for O(1) lookup and clear cache-key semantics.
   */
  const destinationsByPayee = ref<Map<string, PaymentDestination[]>>(new Map())
  const loading = ref(false)
  const error = ref<string | null>(null)

  // ─── Helpers ────────────────────────────────────────────────────────────────

  function clearError(): void {
    error.value = null
  }

  /**
   * Extracts a displayable error code or message from the thrown value.
   * Prefers the backend error code so Wave 2 components can map to i18n keys.
   */
  function handleError(err: unknown): void {
    if (err && typeof err === 'object') {
      const e = err as Record<string, unknown>
      if (typeof e.code === 'string' && e.code.length > 0) {
        error.value = e.code
        return
      }
      if (typeof e.message === 'string') {
        error.value = e.message
        return
      }
    }
    error.value = 'UNKNOWN_ERROR'
  }

  // ─── Actions ────────────────────────────────────────────────────────────────

  /**
   * Synchronous read of the cached list for a given payee.
   * Returns an empty array if the payee has not been fetched yet.
   */
  function getForPayee(payeeType: DisbursementPayeeType, payeeId: string): PaymentDestination[] {
    return destinationsByPayee.value.get(payeeKey(payeeType, payeeId)) ?? []
  }

  /**
   * Fetch and cache the destination list for a payee.
   */
  async function fetchForPayee(
    payeeType: DisbursementPayeeType,
    payeeId: string,
  ): Promise<void> {
    clearError()
    loading.value = true
    try {
      const destinations = await paymentDestinationApi.listForPayee(payeeType, payeeId)
      // Replace the map entry (new Map instance to trigger reactivity)
      const next = new Map(destinationsByPayee.value)
      next.set(payeeKey(payeeType, payeeId), destinations)
      destinationsByPayee.value = next
    } catch (err) {
      handleError(err)
    } finally {
      loading.value = false
    }
  }

  /**
   * Create a payment destination, then refresh the cache for that payee.
   */
  async function create(input: CreatePaymentDestinationInput): Promise<PaymentDestination | null> {
    clearError()
    loading.value = true
    try {
      const created = await paymentDestinationApi.create(input)
      await fetchForPayee(input.payeeType, input.payeeId)
      return created
    } catch (err) {
      handleError(err)
      return null
    } finally {
      loading.value = false
    }
  }

  /**
   * Update a destination's label, primary flag, or details, then refresh the
   * payee cache identified by payeeKey.
   *
   * @param id        - UUID of the destination to update
   * @param payeeKey  - `${payeeType}:${payeeId}` string (use payeeKey() helper)
   * @param edits     - partial update fields
   */
  async function update(
    id: string,
    payeeKeyStr: string,
    edits: UpdatePaymentDestinationInput,
  ): Promise<PaymentDestination | null> {
    clearError()
    loading.value = true
    try {
      const updated = await paymentDestinationApi.update(id, edits)
      const [payeeType, payeeId] = payeeKeyStr.split(':') as [DisbursementPayeeType, string]
      await fetchForPayee(payeeType, payeeId)
      return updated
    } catch (err) {
      handleError(err)
      return null
    } finally {
      loading.value = false
    }
  }

  /**
   * Verify a destination, then refresh the payee cache.
   */
  async function verify(
    id: string,
    payeeKeyStr: string,
    method: string,
  ): Promise<PaymentDestination | null> {
    clearError()
    loading.value = true
    try {
      const verified = await paymentDestinationApi.verify(id, method)
      const [payeeType, payeeId] = payeeKeyStr.split(':') as [DisbursementPayeeType, string]
      await fetchForPayee(payeeType, payeeId)
      return verified
    } catch (err) {
      handleError(err)
      return null
    } finally {
      loading.value = false
    }
  }

  /**
   * Soft-delete a destination (sets active=false server-side), then refresh
   * the payee cache.
   */
  async function softDelete(id: string, payeeKeyStr: string): Promise<boolean> {
    clearError()
    loading.value = true
    try {
      await paymentDestinationApi.softDelete(id)
      const [payeeType, payeeId] = payeeKeyStr.split(':') as [DisbursementPayeeType, string]
      await fetchForPayee(payeeType, payeeId)
      return true
    } catch (err) {
      handleError(err)
      return false
    } finally {
      loading.value = false
    }
  }

  // ─── Public interface ────────────────────────────────────────────────────────

  return {
    // state
    destinationsByPayee,
    loading,
    error,
    // synchronous read
    getForPayee,
    // async actions
    fetchForPayee,
    create,
    update,
    verify,
    softDelete,
    clearError,
  }
})

// Export the key helper so Wave 2 components can construct payee keys without
// duplicating the logic.
export { payeeKey }
