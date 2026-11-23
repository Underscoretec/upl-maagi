// Sales listing types
export type ListingStatus = 'draft' | 'active' | 'paused' | 'sold' | 'expired' | 'withdrawn'
export type ListingType = 'sale' | 'auction' | 'tender'

export interface SalesListing {
  id: string
  tenant_id: string
  property_id: string
  engagement_id: string
  listing_type: string
  status: ListingStatus
  title: string
  description?: string
  asking_price?: MoneyAmount
  minimum_offer?: MoneyAmount
  commission_rate: number
  commission_type?: string
  bedrooms?: number
  bathrooms?: number
  area_sqm?: number
  year_built?: number
  features?: string[]
  photos?: string[]
  contact_info?: Record<string, unknown>
  viewing_rules?: Record<string, unknown>
  marketing_channels?: Record<string, unknown>
  published: boolean
  published_at?: string
  featured_until?: string
  view_count: number
  inquiry_count: number
  viewing_count: number
  version: number
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
}

export interface MoneyAmount {
  amount: number
  currency: string
}

// Viewing types
export type ViewingStatus = 'scheduled' | 'confirmed' | 'completed' | 'cancelled' | 'no_show'
export type ViewingType = 'in_person' | 'virtual' | 'self_guided'

export interface SalesViewing {
  id: string
  tenant_id: string
  listing_id: string
  engagement_id: string
  viewer_name: string
  viewer_phone?: string
  viewer_email?: string
  viewer_id?: string
  scheduled_at: string
  duration_minutes: number
  viewing_type: string
  status: ViewingStatus
  feedback?: string
  rating?: number
  agent_notes?: string
  version: number
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
}

// Offer types
export type OfferStatus = 'pending' | 'accepted' | 'rejected' | 'countered' | 'withdrawn' | 'expired'

export interface SalesOffer {
  id: string
  tenant_id: string
  listing_id: string
  engagement_id: string
  buyer_id?: string
  buyer_name: string
  buyer_phone?: string
  buyer_email?: string
  offer_amount: MoneyAmount
  status: OfferStatus
  conditions?: string
  cash_offer: boolean
  financing_type?: string
  down_payment?: MoneyAmount
  counter_amount?: MoneyAmount
  submitted_at?: string
  expires_at?: string
  responded_at?: string
  agent_notes?: string
  version: number
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
}

// Transaction types
export type TransactionStatus = 'pending' | 'in_progress' | 'completed' | 'cancelled'

export interface SalesTransaction {
  id: string
  tenant_id: string
  listing_id: string
  offer_id?: string
  engagement_id: string
  sale_price: MoneyAmount
  commission_amount: MoneyAmount
  commission_rate: number
  status: TransactionStatus
  buyer_name: string
  buyer_id?: string
  seller_id?: string
  closing_date?: string
  completed_at?: string
  notes?: string
  version: number
  created_at: string
  updated_at: string
  created_by: string
  updated_by: string
}

// Request types
export interface CreateListingRequest {
  property_id: string
  engagement_id: string
  title?: string
  description?: string
  asking_price?: MoneyAmount
  minimum_offer?: MoneyAmount
  commission_rate?: number
  commission_type?: string
  listing_type?: string
  bedrooms?: number
  bathrooms?: number
  area_sqm?: number
  year_built?: number
}

export interface UpdateListingRequest {
  title?: string
  description?: string
  asking_price?: MoneyAmount
  minimum_offer?: MoneyAmount
  commission_rate?: number
  commission_type?: string
  bedrooms?: number
  bathrooms?: number
  area_sqm?: number
  year_built?: number
}

export interface ScheduleViewingRequest {
  listing_id: string
  engagement_id: string
  viewer_name: string
  viewer_phone?: string
  viewer_email?: string
  scheduled_at: string
  duration_minutes?: number
  viewing_type?: string
  agent_notes?: string
}

export interface CompleteViewingRequest {
  feedback?: string
  rating?: number
}

export interface SubmitOfferRequest {
  listing_id: string
  engagement_id: string
  buyer_name: string
  buyer_phone?: string
  buyer_email?: string
  offer_amount: MoneyAmount
  conditions?: string
  cash_offer?: boolean
  financing_type?: string
  down_payment?: MoneyAmount
  expires_at?: string
  agent_notes?: string
}

export interface CounterOfferRequest {
  counter_amount: MoneyAmount
}
