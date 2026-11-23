import { describe, it, expect, vi } from 'vitest'

const getMyLeases = vi.fn()
vi.mock('@/services/renterService', () => ({ renterService: { getMyLeases: (...a: unknown[]) => getMyLeases(...a) } }))

import { loadMyActiveLeases } from '../myActiveLeases'

describe('loadMyActiveLeases', () => {
  it('reads the renter portal leases (lease_id, property and unit)', async () => {
    getMyLeases.mockResolvedValue({
      items: [{ lease_id: 'l1', lease_number: 'BAIL-1', property_id: 'p1', property_name: 'Villa', address: '100 Main st', unit_id: 'u1', unit_number: '204' }],
      total: 1,
    })
    const leases = await loadMyActiveLeases()
    expect(getMyLeases).toHaveBeenCalledWith({ status: 'active', limit: 50 })
    expect(leases).toEqual([
      { id: 'l1', leaseNumber: 'BAIL-1', propertyId: 'p1', propertyName: 'Villa', propertyAddress: '100 Main st', unitId: 'u1', unitNumber: '204' },
    ])
  })

  it('tolerates an empty or null list', async () => {
    getMyLeases.mockResolvedValue({ items: null })
    expect(await loadMyActiveLeases()).toEqual([])
  })
})
