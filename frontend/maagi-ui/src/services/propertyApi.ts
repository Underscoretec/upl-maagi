import { matchesSearch } from '@/utils/searchKey'
import { createApiClient, uploadFiles, buildQueryParams, handleApiResponse, type MAAGIApiError } from './apiClient'
import { getDefaultCurrency } from '@/utils/currency'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse, BaseFilters } from '@/types/api'
import type {
  Property,
  CreatePropertyRequest,
  UpdatePropertyRequest,
  PropertyFilters,
  PropertyListResponse,
  PropertyImage,
  PropertyCodeValidation,
  Unit,
  CreateUnitRequest
} from '@/types/property'
// Note: useAuthStore import removed — token resolution moved to render-time utility (see utils/fileUrl.ts)

class PropertyApiService {
  private client: AxiosInstance

  constructor() {
    // Use the standardized API client
    this.client = createApiClient({
      timeout: 15000 // Longer timeout for file uploads
    })
  }

  // Legacy compatibility methods (now handled by API client)
  setAuthToken(token: string) {
    // Token management is now handled by the standardized API client
    console.warn('setAuthToken is deprecated - token management is automatic')
  }

  clearAuthToken() {
    // Token management is now handled by the standardized API client
    console.warn('clearAuthToken is deprecated - token management is automatic')
  }

  // Helper method to parse address that might be a JSON string or object
  private parseAddress(address: any): any {
    if (!address) return null
    
    // If it's already an object, return it
    if (typeof address === 'object' && address !== null) {
      return address
    }
    
    // If it's a JSON string, try to parse it
    if (typeof address === 'string') {
      try {
        const parsed = JSON.parse(address)
        return typeof parsed === 'object' ? parsed : null
      } catch (e) {
        // If parsing fails, treat it as a simple street address
        return { street: address }
      }
    }
    
    return null
  }

  // Transform backend property response to frontend Property interface
  private transformBackendProperty(backendProperty: any): Property {
    // Debug logging to see what we're receiving
    console.log('Backend property data:', {
      id: backendProperty.id,
      property_code: backendProperty.property_code,
      propertyCode: backendProperty.propertyCode,
      title: backendProperty.title
    })
    
    return {
      id: backendProperty.id || '',
      propertyCode: backendProperty.property_code || backendProperty.propertyCode,
      propertyCodeVersion: backendProperty.property_code_version || backendProperty.propertyCodeVersion,
      title: backendProperty.title || 'Untitled Property',
      description: backendProperty.description || '',
      type: backendProperty.property_type || 'apartment',
      status: backendProperty.property_status || 'draft',
      price: backendProperty.current_value?.amount || 0,
      currency: backendProperty.current_value?.currency || getDefaultCurrency(),
      ownerId: backendProperty.owner_id || '',
      ownerName: backendProperty.owner_name || backendProperty.ownerName,
      ownerSalutation: backendProperty.owner_salutation || undefined,
      address: this.parseAddress(backendProperty.address)?.street || '',
      city: this.parseAddress(backendProperty.address)?.city || backendProperty.city || '',
      region: this.parseAddress(backendProperty.address)?.region || backendProperty.region || '',
      neighborhood: backendProperty.neighborhood || '',
      district: this.parseAddress(backendProperty.address)?.district || backendProperty.district || '',
      postalCode: this.parseAddress(backendProperty.address)?.postal_code || '',
      bedrooms: backendProperty.characteristics?.bedrooms || 0,
      bathrooms: backendProperty.characteristics?.bathrooms || 0,
      area: backendProperty.characteristics?.total_area || 0,
      yearBuilt: backendProperty.characteristics?.year_built || 0,
      images: backendProperty.images?.map((img: any) => ({
        id: img.id,
        url: img.image_url || '',
        filename: img.file_name,
        caption: img.description,
        alt: img.title,
        title: img.title,
        description: img.description,
        thumbnailUrl: img.thumbnail_url || undefined,
        size: img.file_size,
        uploadedAt: img.uploaded_at,
        isPrimary: img.is_primary,
        order: img.sort_order
      })) || [],
      documents: backendProperty.documents?.map((doc: any) => ({
        id: doc.id,
        name: doc.title,
        filename: doc.file_name,
        url: doc.file_url,
        mimeType: doc.mime_type,
        type: doc.document_type,
        size: doc.file_size,
        description: doc.title,
        uploadedAt: doc.uploaded_at,
        updatedAt: doc.updated_at || doc.uploaded_at
      })) || [],
      characteristics: {
        hasParking: backendProperty.characteristics?.parking_spaces > 0 || false,
        hasGarden: backendProperty.characteristics?.features?.has_garden || false,
        hasBalcony: backendProperty.characteristics?.features?.has_balcony || false,
        hasPool: backendProperty.characteristics?.features?.has_pool || false,
        hasElevator: backendProperty.characteristics?.features?.has_elevator || false,
        hasAirConditioning: backendProperty.characteristics?.features?.has_air_conditioning || false,
        hasHeating: backendProperty.characteristics?.features?.has_central_heating || false,
        hasFireplace: backendProperty.characteristics?.features?.has_fireplace || false,
        hasBasement: false,
        hasAttic: false,
        floor: backendProperty.characteristics?.floors || null,
        totalFloors: backendProperty.characteristics?.floors || null,
        furnished: backendProperty.characteristics?.furnishing !== 'unfurnished'
      },
      tenantId: backendProperty.tenant_id || '',
      createdAt: backendProperty.created_at || new Date().toISOString(),
      updatedAt: backendProperty.updated_at || new Date().toISOString(),
      createdBy: backendProperty.created_by || '',
      // Multi-unit property fields
      isMultiUnit: backendProperty.is_multi_unit || backendProperty.isMultiUnit || false,
      ownershipModel: backendProperty.ownership_model || backendProperty.ownershipModel || 'single_owner',
      totalUnits: backendProperty.total_units || backendProperty.totalUnits
    }
  }

  // Property CRUD operations
  async getProperties(filters?: PropertyFilters): Promise<PropertyListResponse> {
    try {
      const queryParams = buildQueryParams(filters || {})
      const response = await this.client.get<ApiResponse<any>>(`/properties?${queryParams}`)
      
      // Handle standardized backend response with data envelope
      const backendData = handleApiResponse(response)
      
      // Transform backend properties to frontend format
      const transformedProperties = (backendData.items || backendData.properties || []).map(this.transformBackendProperty.bind(this))
      
      return {
        properties: transformedProperties,
        total: backendData.total || 0,
        page: backendData.page || 1,
        limit: backendData.page_size || 20
      }
    } catch (error: any) {
      console.error('Failed to fetch properties:', error)
      throw error
    }
  }

  async getProperty(id: string): Promise<Property> {
    try {
      const response = await this.client.get<ApiResponse<any>>(`/properties/${id}`)
      
      // Handle standardized backend response with data envelope
      const responseData = handleApiResponse(response)
      
      // The API returns the property nested under 'property' key
      const propertyData = responseData.property || responseData
      
      return this.transformBackendProperty.bind(this)(propertyData)
    } catch (error: any) {
      console.error('Failed to fetch property:', error)
      throw error
    }
  }

  async createProperty(propertyData: CreatePropertyRequest): Promise<Property> {
    try {
      const { images, address, city, region, postalCode, ownerId, units, ...otherFields } = propertyData

      // Validate that ownerId is provided (required except for unit_ownership model)
      const isUnitOwnership = otherFields.isMultiUnit && otherFields.ownershipModel === 'unit_ownership'
      if (!ownerId && !isUnitOwnership) {
        throw new Error('Property owner must be selected')
      }

      // Transform the request to match backend structure
      const backendPayload: Record<string, any> = {
        ...otherFields,
        property_type: otherFields.type,
        property_status: otherFields.status,
        city: city,
        region: region,
        country: 'Senegal',
        current_value: {
          amount: otherFields.price,
          currency: otherFields.currency
        },
        address: {
          street: address,
          city: city,
          region: region,
          postal_code: postalCode,
          country: 'Senegal'
        },
        characteristics: {
          bedrooms: otherFields.bedrooms,
          bathrooms: Math.ceil(otherFields.bathrooms), // Convert to integer (round up for half baths)
          total_area: otherFields.area,
          year_built: otherFields.yearBuilt,
          parking_spaces: otherFields.characteristics?.hasParking ? 1 : 0,
          features: {
            has_garden: otherFields.characteristics?.hasGarden || false,
            has_balcony: otherFields.characteristics?.hasBalcony || false,
            has_pool: otherFields.characteristics?.hasPool || false,
            has_elevator: otherFields.characteristics?.hasElevator || false,
            has_air_conditioning: otherFields.characteristics?.hasAirConditioning || false,
            has_central_heating: otherFields.characteristics?.hasHeating || false,
            has_fireplace: otherFields.characteristics?.hasFireplace || false
          },
          floors: otherFields.characteristics?.floor || null,
          furnishing: otherFields.characteristics?.furnished ? 'furnished' : 'unfurnished'
        },
        // Only include owner_id if provided (optional for unit_ownership model)
        ...(ownerId ? { owner_id: ownerId } : {}),
        // Multi-unit property fields
        is_multi_unit: otherFields.isMultiUnit || false,
        ownership_model: otherFields.ownershipModel || 'single_owner'
      }

      // Remove frontend-specific fields
      delete (backendPayload as any).type
      delete (backendPayload as any).status
      delete (backendPayload as any).price
      delete (backendPayload as any).currency
      delete (backendPayload as any).bedrooms
      delete (backendPayload as any).bathrooms
      delete (backendPayload as any).isMultiUnit
      delete (backendPayload as any).ownershipModel
      delete (backendPayload as any).area
      delete (backendPayload as any).yearBuilt
      delete (backendPayload as any).units // Units are created separately

      let createdProperty: Property

      if (images && images.length > 0) {
        // Create FormData for multipart upload
        const formData = new FormData()

        // Add property data
        Object.entries(backendPayload).forEach(([key, value]) => {
          if (typeof value === 'object' && value !== null) {
            formData.append(key, JSON.stringify(value))
          } else if (value !== undefined && value !== null) {
            formData.append(key, value.toString())
          }
        })

        // Add images
        images.forEach((file) => {
          formData.append('images', file)
        })

        const response = await this.client.post<ApiResponse<any>>('/properties', formData, {
          headers: {
            'Content-Type': 'multipart/form-data',
          },
          timeout: 60000 // Extended timeout for uploads
        })

        // Handle standardized backend response with data envelope
        const responseData = handleApiResponse(response)
        if (responseData.property) {
          createdProperty = this.transformBackendProperty.bind(this)(responseData.property)
        } else {
          createdProperty = this.transformBackendProperty.bind(this)(responseData)
        }
      } else {
        // JSON request for properties without images
        const response = await this.client.post<ApiResponse<any>>('/properties', backendPayload)

        // Handle standardized backend response with data envelope
        const responseData = handleApiResponse(response)
        console.log('Property creation response:', responseData)
        if (responseData.property) {
          createdProperty = this.transformBackendProperty.bind(this)(responseData.property)
        } else {
          createdProperty = this.transformBackendProperty.bind(this)(responseData)
        }
      }

      // If this is a multi-unit property with units, create them via bulk API
      if (otherFields.isMultiUnit && units && units.length > 0) {
        try {
          console.log('Creating units for multi-unit property:', createdProperty.id)
          await this.bulkCreateUnits(createdProperty.id, units)
          console.log('Units created successfully')
        } catch (unitError: any) {
          console.error('Failed to create units:', unitError)
          // Property was created, but units failed - don't throw, just log
          // The property is still valid, units can be added later
        }
      }

      return createdProperty
    } catch (error: any) {
      console.error('Failed to create property:', error)
      throw error
    }
  }

  /**
   * Create multiple units for a property in bulk
   */
  async bulkCreateUnits(propertyId: string, units: Partial<CreateUnitRequest>[]): Promise<Unit[]> {
    try {
      // Transform frontend unit data to backend format
      const backendUnits = units.map(unit => ({
        unit_number: unit.unitNumber || '',
        unit_type: unit.unitType || 'apartment',
        status: unit.status || 'available',
        floor_number: unit.floor,
        total_area: unit.area,
        bedrooms: unit.bedrooms || 0,
        bathrooms: unit.bathrooms || 0,
        furnishing: unit.furnishing || 'unfurnished',
        description: unit.description || '',
        owner_id: unit.ownerId || undefined,
        market_rent: unit.marketRent ? {
          amount: unit.marketRent.amount,
          currency: unit.marketRent.currency || getDefaultCurrency()
        } : undefined
      }))

      const response = await this.client.post<ApiResponse<any>>(
        `/properties/${propertyId}/units/bulk`,
        { units: backendUnits }
      )

      const responseData = handleApiResponse(response)
      console.log('Bulk units creation response:', responseData)

      // Transform response units to frontend format
      const createdUnits = responseData.units || responseData.data?.units || []
      return createdUnits.map((unit: any) => this.transformBackendUnit(unit))
    } catch (error: any) {
      console.error('Failed to bulk create units:', error)
      throw error
    }
  }

  /**
   * Transform backend unit data to frontend Unit interface
   */
  private transformBackendUnit(backendUnit: any): Unit {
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
      marketRent: backendUnit.market_rent ? {
        amount: backendUnit.market_rent.amount || 0,
        currency: backendUnit.market_rent.currency || getDefaultCurrency()
      } : undefined,
      description: backendUnit.description || '',
      furnishing: backendUnit.furnishing || 'unfurnished',
      ownerId: backendUnit.owner_id || backendUnit.ownerId,
      ownerName: backendUnit.owner_name || backendUnit.ownerName,
      ownerSalutation: backendUnit.owner_salutation || undefined,
      currentLeaseId: backendUnit.current_lease_id || backendUnit.currentLeaseId,
      currentRenterId: backendUnit.current_renter_id || backendUnit.currentRenterId,
      currentRenterName: backendUnit.current_renter_name || backendUnit.currentRenterName,
      currentRenterSalutation: backendUnit.current_renter_salutation || undefined,
      createdAt: backendUnit.created_at || backendUnit.createdAt || new Date().toISOString(),
      updatedAt: backendUnit.updated_at || backendUnit.updatedAt || new Date().toISOString()
    }
  }

  async updateProperty(propertyData: UpdatePropertyRequest): Promise<Property> {
    console.log('PropertyAPI updateProperty called with:', propertyData)
    try {
      const { id, images, ...updateFields } = propertyData
      console.log('Extracted id:', id)
      console.log('Extracted images:', images)
      console.log('Update fields:', updateFields)
      
      if (images && images.length > 0) {
        // Create FormData for multipart upload
        const formData = new FormData()
        
        // Transform updateFields for backend
        const backendUpdateFields = { ...updateFields }
        
        // Transform ownerId to owner_id for backend
        if (backendUpdateFields.ownerId) {
          backendUpdateFields.owner_id = backendUpdateFields.ownerId
          delete backendUpdateFields.ownerId
        }
        
        // Transform address fields to backend structure
        if (backendUpdateFields.address !== undefined || 
            backendUpdateFields.city !== undefined || 
            backendUpdateFields.region !== undefined || 
            backendUpdateFields.postalCode !== undefined) {
          backendUpdateFields.address = {
            street: backendUpdateFields.address || '',
            city: backendUpdateFields.city || '',
            region: backendUpdateFields.region || '',
            postal_code: backendUpdateFields.postalCode || '',
            country: 'Senegal'
          }
          // Remove frontend address fields
          delete backendUpdateFields.city
          delete backendUpdateFields.region
          delete backendUpdateFields.postalCode
        }
        
        // Add update data
        Object.entries(backendUpdateFields).forEach(([key, value]) => {
          if (key === 'characteristics') {
            formData.append(key, JSON.stringify(value))
          } else if (value !== undefined && value !== null) {
            formData.append(key, value.toString())
          }
        })
        
        // Add new images
        images.forEach((file) => {
          formData.append('images', file)
        })

        const response = await this.client.put<ApiResponse<any>>(`/properties/${id}`, formData, {
          headers: {
            'Content-Type': 'multipart/form-data',
          },
          timeout: 60000
        })
        const responseData = handleApiResponse(response)
        if (responseData.property) {
          return this.transformBackendProperty.bind(this)(responseData.property)
        } else {
          return this.transformBackendProperty.bind(this)(responseData)
        }
      } else {
        // JSON request for updates without images
        // Transform for backend structure
        const backendUpdateFields = { ...updateFields }
        
        // Transform ownerId to owner_id for backend
        if (backendUpdateFields.ownerId) {
          backendUpdateFields.owner_id = backendUpdateFields.ownerId
          delete backendUpdateFields.ownerId
        }
        
        // Transform address fields to backend structure
        if (backendUpdateFields.address !== undefined || 
            backendUpdateFields.city !== undefined || 
            backendUpdateFields.region !== undefined || 
            backendUpdateFields.postalCode !== undefined) {
          backendUpdateFields.address = {
            street: backendUpdateFields.address || '',
            city: backendUpdateFields.city || '',
            region: backendUpdateFields.region || '',
            postal_code: backendUpdateFields.postalCode || '',
            country: 'Senegal'
          }
          // Remove frontend address fields
          delete backendUpdateFields.city
          delete backendUpdateFields.region
          delete backendUpdateFields.postalCode
        }
        
        console.log('Making PUT request to /properties/' + id, 'with data:', backendUpdateFields)
        const response = await this.client.put<ApiResponse<any>>(`/properties/${id}`, backendUpdateFields)
        console.log('API response status:', response.status)
        console.log('API response data:', response.data)
        const responseData = handleApiResponse(response)
        if (responseData.property) {
          return this.transformBackendProperty.bind(this)(responseData.property)
        } else {
          return this.transformBackendProperty.bind(this)(responseData)
        }
      }
    } catch (error: any) {
      console.error('Failed to update property:', error)
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to update property')
    }
  }

  async deleteProperty(id: string): Promise<void> {
    try {
      // Some backends expect a body even for DELETE requests
      // Send an empty object with proper content-type
      const response = await this.client.delete<ApiResponse<void>>(`/properties/${id}`, {
        data: {},
        headers: {
          'Content-Type': 'application/json'
        }
      })
      handleApiResponse(response)
    } catch (error: any) {
      console.error('Failed to delete property:', error)
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to delete property')
    }
  }

  // Image management

  /**
   * Upload a single property image via multipart form data.
   * Backend expects: field 'image' (file), optional 'image_type', 'alt_text', 'is_primary'.
   */
  async uploadPropertyImage(
    propertyId: string,
    image: File,
    options?: { imageType?: string; altText?: string; isPrimary?: boolean },
    onProgress?: (progress: { loaded: number; total: number; percentage: number }) => void
  ): Promise<{ file: any; thumbnail_url: string; image_id: string; is_primary: boolean }> {
    try {
      const formData = new FormData()
      formData.append('image', image)
      if (options?.imageType) formData.append('image_type', options.imageType)
      if (options?.altText) formData.append('alt_text', options.altText)
      if (options?.isPrimary !== undefined) formData.append('is_primary', String(options.isPrimary))

      const response = await this.client.post<ApiResponse<any>>(
        `/properties/${propertyId}/images`,
        formData,
        {
          headers: { 'Content-Type': 'multipart/form-data' },
          timeout: 60000,
          onUploadProgress: (progressEvent) => {
            if (onProgress && progressEvent.total) {
              onProgress({
                loaded: progressEvent.loaded,
                total: progressEvent.total,
                percentage: Math.round((progressEvent.loaded * 100) / progressEvent.total)
              })
            }
          }
        }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) throw error
      throw new Error('Failed to upload image')
    }
  }

  /**
   * Upload multiple property images sequentially.
   * Each image is uploaded individually via the multipart endpoint.
   */
  async uploadPropertyImages(
    propertyId: string,
    images: File[],
    onProgress?: (progress: { loaded: number; total: number; percentage: number }) => void
  ): Promise<PropertyImage[]> {
    const results: PropertyImage[] = []
    for (let i = 0; i < images.length; i++) {
      const result = await this.uploadPropertyImage(
        propertyId,
        images[i],
        { isPrimary: i === 0 && results.length === 0 },
        onProgress
      )
      results.push({
        id: result.image_id,
        url: result.file?.storage_url || result.file?.url || '',
        filename: images[i].name,
        thumbnailUrl: result.thumbnail_url,
        isPrimary: result.is_primary,
        order: i
      })
    }
    return results
  }

  /**
   * Get all images for a property.
   * Backend: GET /properties/:id/images/list
   */
  async getPropertyImages(propertyId: string): Promise<{ images: any[]; count: number }> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `/properties/${propertyId}/images/list`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) throw error
      throw new Error('Failed to get property images')
    }
  }

  /**
   * Get all documents for a property.
   * Backend: GET /properties/:id/documents/list
   */
  async getPropertyDocuments(propertyId: string): Promise<{ documents: any[]; count: number }> {
    try {
      const response = await this.client.get<ApiResponse<any>>(
        `/properties/${propertyId}/documents/list`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) throw error
      throw new Error('Failed to get property documents')
    }
  }

  /**
   * Delete a property file (image or document).
   * Backend: DELETE /properties/:id/files/:fileId
   */
  async deletePropertyFile(propertyId: string, fileId: string): Promise<void> {
    try {
      await this.client.delete(`/properties/${propertyId}/files/${fileId}`)
    } catch (error: any) {
      if (error instanceof Error) throw error
      throw new Error('Failed to delete property file')
    }
  }

  /** @deprecated Use deletePropertyFile instead */
  async deletePropertyImage(propertyId: string, imageId: string): Promise<void> {
    return this.deletePropertyFile(propertyId, imageId)
  }

  async updateImageOrder(propertyId: string, imageIds: string[]): Promise<void> {
    try {
      await this.client.put(`/properties/${propertyId}/images/reorder`, { imageIds })
      // Reorder successful, no need to handle response data
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to reorder images')
    }
  }

  async setPrimaryImage(propertyId: string, imageId: string): Promise<void> {
    try {
      await this.client.patch(`/properties/${propertyId}/images/${imageId}/primary`)
      // Set primary successful, no need to handle response data
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to set primary image')
    }
  }

  // Property status management
  async updatePropertyStatus(id: string, status: string, reason?: string): Promise<Property> {
    try {
      const response = await this.client.patch<ApiResponse<any>>(`/properties/${id}/status`, { 
        status,
        reason 
      })
      const responseData = handleApiResponse(response)
      if (responseData.property) {
        return this.transformBackendProperty(responseData.property)
      } else {
        return this.transformBackendProperty(responseData)
      }
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to update property status')
    }
  }

  // Owner property statistics
  async getOwnerPropertyStats(ownerId: string): Promise<{
    owner_id: string
    total_properties: number
    active_properties: number
    occupied_properties: number
    total_units: number
    rented_units: number
    available_units: number
    occupancy_rate: number
    for_sale_count: number
    for_rent_count: number
    total_value: number
    currency: string
  }> {
    try {
      const response = await this.client.get<ApiResponse<any>>(`/properties/owner/${ownerId}/stats`)
      const responseData = handleApiResponse(response)
      return responseData
    } catch (error: any) {
      console.error('Failed to get owner property stats:', error)
      // Return empty stats on error
      return {
        owner_id: ownerId,
        total_properties: 0,
        active_properties: 0,
        occupied_properties: 0,
        total_units: 0,
        rented_units: 0,
        available_units: 0,
        occupancy_rate: 0,
        for_sale_count: 0,
        for_rent_count: 0,
        total_value: 0,
        currency: getDefaultCurrency()
      }
    }
  }

  // Search and filtering helpers
  async getPropertyTypes(): Promise<{ value: string; label: string }[]> {
    return [
      { value: 'apartment', label: 'Apartment' },
      { value: 'house', label: 'House' },
      { value: 'commercial', label: 'Commercial' },
      { value: 'land', label: 'Land' },
      { value: 'office', label: 'Office' },
      { value: 'warehouse', label: 'Warehouse' },
      { value: 'retail', label: 'Retail' }
    ]
  }

  async getPropertyStatuses(): Promise<{ value: string; label: string }[]> {
    return [
      { value: 'available', label: 'Available' },
      { value: 'sold', label: 'Sold' },
      { value: 'rented', label: 'Rented' },
      { value: 'maintenance', label: 'Under Maintenance' },
      { value: 'pending', label: 'Pending' },
      { value: 'draft', label: 'Draft' }
    ]
  }

  async getCities(): Promise<string[]> {
    try {
      const response = await this.client.get('/properties/cities')
      return response.data
    } catch (error) {
      console.warn('Cities API call failed, returning empty array for demo')
      return []
    }
  }

  async getRegions(): Promise<string[]> {
    try {
      const response = await this.client.get('/properties/regions')
      return response.data
    } catch (error) {
      console.warn('Regions API call failed, returning empty array for demo')
      return []
    }
  }

  // Property Code operations
  async findByPropertyCode(code: string): Promise<Property> {
    try {
      const response = await this.client.get<ApiResponse<any>>(`/properties/codes/${code}`)
      const responseData = handleApiResponse(response)
      const propertyData = responseData.property || responseData
      return this.transformBackendProperty(propertyData)
    } catch (error: any) {
      console.error('Failed to find property by code:', error)
      throw error
    }
  }

  async validatePropertyCode(code: string): Promise<PropertyCodeValidation> {
    try {
      const response = await this.client.post<ApiResponse<any>>('/properties/codes/validate', { code })
      const responseData = handleApiResponse(response)
      return {
        code: responseData.code || code,
        isValid: responseData.is_valid || responseData.isValid || false,
        formatDetected: responseData.format_detected || responseData.formatDetected || false,
        version: responseData.version || 0,
        details: responseData.details ? {
          tenantPrefix: responseData.details.tenant_prefix || responseData.details.tenantPrefix || '',
          propertySuffix: responseData.details.property_suffix || responseData.details.propertySuffix || '',
          checksum: responseData.details.checksum || '',
          checksumValid: responseData.details.checksum_valid || responseData.details.checksumValid,
          formatName: responseData.details.format_name || responseData.details.formatName || '',
          formatPattern: responseData.details.format_pattern || responseData.details.formatPattern || '',
          length: responseData.details.length || 0,
          supportsChecksum: responseData.details.supports_checksum || responseData.details.supportsChecksum || false
        } : undefined,
        errors: responseData.errors || [],
        warnings: responseData.warnings || []
      }
    } catch (error: any) {
      console.error('Failed to validate property code:', error)
      // Return a basic validation response for offline/error scenarios
      return {
        code,
        isValid: false,
        formatDetected: false,
        version: 0,
        errors: ['Validation service unavailable']
      }
    }
  }

  async generatePropertyCode(tenantId: string, propertyId: string): Promise<{ propertyCode: string; version: number; details: any }> {
    try {
      // Property ID is now in the URL path, not request body
      const response = await this.client.post<ApiResponse<any>>(`/properties/${propertyId}/codes/generate`, {
        // tenant_id can be sent in body or will be extracted from auth context
        tenant_id: tenantId
      })
      const responseData = handleApiResponse(response)
      return {
        propertyCode: responseData.property_code || responseData.propertyCode || '',
        version: responseData.version || 2,
        details: responseData.details || {}
      }
    } catch (error: any) {
      console.error('Failed to generate property code:', error)
      throw error
    }
  }

  // Bulk operations
  async bulkUpdateProperties(request: {
    propertyIds: string[]
    updates: {
      status?: string
      rentAdjustment?: number
      [key: string]: any
    }
  }): Promise<{ success: number; failed: number; errors: any[] }> {
    try {
      const response = await this.client.post<ApiResponse<any>>('/properties/bulk/update', {
        property_ids: request.propertyIds,
        updates: request.updates
      })
      const responseData = handleApiResponse(response)
      return {
        success: responseData.success_count || 0,
        failed: responseData.failed_count || 0,
        errors: responseData.errors || []
      }
    } catch (error: any) {
      console.error('Failed to bulk update properties:', error)
      throw error
    }
  }

  async bulkDeleteProperties(request: {
    propertyIds: string[]
    force?: boolean
  }): Promise<{ success: number; failed: number; errors: any[] }> {
    try {
      const response = await this.client.post<ApiResponse<any>>('/properties/bulk/delete', {
        property_ids: request.propertyIds,
        force: request.force || false
      })
      const responseData = handleApiResponse(response)
      return {
        success: responseData.success_count || 0,
        failed: responseData.failed_count || 0,
        errors: responseData.errors || []
      }
    } catch (error: any) {
      console.error('Failed to bulk delete properties:', error)
      throw error
    }
  }

  /**
   * Export all properties as CSV for lease import preparation.
   *
   * Passes `?include_all_statuses=true` so terminated / sold / inactive
   * properties are included — required for the legacy-migration owner
   * bundle (an owner whose properties are all in a non-managed status
   * would otherwise be invisible to the resolver). The default UI list
   * view continues to hide those; export is the only consumer that needs
   * the full set.
   */
  async exportPropertiesCSV(): Promise<Blob> {
    const response = await this.client.get('/properties/export', {
      params: { include_all_statuses: true },
      responseType: 'blob',
    })
    return response.data
  }

  /**
   * Fetch all units for a property (used by PropertySelectorModal to show
   * unit-level selection for multi-unit properties).
   */
  async getPropertyUnits(propertyId: string): Promise<Unit[]> {
    try {
      const response = await this.client.get<ApiResponse<any>>(`/properties/${propertyId}/units`)
      const responseData = handleApiResponse(response)
      const rawUnits: any[] = responseData.units || responseData.data?.units || responseData || []
      return rawUnits.map(this.transformBackendUnit.bind(this))
    } catch (error: any) {
      console.error('Failed to fetch units for property', propertyId, error)
      return []
    }
  }

  // Mock data methods for demo purposes
  private getMockPropertyListResponse(filters?: PropertyFilters): PropertyListResponse {
    const mockProperties = this.getMockProperties()
    let filteredProperties = mockProperties

    // Apply filters
    if (filters) {
      if (filters.type) {
        filteredProperties = filteredProperties.filter(p => p.type === filters.type)
      }
      if (filters.status) {
        filteredProperties = filteredProperties.filter(p => p.status === filters.status)
      }
      if (filters.city) {
        filteredProperties = filteredProperties.filter(p => 
          matchesSearch(p.city, filters.city)
        )
      }
      if (filters.minPrice && filters.maxPrice) {
        filteredProperties = filteredProperties.filter(p => 
          p.price >= filters.minPrice! && p.price <= filters.maxPrice!
        )
      }
      if (filters.search) {
        const search = filters.search.toLowerCase()
        filteredProperties = filteredProperties.filter(p => 
          matchesSearch(p.title, search) ||
          matchesSearch(p.description, search) ||
          matchesSearch(p.city, search)
        )
      }
    }

    // Apply pagination
    const page = (filters as any)?.page || 1
    const limit = (filters as any)?.limit || 10
    const start = (page - 1) * limit
    const end = start + limit
    const paginatedProperties = filteredProperties.slice(start, end)

    return {
      properties: paginatedProperties,
      total: filteredProperties.length,
      page,
      limit
    }
  }

  private getMockProperty(id: string): Property {
    const properties = this.getMockProperties()
    // Check if we have a property with matching ID, otherwise create one with the requested ID
    const foundProperty = properties.find(p => p.id === id)
    if (foundProperty) {
      return foundProperty
    }
    
    // Create a mock property with the specific ID requested
    return {
      id: id,
      propertyCode: 'ABC12-XY345-K',
      propertyCodeVersion: 2,
      title: 'Modern Downtown Property (Demo)',
      description: 'Demo property for development and testing purposes',
      type: 'apartment',
      status: 'available',
      price: 2500,
      currency: getDefaultCurrency(),
      area: 1200,
      bedrooms: 2,
      bathrooms: 2,
      address: '123 Main Street',
      city: 'Dakar',
      region: 'Dakar',
      postalCode: '10001',
      yearBuilt: 2018,
      images: [
        {
          id: 'img-1',
          filename: 'living-room.jpg',
          url: 'https://images.unsplash.com/photo-1545324418-cc1a3fa10c00?w=800',
          alt: 'Living room',
          isPrimary: true,
          order: 1
        }
      ],
      characteristics: {
        furnished: true,
        hasParking: true,
        hasGarden: false,
        hasPool: false,
        hasElevator: true,
        hasBalcony: true,
        hasAirConditioning: true,
        hasHeating: true,
        hasFireplace: false,
        hasBasement: false,
        hasAttic: false,
        floor: 5,
        totalFloors: 12
      },
      documents: [],
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      createdBy: 'demo-user',
      tenantId: 'demo-tenant'
    }
  }

  private getMockProperties(): Property[] {
    return [
      {
        id: 'prop-1',
        propertyCode: 'ABC12-XY345-K',
        propertyCodeVersion: 2,
        title: 'Modern Downtown Apartment',
        description: 'Beautiful 2-bedroom apartment in the heart of downtown with stunning city views',
        type: 'apartment',
        status: 'available',
        price: 2500,
        currency: getDefaultCurrency(),
        area: 1200,
        bedrooms: 2,
        bathrooms: 2,
        address: '123 Main Street',
        city: 'New York',
        region: 'NY',
        postalCode: '10001',
        yearBuilt: 2018,
        images: [
          {
            id: 'img-1',
            filename: 'living-room.jpg',
            url: 'https://images.unsplash.com/photo-1545324418-cc1a3fa10c00?w=800',
            alt: 'Living room',
            isPrimary: true,
            order: 1
          }
        ],
        characteristics: {
          furnished: true,
          hasParking: true,
          hasGarden: false,
          hasPool: false,
          hasElevator: true,
          hasBalcony: true,
          hasAirConditioning: true,
          hasHeating: true,
          hasFireplace: false,
          hasBasement: false,
          hasAttic: false,
          floor: 5,
          totalFloors: 12,
          energyRating: 'A'
        },
        documents: [],
        createdAt: '2024-01-01T00:00:00Z',
        updatedAt: '2024-01-15T00:00:00Z',
        createdBy: 'user-1',
        tenantId: 'tenant-1'
      },
      {
        id: 'prop-2',
        propertyCode: 'DEF34-ZW567-M',
        propertyCodeVersion: 2,
        title: 'Suburban Family House',
        description: 'Spacious 4-bedroom family house with large garden and garage',
        type: 'house',
        status: 'rented',
        price: 3200,
        currency: getDefaultCurrency(),
        area: 2400,
        bedrooms: 4,
        bathrooms: 3,
        address: '456 Oak Avenue',
        city: 'Los Angeles',
        region: 'CA',
        postalCode: '90210',
        yearBuilt: 2015,
        images: [
          {
            id: 'img-2',
            filename: 'house-exterior.jpg',
            url: 'https://images.unsplash.com/photo-1564013799919-ab600027ffc6?w=800',
            alt: 'House exterior',
            isPrimary: true,
            order: 1
          }
        ],
        characteristics: {
          furnished: false,
          hasParking: true,
          hasGarden: true,
          hasPool: true,
          hasElevator: false,
          hasBalcony: false,
          hasAirConditioning: true,
          hasHeating: true,
          hasFireplace: true,
          hasBasement: true,
          hasAttic: false,
          floor: 1,
          totalFloors: 2,
          energyRating: 'B'
        },
        documents: [],
        createdAt: '2024-01-02T00:00:00Z',
        updatedAt: '2024-01-10T00:00:00Z',
        createdBy: 'user-2',
        tenantId: 'tenant-1'
      },
      {
        id: 'prop-3',
        propertyCode: 'GHJ56-QA789-P',
        propertyCodeVersion: 2,
        title: 'Downtown Office Space',
        description: 'Premium office space perfect for startups and small businesses',
        type: 'commercial',
        status: 'available',
        price: 5000,
        currency: getDefaultCurrency(),
        area: 1800,
        bedrooms: 0,
        bathrooms: 2,
        address: '789 Business Plaza',
        city: 'Chicago',
        region: 'IL',
        postalCode: '60601',
        yearBuilt: 2020,
        images: [
          {
            id: 'img-3',
            filename: 'office-space.jpg',
            url: 'https://images.unsplash.com/photo-1497366216548-37526070297c?w=800',
            alt: 'Office space',
            isPrimary: true,
            order: 1
          }
        ],
        characteristics: {
          furnished: true,
          hasParking: true,
          hasGarden: false,
          hasPool: false,
          hasElevator: true,
          hasBalcony: false,
          hasAirConditioning: true,
          hasHeating: true,
          hasFireplace: false,
          hasBasement: false,
          hasAttic: false,
          floor: 8,
          totalFloors: 25,
          energyRating: 'A+'
        },
        documents: [],
        createdAt: '2024-01-03T00:00:00Z',
        updatedAt: '2024-01-12T00:00:00Z',
        createdBy: 'user-3',
        tenantId: 'tenant-1'
      }
    ]
  }
}

export const propertyApi = new PropertyApiService()