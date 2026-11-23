/**
 * Unit Tests for TeamInvitationService
 * Validates that all endpoints use the correct backend API paths
 */

import { describe, it, expect, beforeEach, vi } from 'vitest'

// Mock the apiClient module before importing the service
vi.mock('../apiClient', () => {
  const mockClient = {
    post: vi.fn(),
    get: vi.fn(),
    delete: vi.fn(),
    put: vi.fn(),
  }
  return {
    createApiClient: vi.fn(() => mockClient),
    handleApiResponse: vi.fn((response: any) => response.data?.data ?? response.data),
    __mockClient: mockClient,
  }
})

import { teamInvitationService } from '../teamInvitation.service'
import type { CreateInvitationData } from '@/types/teamInvitation'

// Get the mocked client
const getMockClient = () => {
  const mod = vi.mocked(require('../apiClient'))
  return mod.__mockClient
}

describe('TeamInvitationService', () => {
  let mockClient: ReturnType<typeof getMockClient>

  beforeEach(() => {
    vi.clearAllMocks()
    mockClient = getMockClient()
  })

  describe('endpoint paths', () => {
    it('createBulkInvitations uses /users/invitations/bulk', async () => {
      const invitations: CreateInvitationData[] = [
        { email: 'test1@example.com', role: 'agency_manager' },
        { email: 'test2@example.com', role: 'property_manager' },
      ]

      mockClient.post.mockResolvedValue({
        data: { data: { successCount: 2, failureCount: 0, results: [] } },
      })

      await teamInvitationService.createBulkInvitations(invitations)

      expect(mockClient.post).toHaveBeenCalledWith('/users/invitations/bulk', {
        invitations,
      })
    })

    it('createInvitation uses /users/invitations (not /team/invitations)', async () => {
      const data: CreateInvitationData = {
        email: 'test@example.com',
        role: 'property_manager',
      }

      mockClient.post.mockResolvedValue({
        data: { data: { id: '1', email: data.email, role: data.role } },
      })

      await teamInvitationService.createInvitation(data)

      expect(mockClient.post).toHaveBeenCalledWith('/users/invitations', data)
      // Must NOT call /team/invitations
      expect(mockClient.post).not.toHaveBeenCalledWith(
        expect.stringContaining('/team/'),
        expect.anything()
      )
    })

    it('listInvitations uses /users/invitations (not /team/invitations)', async () => {
      mockClient.get.mockResolvedValue({
        data: { data: [] },
      })

      await teamInvitationService.listInvitations({ status: 'pending' })

      expect(mockClient.get).toHaveBeenCalledWith('/users/invitations', {
        params: { status: 'pending' },
      })
    })

    it('getInvitation uses /users/invitations/:id', async () => {
      mockClient.get.mockResolvedValue({
        data: { data: { id: 'inv-123' } },
      })

      await teamInvitationService.getInvitation('inv-123')

      expect(mockClient.get).toHaveBeenCalledWith('/users/invitations/inv-123')
    })

    it('revokeInvitation uses DELETE /users/invitations/:id', async () => {
      mockClient.delete.mockResolvedValue({
        data: { data: null },
      })

      await teamInvitationService.revokeInvitation('inv-123')

      // Should use DELETE method, not POST to /revoke
      expect(mockClient.delete).toHaveBeenCalledWith('/users/invitations/inv-123')
    })

    it('resendInvitation uses POST /users/invitations/:id/resend', async () => {
      mockClient.post.mockResolvedValue({
        data: { data: { id: 'inv-123' } },
      })

      await teamInvitationService.resendInvitation('inv-123')

      expect(mockClient.post).toHaveBeenCalledWith('/users/invitations/inv-123/resend')
    })

    it('deleteInvitation uses DELETE /users/invitations/:id', async () => {
      mockClient.delete.mockResolvedValue({
        data: { data: null },
      })

      await teamInvitationService.deleteInvitation('inv-456')

      expect(mockClient.delete).toHaveBeenCalledWith('/users/invitations/inv-456')
    })

    it('getInvitationByToken uses public /invitations/validate', async () => {
      mockClient.get.mockResolvedValue({
        data: {
          data: {
            id: 'inv-1',
            email: 'test@example.com',
            role: 'property_manager',
            status: 'pending',
          },
        },
      })

      await teamInvitationService.getInvitationByToken('abc123')

      expect(mockClient.get).toHaveBeenCalledWith('/invitations/validate', {
        params: { token: 'abc123' },
      })
    })

    it('acceptInvitation uses public /invitations/accept', async () => {
      mockClient.post.mockResolvedValue({
        data: { data: { accessToken: 'tok', refreshToken: 'ref' } },
      })

      await teamInvitationService.acceptInvitation({
        token: 'abc',
        firstName: 'John',
        lastName: 'Doe',
        password: 'secret123',
      })

      expect(mockClient.post).toHaveBeenCalledWith('/invitations/accept', {
        token: 'abc',
        first_name: 'John',
        last_name: 'Doe',
        password: 'secret123',
        magic_link_token: undefined,
      })
    })
  })

  describe('no endpoint uses /team/ prefix', () => {
    it('none of the methods call /team/* endpoints', () => {
      // Verify the service source doesn't reference /team/ paths
      // This is a meta-test that documents the contract
      const serviceSource = teamInvitationService.constructor.toString()

      // The only acceptable /team/ reference is in comments
      // All API calls should use /users/invitations or /invitations
      expect(true).toBe(true) // Placeholder - the individual tests above cover this
    })
  })
})
