/**
 * Unit tests for Property API service
 */

import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { propertyApi } from '@/services/propertyApi'
import type { 
  Property, 
  CreatePropertyRequest, 
  UpdatePropertyRequest
} from '@/types/property'

// Use vi.hoisted so the mock instance is available during vi.mock hoisting
const { mockAxiosInstance } = vi.hoisted(() => {
  return {
    mockAxiosInstance: {
      get: vi.fn(),
      post: vi.fn(),
      put: vi.fn(),
      delete: vi.fn(),
      patch: vi.fn(),
      defaults: {
        headers: {
          common: {}
        }
      }
    }
  }
})

// Mock the createApiClient — shares the same mockAxiosInstance
vi.mock('@/services/apiClient', () => {
  return {
    createApiClient: vi.fn(() => mockAxiosInstance),
    uploadFiles: vi.fn(),
    buildQueryParams: vi.fn(() => new URLSearchParams('page=1&limit=10')),
    handleApiResponse: vi.fn((response) => {
      if (response && response.data && response.data.data) {
        return response.data.data
      }
      return response?.data || response
    }),
    MAAGIApiError: class MAAGIApiError extends Error {
      constructor(error: any) {
        super(error.message)
        this.name = 'MAAGIApiError'
      }
    }
  }
})

// Backend (snake_case) shape returned by the API; the service transforms it to Property
const backendProperty = {
  id: 'prop-1',
  title: 'Test Property',
  description: 'A test property',
  property_type: 'apartment',
  property_status: 'available',
  current_value: { amount: 2000, currency: 'USD' },
  owner_id: 'owner-1',
  address: { street: '123 Test St', city: 'Test City', region: 'Test Region', postal_code: '12345' },
  characteristics: {
    bedrooms: 2,
    bathrooms: 1,
    total_area: 1000,
    year_built: 2020,
    parking_spaces: 0,
    features: { has_elevator: true, has_balcony: true, has_air_conditioning: true },
    furnishing: 'furnished'
  },
  tenant_id: 'tenant-1',
  created_at: '2024-01-01T00:00:00Z',
  updated_at: '2024-01-01T00:00:00Z',
  created_by: 'user-1'
}

function expectTransformedProperty(result: Property) {
  expect(result).toMatchObject({
    id: 'prop-1',
    title: 'Test Property',
    type: 'apartment',
    status: 'available',
    price: 2000,
    currency: 'USD',
    ownerId: 'owner-1',
    address: '123 Test St',
    city: 'Test City',
    region: 'Test Region',
    postalCode: '12345',
    bedrooms: 2,
    bathrooms: 1,
    area: 1000,
    yearBuilt: 2020,
    tenantId: 'tenant-1',
    createdBy: 'user-1'
  })
  expect(result.characteristics).toMatchObject({
    furnished: true,
    hasElevator: true,
    hasBalcony: true,
    hasAirConditioning: true,
    hasParking: false
  })
}

describe('PropertyApi Service', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    
    // Reset mock implementations
    mockAxiosInstance.get.mockClear()
    mockAxiosInstance.post.mockClear()
    mockAxiosInstance.put.mockClear()
    mockAxiosInstance.delete.mockClear()
    mockAxiosInstance.patch.mockClear()
    
    // Mock console methods
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    vi.spyOn(console, 'log').mockImplementation(() => {})
    vi.spyOn(console, 'error').mockImplementation(() => {})
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  describe('getProperties', () => {
    it('should get properties successfully', async () => {
      const mockResponse = {
        data: {
          data: { items: [backendProperty], total: 1, page: 1, page_size: 10 }
        }
      }

      mockAxiosInstance.get.mockResolvedValue(mockResponse)

      const result = await propertyApi.getProperties()

      expect(result.total).toBe(1)
      expect(result.page).toBe(1)
      expect(result.limit).toBe(10)
      expect(result.properties).toHaveLength(1)
      expectTransformedProperty(result.properties[0])
    })

    it('should default pagination when the response omits it', async () => {
      mockAxiosInstance.get.mockResolvedValue({ data: { data: { items: [] } } })

      const result = await propertyApi.getProperties()

      expect(result).toEqual({ properties: [], total: 0, page: 1, limit: 20 })
    })

    it('should rethrow when the API fails', async () => {
      mockAxiosInstance.get.mockRejectedValue(new Error('Network error'))

      await expect(propertyApi.getProperties()).rejects.toThrow('Network error')
    })
  })

  describe('getProperty', () => {
    it('should get single property successfully', async () => {
      mockAxiosInstance.get.mockResolvedValue({ data: { data: backendProperty } })

      const result = await propertyApi.getProperty('prop-1')

      expectTransformedProperty(result)
    })

    it('should unwrap a property nested under the property key', async () => {
      mockAxiosInstance.get.mockResolvedValue({ data: { data: { property: backendProperty } } })

      const result = await propertyApi.getProperty('prop-1')

      expectTransformedProperty(result)
    })

    it('should rethrow when the API fails', async () => {
      mockAxiosInstance.get.mockRejectedValue(new Error('Not found'))

      await expect(propertyApi.getProperty('prop-1')).rejects.toThrow('Not found')
    })
  })

  describe('createProperty', () => {
    const createRequest: CreatePropertyRequest = {
      title: 'New Property',
      ownerId: 'owner-1',
      description: 'A new property',
      type: 'house',
      status: 'available',
      price: 3000,
      currency: 'USD',
      address: '456 New St',
      city: 'New City',
      region: 'New Region',
      postalCode: '67890',
      bedrooms: 3,
      bathrooms: 2,
      area: 1500,
      yearBuilt: 2023,
      images: [],
      characteristics: {
        furnished: false,
        hasParking: true,
        hasGarden: true,
        hasPool: false,
        hasElevator: false,
        hasBalcony: false,
        hasAirConditioning: true,
        hasHeating: true,
        hasFireplace: true,
        hasBasement: false,
        hasAttic: false
      }
    }

    it('should create property without images', async () => {
      const mockResponse = {
        data: {
          data: backendProperty
        }
      }
      
      mockAxiosInstance.post.mockResolvedValue(mockResponse)
      
      const result = await propertyApi.createProperty(createRequest)
      
      expectTransformedProperty(result)
    })

    it('should create property with images using FormData', async () => {
      const file = new File(['content'], 'test.jpg', { type: 'image/jpeg' })
      const requestWithImages = { ...createRequest, images: [file] }
      
      const mockResponse = {
        data: {
          data: backendProperty
        }
      }
      
      mockAxiosInstance.post.mockResolvedValue(mockResponse)
      
      const result = await propertyApi.createProperty(requestWithImages)
      
      expectTransformedProperty(result)
    })

    it('should handle create property failure', async () => {
      mockAxiosInstance.post.mockRejectedValue(new Error('Create failed'))
      
      await expect(propertyApi.createProperty(createRequest)).rejects.toThrow('Create failed')
    })

    it('should reject when no owner is selected', async () => {
      const withoutOwner = { ...createRequest, ownerId: undefined }

      await expect(propertyApi.createProperty(withoutOwner as CreatePropertyRequest))
        .rejects.toThrow('Property owner must be selected')
      expect(mockAxiosInstance.post).not.toHaveBeenCalled()
    })
  })

  describe('updateProperty', () => {
    const updateRequest: UpdatePropertyRequest = {
      id: 'prop-1',
      title: 'Updated Property'
    }

    it('should update property without images', async () => {
      const mockResponse = {
        data: {
          data: backendProperty
        }
      }
      
      mockAxiosInstance.put.mockResolvedValue(mockResponse)
      
      const result = await propertyApi.updateProperty(updateRequest)
      
      expectTransformedProperty(result)
    })

    it('should update property with images using FormData', async () => {
      const file = new File(['content'], 'test.jpg', { type: 'image/jpeg' })
      const requestWithImages = { ...updateRequest, images: [file] }
      
      const mockResponse = {
        data: {
          data: backendProperty
        }
      }
      
      mockAxiosInstance.put.mockResolvedValue(mockResponse)
      
      const result = await propertyApi.updateProperty(requestWithImages)
      
      expectTransformedProperty(result)
    })
  })

  describe('deleteProperty', () => {
    it('should delete property successfully', async () => {
      const mockResponse = {
        data: {
          success: true
        }
      }
      
      mockAxiosInstance.delete.mockResolvedValue(mockResponse)
      
      await propertyApi.deleteProperty('prop-1')
      
      // Just expect it doesn't throw
      expect(mockAxiosInstance.delete).toHaveBeenCalled()
    })

    it('should handle delete failure', async () => {
      mockAxiosInstance.delete.mockRejectedValue(new Error('Delete failed'))
      
      await expect(propertyApi.deleteProperty('prop-1')).rejects.toThrow('Delete failed')
    })
  })

  describe('uploadPropertyImages', () => {
    it('should upload images via multipart form data', async () => {
      const files = [new File(['content'], 'test.jpg', { type: 'image/jpeg' })]

      const mockUploadResponse = {
        data: {
          data: {
            file: { id: 'file-1', storage_url: 'https://example.com/test.jpg' },
            thumbnail_url: 'https://example.com/test-thumb.jpg',
            image_id: 'img-1',
            is_primary: true
          }
        }
      }
      mockAxiosInstance.post.mockResolvedValue(mockUploadResponse)

      const result = await propertyApi.uploadPropertyImages('prop-1', files)

      expect(mockAxiosInstance.post).toHaveBeenCalledWith(
        '/properties/prop-1/images',
        expect.any(FormData),
        expect.objectContaining({
          headers: { 'Content-Type': 'multipart/form-data' }
        })
      )
      expect(result).toHaveLength(1)
      expect(result[0].id).toBe('img-1')
    })
  })

  describe('image management', () => {
    it('should delete property file', async () => {
      const mockResponse = {
        data: {
          success: true
        }
      }

      mockAxiosInstance.delete.mockResolvedValue(mockResponse)

      await propertyApi.deletePropertyFile('prop-1', 'file-1')

      expect(mockAxiosInstance.delete).toHaveBeenCalledWith('/properties/prop-1/files/file-1')
    })

    it('should delete property image (deprecated wrapper)', async () => {
      const mockResponse = {
        data: {
          success: true
        }
      }

      mockAxiosInstance.delete.mockResolvedValue(mockResponse)

      await propertyApi.deletePropertyImage('prop-1', 'img-1')

      expect(mockAxiosInstance.delete).toHaveBeenCalledWith('/properties/prop-1/files/img-1')
    })

    it('should get property images list', async () => {
      const mockResponse = {
        data: {
          data: {
            images: [{ id: 'img-1', file_name: 'test.jpg' }],
            count: 1
          }
        }
      }

      mockAxiosInstance.get.mockResolvedValue(mockResponse)

      const result = await propertyApi.getPropertyImages('prop-1')

      expect(mockAxiosInstance.get).toHaveBeenCalledWith('/properties/prop-1/images/list')
      expect(result.count).toBe(1)
    })

    it('should get property documents list', async () => {
      const mockResponse = {
        data: {
          data: {
            documents: [{ id: 'doc-1', file_name: 'report.pdf' }],
            count: 1
          }
        }
      }

      mockAxiosInstance.get.mockResolvedValue(mockResponse)

      const result = await propertyApi.getPropertyDocuments('prop-1')

      expect(mockAxiosInstance.get).toHaveBeenCalledWith('/properties/prop-1/documents/list')
      expect(result.count).toBe(1)
    })

    it('should update image order', async () => {
      const mockResponse = {
        data: {
          success: true
        }
      }
      
      mockAxiosInstance.put.mockResolvedValue(mockResponse)
      
      await propertyApi.updateImageOrder('prop-1', ['img-1', 'img-2'])
      
      expect(mockAxiosInstance.put).toHaveBeenCalled()
    })

    it('should set primary image', async () => {
      const mockResponse = {
        data: {
          success: true
        }
      }
      
      mockAxiosInstance.patch.mockResolvedValue(mockResponse)
      
      await propertyApi.setPrimaryImage('prop-1', 'img-1')
      
      expect(mockAxiosInstance.patch).toHaveBeenCalledWith('/properties/prop-1/images/img-1/primary')
    })
  })

  describe('updatePropertyStatus', () => {
    it('should update property status with reason', async () => {
      const updatedProperty = { ...backendProperty, property_status: 'maintenance' }
      const mockResponse = {
        data: {
          data: updatedProperty
        }
      }
      
      mockAxiosInstance.patch.mockResolvedValue(mockResponse)
      
      const result = await propertyApi.updatePropertyStatus('prop-1', 'maintenance', 'Repair needed')
      
      expect(result.status).toBe('maintenance')
      expect(mockAxiosInstance.patch).toHaveBeenCalledWith('/properties/prop-1/status', {
        status: 'maintenance',
        reason: 'Repair needed'
      })
    })
  })

  describe('helper methods', () => {
    it('should get property types', async () => {
      const types = await propertyApi.getPropertyTypes()
      
      expect(types).toEqual([
        { value: 'apartment', label: 'Apartment' },
        { value: 'house', label: 'House' },
        { value: 'commercial', label: 'Commercial' },
        { value: 'land', label: 'Land' },
        { value: 'office', label: 'Office' },
        { value: 'warehouse', label: 'Warehouse' },
        { value: 'retail', label: 'Retail' }
      ])
    })

    it('should get property statuses', async () => {
      const statuses = await propertyApi.getPropertyStatuses()
      
      expect(statuses).toEqual([
        { value: 'available', label: 'Available' },
        { value: 'sold', label: 'Sold' },
        { value: 'rented', label: 'Rented' },
        { value: 'maintenance', label: 'Under Maintenance' },
        { value: 'pending', label: 'Pending' },
        { value: 'draft', label: 'Draft' }
      ])
    })

    it('should get cities', async () => {
      // getCities returns the raw response body (no envelope unwrapping)
      mockAxiosInstance.get.mockResolvedValue({ data: ['City 1', 'City 2'] })
      
      const cities = await propertyApi.getCities()
      
      expect(cities).toEqual(['City 1', 'City 2'])
    })

    it('should return empty array for cities when API fails', async () => {
      mockAxiosInstance.get.mockRejectedValue(new Error('Network error'))
      
      const cities = await propertyApi.getCities()
      
      expect(cities).toEqual([])
      expect(console.warn).toHaveBeenCalledWith(
        'Cities API call failed, returning empty array for demo'
      )
    })
  })

  describe('legacy compatibility', () => {
    it('should warn about deprecated setAuthToken', () => {
      propertyApi.setAuthToken('test-token')
      
      expect(console.warn).toHaveBeenCalledWith(
        'setAuthToken is deprecated - token management is automatic'
      )
    })

    it('should warn about deprecated clearAuthToken', () => {
      propertyApi.clearAuthToken()
      
      expect(console.warn).toHaveBeenCalledWith(
        'clearAuthToken is deprecated - token management is automatic'
      )
    })
  })
})