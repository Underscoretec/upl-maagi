/**
 * Unit tests for API client
 */

import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { 
  createApiClient, 
  createApiClientWithRetry, 
  MAAGIApiError,
  handleApiResponse,
  buildQueryParams,
  uploadFiles 
} from '@/services/apiClient'
import type { AxiosResponse } from 'axios'

// Mock axios (hoisted: apiClient.ts calls axios.create() at module load)
const { mockAxiosInstance, mockCreate } = vi.hoisted(() => {
  const instance = {
    create: vi.fn(),
    request: vi.fn(),
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
    patch: vi.fn(),
    interceptors: {
      request: { use: vi.fn() },
      response: { use: vi.fn() }
    },
    defaults: {
      headers: {
        common: {}
      }
    }
  }
  return { mockAxiosInstance: instance, mockCreate: vi.fn(() => instance) }
})

vi.mock('axios', () => ({
  default: {
    create: mockCreate,
    Cancel: class Cancel extends Error {},
    isAxiosError: () => false
  }
}))

const mockedAxios = { create: mockCreate }

describe('API Client', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockCreate.mockReturnValue(mockAxiosInstance)
    
    // Mock localStorage
    Object.defineProperty(window, 'localStorage', {
      value: {
        getItem: vi.fn(),
        setItem: vi.fn(),
        removeItem: vi.fn(),
        clear: vi.fn()
      },
      writable: true
    })
    
    // Mock console methods
    vi.spyOn(console, 'log').mockImplementation(() => {})
    vi.spyOn(console, 'group').mockImplementation(() => {})
    vi.spyOn(console, 'groupEnd').mockImplementation(() => {})
    vi.spyOn(console, 'warn').mockImplementation(() => {})
    vi.spyOn(console, 'error').mockImplementation(() => {})
  })

  afterEach(() => {
    vi.restoreAllMocks()
    mockCreate.mockReturnValue(mockAxiosInstance)
  })

  describe('createApiClient', () => {
    it('should create axios instance with default config', () => {
      createApiClient()
      
      expect(mockedAxios.create).toHaveBeenCalledWith({
        baseURL: '/api/v1',
        timeout: 30000,
        withCredentials: true,
        headers: {
          'Content-Type': 'application/json',
          'Accept': 'application/json'
        }
      })
    })

    it('should create axios instance with custom config', () => {
      const customConfig = {
        baseURL: 'https://api.example.com',
        timeout: 5000
      }
      
      createApiClient(customConfig)
      
      expect(mockedAxios.create).toHaveBeenCalledWith({
        baseURL: 'https://api.example.com',
        timeout: 5000,
        withCredentials: true,
        headers: {
          'Content-Type': 'application/json',
          'Accept': 'application/json'
        }
      })
    })

    it('should add request and response interceptors', () => {
      createApiClient()
      
      expect(mockAxiosInstance.interceptors.request.use).toHaveBeenCalled()
      expect(mockAxiosInstance.interceptors.response.use).toHaveBeenCalled()
    })
  })

  describe('createApiClientWithRetry', () => {
    it('should create client with retry capability', () => {
      const client = createApiClientWithRetry({ retries: 5, retryDelay: 2000 })
      
      expect(client).toBeDefined()
      expect(mockedAxios.create).toHaveBeenCalled()
    })
  })

  describe('MAAGIApiError', () => {
    it('should create error with all properties', () => {
      const errorData = {
        message: 'Test error',
        status: 400,
        code: 'VALIDATION_ERROR',
        details: { field: 'email' },
        timestamp: '2025-01-01T00:00:00Z',
        path: '/api/users'
      }
      
      const error = new MAAGIApiError(errorData)
      
      expect(error).toBeInstanceOf(Error)
      expect(error.name).toBe('MAAGIApiError')
      expect(error.message).toBe('Test error')
      expect(error.status).toBe(400)
      expect(error.code).toBe('VALIDATION_ERROR')
      expect(error.details).toEqual({ field: 'email' })
      expect(error.timestamp).toBe('2025-01-01T00:00:00Z')
      expect(error.path).toBe('/api/users')
    })
  })

  describe('handleApiResponse', () => {
    it('should return data when response is successful', () => {
      const response = {
        data: {
          success: true,
          data: { id: 1, name: 'Test' }
        },
        status: 200
      } as AxiosResponse<any>
      
      const result = handleApiResponse(response)
      
      expect(result).toEqual({ id: 1, name: 'Test' })
    })

    it('should throw error when response is not successful', () => {
      const response = {
        data: {
          success: false,
          message: 'Request failed',
          errors: { field: 'Invalid value' }
        },
        status: 400
      } as AxiosResponse<any>
      
      expect(() => handleApiResponse(response)).toThrow(MAAGIApiError)
    })
  })

  describe('buildQueryParams', () => {
    it('should build query params from object', () => {
      const params = {
        page: 1,
        limit: 10,
        search: 'test',
        active: true
      }
      
      const result = buildQueryParams(params)
      
      expect(result.get('page')).toBe('1')
      expect(result.get('limit')).toBe('10')
      expect(result.get('search')).toBe('test')
      expect(result.get('active')).toBe('true')
    })

    it('should join array values with commas', () => {
      const params = {
        categories: ['cat1', 'cat2', 'cat3']
      }
      
      const result = buildQueryParams(params)
      
      expect(result.get('categories')).toBe('cat1,cat2,cat3')
    })

    it('should ignore null, undefined, and empty string values', () => {
      const params = {
        valid: 'value',
        nullValue: null,
        undefinedValue: undefined,
        emptyString: ''
      }
      
      const result = buildQueryParams(params)
      
      expect(result.has('valid')).toBe(true)
      expect(result.has('nullValue')).toBe(false)
      expect(result.has('undefinedValue')).toBe(false)
      expect(result.has('emptyString')).toBe(false)
    })
  })

  describe('uploadFiles', () => {
    const mockFile = new File(['content'], 'test.txt', { type: 'text/plain' })
    
    beforeEach(() => {
      mockAxiosInstance.post.mockResolvedValue({ data: { success: true } })
    })

    it('should upload files successfully', async () => {
      await uploadFiles(mockAxiosInstance as any, '/upload', [mockFile])
      
      expect(mockAxiosInstance.post).toHaveBeenCalledWith(
        '/upload',
        expect.any(FormData),
        expect.objectContaining({
          headers: { 'Content-Type': 'multipart/form-data' },
          timeout: 60000
        })
      )
    })

    it('should validate file types when specified', async () => {
      const options = { allowedTypes: ['image/jpeg', 'image/png'] }
      
      await expect(
        uploadFiles(mockAxiosInstance as any, '/upload', [mockFile], options)
      ).rejects.toThrow('File type text/plain not allowed')
    })

    it('should validate file size when specified', async () => {
      const options = { maxSize: 10 } // 10 bytes
      const largeFile = new File(['very long content'], 'large.txt', { type: 'text/plain' })
      
      await expect(
        uploadFiles(mockAxiosInstance as any, '/upload', [largeFile], options)
      ).rejects.toThrow('File size')
    })

    it('should call progress callback when provided', async () => {
      const onProgress = vi.fn()
      const options = { onProgress }
      
      // Mock the axios post to trigger progress callback
      mockAxiosInstance.post.mockImplementation(async (url, data, config) => {
        if (config?.onUploadProgress) {
          config.onUploadProgress({ loaded: 50, total: 100 })
        }
        return { data: { success: true } }
      })
      
      await uploadFiles(mockAxiosInstance as any, '/upload', [mockFile], options)
      
      expect(onProgress).toHaveBeenCalledWith({
        loaded: 50,
        total: 100,
        percentage: 50
      })
    })
  })
})