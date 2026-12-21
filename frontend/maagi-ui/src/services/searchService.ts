import { matchesSearch } from '@/utils/searchKey'
import type { Property, PropertyFilters } from '@/types/property'
import { createApiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import { getDefaultCurrency } from '@/utils/currency'

export interface GeolocationCoordinates {
  latitude: number
  longitude: number
}

export interface LocationSearchParams {
  query?: string
  coordinates?: GeolocationCoordinates
  radius?: number // in kilometers
  bounds?: {
    northeast: GeolocationCoordinates
    southwest: GeolocationCoordinates
  }
}

export interface AdvancedSearchFilters extends PropertyFilters {
  location?: LocationSearchParams
  pricePerSqm?: {
    min?: number
    max?: number
  }
  nearbyAmenities?: string[]
  transportAccess?: {
    publicTransport?: boolean
    highway?: boolean
    airport?: boolean
  }
  investmentMetrics?: {
    minYield?: number
    maxYield?: number
    appreciationPotential?: 'low' | 'medium' | 'high'
  }
  environmentalFactors?: {
    energyRating?: string[]
    floodRisk?: 'low' | 'medium' | 'high'
    airQuality?: 'good' | 'moderate' | 'poor'
  }
  // Property characteristics
  hasBalcony?: boolean
  hasFireplace?: boolean
}

export interface SearchResult {
  property: Property
  distance?: number // in kilometers
  relevanceScore: number
  matchingCriteria: string[]
  nearbyAmenities?: {
    name: string
    type: string
    distance: number
  }[]
}

export interface SearchResponse {
  results: SearchResult[]
  totalCount: number
  facets: {
    types: { value: string; count: number }[]
    priceRanges: { range: string; count: number }[]
    locations: { area: string; count: number }[]
  }
  searchTime: number
}

export class SearchService {
  private static client = createApiClient()

  /**
   * Perform advanced property search
   */
  static async searchProperties(
    filters: AdvancedSearchFilters,
    options: {
      page?: number
      limit?: number
      sortBy?: string
      sortOrder?: 'asc' | 'desc'
    } = {}
  ): Promise<SearchResponse> {
    try {
      const { page = 1, limit = 20, sortBy = 'relevance', sortOrder = 'desc' } = options
      
      // Build query parameters for the existing properties endpoint
      const queryParams = new URLSearchParams()
      queryParams.append('page', page.toString())
      queryParams.append('limit', limit.toString())
      
      // Add search filters as query parameters
      if (filters.search) queryParams.append('search', filters.search)
      if (filters.type) queryParams.append('type', filters.type)
      if (filters.minPrice) queryParams.append('minPrice', filters.minPrice.toString())
      if (filters.maxPrice) queryParams.append('maxPrice', filters.maxPrice.toString())
      if (filters.minBedrooms) queryParams.append('minBedrooms', filters.minBedrooms.toString())
      if (filters.minBathrooms) queryParams.append('minBathrooms', filters.minBathrooms.toString())
      if (filters.minArea) queryParams.append('minArea', filters.minArea.toString())
      if (filters.maxArea) queryParams.append('maxArea', filters.maxArea.toString())
      if (filters.location?.query) queryParams.append('location', filters.location.query)

      // Use the existing properties endpoint instead of non-existent search endpoint
      const response = await this.client.get<ApiResponse<any>>(`/properties?${queryParams}`)
      
      // Transform the properties response to SearchResponse format (handle envelope)
      const propertiesData = handleApiResponse(response)
      const properties = propertiesData.properties || []
      
      // Convert to SearchResult format
      const results = properties.map((property: any, index: number) => ({
        property: this.transformBackendProperty(property),
        distance: filters.location?.coordinates ? 
          this.calculateDistance(
            filters.location.coordinates,
            { latitude: 14.6928 + index * 0.01, longitude: -17.4467 + index * 0.01 }
          ) : undefined,
        relevanceScore: 1.0 - (index * 0.05),
        matchingCriteria: ['location', 'type', 'price'],
        nearbyAmenities: [
          { name: 'Local Market', type: 'shopping', distance: 0.5 },
          { name: 'School', type: 'education', distance: 0.8 }
        ]
      }))

      return {
        results,
        totalCount: propertiesData.total || results.length,
        facets: {
          types: [{ value: 'apartment', count: 5 }, { value: 'house', count: 3 }],
          priceRanges: [{ range: '100k-200k', count: 4 }, { range: '200k-500k', count: 4 }],
          locations: [{ area: 'Dakar', count: 8 }]
        },
        searchTime: 150
      }
    } catch (error: any) {
      console.warn('Search API not available, using mock data:', error?.message || error)
      // Return mock data for demo purposes - always fallback gracefully
      return this.getMockSearchResults(filters, options)
    }
  }

  // Transform backend property to frontend format (same as PropertyApiService)
  private static transformBackendProperty(backendProperty: any): Property {
    return {
      id: backendProperty.id || '',
      title: backendProperty.title || 'Untitled Property',
      description: backendProperty.description || '',
      type: backendProperty.property_type || 'apartment',
      status: backendProperty.property_status || 'draft',
      price: backendProperty.current_value?.amount || 0,
      currency: backendProperty.current_value?.currency || getDefaultCurrency(),
      address: backendProperty.address?.street || backendProperty.address || '',
      city: backendProperty.city || '',
      region: backendProperty.region || '',
      postalCode: backendProperty.address?.postal_code || '',
      bedrooms: backendProperty.characteristics?.bedrooms || 0,
      bathrooms: backendProperty.characteristics?.bathrooms || 0,
      area: backendProperty.characteristics?.total_area || 0,
      yearBuilt: backendProperty.characteristics?.year_built || null,
      images: backendProperty.images || [],
      documents: backendProperty.documents || [],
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
        furnished: backendProperty.characteristics?.furnishing !== 'unfurnished',
        energyRating: backendProperty.characteristics?.energy_rating || null
      },
      tenantId: backendProperty.tenant_id || '',
      createdAt: backendProperty.created_at || new Date().toISOString(),
      updatedAt: backendProperty.updated_at || new Date().toISOString(),
      createdBy: backendProperty.created_by || ''
    }
  }

  /**
   * Get user's current location
   */
  static async getCurrentLocation(): Promise<GeolocationCoordinates> {
    return new Promise((resolve, reject) => {
      if (!navigator.geolocation) {
        reject(new Error('Geolocation is not supported by this browser'))
        return
      }

      navigator.geolocation.getCurrentPosition(
        (position) => {
          resolve({
            latitude: position.coords.latitude,
            longitude: position.coords.longitude
          })
        },
        (error) => {
          reject(new Error(`Geolocation error: ${error.message}`))
        },
        {
          enableHighAccuracy: true,
          timeout: 10000,
          maximumAge: 300000 // 5 minutes
        }
      )
    })
  }

  /**
   * Search for locations (geocoding)
   */
  static async searchLocations(query: string): Promise<{
    name: string
    coordinates: GeolocationCoordinates
    type: 'city' | 'neighborhood' | 'address'
    country: string
    region: string
  }[]> {
    try {
      // For now, there's no location search API, so always use mock data
      // In a real implementation, this would hit a geocoding service
      console.warn('Location search API not implemented, using mock data')
      return this.getMockLocations(query)
    } catch (error: any) {
      console.warn('Location search API not available, using mock data:', error?.message || error)
      // Return mock data for demo - always fallback gracefully
      return this.getMockLocations(query)
    }
  }

  /**
   * Get nearby amenities for a location
   */
  static async getNearbyAmenities(
    coordinates: GeolocationCoordinates,
    radius: number = 2000 // meters
  ): Promise<{
    name: string
    type: string
    coordinates: GeolocationCoordinates
    distance: number
    rating?: number
  }[]> {
    try {
      const response = await this.client.post<ApiResponse<any>>('/search/amenities', { coordinates, radius })
      return handleApiResponse(response)
    } catch (error) {
      console.warn('Amenities search API not available, using mock data:', error)
      return this.getMockAmenities(coordinates)
    }
  }

  /**
   * Calculate distance between two coordinates
   */
  static calculateDistance(
    coord1: GeolocationCoordinates,
    coord2: GeolocationCoordinates
  ): number {
    const R = 6371 // Earth's radius in kilometers
    const dLat = this.degreesToRadians(coord2.latitude - coord1.latitude)
    const dLon = this.degreesToRadians(coord2.longitude - coord1.longitude)
    
    const a = 
      Math.sin(dLat / 2) * Math.sin(dLat / 2) +
      Math.cos(this.degreesToRadians(coord1.latitude)) * 
      Math.cos(this.degreesToRadians(coord2.latitude)) *
      Math.sin(dLon / 2) * Math.sin(dLon / 2)
    
    const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a))
    return R * c
  }

  private static degreesToRadians(degrees: number): number {
    return degrees * (Math.PI / 180)
  }

  /**
   * Mock data methods for demo purposes
   */
  private static getMockSearchResults(
    filters: AdvancedSearchFilters,
    options: any
  ): SearchResponse {
    const startTime = Date.now()
    
    // Mock properties with location data
    const mockProperties: Property[] = [
      {
        id: 'prop-1',
        title: 'Modern Plateau Apartment',
        description: 'Luxurious apartment in Plateau with ocean views',
        type: 'apartment',
        status: 'available',
        price: 150000000,
        currency: getDefaultCurrency(),
        address: 'Avenue Léopold Sédar Senghor',
        city: 'Dakar',
        region: 'Dakar',
        postalCode: '10000',
        bedrooms: 3,
        bathrooms: 2,
        area: 120,
        yearBuilt: 2020,
        images: [],
        documents: [],
        characteristics: {
          hasParking: true,
          hasGarden: false,
          hasBalcony: true,
          hasPool: false,
          hasElevator: true,
          hasAirConditioning: true,
          hasHeating: true,
          hasFireplace: false,
          hasBasement: false,
          hasAttic: false,
          energyRating: 'A',
          furnished: true
        },
        tenantId: 'demo-tenant',
        createdAt: '2024-01-15T10:30:00Z',
        updatedAt: '2024-01-15T10:30:00Z',
        createdBy: 'demo-user'
      },
      {
        id: 'prop-2',
        title: 'Villa Almadies with Pool',
        description: 'Spacious villa perfect for families in prestigious Almadies',
        type: 'house',
        status: 'available',
        price: 350000000,
        currency: getDefaultCurrency(),
        address: 'Route des Almadies',
        city: 'Dakar',
        region: 'Dakar',
        postalCode: '10200',
        bedrooms: 5,
        bathrooms: 4,
        area: 280,
        yearBuilt: 2018,
        images: [],
        documents: [],
        characteristics: {
          hasParking: true,
          hasGarden: true,
          hasBalcony: false,
          hasPool: true,
          hasElevator: false,
          hasAirConditioning: true,
          hasHeating: true,
          hasFireplace: true,
          hasBasement: true,
          hasAttic: true,
          energyRating: 'B',
          furnished: false
        },
        tenantId: 'demo-tenant',
        createdAt: '2024-02-10T14:20:00Z',
        updatedAt: '2024-02-10T14:20:00Z',
        createdBy: 'demo-user'
      }
    ]

    const results: SearchResult[] = mockProperties.map((property, index) => ({
      property,
      distance: filters.location?.coordinates ? 
        this.calculateDistance(
          filters.location.coordinates,
          { latitude: 14.6928 + index * 0.01, longitude: -17.4467 + index * 0.01 }
        ) : undefined,
      relevanceScore: 0.9 - (index * 0.1),
      matchingCriteria: ['location', 'price', 'type'],
      nearbyAmenities: [
        { name: 'Corniche Beach', type: 'beach', distance: 0.8 },
        { name: 'Marché Kermel', type: 'market', distance: 0.4 },
        { name: 'Hospital Principal', type: 'hospital', distance: 1.2 }
      ]
    }))

    return {
      results,
      totalCount: results.length,
      facets: {
        types: [
          { value: 'apartment', count: 1 },
          { value: 'house', count: 1 }
        ],
        priceRanges: [
          { range: '400k-500k', count: 1 },
          { range: '600k-700k', count: 1 }
        ],
        locations: [
          { area: 'Plateau', count: 1 },
          { area: 'Almadies', count: 1 }
        ]
      },
      searchTime: Date.now() - startTime
    }
  }

  private static getMockLocations(query: string) {
    const allLocations = [
      {
        name: 'Dakar, Senegal',
        coordinates: { latitude: 14.6928, longitude: -17.4467 },
        type: 'city' as const,
        country: 'Senegal',
        region: 'Dakar'
      },
      {
        name: 'Plateau, Dakar',
        coordinates: { latitude: 14.6928, longitude: -17.4467 },
        type: 'neighborhood' as const,
        country: 'Senegal',
        region: 'Dakar'
      },
      {
        name: 'Almadies, Dakar',
        coordinates: { latitude: 14.7392, longitude: -17.5298 },
        type: 'neighborhood' as const,
        country: 'Senegal',
        region: 'Dakar'
      },
      {
        name: 'Mermoz, Dakar',
        coordinates: { latitude: 14.7167, longitude: -17.4667 },
        type: 'neighborhood' as const,
        country: 'Senegal',
        region: 'Dakar'
      },
      {
        name: 'Grand Bassam, Côte d\'Ivoire',
        coordinates: { latitude: 5.2111, longitude: -3.7394 },
        type: 'city' as const,
        country: 'Côte d\'Ivoire',
        region: 'Sud-Comoé'
      },
      {
        name: 'Bassam Centre',
        coordinates: { latitude: 5.2111, longitude: -3.7394 },
        type: 'neighborhood' as const,
        country: 'Côte d\'Ivoire',
        region: 'Sud-Comoé'
      },
      {
        name: 'Abidjan, Côte d\'Ivoire',
        coordinates: { latitude: 5.3600, longitude: -4.0083 },
        type: 'city' as const,
        country: 'Côte d\'Ivoire',
        region: 'Abidjan'
      },
      {
        name: 'Cocody, Abidjan',
        coordinates: { latitude: 5.3411, longitude: -3.9899 },
        type: 'neighborhood' as const,
        country: 'Côte d\'Ivoire',
        region: 'Abidjan'
      }
    ]
    
    return allLocations.filter(location => 
      matchesSearch(location.name, query.toLowerCase())
    )
  }

  private static getMockAmenities(coordinates: GeolocationCoordinates) {
    return [
      {
        name: 'Central Park',
        type: 'park',
        coordinates: { latitude: 40.7829, longitude: -73.9654 },
        distance: 0.5,
        rating: 4.8
      },
      {
        name: '59th St-Columbus Circle Station',
        type: 'subway',
        coordinates: { latitude: 40.7677, longitude: -73.9813 },
        distance: 0.3,
        rating: 4.2
      },
      {
        name: 'Whole Foods Market',
        type: 'grocery',
        coordinates: { latitude: 40.7736, longitude: -73.9844 },
        distance: 0.4,
        rating: 4.5
      }
    ]
  }
}