import { renterService } from '@/services/renterService'

/** One of the signed-in renter's active leases, as the renter portal forms need it. */
export interface MyActiveLease {
  id: string
  leaseNumber: string
  propertyId: string
  propertyName: string
  propertyAddress: string
  unitId: string
  unitNumber: string
}

/** Maps a GET /renters/me/leases row (lease_id, property_*, unit_*) to a MyActiveLease. */
export function toMyActiveLease(row: Record<string, any>): MyActiveLease {
  return {
    id: row.lease_id ?? row.id ?? '',
    leaseNumber: row.lease_number ?? '',
    propertyId: row.property_id ?? '',
    propertyName: row.property_name ?? '',
    propertyAddress: row.address ?? row.property_address ?? '',
    unitId: row.unit_id ?? '',
    unitNumber: row.unit_number ?? '',
  }
}

/**
 * The signed-in renter's active leases, from the renter portal API. Renters cannot list leases through
 * the agency GET /leases (403 "Renters can only access their rental information").
 */
export async function loadMyActiveLeases(): Promise<MyActiveLease[]> {
  const page = (await renterService.getMyLeases({ status: 'active', limit: 50 })) as Record<string, any>
  const rows = (page?.items ?? page?.leases ?? []) as Record<string, any>[]
  return rows.map(toMyActiveLease).filter((l) => l.id)
}
