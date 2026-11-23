import { renterService } from '@/services/renterService'
import { fromMinorUnits, getDefaultCurrency } from '@/utils/currency'

/** A lease of the signed-in renter, as the lease overview page shows it. */
export interface RenterLeaseOverview {
  id: string
  leaseNumber: string
  status: string
  propertyName: string
  propertyAddress: string
  unitNumber: string
  startDate: string
  endDate: string
  paymentDay: number
  /** Monthly rent in major units (display-ready). */
  monthlyRent: number
  currency: string
  daysUntilExpiry: number | null
}

/** Maps a GET /renters/me/leases row. Fields the renter endpoint does not carry are not invented. */
export function toRenterLeaseOverview(row: Record<string, any>): RenterLeaseOverview {
  const currency: string = row.currency || getDefaultCurrency()
  return {
    id: row.lease_id ?? row.id ?? '',
    leaseNumber: row.lease_number ?? '',
    status: row.status ?? '',
    propertyName: row.property_name ?? '',
    propertyAddress: row.address ?? '',
    unitNumber: row.unit_number ?? '',
    startDate: row.start_date ?? '',
    endDate: row.end_date ?? '',
    paymentDay: Number(row.payment_day) || 0,
    monthlyRent: fromMinorUnits(Number(row.monthly_rent) || 0, currency),
    currency,
    daysUntilExpiry: typeof row.days_until_expiry === 'number' ? row.days_until_expiry : null
  }
}

/** The renter's active leases from the renter portal API (the agency GET /leases answers 403 to renters). */
export async function loadMyLeaseOverviews(): Promise<RenterLeaseOverview[]> {
  const page = (await renterService.getMyLeases({ status: 'active', limit: 50 })) as Record<string, any>
  const rows = (page?.items ?? page?.leases ?? []) as Record<string, any>[]
  return rows.map(toRenterLeaseOverview).filter((l) => l.id)
}
