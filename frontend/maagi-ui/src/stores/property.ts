import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { 
  Property, 
  PropertyFilters, 
  PropertyListResponse,
  CreatePropertyRequest,
  UpdatePropertyRequest,
  PropertyImage,
  PropertyCodeValidation
} from '@/types/property'
import { propertyApi } from '@/services/propertyApi'

export const usePropertyStore = defineStore('property', () => {
  // State
  const properties = ref<Property[]>([])
  const currentProperty = ref<Property | null>(null)
  const isLoading = ref(false)
  const isCreating = ref(false)
  const isUpdating = ref(false)
  const isDeleting = ref(false)
  const totalProperties = ref(0)
  const currentPage = ref(1)
  const pageSize = ref(10)
  const filters = ref<PropertyFilters>({
    sortBy: 'createdAt',
    sortOrder: 'desc'
  })
  const searchQuery = ref('')
  const error = ref<string | null>(null)

  // Bulk selection state
  const selectedProperties = ref<Set<string>>(new Set())

  // Getters
  const hasProperties = computed(() => properties.value.length > 0)
  const totalPages = computed(() => Math.ceil(totalProperties.value / pageSize.value))
  const isFirstPage = computed(() => currentPage.value === 1)
  const isLastPage = computed(() => currentPage.value >= totalPages.value)
  
  const availableProperties = computed(() => 
    properties.value.filter(p => p.status === 'available')
  )
  
  const soldProperties = computed(() => 
    properties.value.filter(p => p.status === 'sold')
  )
  
  const rentedProperties = computed(() => 
    properties.value.filter(p => p.status === 'rented')
  )

  const propertiesByType = computed(() => {
    const grouped: Record<string, Property[]> = {}
    properties.value.forEach(property => {
      if (!grouped[property.type]) {
        grouped[property.type] = []
      }
      grouped[property.type].push(property)
    })
    return grouped
  })

  // Actions
  async function fetchProperties(newFilters?: Partial<PropertyFilters>) {
    isLoading.value = true
    error.value = null

    try {
      if (newFilters) {
        filters.value = { ...filters.value, ...newFilters }
      }

      const queryFilters = {
        ...filters.value,
        page: currentPage.value,
        page_size: pageSize.value,
        search: searchQuery.value || undefined
      }

      const response = await propertyApi.getProperties(queryFilters)
      properties.value = response.properties
      totalProperties.value = response.total
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch properties'
      properties.value = []
    } finally {
      isLoading.value = false
    }
  }

  async function fetchProperty(id: string) {
    isLoading.value = true
    error.value = null

    try {
      const property = await propertyApi.getProperty(id)
      currentProperty.value = property
      return property
    } catch (err: any) {
      console.error('[PropertyStore] fetchProperty error:', err)
      error.value = err.message || 'Failed to fetch property'
      currentProperty.value = null
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function createProperty(propertyData: CreatePropertyRequest) {
    isCreating.value = true
    error.value = null

    try {
      const newProperty = await propertyApi.createProperty(propertyData)
      
      // Add to local state if it matches current filters
      if (shouldIncludeProperty(newProperty)) {
        properties.value.unshift(newProperty)
        totalProperties.value += 1
      }
      
      return newProperty
    } catch (err: any) {
      error.value = err.message || 'Failed to create property'
      throw err
    } finally {
      isCreating.value = false
    }
  }

  async function updateProperty(propertyData: UpdatePropertyRequest) {
    console.log('PropertyStore updateProperty called with:', propertyData)
    isUpdating.value = true
    error.value = null

    try {
      console.log('Calling propertyApi.updateProperty...')
      const updatedProperty = await propertyApi.updateProperty(propertyData)
      console.log('Property API returned:', updatedProperty)
      
      // Update in local state
      const index = properties.value.findIndex(p => p.id === updatedProperty.id)
      if (index !== -1) {
        properties.value[index] = updatedProperty
      }
      
      // Update current property if it's the same one
      if (currentProperty.value?.id === updatedProperty.id) {
        currentProperty.value = updatedProperty
      }
      
      return updatedProperty
    } catch (err: any) {
      error.value = err.message || 'Failed to update property'
      throw err
    } finally {
      isUpdating.value = false
    }
  }

  async function deleteProperty(id: string) {
    isDeleting.value = true
    error.value = null

    try {
      await propertyApi.deleteProperty(id)
      
      // Since we use soft deletes, update the property status to 'inactive' instead of removing
      const propertyIndex = properties.value.findIndex(p => p.id === id)
      if (propertyIndex !== -1) {
        properties.value[propertyIndex].status = 'inactive'
      }
      
      // Clear current property if it's the deleted one
      if (currentProperty.value?.id === id) {
        currentProperty.value = null
      }
      
      // Don't throw error, just return success
    } catch (err: any) {
      // Check if it's the "already inactive" error and handle gracefully
      if (err.message?.includes('already inactive')) {
        console.log('Property is already inactive')
        // Still update local state to reflect inactive status
        const propertyIndex = properties.value.findIndex(p => p.id === id)
        if (propertyIndex !== -1) {
          properties.value[propertyIndex].status = 'inactive'
        }
      } else {
        error.value = err.message || 'Failed to delete property'
        throw err
      }
    } finally {
      isDeleting.value = false
    }
  }

  async function updatePropertyStatus(id: string, status: string, reason?: string) {
    error.value = null

    try {
      const updatedProperty = await propertyApi.updatePropertyStatus(id, status, reason)
      
      // Update in local state
      const index = properties.value.findIndex(p => p.id === id)
      if (index !== -1) {
        properties.value[index] = updatedProperty
      }
      
      // Update current property if it's the same one
      if (currentProperty.value?.id === id) {
        currentProperty.value = updatedProperty
      }
      
      return updatedProperty
    } catch (err: any) {
      error.value = err.message || 'Failed to update property status'
      throw err
    }
  }

  // Image management
  async function uploadImages(propertyId: string, images: File[]) {
    error.value = null

    try {
      const uploadedImages = await propertyApi.uploadPropertyImages(propertyId, images)
      
      // Update property in local state
      const property = properties.value.find(p => p.id === propertyId)
      if (property) {
        property.images.push(...uploadedImages)
      }
      
      if (currentProperty.value?.id === propertyId) {
        currentProperty.value.images.push(...uploadedImages)
      }
      
      return uploadedImages
    } catch (err: any) {
      error.value = err.message || 'Failed to upload images'
      throw err
    }
  }

  async function deleteImage(propertyId: string, imageId: string) {
    error.value = null

    try {
      await propertyApi.deletePropertyImage(propertyId, imageId)
      
      // Remove from local state
      const property = properties.value.find(p => p.id === propertyId)
      if (property) {
        property.images = property.images.filter(img => img.id !== imageId)
      }
      
      if (currentProperty.value?.id === propertyId) {
        currentProperty.value.images = currentProperty.value.images.filter(img => img.id !== imageId)
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to delete image'
      throw err
    }
  }

  async function setPrimaryImage(propertyId: string, imageId: string) {
    error.value = null

    try {
      await propertyApi.setPrimaryImage(propertyId, imageId)
      
      // Update local state
      const updateImages = (images: PropertyImage[]) => {
        images.forEach(img => {
          img.isPrimary = img.id === imageId
        })
      }
      
      const property = properties.value.find(p => p.id === propertyId)
      if (property) {
        updateImages(property.images)
      }
      
      if (currentProperty.value?.id === propertyId) {
        updateImages(currentProperty.value.images)
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to set primary image'
      throw err
    }
  }

  // Pagination
  function setPage(page: number) {
    currentPage.value = page
    fetchProperties()
  }

  function nextPage() {
    if (!isLastPage.value) {
      setPage(currentPage.value + 1)
    }
  }

  function previousPage() {
    if (!isFirstPage.value) {
      setPage(currentPage.value - 1)
    }
  }

  function setPageSize(size: number) {
    pageSize.value = size
    currentPage.value = 1
    fetchProperties()
  }

  // Search and filtering
  function setSearchQuery(query: string) {
    searchQuery.value = query
    currentPage.value = 1
    fetchProperties()
  }

  function setFilters(newFilters: Partial<PropertyFilters>) {
    filters.value = { ...filters.value, ...newFilters }
    currentPage.value = 1
    fetchProperties()
  }

  function clearFilters() {
    filters.value = {
      sortBy: 'createdAt',
      sortOrder: 'desc'
    }
    searchQuery.value = ''
    currentPage.value = 1
    fetchProperties()
  }

  function setSorting(sortBy: string, sortOrder: 'asc' | 'desc') {
    filters.value.sortBy = sortBy as any
    filters.value.sortOrder = sortOrder
    fetchProperties()
  }

  // Helper functions
  function shouldIncludeProperty(property: Property): boolean {
    // Check if property matches current filters
    if (filters.value.type && property.type !== filters.value.type) return false
    if (filters.value.status && property.status !== filters.value.status) return false
    if (filters.value.minPrice && property.price < filters.value.minPrice) return false
    if (filters.value.maxPrice && property.price > filters.value.maxPrice) return false
    if (filters.value.city && property.city !== filters.value.city) return false
    if (filters.value.region && property.region !== filters.value.region) return false
    
    return true
  }

  function clearError() {
    error.value = null
  }

  function clearCurrentProperty() {
    currentProperty.value = null
  }

  function reset() {
    properties.value = []
    currentProperty.value = null
    isLoading.value = false
    isCreating.value = false
    isUpdating.value = false
    isDeleting.value = false
    totalProperties.value = 0
    currentPage.value = 1
    filters.value = {
      sortBy: 'createdAt',
      sortOrder: 'desc'
    }
    searchQuery.value = ''
    error.value = null
  }

  // Property Code Actions
  async function findPropertyByCode(code: string): Promise<Property | null> {
    if (!code.trim()) return null
    
    isLoading.value = true
    error.value = null
    
    try {
      const property = await propertyApi.findByPropertyCode(code)
      currentProperty.value = property
      return property
    } catch (err: any) {
      error.value = err.response?.data?.message || err.message || 'Property not found with code: ' + code
      console.error('Failed to find property by code:', err)
      return null
    } finally {
      isLoading.value = false
    }
  }

  async function validatePropertyCode(code: string): Promise<PropertyCodeValidation> {
    try {
      return await propertyApi.validatePropertyCode(code)
    } catch (err: any) {
      console.error('Failed to validate property code:', err)
      return {
        code,
        isValid: false,
        formatDetected: false,
        version: 0,
        errors: ['Validation service unavailable']
      }
    }
  }

  async function generatePropertyCode(tenantId: string, propertyId: string): Promise<{ propertyCode: string; version: number; details: any } | null> {
    try {
      const result = await propertyApi.generatePropertyCode(tenantId, propertyId)
      return result
    } catch (err: any) {
      error.value = err.response?.data?.message || err.message || 'Failed to generate property code'
      console.error('Failed to generate property code:', err)
      return null
    }
  }

  // Enhanced search that can handle property codes
  async function searchProperties(query: string): Promise<Property[]> {
    if (!query.trim()) return properties.value

    isLoading.value = true
    error.value = null

    try {
      // First check if query looks like a property code
      const codePattern = /^[A-Z0-9]{3,5}(-[A-Z0-9]{4,5})?(-[A-Z0-9])?$/i

      if (codePattern.test(query)) {
        // Search by property code
        const property = await findPropertyByCode(query)
        return property ? [property] : []
      } else {
        // Regular search
        const searchFilters: PropertyFilters = {
          ...filters.value,
          search: query
        }

        const response = await propertyApi.getProperties(searchFilters)
        return response.properties
      }
    } catch (err: any) {
      error.value = err.response?.data?.message || err.message || 'Search failed'
      console.error('Search failed:', err)
      return []
    } finally {
      isLoading.value = false
    }
  }

  // Bulk selection actions
  function selectProperty(id: string) {
    selectedProperties.value.add(id)
  }

  function deselectProperty(id: string) {
    selectedProperties.value.delete(id)
  }

  function selectAll() {
    properties.value.forEach(property => {
      selectedProperties.value.add(property.id)
    })
  }

  function clearSelection() {
    selectedProperties.value.clear()
  }

  function togglePropertySelection(id: string) {
    if (selectedProperties.value.has(id)) {
      deselectProperty(id)
    } else {
      selectProperty(id)
    }
  }

  // Bulk operations
  async function bulkDelete(ids: string[]): Promise<{ success: number; failed: number }> {
    try {
      const result = await propertyApi.bulkDeleteProperties({
        propertyIds: ids,
        force: false
      })

      // Refresh properties list after bulk delete
      await fetchProperties()

      // Clear selection
      clearSelection()

      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to delete properties'
      throw err
    }
  }

  async function bulkUpdateStatus(ids: string[], status: string): Promise<{ success: number; failed: number }> {
    try {
      const result = await propertyApi.bulkUpdateProperties({
        propertyIds: ids,
        updates: { status }
      })

      // Refresh properties list after bulk update
      await fetchProperties()

      // Clear selection
      clearSelection()

      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to update property status'
      throw err
    }
  }

  async function exportProperties(ids: string[]): Promise<void> {
    try {
      // Get the properties to export
      const propertiesToExport = properties.value.filter(p => ids.includes(p.id))

      if (propertiesToExport.length === 0) {
        throw new Error('No properties selected for export')
      }

      // Convert to CSV format
      const headers = ['ID', 'Title', 'Type', 'Status', 'Price', 'Currency', 'Area', 'Bedrooms', 'Bathrooms', 'City', 'Region', 'Owner']
      const csvRows = [headers.join(',')]

      propertiesToExport.forEach(property => {
        const row = [
          property.id,
          `"${property.title}"`,
          property.type,
          property.status,
          property.price,
          property.currency,
          property.area,
          property.bedrooms,
          property.bathrooms,
          `"${property.city}"`,
          `"${property.region}"`,
          `"${property.ownerName || 'Unassigned'}"`
        ]
        csvRows.push(row.join(','))
      })

      const csvContent = csvRows.join('\n')
      const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
      const link = document.createElement('a')
      const url = URL.createObjectURL(blob)

      link.setAttribute('href', url)
      link.setAttribute('download', `properties-export-${new Date().toISOString().split('T')[0]}.csv`)
      link.style.visibility = 'hidden'
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
    } catch (err: any) {
      error.value = err.message || 'Failed to export properties'
      throw err
    }
  }

  // Fetch properties by owner
  async function fetchPropertiesByOwner(ownerId: string) {
    isLoading.value = true
    error.value = null

    try {
      // TODO: Replace with actual API endpoint when backend is ready
      // const response = await propertyApi.getPropertiesByOwner(ownerId)

      console.warn(`TODO: Implement fetchPropertiesByOwner API for owner: ${ownerId}`)
      console.log('fetchPropertiesByOwner: This should call /properties?ownerId=${ownerId} endpoint')

      // For now, filter local properties by ownerId
      const ownerProperties = properties.value.filter(p => p.ownerId === ownerId)
      return ownerProperties

      /* When backend is ready, use this implementation:
      const queryFilters = {
        ownerId,
        limit: 100
      }
      const response = await propertyApi.getProperties(queryFilters)
      return response.properties
      */
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch properties by owner'
      console.error('Failed to fetch properties by owner:', err)
      return []
    } finally {
      isLoading.value = false
    }
  }

  return {
    // State
    properties,
    currentProperty,
    isLoading,
    isCreating,
    isUpdating,
    isDeleting,
    totalProperties,
    currentPage,
    pageSize,
    filters,
    searchQuery,
    error,
    selectedProperties,

    // Getters
    hasProperties,
    totalPages,
    isFirstPage,
    isLastPage,
    availableProperties,
    soldProperties,
    rentedProperties,
    propertiesByType,

    // Actions
    fetchProperties,
    fetchProperty,
    createProperty,
    updateProperty,
    deleteProperty,
    updatePropertyStatus,
    uploadImages,
    deleteImage,
    setPrimaryImage,
    setPage,
    nextPage,
    previousPage,
    setPageSize,
    setSearchQuery,
    setFilters,
    clearFilters,
    setSorting,
    clearError,
    clearCurrentProperty,
    reset,

    // Property Code Actions
    findPropertyByCode,
    validatePropertyCode,
    generatePropertyCode,
    searchProperties,

    // Bulk selection actions
    selectProperty,
    deselectProperty,
    selectAll,
    clearSelection,
    togglePropertySelection,

    // Bulk operations
    bulkDelete,
    bulkUpdateStatus,
    exportProperties,
    fetchPropertiesByOwner
  }
})