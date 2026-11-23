import { describe, it, expect, beforeEach, vi, afterEach } from 'vitest'

const { mockGet, mockPut } = vi.hoisted(() => ({
  mockGet: vi.fn(),
  mockPut: vi.fn(),
}))

vi.mock('@/services/apiClient', () => {
  const client = {
    get: mockGet,
    put: mockPut,
    post: vi.fn(),
    patch: vi.fn(),
    delete: vi.fn(),
    interceptors: {
      request: { use: vi.fn() },
      response: { use: vi.fn() },
    },
  }
  return {
    createApiClient: vi.fn(() => client),
    apiClient: client,
    on403Return: vi.fn((err: unknown) => {
      throw err
    }),
    setPermissionChecker: vi.fn(),
  }
})

import { workflowConfigApi } from '@/services/workflowConfigApi'

describe('workflowConfigApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  describe('listWorkflows', () => {
    it('returns data array from wrapped response', async () => {
      const mockDefs = [
        {
          workflow_type: 'lease_lifecycle',
          name: 'Lease',
          module: 'rental',
          version: 1,
          stages: [{ id: 'draft', required: true, label: 'Draft' }],
          is_active: true,
        },
      ]
      mockGet.mockResolvedValue({
        data: { success: true, message: 'ok', data: mockDefs },
      })

      const result = await workflowConfigApi.listWorkflows()

      expect(result).toEqual(mockDefs)
      expect(mockGet).toHaveBeenCalledWith('/workflows')
    })
  })

  describe('getEffectiveWorkflow', () => {
    it('encodes workflow type in path', async () => {
      const effective = {
        workflow_type: 'lease_lifecycle',
        name: 'Lease',
        module: 'rental',
        all_stages: [],
        active_stages: [],
        universal_transitions: [],
        terminal_states: [],
      }
      mockGet.mockResolvedValue({
        data: { success: true, data: effective },
      })

      const result = await workflowConfigApi.getEffectiveWorkflow('lease_lifecycle')

      expect(result).toEqual(effective)
      expect(mockGet).toHaveBeenCalledWith('/workflows/lease_lifecycle/effective')
    })
  })

  describe('saveOverrides', () => {
    it('PUTs enabled_stages payload', async () => {
      mockPut.mockResolvedValue({
        data: { success: true, message: 'saved', data: {} },
      })

      await workflowConfigApi.saveOverrides('lease_lifecycle', { visiting: true, vetting: false })

      expect(mockPut).toHaveBeenCalledWith('/workflows/lease_lifecycle/overrides', {
        enabled_stages: { visiting: true, vetting: false },
      })
    })
  })
})
