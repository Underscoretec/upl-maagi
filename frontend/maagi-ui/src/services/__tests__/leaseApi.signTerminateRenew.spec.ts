import { describe, it, expect, vi, beforeEach } from 'vitest'

// F7 Phase 2 — verifies leaseApi routes sign / renew / terminate through
// PATCH /leases/{id} with the correct action+payload shape, instead
// of the legacy POST /sign · /renew · /terminate endpoints.

vi.mock('axios')

// vi.mock factories are hoisted above top-level code, so a top-level
// `const patchMock = vi.fn()` would be undefined when the factory runs.
// Stash the mock spies on globalThis instead — Vitest creates them lazily
// on first access.
vi.mock('../apiClient', () => {
  const g = globalThis as any
  g.__leaseApiMockPatch = g.__leaseApiMockPatch ?? vi.fn()
  return {
    createApiClient: () => ({
      patch: g.__leaseApiMockPatch,
      get: vi.fn(),
      post: vi.fn(),
      put: vi.fn(),
      delete: vi.fn(),
    }),
    apiClient: {},
    handleApiResponse: (resp: any) => resp?.data?.data ?? resp?.data,
    buildQueryParams: () => '',
    apiResponseToPagination: (_resp: any, fallback: any) => fallback,
  }
})

import { leaseApi } from '../leaseApi'

const patchMock = (globalThis as any).__leaseApiMockPatch as ReturnType<typeof vi.fn>

beforeEach(() => {
  patchMock.mockReset()
})

describe('leaseApi.signLease', () => {
  it('PATCHes the lease with action=sign and the contract URL', async () => {
    patchMock.mockResolvedValue({ data: { data: { id: 'lease-1', status: 'pending' } } })

    const result = await leaseApi.signLease('lease-1', 'https://files.example.com/signed.pdf')

    expect(patchMock).toHaveBeenCalledTimes(1)
    const [url, body] = patchMock.mock.calls[0]
    expect(url).toBe('/leases/lease-1')
    expect(body).toEqual({
      action: 'sign',
      signed_contract_url: 'https://files.example.com/signed.pdf',
    })
    expect(result).toMatchObject({ id: 'lease-1', status: 'pending' })
  })
})

describe('leaseApi.terminateLease', () => {
  it('PATCHes the lease with action=terminate and RFC3339 termination_date', async () => {
    patchMock.mockResolvedValue({ data: { data: { id: 'lease-2', status: 'terminated' } } })

    await leaseApi.terminateLease({
      leaseId: 'lease-2',
      terminationDate: '2026-12-31',
      reason: 'mutual_agreement',
    })

    expect(patchMock).toHaveBeenCalledTimes(1)
    const [url, body] = patchMock.mock.calls[0]
    expect(url).toBe('/leases/lease-2')
    expect(body.action).toBe('terminate')
    expect(body.reason).toBe('mutual_agreement')
    // toRFC3339 turns "2026-12-31" into "2026-12-31T00:00:00Z"
    expect(body.termination_date).toBe('2026-12-31T00:00:00Z')
  })
})

describe('leaseApi.renewLease', () => {
  it('PATCHes the lease with action=renew, RFC3339 date, and money struct', async () => {
    patchMock.mockResolvedValue({ data: { data: { id: 'lease-3', status: 'active' } } })

    await leaseApi.renewLease(
      {
        leaseId: 'lease-3',
        newEndDate: '2027-12-31',
        newRentAmount: 160000,
        reason: 'Annual renewal',
      },
      'XOF',
    )

    expect(patchMock).toHaveBeenCalledTimes(1)
    const [url, body] = patchMock.mock.calls[0]
    expect(url).toBe('/leases/lease-3')
    expect(body.action).toBe('renew')
    expect(body.new_end_date).toBe('2027-12-31T00:00:00Z')
    expect(body.new_monthly_rent).toEqual({ amount: 160000, currency: 'XOF' })
    expect(body.reason).toBe('Annual renewal')
  })

  it('omits new_monthly_rent when no new rent amount is provided', async () => {
    patchMock.mockResolvedValue({ data: { data: { id: 'lease-4' } } })

    await leaseApi.renewLease({
      leaseId: 'lease-4',
      newEndDate: '2028-01-15',
    })

    const [, body] = patchMock.mock.calls[0]
    expect(body.action).toBe('renew')
    expect(body).not.toHaveProperty('new_monthly_rent')
    expect(body).not.toHaveProperty('reason')
  })
})
