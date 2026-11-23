import { createApiClient, handleApiResponse } from './apiClient'
import { getDefaultCurrency } from '@/utils/currency'
import type { AxiosInstance } from 'axios'
import type { ApiResponse } from '@/types/api'
import type {
  Unit,
  CreateUnitRequest,
  UpdateUnitRequest,
  UnitListResponse,
  UnitStatistics,
  UnitStatus
} from '@/types/property'

/** A unit enriched with its property's label (tenant-wide drill-down rows). */
export interface UnitWithProperty extends Unit {
  propertyName: string
  propertyCode: string
}

class UnitApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 10000
    })
  }

  // Transform backend unit response to frontend Unit interface
  private transformBackendUnit(backendUnit: any): Unit {
    // Parse market_rent from backend (JSON object with amount and currency)
    const marketRent = backendUnit.market_rent || backendUnit.marketRent

    return {
      id: backendUnit.id || '',
      propertyId: backendUnit.property_id || backendUnit.propertyId || '',
      unitNumber: backendUnit.unit_number || backendUnit.unitNumber || '',
      unitType: backendUnit.unit_type || backendUnit.unitType || 'apartment',
      status: backendUnit.status || 'available',
      floor: backendUnit.floor_number || backendUnit.floor,
      bedrooms: backendUnit.bedrooms || 0,
      bathrooms: backendUnit.bathrooms || 0,
      area: backendUnit.total_area || backendUnit.area || 0,
      // Market rent as structured object
      marketRent: marketRent ? {
        amount: marketRent.amount || 0,
        currency: marketRent.currency || getDefaultCurrency()
      } : undefined,
      // Legacy fields for backward compatibility
      rentAmount: marketRent?.amount || backendUnit.rent_amount || backendUnit.rentAmount,
      currency: marketRent?.currency || backendUnit.currency || getDefaultCurrency(),
      description: backendUnit.description || '',
      features: backendUnit.features || {},
      currentLeaseId: backendUnit.current_lease_id || backendUnit.currentLeaseId,
      currentRenterId: backendUnit.current_renter_id || backendUnit.currentRenterId,
      createdAt: backendUnit.created_at || backendUnit.createdAt || new Date().toISOString(),
      updatedAt: backendUnit.updated_at || backendUnit.updatedAt || new Date().toISOString()
    }
  }

  // Transform frontend request to backend format
  private transformToBackendRequest(request: CreateUnitRequest | UpdateUnitRequest): any {
    const backendRequest: any = {
      unit_number: request.unitNumber,
      unit_type: request.unitType,
      status: request.status,
      bedrooms: request.bedrooms,
      bathrooms: request.bathrooms,
      total_area: request.area
    }

    if (request.floor !== undefined) backendRequest.floor_number = request.floor
    if (request.description !== undefined) backendRequest.description = request.description
    if (request.features !== undefined) backendRequest.features = request.features

    // Handle market_rent as a structured object for the backend
    if (request.marketRent) {
      backendRequest.market_rent = {
        amount: request.marketRent.amount || 0,
        currency: request.marketRent.currency || getDefaultCurrency()
      }
    } else if (request.rentAmount !== undefined) {
      // Fallback: convert legacy rentAmount/currency to market_rent
      backendRequest.market_rent = {
        amount: request.rentAmount,
        currency: request.currency || getDefaultCurrency()
      }
    }

    return backendRequest
  }

  // Create a new unit for a property
  async createUnit(request: CreateUnitRequest): Promise<Unit> {
    try {
      const backendRequest = this.transformToBackendRequest(request)
      const response = await this.client.post<ApiResponse<any>>(
        `/properties/${request.propertyId}/units`,
        backendRequest
      )

      const responseData = handleApiResponse(response)
      const unitData = responseData.unit || responseData
      return this.transformBackendUnit(unitData)
    } catch (error: any) {
      console.error('Failed to create unit:', error)
      throw error
    }
  }

  // Get all units for a property
  async getUnits(propertyId: string, page = 1, limit = 20): Promise<UnitListResponse> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `/properties/${propertyId}/units?page=${page}&limit=${limit}`
      )

      const responseData = handleApiResponse(response)
      const units = (responseData.units || []).map(this.transformBackendUnit.bind(this))

      return {
        units,
        total: responseData.total || units.length,
        page: responseData.page || page,
        limit: responseData.limit || responseData.page_size || limit
      }
    } catch (error: any) {
      console.error('Failed to fetch units:', error)
      throw error
    }
  }

  // Get available units for a property (status filter on the units list)
  async getAvailableUnits(propertyId: string): Promise<Unit[]> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `/properties/${propertyId}/units?status=available`
      )

      const responseData = handleApiResponse(response)
      const units = responseData.units || []
      return units.map(this.transformBackendUnit.bind(this))
    } catch (error: any) {
      console.error('Failed to fetch available units:', error)
      throw error
    }
  }

  // Tenant-wide: list managed units with a given status, paginated and enriched
  // with each unit's property (portfolio drill-down).
  async listUnitsByStatus(
    status: string,
    opts: { page?: number; limit?: number } = {}
  ): Promise<{ units: UnitWithProperty[]; total: number; page: number; pageSize: number }> {
    const page = opts.page ?? 1
    const limit = opts.limit ?? 20
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `/units?status=${encodeURIComponent(status)}&page=${page}&limit=${limit}`
      )
      const data = handleApiResponse(response) // paginated envelope: { items, total, page, page_size }
      const rows: UnitWithProperty[] = (data.items || []).map((u: any) => ({
        ...this.transformBackendUnit(u),
        propertyName: u.property_name || '',
        propertyCode: u.property_code || '',
      }))
      return {
        units: rows,
        total: data.total ?? rows.length,
        page: data.page ?? page,
        pageSize: data.page_size ?? limit,
      }
    } catch (error: any) {
      console.error('Failed to fetch units by status:', error)
      throw error
    }
  }

  // Get unit statistics for a property
  async getUnitStatistics(propertyId: string): Promise<UnitStatistics> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `/properties/${propertyId}/units/stats`
      )

      const responseData = handleApiResponse(response)
      const stats = responseData.statistics || responseData

      return {
        totalUnits: stats.total_units || stats.totalUnits || 0,
        availableUnits: stats.available_units || stats.availableUnits || 0,
        rentedUnits: stats.rented_units || stats.rentedUnits || 0,
        ownerOccupiedUnits: stats.owner_occupied_units || stats.ownerOccupiedUnits || 0,
        maintenanceUnits: stats.maintenance_units || stats.maintenanceUnits || 0,
        renovationUnits: stats.renovation_units || stats.renovationUnits || 0,
        reservedUnits: stats.reserved_units || stats.reservedUnits || 0,
        inactiveUnits: stats.inactive_units || stats.inactiveUnits || 0,
        occupancyRate: stats.occupancy_rate || stats.occupancyRate || 0,
        totalMonthlyRent: stats.total_monthly_rent || stats.totalMonthlyRent || 0,
        averageRentPerUnit: stats.average_rent_per_unit || stats.averageRentPerUnit || 0
      }
    } catch (error: any) {
      console.error('Failed to fetch unit statistics:', error)
      throw error
    }
  }

  // Get a specific unit
  async getUnit(unitId: string): Promise<Unit> {
    try {
      const response = await this.client.get<ApiResponse<any>>(`/units/${unitId}`)

      const responseData = handleApiResponse(response)
      const unitData = responseData.unit || responseData
      return this.transformBackendUnit(unitData)
    } catch (error: any) {
      console.error('Failed to fetch unit:', error)
      throw error
    }
  }

  // Update a unit
  async updateUnit(request: UpdateUnitRequest): Promise<Unit> {
    try {
      const { id, ...updateData } = request
      const backendRequest = this.transformToBackendRequest(updateData as CreateUnitRequest)

      const response = await this.client.put<ApiResponse<any>>(
        `/units/${id}`,
        backendRequest
      )

      const responseData = handleApiResponse(response)
      const unitData = responseData.unit || responseData
      return this.transformBackendUnit(unitData)
    } catch (error: any) {
      console.error('Failed to update unit:', error)
      throw error
    }
  }

  // Delete a unit
  async deleteUnit(unitId: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`/units/${unitId}`, {
        data: {},
        headers: {
          'Content-Type': 'application/json'
        }
      })
      handleApiResponse(response)
    } catch (error: any) {
      console.error('Failed to delete unit:', error)
      throw error
    }
  }

  // Update unit status
  async updateUnitStatus(unitId: string, status: UnitStatus, reason?: string): Promise<Unit> {
    try {
      const response = await this.client.patch<ApiResponse<any>>(
        `/units/${unitId}/status`,
        {
          status,
          reason
        }
      )

      const responseData = handleApiResponse(response)
      const unitData = responseData.unit || responseData
      return this.transformBackendUnit(unitData)
    } catch (error: any) {
      console.error('Failed to update unit status:', error)
      throw error
    }
  }
}

export const unitApi = new UnitApiService()
