import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'
import teamInvitationApi from '@/services/teamInvitationApi'
import { apiClient } from '@/services/apiClient'

vi.mock('@/services/apiClient')

describe('teamInvitationApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('createBulkInvitations should POST to /api/v1/users/invitations/bulk', async () => {
    const invitations = [
      { email: 'user1@example.com', role: 'agency_manager' },
      { email: 'user2@example.com', role: 'property_manager' },
    ]

    const mockResponse = {
      data: {
        data: {
          successful: [],
          failed: [],
          summary: {
            total: 2,
            successful: 0,
            failed: 0,
            email_send_failures: 0,
          },
        },
      },
    }

    vi.mocked(apiClient.post).mockResolvedValue(mockResponse as any)

    const result = await teamInvitationApi.createBulkInvitations(invitations)

    expect(apiClient.post).toHaveBeenCalledWith('/api/v1/users/invitations/bulk', {
      invitations,
    })
    expect(result.summary.total).toBe(2)
  })

  it('listInvitations should GET /api/v1/users/invitations with params', async () => {
    const mockResponse = {
      data: {
        data: {
          invitations: [],
          count: 0,
        },
      },
    }

    vi.mocked(apiClient.get).mockResolvedValue(mockResponse as any)

    const params = { status: 'pending', limit: 10, offset: 0 }
    const result = await teamInvitationApi.listInvitations(params)

    expect(apiClient.get).toHaveBeenCalledWith('/api/v1/users/invitations', {
      params,
    })
    expect(result.count).toBe(0)
  })

  it('validateInvitation should GET /api/v1/users/invitations/validate', async () => {
    const token = 'test-token'
    const mockResponse = {
      data: {
        data: {
          id: 'inv-1',
          email: 'invitee@example.com',
          role: 'agency_manager',
          role_name: 'Agency Manager',
          organization_name: 'MAAGI Demo Company',
          inviter_name: 'Admin User',
          expires_at: '2026-01-01T00:00:00Z',
          status: 'pending',
        },
      },
    }

    vi.mocked(apiClient.get).mockResolvedValue(mockResponse as any)

    const result = await teamInvitationApi.validateInvitation(token)

    expect(apiClient.get).toHaveBeenCalledWith('/api/v1/users/invitations/validate', {
      params: { token },
    })
    expect(result.email).toBe('invitee@example.com')
  })

  it('acceptInvitation should POST to /api/v1/invitations/accept', async () => {
    const payload = {
      token: 'test-token',
      first_name: 'John',
      last_name: 'Doe',
      password: 'password123',
    }

    const mockResponse = {
      data: {
        data: {
          user: { id: 'user-1', email: 'invitee@example.com' },
          access_token: 'access-token',
          refresh_token: 'refresh-token',
        },
      },
    }

    vi.mocked(apiClient.post).mockResolvedValue(mockResponse as any)

    const result = await teamInvitationApi.acceptInvitation(payload)

    expect(apiClient.post).toHaveBeenCalledWith('/api/v1/invitations/accept', payload)
    expect(result.access_token).toBe('access-token')
  })
})

