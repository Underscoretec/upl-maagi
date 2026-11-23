import { createApiClient, handleApiResponse, buildQueryParams, uploadFiles, type MAAGIApiError } from './apiClient'
import type { AxiosInstance } from 'axios'
import type { ApiResponse, PaginatedResponse } from '@/types/api'
import type {
  Contractor,
  ContractorStatus,
  ContractorDocument,
  ContractorCertification,
  MaintenanceCategory,
  CreateContractorRequest,
  UpdateContractorRequest
} from '@/types/maintenance'

export interface ContractorFilters {
  status?: ContractorStatus | ContractorStatus[]
  specialties?: MaintenanceCategory | MaintenanceCategory[]
  preferredAreas?: string[]
  emergencyAvailable?: boolean
  minRating?: number
  availableDate?: string
  search?: string
  page?: number
  limit?: number
  sortBy?: 'name' | 'rating' | 'totalJobs' | 'createdAt' | 'lastActive'
  sortOrder?: 'asc' | 'desc'
}

export interface ContractorListResponse {
  contractors: Contractor[]
  total: number
  page: number
  limit: number
  hasMore: boolean
}

export interface ContractorStatistics {
  total: number
  active: number
  inactive: number
  suspended: number
  averageRating: number
  totalJobsCompleted: number
  averageJobsPerContractor: number
  topPerformers: Array<{
    id: string
    name: string
    rating: number
    completedJobs: number
  }>
  specialtyDistribution: Record<MaintenanceCategory, number>
}

export interface ContractorAssignmentRequest {
  contractorId: string
  maintenanceRequestId?: string
  workOrderId?: string
  preferredDate?: string
  notes?: string
}

export interface ContractorPerformanceMetrics {
  contractorId: string
  period: 'week' | 'month' | 'quarter' | 'year'
  jobsCompleted: number
  jobsCancelled: number
  averageCompletionTime: number
  averageRating: number
  totalEarnings: number
  onTimeDeliveryRate: number
  customerSatisfactionRate: number
  repeatCustomerRate: number
}

class ContractorApiService {
  private client: AxiosInstance
  private baseUrl: string = '/maintenance'

  constructor() {
    this.client = createApiClient({
      timeout: 15000
    })
  }

  /**
   * Map API response (snake_case) to frontend format (camelCase)
   */
  private mapContractorFromApi(apiContractor: any): Contractor {
    return {
      id: apiContractor.id,
      // Map name fields - prefer contact_name, fallback to company_name
      name: apiContractor.contact_name || apiContractor.name || apiContractor.company_name || '',
      company: apiContractor.company_name || apiContractor.company || '',
      companyName: apiContractor.company_name || apiContractor.company || '',
      contactName: apiContractor.contact_name || apiContractor.name || '',
      businessType: apiContractor.business_type || apiContractor.businessType || 'individual',
      email: apiContractor.email || '',
      phone: apiContractor.phone || '',
      address: apiContractor.address,
      specialties: apiContractor.specialties || [],
      status: apiContractor.status || 'pending',
      // Rating fields
      rating: apiContractor.rating || 0,
      averageRating: apiContractor.rating || apiContractor.average_rating || 0,
      // Job counts
      totalJobs: apiContractor.total_jobs_completed || apiContractor.completed_jobs || 0,
      completedJobs: apiContractor.completed_jobs || apiContractor.total_jobs_completed || 0,
      // Availability
      emergencyAvailable: apiContractor.emergency_available || apiContractor.emergencyAvailable || false,
      availability: apiContractor.availability_schedule || apiContractor.availability,
      // Rates - map to expected structure
      rates: apiContractor.rates || {
        hourlyRate: apiContractor.hourly_rate || 0,
        emergencyRate: apiContractor.emergency_rate || 0,
        minimumCharge: apiContractor.minimum_charge || 0,
        travelFee: 0
      },
      hourlyRate: apiContractor.hourly_rate,
      // Insurance
      insuranceInfo: apiContractor.insurance_info || apiContractor.insuranceInfo,
      // Other fields
      certifications: apiContractor.certifications || [],
      documents: apiContractor.documents || [],
      preferredAreas: apiContractor.service_areas || apiContractor.preferredAreas || [],
      paymentTerms: apiContractor.payment_terms || apiContractor.paymentTerms,
      notes: apiContractor.notes || '',
      // Timestamps
      createdAt: apiContractor.created_at || apiContractor.createdAt,
      updatedAt: apiContractor.updated_at || apiContractor.updatedAt,
      lastActive: apiContractor.last_job_date || apiContractor.updated_at,
      // Additional backend fields
      verified: apiContractor.verified || false,
      preferredVendor: apiContractor.preferred_vendor || false,
      insuranceStatus: apiContractor.insurance_status
    }
  }

  /**
   * Get contractors with filtering and pagination
   */
  async getContractors(filters?: ContractorFilters): Promise<ContractorListResponse> {
    try {
      const queryParams = buildQueryParams(filters || {})
      const response = await this.client.get<ApiResponse<PaginatedResponse<Contractor>>>(
        `${this.baseUrl}/contractors?${queryParams}`
      )
      const data = handleApiResponse(response)

      // Handle both paginated response format and direct array format
      // Backend may return { data: [...], meta: {...} } or just [...]
      const rawContractors = Array.isArray(data) ? data : (data.data || [])
      const meta = Array.isArray(data) ? null : data.meta

      // Map each contractor from API format to frontend format
      const contractors = rawContractors.map((c: any) => this.mapContractorFromApi(c))

      return {
        contractors,
        total: meta?.total || contractors.length,
        page: meta?.page || filters?.page || 1,
        limit: meta?.limit || filters?.limit || 10,
        hasMore: meta?.hasNext || false
      }
    } catch (error: any) {
      console.warn('Contractors API call failed, returning mock data for demo:', error.message)
      return this.getMockContractors(filters)
    }
  }

  /**
   * Get a single contractor by ID
   */
  async getContractor(id: string): Promise<Contractor> {
    try {
      const response = await this.client.get<ApiResponse<any>>(`${this.baseUrl}/contractors/${id}`)
      const data = handleApiResponse(response)
      // Handle nested contractor object (backend returns { contractor: {...} })
      const rawContractor = data.contractor || data
      return this.mapContractorFromApi(rawContractor)
    } catch (error: any) {
      console.warn('Contractor API call failed, returning mock data for demo:', error.message)
      return this.getMockContractor(id)
    }
  }

  /**
   * Create a new contractor
   */
  async createContractor(contractorData: CreateContractorRequest): Promise<Contractor> {
    const response = await this.client.post<ApiResponse<any>>(`${this.baseUrl}/contractors`, contractorData)
    const data = handleApiResponse(response)
    // Handle nested contractor object
    const rawContractor = data.contractor || data
    return this.mapContractorFromApi(rawContractor)
  }

  /**
   * Update an existing contractor
   */
  async updateContractor(id: string, updates: UpdateContractorRequest): Promise<Contractor> {
    try {
      const response = await this.client.patch<ApiResponse<any>>(`${this.baseUrl}/contractors/${id}`, updates)
      const data = handleApiResponse(response)
      const rawContractor = data.contractor || data
      return this.mapContractorFromApi(rawContractor)
    } catch (error: any) {
      console.warn('Update contractor API call failed, returning mock data for demo:', error.message)
      return this.getMockContractor(id)
    }
  }

  /**
   * Delete a contractor
   */
  async deleteContractor(id: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(`${this.baseUrl}/contractors/${id}`)
      handleApiResponse(response)
    } catch (error: any) {
      if (error instanceof Error) {
        throw error
      }
      throw new Error('Failed to delete contractor')
    }
  }

  /**
   * Activate contractor
   */
  async activateContractor(id: string): Promise<Contractor> {
    try {
      const response = await this.client.patch<ApiResponse<any>>(`${this.baseUrl}/contractors/${id}`, { action: 'activate' })
      const data = handleApiResponse(response)
      const rawContractor = data.contractor || data
      return this.mapContractorFromApi(rawContractor)
    } catch (error: any) {
      console.warn('Activate contractor API call failed, returning mock data for demo:', error.message)
      return this.getMockContractor(id)
    }
  }

  /**
   * Deactivate contractor
   */
  async deactivateContractor(id: string, reason?: string): Promise<Contractor> {
    try {
      const response = await this.client.patch<ApiResponse<any>>(
        `${this.baseUrl}/contractors/${id}`,
        { action: 'deactivate', reason }
      )
      const data = handleApiResponse(response)
      const rawContractor = data.contractor || data
      return this.mapContractorFromApi(rawContractor)
    } catch (error: any) {
      console.warn('Deactivate contractor API call failed, returning mock data for demo:', error.message)
      return this.getMockContractor(id)
    }
  }

  /**
   * Suspend contractor
   */
  async suspendContractor(id: string, reason: string): Promise<Contractor> {
    try {
      const response = await this.client.patch<ApiResponse<any>>(
        `${this.baseUrl}/contractors/${id}`,
        { action: 'suspend', reason }
      )
      const data = handleApiResponse(response)
      const rawContractor = data.contractor || data
      return this.mapContractorFromApi(rawContractor)
    } catch (error: any) {
      console.warn('Suspend contractor API call failed, returning mock data for demo:', error.message)
      return this.getMockContractor(id)
    }
  }

  /**
   * Upload contractor documents
   */
  async uploadContractorDocuments(
    contractorId: string,
    files: File[],
    documentType: ContractorDocument['type'],
    onProgress?: (progress: { loaded: number; total: number; percentage: number }) => void
  ): Promise<ContractorDocument[]> {
    try {
      const response = await uploadFiles(
        this.client,
        `${this.baseUrl}/contractors/${contractorId}/documents`,
        files,
        {
          allowedTypes: ['application/pdf', 'image/jpeg', 'image/png', 'application/msword',
                        'application/vnd.openxmlformats-officedocument.wordprocessingml.document'],
          maxSize: 10 * 1024 * 1024, // 10MB
          onProgress
        }
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Upload documents API call failed, returning mock data for demo:', error.message)
      return this.getMockDocuments(contractorId)
    }
  }

  /**
   * Delete contractor document
   */
  async deleteContractorDocument(contractorId: string, documentId: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(
        `${this.baseUrl}/contractors/${contractorId}/documents/${documentId}`
      )
      handleApiResponse(response)
    } catch (error: any) {
      console.warn('Delete document API call failed:', error.message)
    }
  }

  /**
   * Verify contractor document
   */
  async verifyContractorDocument(contractorId: string, documentId: string): Promise<ContractorDocument> {
    try {
      const response = await this.client.post<ApiResponse<ContractorDocument>>(
        `${this.baseUrl}/contractors/${contractorId}/documents/${documentId}/verify`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Verify document API call failed, returning mock data for demo:', error.message)
      return this.getMockDocument()
    }
  }

  /**
   * Add contractor certification
   */
  async addContractorCertification(
    contractorId: string, 
    certification: Omit<ContractorCertification, 'id' | 'verified'>
  ): Promise<ContractorCertification> {
    try {
      const response = await this.client.post<ApiResponse<ContractorCertification>>(
        `${this.baseUrl}/contractors/${contractorId}/certifications`,
        certification
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Add certification API call failed, returning mock data for demo:', error.message)
      return this.getMockCertification()
    }
  }

  /**
   * Update contractor certification
   */
  async updateContractorCertification(
    contractorId: string,
    certificationId: string,
    updates: Partial<ContractorCertification>
  ): Promise<ContractorCertification> {
    try {
      const response = await this.client.patch<ApiResponse<ContractorCertification>>(
        `${this.baseUrl}/contractors/${contractorId}/certifications/${certificationId}`,
        updates
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Update certification API call failed, returning mock data for demo:', error.message)
      return this.getMockCertification()
    }
  }

  /**
   * Delete contractor certification
   */
  async deleteContractorCertification(contractorId: string, certificationId: string): Promise<void> {
    try {
      const response = await this.client.delete<ApiResponse<void>>(
        `${this.baseUrl}/contractors/${contractorId}/certifications/${certificationId}`
      )
      handleApiResponse(response)
    } catch (error: any) {
      console.warn('Delete certification API call failed:', error.message)
    }
  }

  /**
   * Get available contractors for assignment
   */
  async getAvailableContractors(
    category: MaintenanceCategory,
    date?: string,
    emergencyOnly = false
  ): Promise<Contractor[]> {
    try {
      // Backend expects 'category' parameter, not 'specialty'
      const queryParams = buildQueryParams({ category, date, emergencyOnly })
      const response = await this.client.get<ApiResponse<any[]>>(
        `${this.baseUrl}/contractors/available?${queryParams}`
      )
      const data = handleApiResponse(response)

      // Handle both array format and nested data format
      const rawContractors = Array.isArray(data) ? data : (data.data || [])

      // Map each contractor from API format to frontend format
      return rawContractors.map((c: any) => this.mapContractorFromApi(c))
    } catch (error: any) {
      console.warn('Get available contractors API call failed, returning mock data for demo:', error.message)
      return this.getMockAvailableContractors(category)
    }
  }

  /**
   * Assign contractor to maintenance request or work order
   */
  async assignContractor(assignment: ContractorAssignmentRequest): Promise<void> {
    try {
      const response = await this.client.post<ApiResponse<void>>(`${this.baseUrl}/contractors/assign`, assignment)
      handleApiResponse(response)
    } catch (error: any) {
      console.warn('Assign contractor API call failed:', error.message)
    }
  }

  /**
   * Get contractor performance metrics
   */
  async getContractorPerformanceMetrics(
    contractorId: string,
    period: ContractorPerformanceMetrics['period'] = 'month'
  ): Promise<ContractorPerformanceMetrics> {
    try {
      const response = await this.client.get<ApiResponse<ContractorPerformanceMetrics>>(
        `${this.baseUrl}/contractors/${contractorId}/performance?period=${period}`
      )
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get performance metrics API call failed, returning mock data for demo:', error.message)
      return this.getMockPerformanceMetrics(contractorId, period)
    }
  }

  /**
   * Get contractor statistics
   */
  async getContractorStatistics(): Promise<ContractorStatistics> {
    try {
      const response = await this.client.get<ApiResponse<ContractorStatistics>>(`${this.baseUrl}/contractors/statistics`)
      return handleApiResponse(response)
    } catch (error: any) {
      console.warn('Get contractor statistics API call failed, returning mock data for demo:', error.message)
      return this.getMockStatistics()
    }
  }

  /**
   * Export contractors
   */
  async exportContractors(format: 'csv' | 'excel' | 'pdf', filters?: ContractorFilters): Promise<void> {
    try {
      const queryParams = buildQueryParams({ format, ...filters })
      const response = await this.client.get(`${this.baseUrl}/contractors/export?${queryParams}`, {
        responseType: 'blob'
      })
      
      const blob = response.data
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `contractors-${Date.now()}.${format}`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
    } catch (error: any) {
      console.warn('Export contractors API call failed, creating mock export for demo:', error.message)
      this.createMockExport(format, filters)
    }
  }

  // Mock data methods for demo purposes
  private getMockContractors(filters?: ContractorFilters): ContractorListResponse {
    const mockContractors = this.getAllMockContractors()
    
    let filtered = mockContractors
    if (filters?.status) {
      const statuses = Array.isArray(filters.status) ? filters.status : [filters.status]
      filtered = filtered.filter(c => statuses.includes(c.status))
    }
    if (filters?.specialties) {
      const specialties = Array.isArray(filters.specialties) ? filters.specialties : [filters.specialties]
      filtered = filtered.filter(c => specialties.some(s => c.specialties.includes(s)))
    }
    if (filters?.emergencyAvailable) {
      filtered = filtered.filter(c => c.emergencyAvailable)
    }
    if (filters?.minRating) {
      filtered = filtered.filter(c => (c.rating || 0) >= filters.minRating!)
    }
    
    const page = filters?.page || 1
    const limit = filters?.limit || 10
    const start = (page - 1) * limit
    const paginated = filtered.slice(start, start + limit)
    
    return {
      contractors: paginated,
      total: filtered.length,
      page,
      limit,
      hasMore: start + limit < filtered.length
    }
  }

  private getMockContractor(id: string): Contractor {
    const contractors = this.getAllMockContractors()
    return contractors.find(c => c.id === id) || contractors[0]
  }

  private getMockCreatedContractor(data: CreateContractorRequest): Contractor {
    // Default availability if not provided
    const defaultAvailability = {
      monday: true,
      tuesday: true,
      wednesday: true,
      thursday: true,
      friday: true,
      saturday: false,
      sunday: false,
      startTime: '08:00',
      endTime: '17:00',
      timeZone: 'America/New_York'
    }

    // Default rates if not provided
    const defaultRates = {
      hourlyRate: 0,
      emergencyRate: 0,
      minimumCharge: 0,
      travelFee: 0
    }

    // Default insurance info if not provided
    const defaultInsurance = {
      hasLiabilityInsurance: false,
      liabilityAmount: 0,
      hasWorkerCompensation: false,
      policyNumber: '',
      expiryDate: '',
      insuranceCompany: ''
    }

    return {
      id: `contractor-${Date.now()}`,
      // Use backend field names with fallback to frontend names
      name: data.contact_name || data.name || '',
      company: data.company_name || data.company,
      companyName: data.company_name || data.company,
      contactName: data.contact_name || data.name,
      businessType: data.business_type || data.businessType,
      email: data.email,
      phone: data.phone,
      address: data.address,
      specialties: data.specialties,
      status: 'pending_approval',
      totalJobs: 0,
      completedJobs: 0,
      averageRating: 0,
      certifications: data.certifications?.map((cert, index) => ({
        id: `cert-${index}`,
        ...cert,
        verified: false
      })) || [],
      availability: data.availability || defaultAvailability,
      rates: data.rates || defaultRates,
      preferredAreas: data.preferredAreas,
      emergencyAvailable: data.emergencyAvailable || false,
      insuranceInfo: data.insuranceInfo || defaultInsurance,
      documents: [],
      paymentTerms: data.paymentTerms,
      notes: data.notes,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString()
    }
  }

  private getMockDocuments(contractorId: string): ContractorDocument[] {
    return [
      {
        id: 'doc-1',
        name: 'Business License.pdf',
        type: 'license',
        url: '/mock-documents/license.pdf',
        uploadedAt: new Date().toISOString(),
        verified: false
      }
    ]
  }

  private getMockDocument(): ContractorDocument {
    return {
      id: `doc-${Date.now()}`,
      name: 'Document.pdf',
      type: 'other',
      url: '/mock-documents/document.pdf',
      uploadedAt: new Date().toISOString(),
      verified: true
    }
  }

  private getMockCertification(): ContractorCertification {
    return {
      id: `cert-${Date.now()}`,
      name: 'Plumbing License',
      issuingBody: 'State Board',
      issueDate: '2023-01-01',
      expiryDate: '2025-01-01',
      certificateNumber: 'PL123456',
      verified: false
    }
  }

  private getMockAvailableContractors(specialty: MaintenanceCategory): Contractor[] {
    const contractors = this.getAllMockContractors()
    return contractors.filter(c => 
      c.status === 'active' && 
      c.specialties.includes(specialty)
    ).slice(0, 5)
  }

  private getMockPerformanceMetrics(contractorId: string, period: string): ContractorPerformanceMetrics {
    return {
      contractorId,
      period: period as any,
      jobsCompleted: 15,
      jobsCancelled: 1,
      averageCompletionTime: 24,
      averageRating: 4.5,
      totalEarnings: 7500,
      onTimeDeliveryRate: 93,
      customerSatisfactionRate: 89,
      repeatCustomerRate: 65
    }
  }

  private getMockStatistics(): ContractorStatistics {
    return {
      total: 45,
      active: 38,
      inactive: 5,
      suspended: 2,
      averageRating: 4.2,
      totalJobsCompleted: 1250,
      averageJobsPerContractor: 28,
      topPerformers: [
        { id: 'contractor-1', name: 'ABC Plumbing', rating: 4.8, completedJobs: 85 },
        { id: 'contractor-2', name: 'ElectricPro', rating: 4.7, completedJobs: 72 },
        { id: 'contractor-3', name: 'HVAC Masters', rating: 4.6, completedJobs: 68 }
      ],
      specialtyDistribution: {
        'plumbing': 12,
        'electrical': 10,
        'hvac': 8,
        'appliance': 6,
        'flooring': 4,
        'painting': 3,
        'roofing': 2,
        'carpentry': 2,
        'landscaping': 1,
        'security': 1,
        'cleaning': 0,
        'general': 0,
        'emergency': 0
      }
    }
  }

  private createMockExport(format: string, filters?: ContractorFilters): void {
    const contractors = this.getMockContractors(filters).contractors
    const data = JSON.stringify(contractors, null, 2)
    const blob = new Blob([data], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `contractors-export-${Date.now()}.json`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }

  private getAllMockContractors(): Contractor[] {
    const now = new Date()
    const lastWeek = new Date(now.getTime() - 7 * 24 * 60 * 60 * 1000)
    
    return [
      {
        id: 'contractor-1',
        name: 'John Smith',
        company: 'ABC Plumbing',
        email: 'john@abcplumbing.com',
        phone: '+1 (555) 123-4567',
        address: '123 Trade St, City, State 12345',
        specialties: ['plumbing', 'appliance'],
        status: 'active',
        rating: 4.8,
        totalJobs: 120,
        completedJobs: 115,
        averageRating: 4.8,
        certifications: [
          {
            id: 'cert-1',
            name: 'Master Plumber License',
            issuingBody: 'State Licensing Board',
            issueDate: '2020-01-01',
            expiryDate: '2025-01-01',
            certificateNumber: 'MPL-2020-001',
            verified: true
          }
        ],
        availability: {
          monday: true,
          tuesday: true,
          wednesday: true,
          thursday: true,
          friday: true,
          saturday: true,
          sunday: false,
          startTime: '08:00',
          endTime: '17:00',
          timeZone: 'America/New_York'
        },
        rates: {
          hourlyRate: 75,
          emergencyRate: 120,
          minimumCharge: 100,
          travelFee: 25
        },
        preferredAreas: ['Downtown', 'Midtown', 'Suburbs'],
        emergencyAvailable: true,
        insuranceInfo: {
          hasLiabilityInsurance: true,
          liabilityAmount: 1000000,
          hasWorkerCompensation: true,
          policyNumber: 'INS-123456789',
          expiryDate: '2024-12-31',
          insuranceCompany: 'Professional Contractors Insurance'
        },
        documents: [
          {
            id: 'doc-1',
            name: 'Business License.pdf',
            type: 'license',
            url: '/documents/business-license.pdf',
            uploadedAt: '2023-01-01T00:00:00Z',
            verified: true
          },
          {
            id: 'doc-2',
            name: 'Insurance Certificate.pdf',
            type: 'insurance',
            url: '/documents/insurance-cert.pdf',
            uploadedAt: '2023-01-15T00:00:00Z',
            expiryDate: '2024-12-31',
            verified: true
          }
        ],
        paymentTerms: 'Net 30 days',
        notes: 'Excellent work quality, very reliable',
        createdAt: '2022-06-01T00:00:00Z',
        updatedAt: lastWeek.toISOString(),
        lastActive: lastWeek.toISOString()
      },
      {
        id: 'contractor-2',
        name: 'Sarah Johnson',
        company: 'ElectricPro Services',
        email: 'sarah@electricpro.com',
        phone: '+1 (555) 987-6543',
        address: '456 Electric Ave, City, State 12345',
        specialties: ['electrical', 'security'],
        status: 'active',
        rating: 4.6,
        totalJobs: 85,
        completedJobs: 82,
        averageRating: 4.6,
        certifications: [
          {
            id: 'cert-2',
            name: 'Licensed Electrician',
            issuingBody: 'Electrical Contractors Board',
            issueDate: '2019-03-15',
            expiryDate: '2024-03-15',
            certificateNumber: 'EC-2019-042',
            verified: true
          }
        ],
        availability: {
          monday: true,
          tuesday: true,
          wednesday: true,
          thursday: true,
          friday: true,
          saturday: false,
          sunday: false,
          startTime: '07:00',
          endTime: '16:00',
          timeZone: 'America/New_York'
        },
        rates: {
          hourlyRate: 85,
          emergencyRate: 140,
          minimumCharge: 125,
          travelFee: 30
        },
        preferredAreas: ['Industrial District', 'Commercial Zone'],
        emergencyAvailable: true,
        insuranceInfo: {
          hasLiabilityInsurance: true,
          liabilityAmount: 2000000,
          hasWorkerCompensation: true,
          policyNumber: 'INS-987654321',
          expiryDate: '2024-08-31',
          insuranceCompany: 'Trade Professional Insurance'
        },
        documents: [],
        paymentTerms: 'Due upon completion',
        notes: 'Specializes in commercial electrical work',
        createdAt: '2022-08-15T00:00:00Z',
        updatedAt: new Date(now.getTime() - 2 * 24 * 60 * 60 * 1000).toISOString(),
        lastActive: new Date(now.getTime() - 2 * 24 * 60 * 60 * 1000).toISOString()
      }
    ]
  }
}

export const contractorApi = new ContractorApiService()

// Legacy compatibility - keep static interface for backward compatibility
export const ContractorService = {
  getContractors: (filters?: ContractorFilters) => contractorApi.getContractors(filters),
  getContractor: (id: string) => contractorApi.getContractor(id),
  createContractor: (data: CreateContractorRequest) => contractorApi.createContractor(data),
  updateContractor: (id: string, updates: UpdateContractorRequest) => contractorApi.updateContractor(id, updates),
  deleteContractor: (id: string) => contractorApi.deleteContractor(id),
  activateContractor: (id: string) => contractorApi.activateContractor(id),
  deactivateContractor: (id: string, reason?: string) => contractorApi.deactivateContractor(id, reason),
  suspendContractor: (id: string, reason: string) => contractorApi.suspendContractor(id, reason),
  uploadContractorDocuments: (contractorId: string, files: File[], documentType: any, onProgress?: any) => 
    contractorApi.uploadContractorDocuments(contractorId, files, documentType, onProgress),
  verifyContractorDocument: (contractorId: string, documentId: string) => 
    contractorApi.verifyContractorDocument(contractorId, documentId),
  addContractorCertification: (contractorId: string, certification: any) => 
    contractorApi.addContractorCertification(contractorId, certification),
  updateContractorCertification: (contractorId: string, certificationId: string, updates: any) => 
    contractorApi.updateContractorCertification(contractorId, certificationId, updates),
  getAvailableContractors: (specialty: MaintenanceCategory, date?: string, emergencyOnly?: boolean) => 
    contractorApi.getAvailableContractors(specialty, date, emergencyOnly),
  assignContractor: (assignment: ContractorAssignmentRequest) => contractorApi.assignContractor(assignment),
  getContractorPerformanceMetrics: (contractorId: string, period?: any) => 
    contractorApi.getContractorPerformanceMetrics(contractorId, period),
  getContractorStatistics: () => contractorApi.getContractorStatistics(),
  exportContractors: (format: 'csv' | 'excel' | 'pdf', filters?: ContractorFilters) => 
    contractorApi.exportContractors(format, filters)
}