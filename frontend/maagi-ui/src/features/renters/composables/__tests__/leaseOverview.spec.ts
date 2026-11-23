import { describe, it, expect, vi } from 'vitest'

const getMyLeases = vi.fn()
vi.mock('@/services/renterService', () => ({ renterService: { getMyLeases: (...a: unknown[]) => getMyLeases(...a) } }))

import { loadMyLeaseOverviews, toRenterLeaseOverview } from '../leaseOverview'

const ROW = {
  lease_id: 'l1', lease_number: 'LSE-1', status: 'active', property_id: 'p1', property_name: 'Modern 2-bedroom house',
  address: '100 Main st', unit_id: 'u1', unit_number: 'A1', monthly_rent: 100000, currency: 'XOF', payment_day: 1,
  start_date: '2026-05-31', end_date: '2027-05-31', days_until_expiry: 197
}

describe('lease overview mapping', () => {
  it('maps every field the renter endpoint carries', () => {
    expect(toRenterLeaseOverview(ROW)).toEqual({
      id: 'l1', leaseNumber: 'LSE-1', status: 'active', propertyName: 'Modern 2-bedroom house', propertyAddress: '100 Main st',
      unitNumber: 'A1', startDate: '2026-05-31', endDate: '2027-05-31', paymentDay: 1, monthlyRent: 100000, currency: 'XOF', daysUntilExpiry: 197
    })
  })

  it('converts minor units for currencies with subunits', () => {
    expect(toRenterLeaseOverview({ ...ROW, monthly_rent: 150000, currency: 'EUR' }).monthlyRent).toBe(1500)
  })

  it('loads from the renter portal (not the agency lease list) and coalesces null', async () => {
    getMyLeases.mockResolvedValue({ items: [ROW] })
    expect((await loadMyLeaseOverviews())[0].id).toBe('l1')
    expect(getMyLeases).toHaveBeenCalledWith({ status: 'active', limit: 50 })
    getMyLeases.mockResolvedValue({ items: null })
    expect(await loadMyLeaseOverviews()).toEqual([])
  })
})
