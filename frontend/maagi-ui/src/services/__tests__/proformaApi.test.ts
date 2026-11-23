import { describe, it, expect, vi, beforeEach } from 'vitest'
import { proformaApi } from '../proformaApi'
import type { CreateLeaseRequest } from '@/types/lease'

vi.mock('../apiClient', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../apiClient')>()),
  apiClient: { get: vi.fn(), put: vi.fn(), patch: vi.fn() },
  handleApiResponse: vi.fn((r: { data: { data: unknown } }) => r.data.data),
}))

const state = { lease_id: 'l1', current: null, history: null }

describe('proformaApi', () => {
  let client: Record<string, ReturnType<typeof vi.fn>>

  beforeEach(async () => {
    vi.clearAllMocks()
    client = (await import('../apiClient')).apiClient as unknown as typeof client
    for (const m of ['get', 'put', 'patch']) client[m].mockResolvedValue({ data: { data: state } })
  })

  it('GETs the proforma state of a prospect', async () => {
    expect(await proformaApi.get('p1')).toEqual(state)
    expect(client.get).toHaveBeenCalledWith('/prospects/p1/proforma')
  })

  it('PUTs lease-terms with the create-lease wire payload', async () => {
    const request = {
      propertyId: 'prop1',
      unitId: 'u1',
      prospectId: 'p1',
      type: 'residential',
      status: 'draft',
      startDate: '2026-12-01',
      endDate: '2027-11-30',
      rentAmount: 150000,
      securityDeposit: 300000,
    } as CreateLeaseRequest
    await proformaApi.saveLeaseTerms('p1', request)
    const [url, body] = client.put.mock.calls[0]
    expect(url).toBe('/prospects/p1/lease-terms')
    expect(body).toMatchObject({
      unit_id: 'u1',
      prospect_id: 'p1',
      lease_type: 'residential',
      start_date: '2026-12-01T00:00:00Z',
    })
    expect(body.monthly_rent.amount).toBeGreaterThan(0)
  })

  it('PATCHes an action and drops empty optionals', async () => {
    await proformaApi.transition('p1', { action: 'issue' })
    expect(client.patch).toHaveBeenCalledWith('/prospects/p1/proforma', { action: 'issue' })
  })

  it('sends extend date, reason and accept justification', async () => {
    await proformaApi.transition('p1', {
      action: 'extend',
      valid_until: '2026-12-20T00:00:00Z',
      reason: 'needs time',
    })
    expect(client.patch).toHaveBeenLastCalledWith('/prospects/p1/proforma', {
      action: 'extend',
      valid_until: '2026-12-20T00:00:00Z',
      reason: 'needs time',
    })
    await proformaApi.transition('p1', { action: 'accept', justification: 'why' })
    expect(client.patch).toHaveBeenLastCalledWith('/prospects/p1/proforma', {
      action: 'accept',
      justification: 'why',
    })
  })

  it('unwraps data.lease when reading the draft lease', async () => {
    client.get.mockResolvedValue({ data: { data: { lease: { id: 'l1' } } } })
    expect(await proformaApi.getDraftLease('l1')).toEqual({ id: 'l1' })
    expect(client.get).toHaveBeenCalledWith('/leases/l1')
  })
})
