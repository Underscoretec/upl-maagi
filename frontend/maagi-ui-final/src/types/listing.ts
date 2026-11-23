// Money interface - use the one from property.ts to avoid conflicts
import type { Money } from './property'
export type { Money }

export interface ContactInfo {
  contact_name: string
  phone: string
  email: string
  whatsapp?: string
  preferred_contact?: 'phone' | 'email' | 'whatsapp'
}

export interface ViewingRules {
  viewing_days?: string
  viewing_start_time?: string
  viewing_end_time?: string
  notice_required?: number // hours
  max_group_size?: number
  requires_approval?: boolean
  special_notes?: string
}

export type ListingStatus =
  | 'draft'
  | 'active'
  | 'paused'
  | 'sold'
  | 'rented'
  | 'expired'
  | 'withdrawn'
export type ListingType = 'sale' | 'rental'

export interface SalesListing {
  id: string
  property_id: string
  listing_type: ListingType
  status: ListingStatus
  price: Money
  description?: string
  is_exclusive?: boolean
  commission_rate?: number
  minimum_offer?: Money
  contact_info: ContactInfo
  viewing_rules?: ViewingRules
  marketing_channels?: string[]
  featured_until?: string
  expires_at?: string
  listed_by: string
  listed_at: string
  view_count?: number
  inquiry_count?: number
  viewing_count?: number
  property?: {
    id: string
    title: string
    property_code?: string
    address?: {
      street?: string
      city?: string
      country?: string
    }
    gps?: {
      latitude: number
      longitude: number
    }
  }
  offers?: SalesOffer[]
  created_at: string
  updated_at: string
}

export interface SalesOffer {
  id: string
  listing_id: string
  buyer_id: string
  offer_amount: Money
  offer_date: string
  expiry_date: string
  status: 'pending' | 'accepted' | 'rejected' | 'expired' | 'withdrawn'
  conditions?: Record<string, unknown>
  message?: string
  cash_offer?: boolean
  financing_type?: string
  down_payment?: Money
  response_date?: string
  response_message?: string
  counter_offer?: Money
  created_at: string
  updated_at: string
}

export interface CreateSalesListingInput {
  property_id: string
  listing_type: ListingType
  price: Money
  description?: string
  is_exclusive?: boolean
  commission_rate?: number
  minimum_offer?: Money
  contact_info: ContactInfo
  viewing_rules?: ViewingRules
  marketing_channels?: string[]
  featured_until?: string
  expires_at?: string
}

export interface UpdateSalesListingInput {
  status?: ListingStatus
  price?: Money
  description?: string
  is_exclusive?: boolean
  commission_rate?: number
  minimum_offer?: Money
  contact_info?: ContactInfo
  viewing_rules?: ViewingRules
  marketing_channels?: string[]
  featured_until?: string
  expires_at?: string
}

export interface SalesListingFilters {
  status?: ListingStatus
  property_id?: string
  search?: string
  min_price?: number
  max_price?: number
  limit?: number
  offset?: number
}

export interface SalesListingsResponse {
  listings: SalesListing[]
  total: number
  limit?: number
  offset?: number
}
