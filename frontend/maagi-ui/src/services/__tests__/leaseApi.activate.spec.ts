import { describe, it, expect, vi, beforeEach } from 'vitest'

// Lease activation flow — Phase 1. Verifies activateLease() issues the
// PATCH-on-action call and that isFirstPaymentRequiredError() detects the 409 gate.

vi.mock('axios')

vi.mock('../apiClient', () => {
  const g = globalThis as any
  g.__leaseApiMockPatch = g.__leaseApiMockPatch ?? vi.fn()
  return {
    createApiClient: () => ({
      post: vi.fn(),
      get: vi.fn(),
      patch: g.__leaseApiMockPatch,
      put: vi.fn(),
      delete: vi.fn(),
    }),
    apiClient: {},
    handleApiResponse: (resp: any) => resp?.data?.data ?? resp?.data,
    buildQueryParams: () => '',
    apiResponseToPagination: (_resp: any, fallback: any) => fallback,
  }
})

import { leaseApi, isFirstPaymentRequiredError, LEASE_FIRST_PAYMENT_NOT_COLLECTED } from '../leaseApi'

const patchMock = (globalThis as any).__leaseApiMockPatch as ReturnType<typeof vi.fn>

beforeEach(() => {
  patchMock.mockReset()
  patchMock.mockResolvedValue({ data: { success: true, data: { lease: { id: 'lease-1', status: 'active' } } } })
})

describe('leaseApi.activateLease', () => {
  it('PATCHes /leases/:id with action=activate', async () => {
    await leaseApi.activateLease('lease-1')
    expect(patchMock).toHaveBeenCalledWith('/leases/lease-1', { action: 'activate' })
  })
})

describe('isFirstPaymentRequiredError', () => {
  it('detects the 409 first-payment gate via error.code', () => {
    const err = { response: { status: 409, data: { error: { code: LEASE_FIRST_PAYMENT_NOT_COLLECTED } } } }
    expect(isFirstPaymentRequiredError(err)).toBe(true)
  })

  it('detects it via a flat data.code too', () => {
    const err = { response: { status: 409, data: { code: LEASE_FIRST_PAYMENT_NOT_COLLECTED } } }
    expect(isFirstPaymentRequiredError(err)).toBe(true)
  })

  it('is false for other errors', () => {
    expect(isFirstPaymentRequiredError({ response: { data: { error: { code: 'OTHER' } } } })).toBe(false)
    expect(isFirstPaymentRequiredError(new Error('network'))).toBe(false)
  })
})
