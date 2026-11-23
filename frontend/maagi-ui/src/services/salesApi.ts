import { createApiClient, handleApiResponse } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import type {
  SalesListing,
  SalesViewing,
  SalesOffer,
  CreateListingRequest,
  UpdateListingRequest,
  ScheduleViewingRequest,
  CompleteViewingRequest,
  SubmitOfferRequest,
  CounterOfferRequest
} from '@/types/sales'

class SalesApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  // ===== LISTINGS =====

  async createListing(data: CreateListingRequest): Promise<SalesListing> {
    const response = await this.client.post<ApiResponse<SalesListing>>('/sales/listings', data)
    return handleApiResponse(response)
  }

  async getListings(): Promise<SalesListing[]> {
    const response = await this.client.get<ApiResponse<SalesListing[]>>('/sales/listings')
    return handleApiResponse(response)
  }

  async getListing(id: string): Promise<SalesListing> {
    const response = await this.client.get<ApiResponse<SalesListing>>(`/sales/listings/${id}`)
    return handleApiResponse(response)
  }

  async updateListing(id: string, data: UpdateListingRequest): Promise<SalesListing> {
    const response = await this.client.patch<ApiResponse<SalesListing>>(`/sales/listings/${id}`, data)
    return handleApiResponse(response)
  }

  async publishListing(id: string): Promise<SalesListing> {
    const response = await this.client.patch<ApiResponse<SalesListing>>(`/sales/listings/${id}`, { action: 'publish' })
    return handleApiResponse(response)
  }

  async pauseListing(id: string): Promise<SalesListing> {
    const response = await this.client.patch<ApiResponse<SalesListing>>(`/sales/listings/${id}`, { action: 'pause' })
    return handleApiResponse(response)
  }

  async withdrawListing(id: string): Promise<SalesListing> {
    const response = await this.client.patch<ApiResponse<SalesListing>>(`/sales/listings/${id}`, { action: 'withdraw' })
    return handleApiResponse(response)
  }

  async markListingSold(id: string): Promise<SalesListing> {
    const response = await this.client.patch<ApiResponse<SalesListing>>(`/sales/listings/${id}`, { action: 'sold' })
    return handleApiResponse(response)
  }

  async getListingsByEngagement(engagementId: string): Promise<SalesListing[]> {
    const response = await this.client.get<ApiResponse<SalesListing[]>>(`/engagements/${engagementId}/sales/listings`)
    return handleApiResponse(response)
  }

  // ===== VIEWINGS =====

  async scheduleViewing(data: ScheduleViewingRequest): Promise<SalesViewing> {
    const response = await this.client.post<ApiResponse<SalesViewing>>('/sales/viewings', data)
    return handleApiResponse(response)
  }

  async getViewing(id: string): Promise<SalesViewing> {
    const response = await this.client.get<ApiResponse<SalesViewing>>(`/sales/viewings/${id}`)
    return handleApiResponse(response)
  }

  async confirmViewing(id: string): Promise<SalesViewing> {
    const response = await this.client.patch<ApiResponse<SalesViewing>>(`/sales/viewings/${id}`, { action: 'confirm' })
    return handleApiResponse(response)
  }

  async completeViewing(id: string, data: CompleteViewingRequest): Promise<SalesViewing> {
    const response = await this.client.patch<ApiResponse<SalesViewing>>(`/sales/viewings/${id}`, { action: 'complete', ...data })
    return handleApiResponse(response)
  }

  async cancelViewing(id: string): Promise<SalesViewing> {
    const response = await this.client.patch<ApiResponse<SalesViewing>>(`/sales/viewings/${id}`, { action: 'cancel' })
    return handleApiResponse(response)
  }

  async markViewingNoShow(id: string): Promise<SalesViewing> {
    const response = await this.client.patch<ApiResponse<SalesViewing>>(`/sales/viewings/${id}`, { action: 'no_show' })
    return handleApiResponse(response)
  }

  async getViewingsByEngagement(engagementId: string): Promise<SalesViewing[]> {
    const response = await this.client.get<ApiResponse<SalesViewing[]>>(`/engagements/${engagementId}/sales/viewings`)
    return handleApiResponse(response)
  }

  async getViewingsByListing(listingId: string): Promise<SalesViewing[]> {
    const response = await this.client.get<ApiResponse<SalesViewing[]>>(`/sales/listings/${listingId}/viewings`)
    return handleApiResponse(response)
  }

  // ===== OFFERS =====

  async submitOffer(data: SubmitOfferRequest): Promise<SalesOffer> {
    const response = await this.client.post<ApiResponse<SalesOffer>>('/sales/offers', data)
    return handleApiResponse(response)
  }

  async getOffer(id: string): Promise<SalesOffer> {
    const response = await this.client.get<ApiResponse<SalesOffer>>(`/sales/offers/${id}`)
    return handleApiResponse(response)
  }

  async acceptOffer(id: string): Promise<SalesOffer> {
    const response = await this.client.patch<ApiResponse<SalesOffer>>(`/sales/offers/${id}`, { action: 'accept' })
    return handleApiResponse(response)
  }

  async rejectOffer(id: string): Promise<SalesOffer> {
    const response = await this.client.patch<ApiResponse<SalesOffer>>(`/sales/offers/${id}`, { action: 'reject' })
    return handleApiResponse(response)
  }

  async counterOffer(id: string, data: CounterOfferRequest): Promise<SalesOffer> {
    const response = await this.client.patch<ApiResponse<SalesOffer>>(`/sales/offers/${id}`, { action: 'counter', ...data })
    return handleApiResponse(response)
  }

  async withdrawOffer(id: string): Promise<SalesOffer> {
    const response = await this.client.patch<ApiResponse<SalesOffer>>(`/sales/offers/${id}`, { action: 'withdraw' })
    return handleApiResponse(response)
  }

  async getOffersByEngagement(engagementId: string): Promise<SalesOffer[]> {
    const response = await this.client.get<ApiResponse<SalesOffer[]>>(`/engagements/${engagementId}/sales/offers`)
    return handleApiResponse(response)
  }

  async getOffersByListing(listingId: string): Promise<SalesOffer[]> {
    const response = await this.client.get<ApiResponse<SalesOffer[]>>(`/sales/listings/${listingId}/offers`)
    return handleApiResponse(response)
  }
}

export const salesApi = new SalesApiService()
