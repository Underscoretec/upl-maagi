/**
 * Vendor module types — mirrors the Go DTOs exactly (snake_case on wire).
 *
 * NOTE: `contractor` is NOT a valid VendorKind for the vendor CRUD — contractors
 * are managed via the maintenance module. The backend will reject
 * `POST /vendors` with `vendor_kind: 'contractor'`.
 */

import type { MoneyResponseDTO } from './expense'

// ---------------------------------------------------------------------------
// Enumerations
// ---------------------------------------------------------------------------

export type VendorKind =
  | 'utility'
  | 'insurer'
  | 'tax_authority'
  | 'software'
  | 'professional_services'
  | 'landlord'
  | 'hoa'
  | 'other'

export type VendorStatus = 'active' | 'inactive' | 'suspended'

// ---------------------------------------------------------------------------
// Sub-types
// ---------------------------------------------------------------------------

export interface VendorBankDetails {
  bank_name?: string
  account_number?: string
  account_holder?: string
  swift_code?: string
  iban?: string
  routing_code?: string
}

// ---------------------------------------------------------------------------
// Vendor response
// ---------------------------------------------------------------------------

export interface VendorResponse {
  id: string
  tenant_id: string
  vendor_kind: VendorKind
  display_name: string
  legal_name?: string
  business_type?: string
  tax_id?: string
  email?: string
  phone?: string
  address?: Record<string, unknown>
  bank_details?: VendorBankDetails
  payment_terms?: string
  status: VendorStatus
  notes?: string
  metadata?: Record<string, unknown>
  created_at: string
  updated_at: string
  created_by: string
  version: number
}

export type Vendor = VendorResponse

// ---------------------------------------------------------------------------
// Vendor Account
// ---------------------------------------------------------------------------

export interface VendorAccountResponse {
  id: string
  tenant_id: string
  vendor_id: string
  balance: MoneyResponseDTO
  currency: string
  status: string
  created_at: string
  updated_at: string
}

export type VendorAccount = VendorAccountResponse

// ---------------------------------------------------------------------------
// Request DTOs
// ---------------------------------------------------------------------------

export interface CreateVendorRequest {
  vendor_kind: VendorKind
  display_name: string
  legal_name?: string
  business_type?: string
  tax_id?: string
  email?: string
  phone?: string
  address?: Record<string, unknown>
  bank_details?: VendorBankDetails
  payment_terms?: string
  notes?: string
  metadata?: Record<string, unknown>
  currency?: string
}

export interface UpdateVendorRequest {
  display_name?: string
  legal_name?: string
  business_type?: string
  tax_id?: string
  email?: string
  phone?: string
  address?: Record<string, unknown>
  bank_details?: VendorBankDetails
  payment_terms?: string
  notes?: string
}

// ---------------------------------------------------------------------------
// Filters
// ---------------------------------------------------------------------------

export interface VendorFilter {
  search?: string
  vendor_kind?: VendorKind
  status?: VendorStatus
  page?: number
  limit?: number
}

// ---------------------------------------------------------------------------
// Paginated list response
// ---------------------------------------------------------------------------

export interface VendorListResponse {
  vendors: Vendor[]
  total: number
  page: number
  limit: number
  has_more: boolean
}
