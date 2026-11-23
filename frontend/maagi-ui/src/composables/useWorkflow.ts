import { ref, computed } from 'vue'
import { prospectApi } from '@/services/prospectApi'
import { leaseApi } from '@/services/leaseApi'
import type { CreateLeaseRequest } from '@/types/lease'

interface WorkflowTransitions {
  current_status: string
  workflow_type: string
  transitions: string[]
}

export function useWorkflow(workflowType: string) {
  const transitions = ref<WorkflowTransitions | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  /**
   * Load available transitions for an entity
   */
  async function loadTransitions(entityId: string) {
    loading.value = true
    error.value = null
    try {
      if (workflowType === 'prospect_to_renter') {
        transitions.value = await prospectApi.getAvailableTransitions(entityId)
      } else if (workflowType === 'lease_lifecycle') {
        transitions.value = await leaseApi.getAvailableTransitions(entityId)
      }
    } catch (e: any) {
      error.value = e.message || 'Failed to load transitions'
    } finally {
      loading.value = false
    }
  }

  /**
   * Check if a specific action is available
   */
  function canPerformAction(action: string): boolean {
    return transitions.value?.transitions.includes(action) ?? false
  }

  /**
   * Get all available actions
   */
  const availableActions = computed(() => transitions.value?.transitions ?? [])

  /**
   * Check if the entity is in a terminal state
   */
  const isTerminal = computed(() => {
    return transitions.value !== null && transitions.value.transitions.length === 0
  })

  /**
   * Execute a transition
   */
  async function executeTransition(
    entityId: string,
    action: string,
    reason?: string,
    lease?: CreateLeaseRequest,
  ) {
    loading.value = true
    error.value = null
    try {
      if (workflowType === 'prospect_to_renter') {
        const result = await prospectApi.transitionProspect(entityId, { action, reason, lease })
        await loadTransitions(entityId)
        return result
      } else if (workflowType === 'lease_lifecycle') {
        const result = await leaseApi.transitionLease(entityId, { action, reason })
        await loadTransitions(entityId)
        return result
      }
    } catch (e: any) {
      error.value = e.message || 'Transition failed'
      throw e
    } finally {
      loading.value = false
    }
  }

  return {
    transitions,
    loading,
    error,
    loadTransitions,
    canPerformAction,
    availableActions,
    isTerminal,
    executeTransition,
  }
}
