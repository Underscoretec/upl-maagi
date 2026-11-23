/**
 * Payment Destinations Pinia store — caches per-payee destination lists.
 *
 * Cache is keyed by `${payee_type}:${payee_id}` so multiple payees' destination
 * lists can be held simultaneously without collision. Mutating actions (create,
 * update, verify, soft-delete) refresh the affected payee's cache.
 *
 * Actions never throw; errors are recorded on `error` for component-level
 * surfacing.
 */
import { defineStore } from 'pinia'
import { ref } from 'vue'
import {
  paymentDestinationApi,
  type PaymentDestination,
  type CreatePaymentDestinationInput,
  type UpdatePaymentDestinationInput,
} from '@/services/paymentDestinationApi'
import type { DisbursementPayeeType } from '@/services/disbursementApi'

export type { PaymentDestination }

export function payeeKey(payee_type: DisbursementPayeeType, payee_id: string): string {
  return `${payee_type}:${payee_id}`
}

export const usePaymentDestinationsStore = defineStore('paymentDestinations', () => {
  const destinationsByPayee = ref<Map<string, PaymentDestination[]>>(new Map())
  const loading = ref(false)
  const error = ref<string | null>(null)

  function clearError(): void {
    error.value = null
  }

  function handleError(err: unknown): void {
    if (err && typeof err === 'object') {
      const e = err as Record<string, unknown>
      const resp = (e.response as { data?: { code?: unknown; message?: unknown } } | undefined)
      const respCode = resp?.data?.code
      if (typeof respCode === 'string' && respCode.length > 0) {
        error.value = respCode
        return
      }
      const respMsg = resp?.data?.message
      if (typeof respMsg === 'string' && respMsg.length > 0) {
        error.value = respMsg
        return
      }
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

  function getForPayee(payee_type: DisbursementPayeeType, payee_id: string): PaymentDestination[] {
    return destinationsByPayee.value.get(payeeKey(payee_type, payee_id)) ?? []
  }

  async function fetchForPayee(
    payee_type: DisbursementPayeeType,
    payee_id: string,
  ): Promise<void> {
    clearError()
    loading.value = true
    try {
      const destinations = await paymentDestinationApi.listForPayee(payee_type, payee_id)
      // New Map instance so consumers using deep-equality / map-iteration
      // watchers see the change.
      const next = new Map(destinationsByPayee.value)
      next.set(payeeKey(payee_type, payee_id), destinations)
      destinationsByPayee.value = next
    } catch (err) {
      handleError(err)
    } finally {
      loading.value = false
    }
  }

  async function create(
    input: CreatePaymentDestinationInput,
  ): Promise<PaymentDestination | null> {
    clearError()
    loading.value = true
    try {
      const created = await paymentDestinationApi.create(input)
      await fetchForPayee(input.payee_type, input.payee_id)
      return created
    } catch (err) {
      handleError(err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function update(
    id: string,
    payeeKeyStr: string,
    edits: UpdatePaymentDestinationInput,
  ): Promise<PaymentDestination | null> {
    clearError()
    loading.value = true
    try {
      const updated = await paymentDestinationApi.update(id, edits)
      const [payee_type, payee_id] = payeeKeyStr.split(':') as [DisbursementPayeeType, string]
      await fetchForPayee(payee_type, payee_id)
      return updated
    } catch (err) {
      handleError(err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function verify(
    id: string,
    payeeKeyStr: string,
    method: string,
  ): Promise<PaymentDestination | null> {
    clearError()
    loading.value = true
    try {
      const verified = await paymentDestinationApi.verify(id, method)
      const [payee_type, payee_id] = payeeKeyStr.split(':') as [DisbursementPayeeType, string]
      await fetchForPayee(payee_type, payee_id)
      return verified
    } catch (err) {
      handleError(err)
      return null
    } finally {
      loading.value = false
    }
  }

  async function softDelete(id: string, payeeKeyStr: string): Promise<boolean> {
    clearError()
    loading.value = true
    try {
      await paymentDestinationApi.softDelete(id)
      const [payee_type, payee_id] = payeeKeyStr.split(':') as [DisbursementPayeeType, string]
      await fetchForPayee(payee_type, payee_id)
      return true
    } catch (err) {
      handleError(err)
      return false
    } finally {
      loading.value = false
    }
  }

  return {
    destinationsByPayee,
    loading,
    error,
    getForPayee,
    fetchForPayee,
    create,
    update,
    verify,
    softDelete,
    clearError,
  }
})
