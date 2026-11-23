/**
 * Common API types and interfaces for MAAGI system
 * These types provide consistency across all API services
 */

// Base API response structure
export interface ApiResponse<T = any> {
  success: boolean
  data: T
  message?: string
  errors?: Record<string, string[]>
  meta?: ResponseMeta
}

// Paginated response structure
export interface PaginatedResponse<T = any> {
  data: T[]
  pagination: {
    page: number
    limit: number
    total: number
    totalPages: number
    hasNext: boolean
    hasPrev: boolean
  }
  meta?: ResponseMeta
}

// Response metadata
export interface ResponseMeta {
  timestamp: string
  requestId?: string
  version?: string
  [key: string]: any
}

// Common filter parameters
export interface BaseFilters {
  page?: number
  limit?: number
  search?: string
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
  createdAfter?: string
  createdBefore?: string
  updatedAfter?: string
  updatedBefore?: string
}

// API Error structure
export interface ApiError {
  message: string
  status: number
  code?: string
  details?: any
  timestamp: string
  path?: string
}

// Request configuration options
export interface ApiRequestConfig {
  timeout?: number
  retries?: number
  retryDelay?: number
  skipAuth?: boolean
  skipErrorHandler?: boolean
  metadata?: {
    startTime?: number
    requestId?: string
    [key: string]: any
  }
}

// Upload progress callback
export interface UploadProgressCallback {
  (progress: {
    loaded: number
    total: number
    percentage: number
  }): void
}

// File upload options
export interface FileUploadOptions extends ApiRequestConfig {
  onProgress?: UploadProgressCallback
  allowedTypes?: string[]
  maxSize?: number
}

// Validation error structure
export interface ValidationError {
  field: string
  message: string
  code: string
  value?: any
}

// Health check response
export interface HealthResponse {
  status: 'healthy' | 'unhealthy'
  version: string
  timestamp: string
  services?: Record<string, {
    status: 'healthy' | 'unhealthy'
    latency?: number
    message?: string
  }>
}

// Generic CRUD operations interface
export interface CrudOperations<T, CreateT = Partial<T>, UpdateT = Partial<T>, FiltersT = BaseFilters> {
  getAll(filters?: FiltersT): Promise<PaginatedResponse<T>>
  getById(id: string): Promise<T>
  create(data: CreateT): Promise<T>
  update(id: string, data: UpdateT): Promise<T>
  delete(id: string): Promise<void>
}

// API service base interface
export interface BaseApiService {
  readonly baseUrl: string
  readonly serviceName: string
  healthCheck(): Promise<HealthResponse>
}

// Money value object for financial operations
export interface Money {
  amount: number
  currency: string
}