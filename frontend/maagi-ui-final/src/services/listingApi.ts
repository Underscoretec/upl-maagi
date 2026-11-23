import { apiClient } from './apiClient'
import { eventBus } from '@/utils/event-bus'
import { toast } from '@/utils/toast'
import type {
  SalesListing,
  CreateSalesListingInput,
  UpdateSalesListingInput,
  SalesListingFilters,
  SalesListingsResponse,
} from '@/types/listing'

interface ApiResponse<T> {
  success: boolean
  message: string
  data: T
}

class ListingApiService {
  private client = apiClient

  /**
   * Get all sales listings. Backend: GET /api/v1/sales/listings (returns items, total, offset, limit)
   */
  async getSalesListings(filters?: SalesListingFilters): Promise<SalesListingsResponse> {
    try {
      const params: Record<string, string | number> = {}

      if (filters?.status) params.status = filters.status
      if (filters?.property_id) params.property_id = filters.property_id
      if (filters?.search) params.search = filters.search
      if (filters?.min_price) params.min_price = filters.min_price
      if (filters?.max_price) params.max_price = filters.max_price
      if (filters?.limit) params.limit = filters.limit
      if (filters?.offset) params.offset = filters.offset

      const response = await this.client.get<ApiResponse<{ items?: SalesListing[]; listings?: SalesListing[]; total?: number; limit?: number; offset?: number }>>(
        '/sales/listings',
        { params },
      )

      const responseData = response.data.data || response.data
      const items = responseData.items ?? responseData.listings ?? []

      return {
        listings: items,
        total: responseData.total ?? 0,
        limit: responseData.limit ?? filters?.limit,
        offset: responseData.offset ?? filters?.offset,
      }
    } catch (error: any) {
      console.error('Failed to fetch sales listings:', error)
      throw new Error(error?.response?.data?.message || 'Failed to fetch sales listings')
    }
  }

  /**
   * Get a sales listing by ID. Backend: GET /api/v1/sales/listings/:id
   */
  async getSalesListingById(id: string): Promise<SalesListing> {
    try {
      const response = await this.client.get<ApiResponse<SalesListing | { listing: SalesListing }>>(
        `/sales/listings/${id}`,
      )

      const responseData = response.data.data || response.data
      if (responseData && typeof responseData === 'object' && 'listing' in responseData) {
        return (responseData as { listing: SalesListing }).listing
      }
      return responseData as SalesListing
    } catch (error: any) {
      console.error('Failed to fetch sales listing:', error)
      throw new Error(error?.response?.data?.message || 'Failed to fetch sales listing')
    }
  }

  /**
   * Create a new sales listing. Backend: POST /api/v1/sales/listings
   * Backend expects: property_id, engagement_id (required), title, description, asking_price (JSON), etc.
   */
  async createSalesListing(input: CreateSalesListingInput): Promise<SalesListing> {
    try {
      const response = await this.client.post<ApiResponse<SalesListing | { listing: SalesListing }>>(
        '/sales/listings',
        input,
      )

      const data = response.data.data || response.data
      const listing = (data && typeof data === 'object' && 'listing' in data) ? (data as { listing: SalesListing }).listing : (data as SalesListing)

      eventBus.emit('listing:created', { listingId: listing.id, listing })
      eventBus.emit('data:refresh:listings', {})

      toast.success(
        {
          key: 'toasts.listing.created',
          fallback: 'Sales listing created successfully',
        },
        { timeout: 4000 },
      )

      return listing
    } catch (error: any) {
      console.error('Failed to create sales listing:', error)
      toast.error(
        {
          key: 'toasts.listing.createFailed',
          fallback: 'Failed to create sales listing',
        },
        { timeout: 5000 },
      )
      throw error
    }
  }

  /**
   * Update a sales listing. Backend: PATCH /api/v1/sales/listings/:id (expects asking_price, not price)
   */
  async updateSalesListing(id: string, input: UpdateSalesListingInput): Promise<SalesListing> {
    try {
      const body: Record<string, unknown> = { ...input }
      if (input.price !== undefined) {
        body.asking_price = input.price
        delete body.price
      }
      const response = await this.client.patch<ApiResponse<SalesListing | { listing: SalesListing }>>(
        `/sales/listings/${id}`,
        body,
      )

      const data = response.data.data || response.data
      const listing = (data && typeof data === 'object' && 'listing' in data) ? (data as { listing: SalesListing }).listing : (data as SalesListing)

      eventBus.emit('listing:updated', { listingId: listing.id, listing })
      eventBus.emit('data:refresh:listings', {})

      toast.success(
        {
          key: 'toasts.listing.updated',
          fallback: 'Sales listing updated successfully',
        },
        { timeout: 4000 },
      )

      return listing
    } catch (error: any) {
      console.error('Failed to update sales listing:', error)
      toast.error(
        {
          key: 'toasts.listing.updateFailed',
          fallback: 'Failed to update sales listing',
        },
        { timeout: 5000 },
      )
      throw error
    }
  }

  /**
   * Search sales listings (use getSalesListings with search param; backend GET /sales/listings supports filters)
   */
  async searchSalesListings(criteria: SalesListingFilters): Promise<SalesListingsResponse> {
    return this.getSalesListings(criteria)
  }
}

export const listingApi = new ListingApiService()
