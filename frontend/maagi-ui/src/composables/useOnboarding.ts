/**
 * Onboarding Composable
 * Manages setup wizard state and multi-step onboarding flow
 */

import { ref, computed, readonly } from 'vue'
import { onboardingService } from '@/services/onboarding.service'
import { useAuthStore } from '@/stores/auth'
import type {
  SetupPreferences,
  AgencyBasics,
  OnboardingState,
  OnboardingStep,
  SubscriptionPlan,
  SetupWizardState,
  WizardStatusResponse
} from '@/types/onboarding'

// Define the order of setup wizard steps (3-step quick setup)
const WIZARD_STEPS: OnboardingStep[] = [
  'agency_basics',
  'plan_selection',
  'team_size'
]

export const useOnboarding = () => {
  // Wizard state
  const wizardState = ref<SetupWizardState>({
    currentStep: 'agency_basics',
    completedSteps: [],
    agencyBasics: undefined,
    selectedPlan: undefined,
    setupPreferences: undefined
  })

  const onboardingState = ref<OnboardingState | null>(null)
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  // Async provisioning state
  const provisioningStatus = ref<string | null>(null)
  const provisioningProgress = ref(0)

  // Computed properties
  const currentStep = computed(() => wizardState.value.currentStep)

  const currentStepIndex = computed(() => {
    return WIZARD_STEPS.indexOf(currentStep.value)
  })

  const completionProgress = computed(() => {
    const completed = wizardState.value.completedSteps.length
    const total = WIZARD_STEPS.length
    return Math.round((completed / total) * 100)
  })

  const canGoNext = computed(() => {
    return currentStepIndex.value < WIZARD_STEPS.length - 1
  })

  const canGoPrevious = computed(() => {
    return currentStepIndex.value > 0
  })

  /**
   * Save setup preferences (team size, migration data)
   * During wizard: Store locally without API calls
   */
  const savePreferences = async (prefs: SetupPreferences): Promise<void> => {
    isLoading.value = true
    error.value = null

    try {
      // Store data locally - no API call during wizard
      wizardState.value.setupPreferences = prefs

      // Mark step as completed
      if (!wizardState.value.completedSteps.includes('team_size')) {
        wizardState.value.completedSteps.push('team_size')
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to save preferences'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Update agency basics (name, user info)
   * During wizard: Store locally without API calls
   */
  const updateAgencyBasics = async (basics: AgencyBasics): Promise<void> => {
    isLoading.value = true
    error.value = null

    try {
      // Store data locally - no API call during wizard
      wizardState.value.agencyBasics = basics

      // Mark step as completed
      if (!wizardState.value.completedSteps.includes('agency_basics')) {
        wizardState.value.completedSteps.push('agency_basics')
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to update agency basics'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Select subscription plan
   * During wizard: Store locally without API calls
   */
  const selectSubscriptionPlan = async (plan: SubscriptionPlan): Promise<void> => {
    isLoading.value = true
    error.value = null

    try {
      // Store data locally - no API call during wizard
      wizardState.value.selectedPlan = plan

      // Mark step as completed
      if (!wizardState.value.completedSteps.includes('plan_selection')) {
        wizardState.value.completedSteps.push('plan_selection')
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to select subscription plan'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Get current onboarding state from server
   */
  const getOnboardingState = async (): Promise<void> => {
    isLoading.value = true
    error.value = null

    try {
      const state = await onboardingService.getOnboardingState()
      onboardingState.value = state
    } catch (err: any) {
      error.value = err.message || 'Failed to retrieve onboarding state'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Complete onboarding and finalize setup (Async flow with SSE/Polling)
   * This initiates async tenant and user provisioning, then streams completion via SSE.
   *
   * Flow:
   * 1. Initiate signup (creates tenant, returns correlation_id)
   * 2. Stream completion status via SSE (with automatic polling fallback)
   * 3. User provisioning happens asynchronously in backend
   * 4. When complete, tokens are returned and stored
   * 5. Initialize auth store with tokens and user data
   */
  const completeOnboarding = async (): Promise<void> => {
    isLoading.value = true
    error.value = null
    provisioningStatus.value = 'Initiating signup...'
    provisioningProgress.value = 0

    try {
      // Get magic link token from session storage
      const magicLinkToken = sessionStorage.getItem('magic_link_token')
      const email = sessionStorage.getItem('magic_link_email')

      if (!magicLinkToken || !email) {
        throw new Error('Missing magic link token or email. Please start signup again.')
      }

      // Validate we have all required data
      if (!wizardState.value.agencyBasics || !wizardState.value.selectedPlan) {
        throw new Error('Please complete all wizard steps before finishing.')
      }

      // Step 1: Initiate async signup (returns correlation_id immediately)
      const initiationResponse = await onboardingService.completeOnboarding({
        magicLinkToken,
        email,
        agencyBasics: wizardState.value.agencyBasics,
        subscriptionPlan: wizardState.value.selectedPlan,
        setupPreferences: wizardState.value.setupPreferences || {
          teamSize: 'solo',
          hasMigrationData: false
        }
      })

      provisioningStatus.value = 'Setting up your account...'
      provisioningProgress.value = 10

      // Step 2: Stream completion status via SSE (with automatic polling fallback)
      const completionStatus = await onboardingService.streamCompletion(
        initiationResponse.correlationId,
        // onProgress callback
        (status: WizardStatusResponse) => {
          provisioningStatus.value = status.message
          provisioningProgress.value = status.progress
        },
        // onComplete callback
        (status: WizardStatusResponse) => {
          provisioningStatus.value = 'Account setup complete!'
          provisioningProgress.value = 100
        },
        // onError callback
        (err: Error) => {
          error.value = err.message
          provisioningStatus.value = 'Setup failed'
        }
      )

      // Step 3: Initialize auth store with tokens and user data
      // This ensures the user can access the dashboard after wizard completion
      if (completionStatus.accessToken && completionStatus.user) {
        const authStore = useAuthStore()
        authStore.initializeFromWizardSignup(
          completionStatus.user,
          completionStatus.accessToken,
          completionStatus.refreshToken,
          completionStatus.expiresIn
        )

        provisioningStatus.value = 'Authentication initialized - redirecting...'
      }

      // Clear session storage
      sessionStorage.removeItem('magic_link_token')
      sessionStorage.removeItem('magic_link_email')
    } catch (err: any) {
      error.value = err.message || 'Failed to complete onboarding'
      provisioningStatus.value = 'Setup failed'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Navigate to next step in wizard
   */
  const nextStep = () => {
    if (canGoNext.value) {
      const nextIndex = currentStepIndex.value + 1
      wizardState.value.currentStep = WIZARD_STEPS[nextIndex]
    }
  }

  /**
   * Navigate to previous step in wizard
   */
  const previousStep = () => {
    if (canGoPrevious.value) {
      const prevIndex = currentStepIndex.value - 1
      wizardState.value.currentStep = WIZARD_STEPS[prevIndex]
    }
  }

  /**
   * Go to specific step
   */
  const goToStep = (step: OnboardingStep) => {
    if (WIZARD_STEPS.includes(step)) {
      wizardState.value.currentStep = step
    }
  }

  /**
   * Reset wizard state
   */
  const resetWizard = () => {
    wizardState.value = {
      currentStep: 'agency_basics',
      completedSteps: [],
      agencyBasics: undefined,
      selectedPlan: undefined,
      setupPreferences: undefined
    }
    onboardingState.value = null
    error.value = null
  }

  /**
   * Clear error message
   */
  const clearError = () => {
    error.value = null
  }

  return {
    // State (readonly)
    currentStep: readonly(currentStep),
    completionProgress: readonly(completionProgress),
    onboardingState: readonly(onboardingState),
    isLoading: readonly(isLoading),
    error: readonly(error),
    canGoNext: readonly(canGoNext),
    canGoPrevious: readonly(canGoPrevious),
    wizardState: readonly(wizardState),
    provisioningStatus: readonly(provisioningStatus),
    provisioningProgress: readonly(provisioningProgress),

    // Methods
    savePreferences,
    updateAgencyBasics,
    selectSubscriptionPlan,
    getOnboardingState,
    completeOnboarding,
    nextStep,
    previousStep,
    goToStep,
    resetWizard,
    clearError
  }
}
