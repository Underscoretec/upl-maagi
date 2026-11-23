import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import { propertyApi } from '@/services/propertyApi'
import { apiClient } from '@/services/apiClient'
import { eventBus } from '@/utils/event-bus'
import { PropertyType, PropertyStatus } from '@/types/property'

vi.mock('@/services/apiClient')
vi.mock('@/utils/event-bus')

describe('PropertyApiService', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  describe('getProperties', () => {
    it('should fetch properties successfully', async () => {
      const mockProperties = [
        {
          id: '1',
          title: 'Test Property',
          property_type: PropertyType.APARTMENT,
          property_status: PropertyStatus.AVAILABLE,
          city: 'Abidjan',
        },
      ]

      const mockResponse = {
        data: {
          success: true,
          message: 'Success',
          data: {
            properties: mockProperties,
            total: 1,
            page: 1,
            page_size: 10,
          },
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      const result = await propertyApi.getProperties()

      expect(result.success).toBe(true)
      expect(result.data.properties).toHaveLength(1)
      expect(result.data.total).toBe(1)
      expect(apiClient.get).toHaveBeenCalledWith('/properties', { params: {} })
    })

    it('should apply filters correctly', async () => {
      const mockResponse = {
        data: {
          data: {
            properties: [],
            total: 0,
            page: 1,
            page_size: 10,
          },
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      await propertyApi.getProperties({
        property_type: PropertyType.HOUSE,
        city: 'Abidjan',
        min_price: 100000,
        max_price: 500000,
        page: 1,
        page_size: 20,
      })

      expect(apiClient.get).toHaveBeenCalledWith('/properties', {
        params: {
          type: PropertyType.HOUSE,
          city: 'Abidjan',
          min_rent: 100000,
          max_rent: 500000,
          page: 1,
          limit: 20,
        },
      })
    })

    it('should handle errors gracefully', async () => {
      vi.mocked(apiClient.get).mockRejectedValue(new Error('Network error'))

      await expect(propertyApi.getProperties()).rejects.toThrow('Network error')
    })
  })

  describe('getPropertyById', () => {
    it('should fetch a single property', async () => {
      const mockProperty = {
        id: '123',
        title: 'Test Property',
        property_type: PropertyType.APARTMENT,
        property_status: PropertyStatus.AVAILABLE,
      }

      const mockResponse = {
        data: {
          data: { property: mockProperty },
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      const result = await propertyApi.getPropertyById('123')

      expect(result.id).toBe('123')
      expect(result.title).toBe('Test Property')
      expect(apiClient.get).toHaveBeenCalledWith('/properties/123')
    })

    it('should handle property not found', async () => {
      vi.mocked(apiClient.get).mockRejectedValue(new Error('Property not found'))

      await expect(propertyApi.getPropertyById('invalid-id')).rejects.toThrow('Property not found')
    })
  })

  describe('createProperty', () => {
    it('should create a property and emit events', async () => {
      const mockInput = {
        title: 'New Property',
        description: 'A nice property',
        property_type: PropertyType.APARTMENT,
        property_status: PropertyStatus.AVAILABLE,
        owner_id: 'owner-123',
        address: {
          street: '123 Main St',
          city: 'Abidjan',
          district: 'Cocody',
          country: "Côte d'Ivoire",
        },
        city: 'Abidjan',
        region: 'Abidjan',
        country: "Côte d'Ivoire",
        characteristics: {
          total_area: 100,
          living_area: 80,
          land_area: 0,
          bedrooms: 2,
          bathrooms: 1,
          floors: 1,
          parking_spaces: 1,
          condition: 'good' as const,
          furnishing: 'unfurnished' as const,
          features: {
            has_garden: false,
            has_pool: false,
            has_balcony: true,
            has_terrace: false,
            has_elevator: true,
            has_security: true,
            has_air_conditioning: true,
            has_central_heating: false,
            has_fireplace: false,
            has_storage: true,
            pet_friendly: false,
            accessible_design: false,
          },
          utilities: {
            electricity: true,
            water: true,
            gas: false,
            internet: true,
            cable_tv: true,
            waste_collection: true,
          },
        },
        purchase_price: { amount: 100000, currency: 'XOF' },
        current_value: { amount: 100000, currency: 'XOF' },
      }

      const mockCreatedProperty = {
        id: 'new-property-123',
        ...mockInput,
      }

      const mockResponse = {
        data: {
          data: mockCreatedProperty,
        },
      }

      vi.mocked(apiClient.post).mockResolvedValue(mockResponse)

      const result = await propertyApi.createProperty(mockInput)

      expect(result.id).toBe('new-property-123')
      expect(apiClient.post).toHaveBeenCalledWith('/properties', mockInput)
      expect(eventBus.emit).toHaveBeenCalledWith('property:created', {
        propertyId: 'new-property-123',
        property: mockCreatedProperty,
      })
      expect(eventBus.emit).toHaveBeenCalledWith('data:refresh:properties', {})
    })

    it('should emit error event on failure', async () => {
      const mockInput = {
        title: 'New Property',
        property_type: PropertyType.APARTMENT,
      } as unknown as CreatePropertyInput

      vi.mocked(apiClient.post).mockRejectedValue(new Error('Validation failed'))

      await expect(propertyApi.createProperty(mockInput)).rejects.toThrow('Validation failed')
      expect(eventBus.emit).toHaveBeenCalledWith('error:api', {
        error: expect.any(Error),
        context: 'propertyApi.createProperty',
      })
    })
  })

  describe('updateProperty', () => {
    it('should update property and emit events', async () => {
      const mockUpdate = {
        title: 'Updated Property',
        property_status: PropertyStatus.RENTED,
      }

      const mockUpdatedProperty = {
        id: 'property-123',
        ...mockUpdate,
        property_type: PropertyType.APARTMENT,
        property_status: PropertyStatus.AVAILABLE, // Original status
      }

      const mockResponse = {
        data: {
          data: mockUpdatedProperty,
        },
      }

      vi.mocked(apiClient.put).mockResolvedValue(mockResponse)

      const result = await propertyApi.updateProperty('property-123', mockUpdate)

      expect(result.title).toBe('Updated Property')
      expect(apiClient.put).toHaveBeenCalledWith('/properties/property-123', mockUpdate)
      expect(eventBus.emit).toHaveBeenCalledWith('property:updated', {
        propertyId: 'property-123',
        property: mockUpdatedProperty,
      })
      // Status changed event should be emitted when update includes property_status
      expect(eventBus.emit).toHaveBeenCalledWith('property:status-changed', {
        propertyId: 'property-123',
        status: PropertyStatus.RENTED,
      })
    })
  })

  describe('deleteProperty', () => {
    it('should delete property and emit events', async () => {
      vi.mocked(apiClient.delete).mockResolvedValue({})

      await propertyApi.deleteProperty('property-123')

      expect(apiClient.delete).toHaveBeenCalledWith('/properties/property-123')
      expect(eventBus.emit).toHaveBeenCalledWith('property:deleted', {
        propertyId: 'property-123',
      })
      expect(eventBus.emit).toHaveBeenCalledWith('data:refresh:properties', {})
    })

    it('should emit error event on failure', async () => {
      vi.mocked(apiClient.delete).mockRejectedValue(new Error('Delete failed'))

      await expect(propertyApi.deleteProperty('property-123')).rejects.toThrow('Delete failed')
      expect(eventBus.emit).toHaveBeenCalledWith('error:api', {
        error: expect.any(Error),
        context: 'propertyApi.deleteProperty',
      })
    })
  })

  describe('getPropertiesCount', () => {
    it('should return total count', async () => {
      const mockResponse = {
        data: {
          data: {
            properties: [],
            total: 42,
          },
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      const result = await propertyApi.getPropertiesCount()

      expect(result).toBe(42)
      expect(apiClient.get).toHaveBeenCalledWith('/properties', {
        params: { page_size: 1 },
      })
    })

    it('should return 0 on error', async () => {
      vi.mocked(apiClient.get).mockRejectedValue(new Error('Failed'))

      const result = await propertyApi.getPropertiesCount()

      expect(result).toBe(0)
    })
  })

  describe('getPendingPropertiesCount', () => {
    it('should count pending properties', async () => {
      const mockProperties = [
        { id: '1', property_status: PropertyStatus.UNDER_CONSTRUCTION },
        { id: '2', property_status: PropertyStatus.MAINTENANCE },
        { id: '3', property_status: PropertyStatus.AVAILABLE },
      ]

      const mockResponse = {
        data: {
          data: {
            properties: mockProperties,
            total: 3,
          },
        },
      }

      vi.mocked(apiClient.get).mockResolvedValue(mockResponse)

      const result = await propertyApi.getPendingPropertiesCount()

      expect(result).toBe(2) // Only under_construction and maintenance
    })
  })

  describe('uploadPropertyImage', () => {
    it('should upload image successfully', async () => {
      const mockFile = new File(['content'], 'test.jpg', { type: 'image/jpeg' })
      const mockResponse = {
        data: {
          success: true,
          data: { image_url: 'https://example.com/image.jpg' },
        },
      }

      vi.mocked(apiClient.post).mockResolvedValue(mockResponse)

      const result = await propertyApi.uploadPropertyImage(
        'property-123',
        mockFile,
        true,
        'Alt text',
      )

      expect(result.success).toBe(true)
      expect(apiClient.post).toHaveBeenCalled()
      const callArgs = vi.mocked(apiClient.post).mock.calls[0]
      expect(callArgs[0]).toBe('/properties/property-123/images')
      expect(callArgs[1]).toBeInstanceOf(FormData)
    })
  })
})
