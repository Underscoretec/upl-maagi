/** Vendor API shapes (spec tag "Vendors"). */

export const VENDOR_KINDS = [
  'utility',
  'insurer',
  'tax_authority',
  'software',
  'professional_services',
  'landlord',
  'hoa',
  'other',
  // Listed, but created in the maintenance module only.
  'contractor',
] as const
export type VendorKind = (typeof VENDOR_KINDS)[number]

export const VENDOR_STATUSES = ['active', 'inactive', 'suspended', 'blacklisted'] as const
export type VendorStatus = (typeof VENDOR_STATUSES)[number]

/** The fields the list shows. The response also carries bank details: not typed here. */
export interface VendorListItem {
  id: string
  /** May be a value added to the API after this app was built. */
  vendor_kind: string
  display_name: string
  legal_name?: string | null
  email?: string | null
  phone?: string | null
  status: string
  created_at?: string
}

/** POST /vendors. */
export interface CreateVendorPayload {
  vendor_kind: string
  display_name: string
  email?: string
}

/** Account numbers are masked by `getVendor` before anything else sees them. */
export interface VendorBankDetails {
  bank_name?: string | null
  account_number?: string | null
  account_holder?: string | null
  swift_code?: string | null
  iban?: string | null
  routing_code?: string | null
}

/** GET /vendors/{id}. */
export interface Vendor extends VendorListItem {
  tax_id?: string | null
  payment_terms?: string | null
  notes?: string | null
  bank_details?: VendorBankDetails | null
}

/** GET /vendors/{id}/account: what the agency owes this vendor. */
export interface VendorAccount {
  balance: { amount: number; currency: string }
  currency: string
  status: string
}

interface Money {
  amount: number
  currency: string
}

/** GET /vendors/payables/aging: what is owed to vendors, by age. */
export interface VendorPayablesAging {
  current: Money
  days_31_60: Money
  days_61_90: Money
  days_90_plus: Money
  total: Money
  by_vendor?: { vendor_id: string; vendor_name: string; balance: Money }[] | null
}

export interface VendorListFilters {
  page: number
  pageSize: number
  kind?: VendorKind
  status?: VendorStatus
  search?: string
}
