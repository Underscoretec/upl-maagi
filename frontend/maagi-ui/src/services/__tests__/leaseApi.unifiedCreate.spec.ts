import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { CreateLeaseRequest } from '@/types/lease'

// Home UI workstream — Slice 3 (Unified New Lease). Verifies leaseApi.createLease
// emits the unified POST /leases payload for each party mode (existing renter /
// new_renter inline / approved prospect) plus deposit_custody.

vi.mock('axios')

vi.mock('../apiClient', () => {
  const g = globalThis as any
  g.__leaseApiMockPost = g.__leaseApiMockPost ?? vi.fn()
  return {
    createApiClient: () => ({
      post: g.__leaseApiMockPost,
      get: vi.fn(),
      patch: vi.fn(),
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

const postMock = (globalThis as any).__leaseApiMockPost as ReturnType<typeof vi.fn>

const baseRequest: CreateLeaseRequest = {
  propertyId: 'prop-1',
  unitId: 'unit-1',
  startDate: '2026-10-01',
  endDate: '2027-09-30',
  rentAmount: 250000,
  securityDeposit: 250000,
  paymentDay: 1,
  type: 'residential' as CreateLeaseRequest['type'],
  terms: {} as CreateLeaseRequest['terms'],
}

const lastBody = () => postMock.mock.calls[0][1]

beforeEach(() => {
  postMock.mockReset()
  postMock.mockResolvedValue({ data: { success: true, data: { lease: { id: 'lease-1' } } } })
})

describe('leaseApi.createLease — unified party modes', () => {
  it('Mode A (existing renter): sends renter_id only', async () => {
    await leaseApi.createLease({ ...baseRequest, renterId: 'renter-9' })
    const body = lastBody()
    expect(body.renter_id).toBe('renter-9')
    expect(body.new_renter).toBeUndefined()
    expect(body.prospect_id).toBeUndefined()
    expect(postMock).toHaveBeenCalledWith('/leases', expect.anything())
  })

  it('Mode B (new renter inline): sends new_renter, snake_cased, no renter_id', async () => {
    await leaseApi.createLease({
      ...baseRequest,
      newRenter: {
        renterType: 'company',
        companyName: 'Acme SARL',
        registrationNumber: 'RC-123',
        contactPersonName: 'Ada Lovelace',
        email: 'ada@acme.example',
        phone: '+2250700000000',
      },
    })
    const body = lastBody()
    expect(body.renter_id).toBeUndefined()
    expect(body.prospect_id).toBeUndefined()
    expect(body.new_renter).toEqual({
      renter_type: 'company',
      first_name: undefined,
      last_name: undefined,
      company_name: 'Acme SARL',
      registration_number: 'RC-123',
      contact_person_name: 'Ada Lovelace',
      email: 'ada@acme.example',
      phone: '+2250700000000',
      secondary_phone: undefined,
      id_type: undefined,
      id_number: undefined,
    })
  })

  it('Mode C (approved prospect): sends prospect_id only', async () => {
    await leaseApi.createLease({ ...baseRequest, prospectId: 'prospect-7' })
    const body = lastBody()
    expect(body.prospect_id).toBe('prospect-7')
    expect(body.renter_id).toBeUndefined()
    expect(body.new_renter).toBeUndefined()
  })

  it('forwards deposit_custody when set', async () => {
    await leaseApi.createLease({ ...baseRequest, renterId: 'renter-9', depositCustody: 'held_by_owner' })
    expect(lastBody().deposit_custody).toBe('held_by_owner')
  })

  it('omits deposit_custody when unset (backend defaults from amount)', async () => {
    await leaseApi.createLease({ ...baseRequest, renterId: 'renter-9' })
    expect(lastBody().deposit_custody).toBeUndefined()
  })

  it('forwards the per-lease cadence/mode override in settings.payment_profile', async () => {
    await leaseApi.createLease({
      ...baseRequest,
      renterId: 'renter-9',
      settings: { payment_profile: { basis: 'arrears', frequency: 'quarterly', due_day: 5 } },
    })
    expect(lastBody().settings).toEqual({
      payment_profile: { basis: 'arrears', frequency: 'quarterly', due_day: 5 },
    })
  })

  it('omits settings when no override is provided', async () => {
    await leaseApi.createLease({ ...baseRequest, renterId: 'renter-9' })
    expect(lastBody().settings).toBeUndefined()
  })
})
