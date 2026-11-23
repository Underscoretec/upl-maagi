import type { AxiosInstance } from 'axios'
import axios from 'axios'
import type {
  Property,
  PropertyListResponse,
  CreatePropertyInput,
  UpdatePropertyInput,
  PropertyFilters,
  BulkPropertyImportRow,
  BulkPropertyImportResult,
  PropertyUtilities,
  PropertyFeatures,
  Unit,
  CreateUnitInput,
  UpdateUnitInput,
  BulkCreateUnitsPayload,
} from '@/types/property'
import { PropertyType, PropertyStatus } from '@/types/property'
import { useAuthStore } from '@/stores/auth'
import { apiClient } from './apiClient'
import { eventBus } from '@/utils/event-bus'
import { toast } from '@/utils/toast'

interface ApiResponse<T> {
  success: boolean
  message: string
  data: T
}

class PropertyApiService {
  private client: AxiosInstance

  constructor() {
    this.client = apiClient
  }

  async getProperties(filters?: PropertyFilters): Promise<PropertyListResponse> {
    try {
      // Map frontend filter names to backend API parameter names
      const backendParams: Record<string, string | number> = {}

      if (filters) {
        // Direct mappings
        if (filters.status) backendParams.status = filters.status
        if (filters.owner_id) backendParams.owner_id = filters.owner_id
        if (filters.city) backendParams.city = filters.city
        if (filters.search) backendParams.search = filters.search

        // Mapped parameters (frontend name -> backend name)
        if (filters.property_type) backendParams.type = filters.property_type
        if (filters.min_price !== undefined) backendParams.min_rent = filters.min_price
        if (filters.max_price !== undefined) backendParams.max_rent = filters.max_price

        // Engagement / availability filters (added by Serge for lease creation)
        if (filters.has_active_engagement) {
          backendParams.has_active_engagement = filters.has_active_engagement
        }
        if (filters.has_available_unit !== undefined) {
          backendParams.has_available_unit = String(filters.has_available_unit)
        }

        // Pagination: backend expects limit and offset (not page/page_size)
        const pageSize = filters.page_size ?? filters.limit ?? 10
        const page = filters.page ?? 1
        backendParams.limit = pageSize
        backendParams.offset = (page - 1) * pageSize
      }

      let response
      try {
        response = await this.client.get<ApiResponse<PropertyListResponse['data']>>('/properties', {
          params: backendParams,
        })
      } catch (error: unknown) {
        // Handle backend enum errors gracefully (e.g., "draft" status not supported)
        const axiosError = error as { response?: { status?: number; data?: { details?: string } } }
        if (
          axiosError.response?.status === 500 &&
          axiosError.response?.data?.details?.includes('enum')
        ) {
          console.warn(
            `Backend enum error for status filter "${filters?.status}". Returning empty results.`,
          )
          // Return empty response instead of throwing
          return {
            success: true,
            message: 'Properties retrieved successfully (filtered)',
            data: {
              properties: [],
              total: 0,
              page: filters?.page || 1,
              page_size: filters?.page_size || 10,
            },
          }
        }
        throw error
      }

      let responseData = (response.data as any).data || response.data
      let properties = responseData.items || responseData.properties || []
      const backendTotal = responseData.total || 0 // Preserve backend total

      // Client-side filtering workaround (backend filtering is not working properly)
      // However, status filter DOES work on backend, so we can trust backend total for status-only filters
      const hasOnlyStatusFilter =
        filters?.status &&
        !filters?.property_type &&
        !filters?.city &&
        !filters?.owner_id &&
        !filters?.min_price &&
        !filters?.max_price &&
        !filters?.search

      // Filter by property_type if provided
      if (filters?.property_type) {
        properties = properties.filter(
          (prop: Property) => prop.property_type === filters.property_type,
        )
      }

      // Filter by status if provided
      // Note: If this is the only filter, backend already filtered correctly, so we can trust backend total
      if (filters?.status && !hasOnlyStatusFilter) {
        properties = properties.filter((prop: Property) => prop.property_status === filters.status)
      }

      // Filter by city if provided
      if (filters?.city) {
        const cityLower = filters.city.toLowerCase().trim()
        properties = properties.filter(
          (prop: Property) =>
            prop.city?.toLowerCase().includes(cityLower) ||
            prop.address?.city?.toLowerCase().includes(cityLower),
        )
      }

      // Filter by owner_id if provided
      if (filters?.owner_id) {
        properties = properties.filter((prop: Property) => prop.owner_id === filters.owner_id)
      }

      // Filter by price range if provided
      if (filters?.min_price !== undefined && filters.min_price > 0) {
        properties = properties.filter((prop: Property) => {
          const price = prop.current_value?.amount || prop.purchase_price?.amount || 0
          return price >= filters.min_price!
        })
      }

      if (filters?.max_price !== undefined && filters.max_price > 0) {
        properties = properties.filter((prop: Property) => {
          const price = prop.current_value?.amount || prop.purchase_price?.amount || Infinity
          return price <= filters.max_price!
        })
      }

      // Filter by search query if provided (searches in title, description, and address)
      if (filters?.search && filters.search.trim()) {
        const searchLower = filters.search.toLowerCase().trim()
        properties = properties.filter((prop: Property) => {
          const titleMatch = prop.title?.toLowerCase().includes(searchLower) || false
          const descMatch = prop.description?.toLowerCase().includes(searchLower) || false
          const cityMatch = prop.city?.toLowerCase().includes(searchLower) || false
          const addressMatch = prop.address?.street?.toLowerCase().includes(searchLower) || false
          const neighborhoodMatch = prop.neighborhood?.toLowerCase().includes(searchLower) || false
          return titleMatch || descMatch || cityMatch || addressMatch || neighborhoodMatch
        })
      }

      // Update response data with filtered results
      // If backend already filtered correctly (status-only), use backend total
      // Otherwise, if we did client-side filtering, use filtered count (but note pagination limitations)
      let finalTotal = backendTotal

      if (hasOnlyStatusFilter) {
        // Status filter works on backend - backend total is accurate
        finalTotal = backendTotal
      } else if (
        filters?.property_type ||
        filters?.city ||
        filters?.owner_id ||
        filters?.min_price !== undefined ||
        filters?.max_price !== undefined ||
        filters?.search
      ) {
        // Client-side filtering was applied - backend total is inaccurate
        // Use filtered count (but this only counts properties in current page)
        // For accurate counts with client-side filtering, would need to fetch all properties
        finalTotal = properties.length
      } else if (filters?.status) {
        // Status-only filter - backend works, use backend total
        finalTotal = backendTotal
      }

      responseData = {
        ...responseData,
        properties,
        total: finalTotal,
      }

      return {
        success: true,
        message: 'Properties retrieved successfully',
        data: responseData,
      }
    } catch (error: unknown) {
      console.error('Failed to fetch properties:', error instanceof Error ? error.message : error)
      throw error
    }
  }

  /**
   * Fetch properties that can accept new tenants. Used for the lease-creation
   * property picker (and similar flows: visit scheduling, prospect forms).
   *
   * Backend-side filters (added by Serge):
   *   - has_active_engagement=rental  → only properties under a rental engagement
   *   - has_available_unit=true       → only properties with at least one rentable unit
   *
   * Replaces the older "fetch available + partially_rented and merge" approach
   * — one round-trip, and excludes sale-only / unmanaged properties that the
   * status-based filter could not.
   */
  async getLeasableProperties(extraFilters?: Omit<PropertyFilters, 'status'>): Promise<Property[]> {
    // Per Serge (issue #512 comment): the prospect/lease property pickers
    // should ship with `has_active_engagement=rental` AND
    // `has_available_unit=true` by default — together they exclude
    // sale-only, unmanaged, and fully-occupied properties that the prospect
    // can never actually be assigned to. Callers can still override either
    // flag via `extraFilters` (e.g. internal tools that need the unfiltered
    // list).
    try {
      const res = await this.getProperties({
        has_active_engagement: 'rental',
        has_available_unit: true,
        ...extraFilters,
        page_size: extraFilters?.page_size ?? 100,
      })
      return (res.data as any)?.items || res.data?.properties || []
    } catch (err) {
      console.warn('getLeasableProperties failed:', err)
      return []
    }
  }

  async getPropertyById(id: string): Promise<Property> {
    try {
      const response = await this.client.get<ApiResponse<{ property: Property } | Property>>(
        `/properties/${id}`,
      )
      // API returns { success, message, data: { property: {...} } } or { success, message, data: {...} }
      const responseData = response.data.data as { property?: Property } & Property
      return (
        responseData?.property ||
        (responseData as Property) ||
        (response.data as unknown as Property)
      )
    } catch (error: unknown) {
      console.error('Failed to fetch property:', error instanceof Error ? error.message : error)
      throw error
    }
  }

  /** Get all units for a property (GET /properties/:id/units) */
  async getUnitsByProperty(propertyId: string): Promise<Unit[]> {
    try {
      const response = await this.client.get<ApiResponse<{ units: Unit[] }>>(
        `/properties/${propertyId}/units`,
      )
      const data = response.data?.data ?? response.data
      const units = (data as { units?: Unit[] })?.units ?? []
      return Array.isArray(units) ? units : []
    } catch (error: unknown) {
      console.error(
        'Failed to fetch units for property:',
        error instanceof Error ? error.message : error,
      )
      return []
    }
  }

  /** Get available units for a property (GET /properties/:id/units/available) */
  async getAvailableUnits(propertyId: string): Promise<Unit[]> {
    try {
      const response = await this.client.get<ApiResponse<{ units: Unit[] }>>(
        `/properties/${propertyId}/units/available`,
      )
      const data = response.data?.data ?? response.data
      const units = (data as { units?: Unit[] })?.units ?? []
      return Array.isArray(units) ? units : []
    } catch (error: unknown) {
      console.error(
        'Failed to fetch available units:',
        error instanceof Error ? error.message : error,
      )
      return []
    }
  }

  /** Create a single unit for a property (POST /properties/:id/units) */
  async createUnit(propertyId: string, data: CreateUnitInput): Promise<Unit> {
    const response = await this.client.post<ApiResponse<{ unit: Unit }>>(
      `/properties/${propertyId}/units`,
      data,
    )
    const resData = response.data?.data ?? response.data
    const unit = (resData as { unit?: Unit })?.unit ?? (resData as unknown as Unit)
    return unit
  }

  /** Create multiple units for a property (POST /properties/:id/units/bulk) */
  async createBulkUnits(
    propertyId: string,
    payload: BulkCreateUnitsPayload,
  ): Promise<{
    created: Unit[]
    failed?: Array<{ index: number; unit_number: string; error: string }>
  }> {
    const response = await this.client.post<
      ApiResponse<{
        created: Unit[]
        failed?: Array<{ index: number; unit_number: string; error: string }>
      }>
    >(`/properties/${propertyId}/units/bulk`, payload)
    const data = response.data?.data ?? response.data
    const result = data as {
      created: Unit[]
      failed?: Array<{ index: number; unit_number: string; error: string }>
    }
    return { created: result?.created ?? [], failed: result?.failed }
  }

  /** Update a unit (PUT /units/:unitId) */
  async updateUnit(unitId: string, data: UpdateUnitInput): Promise<Unit> {
    const response = await this.client.put<ApiResponse<{ unit: Unit }>>(`/units/${unitId}`, data)
    const resData = response.data?.data ?? response.data
    const unit = (resData as { unit?: Unit })?.unit ?? (resData as unknown as Unit)
    return unit
  }

  /** Update unit status (PATCH /units/:unitId/status) */
  async updateUnitStatus(unitId: string, status: string): Promise<Unit> {
    const response = await this.client.patch<ApiResponse<{ unit: Unit }>>(
      `/units/${unitId}/status`,
      {
        status,
      },
    )
    const resData = response.data?.data ?? response.data
    const unit = (resData as { unit?: Unit })?.unit ?? (resData as unknown as Unit)
    return unit
  }

  /** Delete a unit (DELETE /units/:unitId) - cannot delete rented units */
  async deleteUnit(unitId: string): Promise<void> {
    await this.client.delete(`/units/${unitId}`)
  }

  async getPropertiesByOwner(
    ownerId: string,
    page?: number,
    pageSize?: number,
  ): Promise<PropertyListResponse> {
    try {
      const limit = pageSize ?? 10
      const p = page ?? 1
      const offset = (p - 1) * limit
      const params: Record<string, string | number> = { limit, offset }

      const response = await this.client.get<ApiResponse<PropertyListResponse['data']>>(
        `/properties/owner/${ownerId}`,
        {
          params,
        },
      )
      return {
        success: true,
        message: 'Properties retrieved successfully',
        data: response.data.data || response.data,
      }
    } catch (error: unknown) {
      console.error(
        'Failed to fetch properties by owner:',
        error instanceof Error ? error.message : error,
      )
      throw error
    }
  }

  async createProperty(data: CreatePropertyInput): Promise<Property> {
    try {
      const response = await this.client.post<ApiResponse<{ property: Property } | Property>>(
        '/properties',
        data,
      )
      // API returns { success, message, data: { property: {...} } } or { success, message, data: {...} }
      const responseData = response.data.data as { property?: Property } & Property
      const property =
        responseData?.property ||
        (responseData as Property) ||
        (response.data as unknown as Property)

      // Emit event for property creation
      if (property?.id) {
        eventBus.emit('property:created', {
          propertyId: property.id,
          property,
        })
        // Emit data refresh event
        eventBus.emit('data:refresh:properties', {})

        // Show success toast with translation
        toast.success(
          {
            key: 'toasts.property.created',
            fallback: 'Property created successfully',
          },
          {
            timeout: 4000,
          },
        )
      }

      return property
    } catch (error: unknown) {
      if (axios.isAxiosError(error) && error.response?.status === 403) {
        useAuthStore().record403Permission('properties:create')
      }
      console.error('Failed to create property:', error instanceof Error ? error.message : error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to create property'),
        context: 'propertyApi.createProperty',
      })

      // Show error toast with translation (global 403 toast also shown by apiClient)
      toast.error(
        {
          key: 'toasts.property.createFailed',
          fallback: 'Failed to create property',
        },
        {
          timeout: 5000,
        },
      )

      throw error
    }
  }

  async updateProperty(id: string, data: UpdatePropertyInput): Promise<Property> {
    try {
      const response = await this.client.put<ApiResponse<{ property: Property } | Property>>(
        `/properties/${id}`,
        data,
      )
      // API returns { success, message, data: { property: {...} } } or { success, message, data: {...} }
      const responseData = response.data.data as { property?: Property } & Property
      const property =
        responseData?.property ||
        (responseData as Property) ||
        (response.data as unknown as Property)

      // Emit event for property update
      eventBus.emit('property:updated', {
        propertyId: id,
        property,
      })

      // Check if status changed
      if (data.property_status && data.property_status !== property.property_status) {
        eventBus.emit('property:status-changed', {
          propertyId: id,
          status: data.property_status,
        })
      }

      // Emit data refresh event
      eventBus.emit('data:refresh:properties', {})

      // Show success toast
      // Show success toast with translation
      toast.success(
        {
          key: 'toasts.property.updated',
          fallback: 'Property updated successfully',
        },
        {
          timeout: 4000,
        },
      )

      return property
    } catch (error: unknown) {
      console.error('Failed to update property:', error instanceof Error ? error.message : error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to update property'),
        context: 'propertyApi.updateProperty',
      })

      // Show error toast
      // Show error toast with translation
      toast.error(
        {
          key: 'toasts.property.updateFailed',
          fallback: 'Failed to update property',
        },
        {
          timeout: 5000,
        },
      )

      throw error
    }
  }

  /**
   * Update property owner (assign an owner to a property).
   * Uses the backend transfer endpoint PATCH /properties/:id/transfer.
   */
  async updatePropertyOwner(propertyId: string, ownerId: string): Promise<Property> {
    return this.transferPropertyOwnership(propertyId, ownerId)
  }

  async deleteProperty(id: string, reason?: string): Promise<void> {
    try {
      // Backend requires a reason field in the request body
      await this.client.delete(`/properties/${id}`, {
        data: {
          reason: reason || 'Property deleted by user',
        },
      })

      // Emit event for property deletion
      eventBus.emit('property:deleted', {
        propertyId: id,
      })

      // Emit data refresh event
      eventBus.emit('data:refresh:properties', {})

      // Show success toast
      // Show success toast with translation
      toast.success(
        {
          key: 'toasts.property.deleted',
          fallback: 'Property deleted successfully',
        },
        {
          timeout: 4000,
        },
      )
    } catch (error: unknown) {
      console.error('Failed to delete property:', error instanceof Error ? error.message : error)
      eventBus.emit('error:api', {
        error: error instanceof Error ? error : new Error('Failed to delete property'),
        context: 'propertyApi.deleteProperty',
      })

      // Show error toast
      // Show error toast with translation
      toast.error(
        {
          key: 'toasts.property.deleteFailed',
          fallback: 'Failed to delete property',
        },
        {
          timeout: 5000,
        },
      )

      throw error
    }
  }

  /**
   * Change property status
   * @param propertyId The property ID
   * @param status The new status
   * @param reason Optional reason for the status change
   */
  async changePropertyStatus(
    propertyId: string,
    status: string,
    reason?: string,
  ): Promise<Property> {
    try {
      const response = await this.client.patch<ApiResponse<{ property: Property } | Property>>(
        `/properties/${propertyId}/status`,
        { status, reason },
      )
      const responseData = response.data.data as { property?: Property } & Property
      const property =
        responseData?.property ||
        (responseData as Property) ||
        (response.data as unknown as Property)

      // Emit event for status change
      eventBus.emit('property:status-changed', {
        propertyId,
        status,
      })
      eventBus.emit('data:refresh:properties', {})

      return property
    } catch (error: unknown) {
      console.error(
        'Failed to change property status:',
        error instanceof Error ? error.message : error,
      )
      throw error
    }
  }

  /**
   * Unassign (remove) a property from its current owner.
   * Uses the same PATCH /properties/:id/transfer with new_owner_id: null.
   */
  async unassignPropertyOwner(propertyId: string): Promise<Property> {
    return this.transferPropertyOwnership(propertyId, null, 'Removed from owner')
  }

  /**
   * Transfer ownership of a property to another owner, or unassign when newOwnerId is null.
   * PATCH /properties/:id/transfer with body { new_owner_id: string | null, reason?: string }.
   * @param propertyId The property ID
   * @param newOwnerId The new owner ID, or null to unassign (remove) the property from its current owner
   * @param notes Optional notes/reason for the transfer or unassign
   */
  async transferPropertyOwnership(
    propertyId: string,
    newOwnerId: string | null,
    notes?: string,
  ): Promise<Property> {
    try {
      const response = await this.client.patch<ApiResponse<Property>>(
        `/properties/${propertyId}/transfer`,
        {
          new_owner_id: newOwnerId,
          reason: notes,
        },
      )
      return response.data.data || response.data
    } catch (error: unknown) {
      console.error(
        'Failed to transfer property ownership:',
        error instanceof Error ? error.message : error,
      )
      throw error
    }
  }

  async getPropertiesCount(): Promise<number> {
    try {
      const response = await this.client.get('/properties', {
        params: { limit: 1, offset: 0 },
      })
      const propertiesData = response.data?.data || {}
      const properties = propertiesData.items || propertiesData.properties || []
      const total = propertiesData.total || 0
      return total > 0 ? total : Array.isArray(properties) ? properties.length : 0
    } catch (error: unknown) {
      console.error(
        'Failed to fetch properties count:',
        error instanceof Error ? error.message : error,
      )
      return 0
    }
  }

  async getPendingPropertiesCount(): Promise<number> {
    try {
      // "Properties Pending" means properties that are under construction or maintenance
      // since there's no "pending" status in the database
      const response = await this.client.get('/properties', {
        params: { limit: 1000, offset: 0 },
      })

      const propertiesData = response.data?.data || {}
      const properties = propertiesData.items || propertiesData.properties || []

      // Count properties that are under construction or in maintenance
      const pendingProperties = properties.filter(
        (prop: Property) =>
          prop.property_status === 'under_construction' || prop.property_status === 'maintenance',
      )

      return pendingProperties.length
    } catch (error: unknown) {
      console.error(
        'Failed to fetch pending properties count:',
        error instanceof Error ? error.message : error,
      )
      return 0
    }
  }

  /**
   * Upload a single image to a property
   * @param propertyId The property ID
   * @param imageFile The image file to upload
   * @param isPrimary Whether this should be set as the primary image
   * @param altText Optional alt text for the image
   */
  async uploadPropertyImage(
    propertyId: string,
    imageFile: File,
    isPrimary: boolean = false,
    altText?: string,
  ): Promise<ApiResponse<unknown>> {
    try {
      const formData = new FormData()
      formData.append('image', imageFile)
      formData.append('is_primary', isPrimary.toString())
      if (altText) {
        formData.append('alt_text', altText)
      }

      const response = await this.client.post(`/properties/${propertyId}/images`, formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      })

      return response.data
    } catch (error: unknown) {
      console.error(
        'Failed to upload property image:',
        error instanceof Error ? error.message : error,
      )
      throw error
    }
  }

  /**
   * Upload multiple images to a property
   * @param propertyId The property ID
   * @param imageFiles Array of image files to upload
   * @param setFirstAsPrimary Whether to set the first image as primary
   */
  async uploadPropertyImages(
    propertyId: string,
    imageFiles: File[],
    setFirstAsPrimary: boolean = true,
  ): Promise<ApiResponse<unknown>[]> {
    try {
      const uploadPromises = imageFiles.map((file, index) =>
        this.uploadPropertyImage(propertyId, file, setFirstAsPrimary && index === 0),
      )

      const results = await Promise.all(uploadPromises)
      return results
    } catch (error: unknown) {
      console.error(
        'Failed to upload property images:',
        error instanceof Error ? error.message : error,
      )
      throw error
    }
  }

  /**
   * Delete a property image (or document) by file ID. Soft-deletes the image
   * record immediately and triggers async S3 cleanup on the backend (#268).
   * Endpoint: DELETE /api/v1/properties/:id/files/:fileId
   */
  async deletePropertyFile(propertyId: string, fileId: string): Promise<void> {
    try {
      await this.client.delete(`/properties/${propertyId}/files/${fileId}`)
    } catch (error: unknown) {
      console.error(
        'Failed to delete property file:',
        error instanceof Error ? error.message : error,
      )
      throw error
    }
  }

  /**
   * Bulk import properties from CSV
   */
  async bulkImportProperties(
    properties: BulkPropertyImportRow[],
  ): Promise<BulkPropertyImportResult> {
    try {
      // Transform bulk import rows to CreatePropertyInput format
      const propertiesToCreate = properties.map((row) => {
        // Parse amenities (pipe-separated string to feature flags)
        const amenitiesList = row.amenities?.split('|').filter(Boolean) || []
        const features: PropertyFeatures = {
          has_garden: amenitiesList.includes('has_garden'),
          has_pool: amenitiesList.includes('has_pool'),
          has_balcony: amenitiesList.includes('has_balcony'),
          has_terrace: amenitiesList.includes('has_terrace'),
          has_elevator: amenitiesList.includes('has_elevator'),
          has_security: amenitiesList.includes('has_security'),
          has_air_conditioning: amenitiesList.includes('has_air_conditioning'),
          has_central_heating: amenitiesList.includes('has_central_heating'),
          has_fireplace: amenitiesList.includes('has_fireplace'),
          has_storage: amenitiesList.includes('has_storage'),
          pet_friendly: amenitiesList.includes('pet_friendly'),
          accessible_design: amenitiesList.includes('accessible_design'),
        }

        // Parse utilities (pipe-separated string to utility flags)
        const utilitiesList = row.utilities?.split('|').filter(Boolean) || []
        const utilities: PropertyUtilities = {
          electricity: utilitiesList.includes('electricity'),
          water: utilitiesList.includes('water'),
          gas: utilitiesList.includes('gas'),
          internet: utilitiesList.includes('internet'),
          cable_tv: utilitiesList.includes('cable_tv'),
          waste_collection: utilitiesList.includes('waste_collection'),
        }

        const propertyData: Record<string, unknown> = {
          title: row.title || '',
          description: row.description || '',
          property_type: row.property_type as PropertyType,
          property_status: row.property_status as PropertyStatus,
          owner_id: row.owner_id || '',
          address: {
            street: row.address_street || '',
            city: row.address_city || '',
            district: row.address_district || '',
            country: row.address_country || '',
          },
          neighborhood: row.neighborhood || '',
          city: row.address_city || '',
          region: row.address_region || row.address_city || '',
          country: row.address_country || '',
          characteristics: {
            total_area: row.total_area,
            living_area: row.living_area || row.total_area,
            land_area: row.land_area || 0,
            bedrooms: row.bedrooms || 0,
            bathrooms: row.bathrooms || 0,
            floors: row.floors || 1,
            parking_spaces: row.parking_spaces || 0,
            condition: row.condition || 'good',
            furnishing:
              (row.furnishing === 'furnished' ? 'fully_furnished' : row.furnishing) ||
              'unfurnished',
            features,
            utilities,
          },
        }

        // Add optional fields
        if (row.purchase_price) {
          propertyData.purchase_price = {
            amount: row.purchase_price,
            currency: row.currency || 'XOF',
          }
          propertyData.current_value = {
            amount: row.purchase_price,
            currency: row.currency || 'XOF',
          }
        }

        // Add document metadata if available
        if (row.notes || row.has_title_deed) {
          propertyData.metadata = {
            notes: row.notes,
            import_date: new Date().toISOString(),
            is_draft: row.is_draft,
            documents: {
              has_title_deed: row.has_title_deed === 'yes',
              has_survey_plan: row.has_survey_plan === 'yes',
              has_building_permit: row.has_building_permit === 'yes',
              has_occupancy_certificate: row.has_occupancy_certificate === 'yes',
              has_property_tax_receipt: row.has_property_tax_receipt === 'yes',
              has_insurance_policy: row.has_insurance_policy === 'yes',
            },
          }
        }

        return propertyData as unknown as CreatePropertyInput
      })

      const response = await this.client.post<ApiResponse<BulkPropertyImportResult>>(
        '/properties/bulk-import',
        { properties: propertiesToCreate },
      )
      return response.data.data
    } catch (error: unknown) {
      console.error(
        'Failed to bulk import properties:',
        error instanceof Error ? error.message : error,
      )
      throw error
    }
  }

  /**
   * Upload a document to a property
   * @param propertyId The property ID
   * @param documentFile The document file to upload
   * @param documentType The type of document (e.g., 'title_deed', 'survey_plan', etc.)
   * @param title Optional title for the document
   */
  async uploadPropertyDocument(
    propertyId: string,
    documentFile: File,
    documentType: string,
    title?: string,
  ): Promise<ApiResponse<unknown>> {
    try {
      const formData = new FormData()
      formData.append('document', documentFile) // Changed from 'file' to 'document'
      formData.append('document_type', documentType)
      if (title) {
        formData.append('title', title)
      }

      const response = await this.client.post(`/properties/${propertyId}/documents`, formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      })

      return response.data
    } catch (error: unknown) {
      console.error(
        'Failed to upload property document:',
        error instanceof Error ? error.message : error,
      )
      throw error
    }
  }

  /**
   * Get all documents for a property
   * @param propertyId The property ID
   */
  async getPropertyDocuments(propertyId: string): Promise<ApiResponse<unknown>> {
    try {
      const response = await this.client.get(`/properties/${propertyId}/documents`)
      return response.data
    } catch (error: unknown) {
      console.error(
        'Failed to get property documents:',
        error instanceof Error ? error.message : error,
      )
      throw error
    }
  }
}

export const propertyApi = new PropertyApiService()
