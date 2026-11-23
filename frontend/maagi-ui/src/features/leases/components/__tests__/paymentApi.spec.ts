/**
 * paymentApi — Wave 4 PATCH dispatcher tests.
 *
 * Asserts that each of the five action verbs calls PATCH on the correct URL
 * with the correct payload shape (action field + verb-specific fields).
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'

// ---------------------------------------------------------------------------
// Mocks — use factory functions so hoisting works correctly in Vitest
// ---------------------------------------------------------------------------

const mockPatch = vi.fn()
const mockPost = vi.fn()
const mockGet = vi.fn()

vi.mock('@/services/apiClient', () => {
  const patch = vi.fn()
  const post = vi.fn()
  const get = vi.fn()
  return {
    apiClient: { get, post, patch },
  }
})

vi.mock('@/utils/currency', () => ({
  getDefaultCurrency: () => 'XOF',
}))

// Import AFTER mocks so the module uses the mocked apiClient
import { paymentApi } from '@/features/renters/services/paymentApi'
import { apiClient } from '@/services/apiClient'

const PAYMENT_ID = 'pay-abc-123'

// Helper: extract the body passed to apiClient.patch
function patchBody(): Record<string, unknown> {
  expect(apiClient.patch).toHaveBeenCalledOnce()
  return (apiClient.patch as ReturnType<typeof vi.fn>).mock.calls[0][1] as Record<string, unknown>
}

// Helper: extract the URL
function patchUrl(): string {
  return (apiClient.patch as ReturnType<typeof vi.fn>).mock.calls[0][0] as string
}

describe('paymentApi PATCH dispatcher — Wave 4', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    // Default successful response
    vi.mocked(apiClient.patch).mockResolvedValue({
      data: { data: { payment: { id: PAYMENT_ID } } },
    })
  })

  // -------------------------------------------------------------------------
  // processPayment
  // -------------------------------------------------------------------------
  describe('processPayment', () => {
    it('calls PATCH /rent-payments/:id with action=process', async () => {
      await paymentApi.processPayment(PAYMENT_ID, {
        amount: 100000,
        currency: 'XOF',
        payment_method: 'cash',
      })

      expect(patchUrl()).toBe(`/rent-payments/${PAYMENT_ID}`)
      const body = patchBody()
      expect(body.action).toBe('process')
      expect(body.amount).toBe(100000)
      expect(body.currency).toBe('XOF')
      expect(body.payment_method).toBe('cash')
    })
  })

  // -------------------------------------------------------------------------
  // refundPayment
  // -------------------------------------------------------------------------
  describe('refundPayment', () => {
    it('calls PATCH /rent-payments/:id with action=refund', async () => {
      await paymentApi.refundPayment(PAYMENT_ID, {
        amount: 50000,
        currency: 'XOF',
        reason: 'Duplicate payment',
      })

      expect(patchUrl()).toBe(`/rent-payments/${PAYMENT_ID}`)
      const body = patchBody()
      expect(body.action).toBe('refund')
      expect(body.amount).toBe(50000)
      expect(body.reason).toBe('Duplicate payment')
    })
  })

  // -------------------------------------------------------------------------
  // applyLateFee
  // -------------------------------------------------------------------------
  describe('applyLateFee', () => {
    it('calls PATCH /rent-payments/:id with action=apply_late_fee', async () => {
      await paymentApi.applyLateFee(PAYMENT_ID, {
        amount: 5000,
        currency: 'XOF',
        reason: 'Late payment penalty',
      })

      expect(patchUrl()).toBe(`/rent-payments/${PAYMENT_ID}`)
      const body = patchBody()
      expect(body.action).toBe('apply_late_fee')
      expect(body.amount).toBe(5000)
    })
  })

  // -------------------------------------------------------------------------
  // clearPayment
  // -------------------------------------------------------------------------
  describe('clearPayment', () => {
    it('calls PATCH /rent-payments/:id with action=clear and clearance_reference', async () => {
      await paymentApi.clearPayment(PAYMENT_ID, 'BANK-2026-001', 'Cheque cleared')

      expect(patchUrl()).toBe(`/rent-payments/${PAYMENT_ID}`)
      const body = patchBody()
      expect(body.action).toBe('clear')
      expect(body.clearance_reference).toBe('BANK-2026-001')
      expect(body.notes).toBe('Cheque cleared')
    })

    it('omits notes when not provided', async () => {
      await paymentApi.clearPayment(PAYMENT_ID, 'BANK-REF')

      const body = patchBody()
      expect(body.action).toBe('clear')
      expect(body.clearance_reference).toBe('BANK-REF')
      expect('notes' in body).toBe(false)
    })
  })

  // -------------------------------------------------------------------------
  // reversePayment
  // -------------------------------------------------------------------------
  describe('reversePayment', () => {
    it('calls PATCH /rent-payments/:id with action=reverse and reason', async () => {
      await paymentApi.reversePayment(PAYMENT_ID, 'Cheque returned NSF', 'Customer notified')

      expect(patchUrl()).toBe(`/rent-payments/${PAYMENT_ID}`)
      const body = patchBody()
      expect(body.action).toBe('reverse')
      expect(body.reason).toBe('Cheque returned NSF')
      expect(body.notes).toBe('Customer notified')
    })

    it('omits notes when not provided', async () => {
      await paymentApi.reversePayment(PAYMENT_ID, 'Bank error')

      const body = patchBody()
      expect(body.action).toBe('reverse')
      expect(body.reason).toBe('Bank error')
      expect('notes' in body).toBe(false)
    })
  })

  // -------------------------------------------------------------------------
  // processRentPayment (legacy bridge) still goes to PATCH
  // -------------------------------------------------------------------------
  describe('processRentPayment (legacy bridge)', () => {
    it('calls PATCH (not POST) for the legacy processRentPayment method', async () => {
      await paymentApi.processRentPayment(PAYMENT_ID, {
        amount_paid: { amount: 100000, currency: 'XOF' },
        payment_method: 'cash',
        transaction_id: 'TXN-123',
      })

      // Must have called patch, not post
      expect(apiClient.patch).toHaveBeenCalledOnce()
      expect(apiClient.post).not.toHaveBeenCalled()
      expect(patchBody().action).toBe('process')
    })
  })
})
