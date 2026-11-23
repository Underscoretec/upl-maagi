import { ref, computed } from 'vue'
import { prospectApi } from '@/services/prospectApi'

interface WorkflowTransitions {
  current_status: string
  workflow_type: string
  transitions: string[]
}

/**
 * Workflow-driver composable mirroring the maagi-ui PoC. Loads the
 * tenant-effective list of next actions for a workflow entity and exposes
 * helpers for checking which actions are currently allowed.
 *
 * Today only `prospect_to_renter` is wired; add `lease_lifecycle` etc. as the
 * matching service methods land in maagi-ui-final.
 */
export function useWorkflow(workflowType: string) {
  const transitions = ref<WorkflowTransitions | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function loadTransitions(entityId: string) {
    loading.value = true
    error.value = null
    try {
      if (workflowType === 'prospect_to_renter') {
        transitions.value = await prospectApi.getAvailableTransitions(entityId)
      }
    } catch (e: unknown) {
      error.value = e instanceof Error ? e.message : 'Failed to load transitions'
    } finally {
      loading.value = false
    }
  }

  function canPerformAction(action: string): boolean {
    return transitions.value?.transitions.includes(action) ?? false
  }

  const availableActions = computed(() => transitions.value?.transitions ?? [])

  const isTerminal = computed(
    () => transitions.value !== null && transitions.value.transitions.length === 0,
  )

  async function executeTransition(entityId: string, action: string, reason?: string) {
    loading.value = true
    error.value = null
    try {
      if (workflowType === 'prospect_to_renter') {
        const result = await prospectApi.transitionProspect(entityId, { action, reason })
        await loadTransitions(entityId)
        return result
      }
    } catch (e: unknown) {
      error.value = e instanceof Error ? e.message : 'Transition failed'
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
