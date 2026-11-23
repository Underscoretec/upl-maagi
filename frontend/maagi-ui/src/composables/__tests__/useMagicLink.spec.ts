/**
 * Unit tests for useMagicLink composable
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useMagicLink } from '../useMagicLink'
import { magicLinkService } from '@/services/magicLink.service'

// Mock the service
vi.mock('@/services/magicLink.service', () => ({
  magicLinkService: {
    requestMagicLink: vi.fn(),
    verifyMagicLink: vi.fn()
  }
}))

describe('useMagicLink', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('requestMagicLink', () => {
    it('should successfully request a magic link', async () => {
      const { requestMagicLink, isRequesting, successMessage, error } = useMagicLink()

      const mockResponse = { email: 'test@example.com', expiresIn: 900 }
      vi.mocked(magicLinkService.requestMagicLink).mockResolvedValue(mockResponse)

      expect(isRequesting.value).toBe(false)

      const promise = requestMagicLink('test@example.com')
      expect(isRequesting.value).toBe(true)

      await promise

      expect(isRequesting.value).toBe(false)
      expect(successMessage.value).toContain('test@example.com')
      expect(error.value).toBeNull()
      expect(magicLinkService.requestMagicLink).toHaveBeenCalledWith('test@example.com', 'default')
    })

    it('should handle request errors gracefully', async () => {
      const { requestMagicLink, isRequesting, successMessage, error } = useMagicLink()

      const errorMessage = 'Service unavailable'
      vi.mocked(magicLinkService.requestMagicLink).mockRejectedValue(new Error(errorMessage))

      await expect(requestMagicLink('test@example.com')).rejects.toThrow()

      expect(isRequesting.value).toBe(false)
      expect(error.value).toContain(errorMessage)
      expect(successMessage.value).toBeNull()
    })

    it('should accept custom tenant ID', async () => {
      const { requestMagicLink } = useMagicLink()

      const mockResponse = { email: 'test@example.com', expiresIn: 900 }
      vi.mocked(magicLinkService.requestMagicLink).mockResolvedValue(mockResponse)

      await requestMagicLink('test@example.com', 'custom-tenant')

      expect(magicLinkService.requestMagicLink).toHaveBeenCalledWith('test@example.com', 'custom-tenant')
    })
  })

  describe('verifyMagicLink', () => {
    it('should successfully verify a magic link', async () => {
      const { verifyMagicLink, isVerifying, successMessage, error } = useMagicLink()

      const mockResponse = {
        accessToken: 'token123',
        refreshToken: 'refresh123',
        user: { id: '1', email: 'test@example.com' }
      }
      vi.mocked(magicLinkService.verifyMagicLink).mockResolvedValue(mockResponse)

      expect(isVerifying.value).toBe(false)

      const promise = verifyMagicLink('valid-token')
      expect(isVerifying.value).toBe(true)

      const result = await promise

      expect(isVerifying.value).toBe(false)
      expect(result).toEqual(mockResponse)
      expect(successMessage.value).toContain('successful')
      expect(error.value).toBeNull()
    })

    it('should handle verification errors', async () => {
      const { verifyMagicLink, isVerifying, error } = useMagicLink()

      const errorMessage = 'Invalid token'
      vi.mocked(magicLinkService.verifyMagicLink).mockRejectedValue(new Error(errorMessage))

      await expect(verifyMagicLink('invalid-token')).rejects.toThrow()

      expect(isVerifying.value).toBe(false)
      expect(error.value).toContain(errorMessage)
    })
  })

  describe('clearMessages', () => {
    it('should clear error and success messages', async () => {
      const { requestMagicLink, clearMessages, error, successMessage } = useMagicLink()

      vi.mocked(magicLinkService.requestMagicLink).mockResolvedValue({
        email: 'test@example.com',
        expiresIn: 900
      })

      await requestMagicLink('test@example.com')
      expect(successMessage.value).not.toBeNull()

      clearMessages()
      expect(successMessage.value).toBeNull()
      expect(error.value).toBeNull()
    })
  })
})
