/**
 * Unit tests for useWorkflow composable
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useWorkflow } from '../useWorkflow'
import { prospectApi } from '@/services/prospectApi'
import { leaseApi } from '@/services/leaseApi'

// Mock the prospect API service
vi.mock('@/services/prospectApi', () => ({
  prospectApi: {
    getAvailableTransitions: vi.fn(),
    transitionProspect: vi.fn()
  }
}))

// Mock the lease API service
vi.mock('@/services/leaseApi', () => ({
  leaseApi: {
    getAvailableTransitions: vi.fn(),
    transitionLease: vi.fn()
  }
}))

const ENTITY_ID = 'prospect-abc-123'

const mockTransitions = {
  current_status: 'applicant',
  workflow_type: 'prospect_to_renter',
  transitions: ['approve', 'reject', 'request_info']
}

const mockProspect = {
  id: ENTITY_ID,
  status: 'approved',
  first_name: 'Jane',
  last_name: 'Doe',
  email: 'jane.doe@example.com'
}

describe('useWorkflow', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('should initialise with default state', () => {
    const { transitions, loading, error, availableActions, isTerminal } = useWorkflow('prospect_to_renter')

    expect(transitions.value).toBeNull()
    expect(loading.value).toBe(false)
    expect(error.value).toBeNull()
    expect(availableActions.value).toEqual([])
    expect(isTerminal.value).toBe(false)
  })

  describe('loadTransitions', () => {
    it('should load transitions and update state for prospect_to_renter workflow', async () => {
      vi.mocked(prospectApi.getAvailableTransitions).mockResolvedValue(mockTransitions)

      const { loadTransitions, transitions, loading, error } = useWorkflow('prospect_to_renter')

      const promise = loadTransitions(ENTITY_ID)
      expect(loading.value).toBe(true)

      await promise

      expect(loading.value).toBe(false)
      expect(error.value).toBeNull()
      expect(transitions.value).toEqual(mockTransitions)
      expect(prospectApi.getAvailableTransitions).toHaveBeenCalledWith(ENTITY_ID)
    })

    it('should not call the API for unsupported workflow types', async () => {
      const { loadTransitions, transitions } = useWorkflow('unsupported_workflow')

      await loadTransitions(ENTITY_ID)

      expect(prospectApi.getAvailableTransitions).not.toHaveBeenCalled()
      expect(transitions.value).toBeNull()
    })

    it('should set error message and clear loading on API failure', async () => {
      vi.mocked(prospectApi.getAvailableTransitions).mockRejectedValue(new Error('Network error'))

      const { loadTransitions, loading, error, transitions } = useWorkflow('prospect_to_renter')

      await loadTransitions(ENTITY_ID)

      expect(loading.value).toBe(false)
      expect(error.value).toBe('Network error')
      expect(transitions.value).toBeNull()
    })

    it('should use fallback error message when the thrown error has no message', async () => {
      vi.mocked(prospectApi.getAvailableTransitions).mockRejectedValue({})

      const { loadTransitions, error } = useWorkflow('prospect_to_renter')

      await loadTransitions(ENTITY_ID)

      expect(error.value).toBe('Failed to load transitions')
    })
  })

  describe('canPerformAction', () => {
    it('should return true when the action is in the transitions list', async () => {
      vi.mocked(prospectApi.getAvailableTransitions).mockResolvedValue(mockTransitions)

      const { loadTransitions, canPerformAction } = useWorkflow('prospect_to_renter')
      await loadTransitions(ENTITY_ID)

      expect(canPerformAction('approve')).toBe(true)
      expect(canPerformAction('reject')).toBe(true)
    })

    it('should return false when the action is not in the transitions list', async () => {
      vi.mocked(prospectApi.getAvailableTransitions).mockResolvedValue(mockTransitions)

      const { loadTransitions, canPerformAction } = useWorkflow('prospect_to_renter')
      await loadTransitions(ENTITY_ID)

      expect(canPerformAction('convert_to_renter')).toBe(false)
    })

    it('should return false when transitions have not been loaded', () => {
      const { canPerformAction } = useWorkflow('prospect_to_renter')

      expect(canPerformAction('approve')).toBe(false)
    })
  })

  describe('availableActions (computed)', () => {
    it('should reflect the transitions list after loading', async () => {
      vi.mocked(prospectApi.getAvailableTransitions).mockResolvedValue(mockTransitions)

      const { loadTransitions, availableActions } = useWorkflow('prospect_to_renter')
      await loadTransitions(ENTITY_ID)

      expect(availableActions.value).toEqual(['approve', 'reject', 'request_info'])
    })

    it('should return an empty array before transitions are loaded', () => {
      const { availableActions } = useWorkflow('prospect_to_renter')

      expect(availableActions.value).toEqual([])
    })
  })

  describe('isTerminal (computed)', () => {
    it('should be false when transitions have not been loaded', () => {
      const { isTerminal } = useWorkflow('prospect_to_renter')

      expect(isTerminal.value).toBe(false)
    })

    it('should be false when transitions list is non-empty', async () => {
      vi.mocked(prospectApi.getAvailableTransitions).mockResolvedValue(mockTransitions)

      const { loadTransitions, isTerminal } = useWorkflow('prospect_to_renter')
      await loadTransitions(ENTITY_ID)

      expect(isTerminal.value).toBe(false)
    })

    it('should be true when transitions list is empty (terminal state)', async () => {
      vi.mocked(prospectApi.getAvailableTransitions).mockResolvedValue({
        ...mockTransitions,
        current_status: 'converted',
        transitions: []
      })

      const { loadTransitions, isTerminal } = useWorkflow('prospect_to_renter')
      await loadTransitions(ENTITY_ID)

      expect(isTerminal.value).toBe(true)
    })
  })

  describe('executeTransition', () => {
    it('should call transitionProspect and reload transitions on success', async () => {
      vi.mocked(prospectApi.getAvailableTransitions).mockResolvedValue(mockTransitions)
      vi.mocked(prospectApi.transitionProspect).mockResolvedValue(mockProspect as any)

      const { executeTransition, loading, error } = useWorkflow('prospect_to_renter')

      const result = await executeTransition(ENTITY_ID, 'approve')

      expect(loading.value).toBe(false)
      expect(error.value).toBeNull()
      expect(result).toEqual(mockProspect)
      expect(prospectApi.transitionProspect).toHaveBeenCalledWith(ENTITY_ID, { action: 'approve', reason: undefined })
      // Transitions are reloaded after the transition
      expect(prospectApi.getAvailableTransitions).toHaveBeenCalledWith(ENTITY_ID)
    })

    it('should forward the optional reason parameter', async () => {
      vi.mocked(prospectApi.getAvailableTransitions).mockResolvedValue(mockTransitions)
      vi.mocked(prospectApi.transitionProspect).mockResolvedValue(mockProspect as any)

      const { executeTransition } = useWorkflow('prospect_to_renter')

      await executeTransition(ENTITY_ID, 'reject', 'Does not meet income criteria')

      expect(prospectApi.transitionProspect).toHaveBeenCalledWith(ENTITY_ID, {
        action: 'reject',
        reason: 'Does not meet income criteria'
      })
    })

    it('should set error and re-throw on API failure', async () => {
      vi.mocked(prospectApi.transitionProspect).mockRejectedValue(new Error('Transition not allowed'))

      const { executeTransition, loading, error } = useWorkflow('prospect_to_renter')

      await expect(executeTransition(ENTITY_ID, 'approve')).rejects.toThrow('Transition not allowed')

      expect(loading.value).toBe(false)
      expect(error.value).toBe('Transition not allowed')
    })

    it('should use fallback error message when the thrown error has no message', async () => {
      vi.mocked(prospectApi.transitionProspect).mockRejectedValue({})

      const { executeTransition, error } = useWorkflow('prospect_to_renter')

      await expect(executeTransition(ENTITY_ID, 'approve')).rejects.toBeDefined()

      expect(error.value).toBe('Transition failed')
    })

    it('should not call the API for unsupported workflow types', async () => {
      const { executeTransition } = useWorkflow('unsupported_workflow')

      await executeTransition(ENTITY_ID, 'approve')

      expect(prospectApi.transitionProspect).not.toHaveBeenCalled()
    })
  })

  describe('lease_lifecycle', () => {
    const LEASE_ID = 'lease-xyz-456'

    const mockLeaseTransitions = {
      current_status: 'active',
      workflow_type: 'lease_lifecycle',
      transitions: ['terminate', 'renew', 'cancelled']
    }

    const mockLease = {
      id: LEASE_ID,
      status: 'terminated',
      leaseNumber: 'L-00123'
    }

    describe('loadTransitions', () => {
      it('should load transitions via leaseApi', async () => {
        vi.mocked(leaseApi.getAvailableTransitions).mockResolvedValue(mockLeaseTransitions)

        const { loadTransitions, transitions, loading, error } = useWorkflow('lease_lifecycle')

        const promise = loadTransitions(LEASE_ID)
        expect(loading.value).toBe(true)

        await promise

        expect(loading.value).toBe(false)
        expect(error.value).toBeNull()
        expect(transitions.value).toEqual(mockLeaseTransitions)
        expect(leaseApi.getAvailableTransitions).toHaveBeenCalledWith(LEASE_ID)
      })

      it('should set error on API failure', async () => {
        vi.mocked(leaseApi.getAvailableTransitions).mockRejectedValue(new Error('Lease not found'))

        const { loadTransitions, loading, error } = useWorkflow('lease_lifecycle')

        await loadTransitions(LEASE_ID)

        expect(loading.value).toBe(false)
        expect(error.value).toBe('Lease not found')
      })

      it('should not call prospectApi', async () => {
        vi.mocked(leaseApi.getAvailableTransitions).mockResolvedValue(mockLeaseTransitions)

        const { loadTransitions } = useWorkflow('lease_lifecycle')
        await loadTransitions(LEASE_ID)

        expect(prospectApi.getAvailableTransitions).not.toHaveBeenCalled()
      })
    })

    describe('canPerformAction', () => {
      it('should return true for available lease actions', async () => {
        vi.mocked(leaseApi.getAvailableTransitions).mockResolvedValue(mockLeaseTransitions)

        const { loadTransitions, canPerformAction } = useWorkflow('lease_lifecycle')
        await loadTransitions(LEASE_ID)

        expect(canPerformAction('terminate')).toBe(true)
        expect(canPerformAction('renew')).toBe(true)
        expect(canPerformAction('cancelled')).toBe(true)
      })

      it('should return false for unavailable actions', async () => {
        vi.mocked(leaseApi.getAvailableTransitions).mockResolvedValue(mockLeaseTransitions)

        const { loadTransitions, canPerformAction } = useWorkflow('lease_lifecycle')
        await loadTransitions(LEASE_ID)

        expect(canPerformAction('activate')).toBe(false)
      })
    })

    describe('isTerminal', () => {
      it('should be true when lease has no available transitions', async () => {
        vi.mocked(leaseApi.getAvailableTransitions).mockResolvedValue({
          ...mockLeaseTransitions,
          current_status: 'terminated',
          transitions: []
        })

        const { loadTransitions, isTerminal } = useWorkflow('lease_lifecycle')
        await loadTransitions(LEASE_ID)

        expect(isTerminal.value).toBe(true)
      })
    })

    describe('executeTransition', () => {
      it('should call transitionLease and reload transitions on success', async () => {
        vi.mocked(leaseApi.getAvailableTransitions).mockResolvedValue(mockLeaseTransitions)
        vi.mocked(leaseApi.transitionLease).mockResolvedValue(mockLease as any)

        const { executeTransition, loading, error } = useWorkflow('lease_lifecycle')

        const result = await executeTransition(LEASE_ID, 'terminate')

        expect(loading.value).toBe(false)
        expect(error.value).toBeNull()
        expect(result).toEqual(mockLease)
        expect(leaseApi.transitionLease).toHaveBeenCalledWith(LEASE_ID, { action: 'terminate', reason: undefined })
        expect(leaseApi.getAvailableTransitions).toHaveBeenCalledWith(LEASE_ID)
      })

      it('should forward the optional reason parameter', async () => {
        vi.mocked(leaseApi.getAvailableTransitions).mockResolvedValue(mockLeaseTransitions)
        vi.mocked(leaseApi.transitionLease).mockResolvedValue(mockLease as any)

        const { executeTransition } = useWorkflow('lease_lifecycle')

        await executeTransition(LEASE_ID, 'terminate', 'Lease violation')

        expect(leaseApi.transitionLease).toHaveBeenCalledWith(LEASE_ID, {
          action: 'terminate',
          reason: 'Lease violation'
        })
      })

      it('should set error and re-throw on API failure', async () => {
        vi.mocked(leaseApi.transitionLease).mockRejectedValue(new Error('Transition not allowed'))

        const { executeTransition, loading, error } = useWorkflow('lease_lifecycle')

        await expect(executeTransition(LEASE_ID, 'terminate')).rejects.toThrow('Transition not allowed')

        expect(loading.value).toBe(false)
        expect(error.value).toBe('Transition not allowed')
      })
    })
  })
})
