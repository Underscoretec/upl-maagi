/**
 * Unit tests for useOnboarding composable
 */

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useOnboarding } from '../useOnboarding'
import { onboardingService } from '@/services/onboarding.service'

// Mock the service
vi.mock('@/services/onboarding.service', () => ({
  onboardingService: {
    saveSetupPreferences: vi.fn(),
    updateAgencyBasics: vi.fn(),
    selectSubscriptionPlan: vi.fn(),
    getOnboardingState: vi.fn(),
    completeOnboarding: vi.fn(),
    streamCompletion: vi.fn()
  }
}))

const mockInitializeFromWizardSignup = vi.hoisted(() => vi.fn())
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ initializeFromWizardSignup: mockInitializeFromWizardSignup })
}))

describe('useOnboarding', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    sessionStorage.clear()
  })

  describe('wizard state management', () => {
    it('should start with correct initial state', () => {
      const { currentStep, completionProgress, canGoNext, canGoPrevious } = useOnboarding()

      expect(currentStep.value).toBe('agency_basics')
      expect(completionProgress.value).toBe(0)
      expect(canGoNext.value).toBe(true)
      expect(canGoPrevious.value).toBe(false)
    })

    it('should navigate to next step', () => {
      const { currentStep, nextStep } = useOnboarding()

      expect(currentStep.value).toBe('agency_basics')

      nextStep()
      expect(currentStep.value).toBe('plan_selection')

      nextStep()
      expect(currentStep.value).toBe('team_size')

      // team_size is the last step of the 3-step wizard
      nextStep()
      expect(currentStep.value).toBe('team_size')
    })

    it('should navigate to previous step', () => {
      const { currentStep, nextStep, previousStep } = useOnboarding()

      nextStep()
      nextStep()
      expect(currentStep.value).toBe('team_size')

      previousStep()
      expect(currentStep.value).toBe('plan_selection')

      previousStep()
      expect(currentStep.value).toBe('agency_basics')
    })

    it('should not go beyond first step when going back', () => {
      const { currentStep, previousStep, canGoPrevious } = useOnboarding()

      expect(currentStep.value).toBe('agency_basics')
      expect(canGoPrevious.value).toBe(false)

      previousStep()
      expect(currentStep.value).toBe('agency_basics')
    })

    it('should not go beyond last step when going forward', () => {
      const { currentStep, nextStep, canGoNext } = useOnboarding()

      nextStep()
      nextStep()
      nextStep()

      expect(currentStep.value).toBe('team_size')
      expect(canGoNext.value).toBe(false)

      nextStep()
      expect(currentStep.value).toBe('team_size')
    })
  })

  describe('updateAgencyBasics', () => {
    it('should store agency basics locally without calling the API', async () => {
      const { updateAgencyBasics, isLoading, error, wizardState } = useOnboarding()

      const basics = {
        agencyName: 'Test Agency',
        firstName: 'John',
        lastName: 'Doe'
      }

      await updateAgencyBasics(basics)

      expect(isLoading.value).toBe(false)
      expect(error.value).toBeNull()
      expect(wizardState.value.agencyBasics).toEqual(basics)
      expect(wizardState.value.completedSteps).toContain('agency_basics')
      expect(onboardingService.updateAgencyBasics).not.toHaveBeenCalled()
    })
  })

  describe('selectSubscriptionPlan', () => {
    it('should store the selected plan locally without calling the API', async () => {
      const { selectSubscriptionPlan, isLoading, error, wizardState } = useOnboarding()

      await selectSubscriptionPlan('professional')

      expect(isLoading.value).toBe(false)
      expect(error.value).toBeNull()
      expect(wizardState.value.selectedPlan).toBe('professional')
      expect(wizardState.value.completedSteps).toContain('plan_selection')
      expect(onboardingService.selectSubscriptionPlan).not.toHaveBeenCalled()
    })
  })

  describe('savePreferences', () => {
    it('should store setup preferences locally without calling the API', async () => {
      const { savePreferences, isLoading, error, wizardState } = useOnboarding()

      const prefs = {
        teamSize: 'solo' as const,
        hasMigrationData: false
      }

      await savePreferences(prefs)

      expect(isLoading.value).toBe(false)
      expect(error.value).toBeNull()
      expect(wizardState.value.setupPreferences).toEqual(prefs)
      expect(wizardState.value.completedSteps).toContain('team_size')
      expect(onboardingService.saveSetupPreferences).not.toHaveBeenCalled()
    })
  })

  describe('completeOnboarding', () => {
    it('should submit wizard data, stream completion and initialize auth', async () => {
      const { completeOnboarding, updateAgencyBasics, selectSubscriptionPlan, savePreferences, isLoading, error, provisioningProgress } = useOnboarding()

      sessionStorage.setItem('magic_link_token', 'tok')
      sessionStorage.setItem('magic_link_email', 'a@b.com')

      const basics = { agencyName: 'Test Agency', firstName: 'John', lastName: 'Doe' }
      const prefs = { teamSize: 'solo' as const, hasMigrationData: false }
      await updateAgencyBasics(basics)
      await selectSubscriptionPlan('professional')
      await savePreferences(prefs)

      const user = { id: 'u1' }
      vi.mocked(onboardingService.completeOnboarding).mockResolvedValue({ correlationId: 'corr-1' } as any)
      vi.mocked(onboardingService.streamCompletion).mockResolvedValue({
        accessToken: 'at',
        refreshToken: 'rt',
        expiresIn: 900,
        user
      } as any)

      await completeOnboarding()

      expect(isLoading.value).toBe(false)
      expect(error.value).toBeNull()
      expect(onboardingService.completeOnboarding).toHaveBeenCalledWith({
        magicLinkToken: 'tok',
        email: 'a@b.com',
        agencyBasics: basics,
        subscriptionPlan: 'professional',
        setupPreferences: prefs
      })
      expect(onboardingService.streamCompletion).toHaveBeenCalledWith(
        'corr-1',
        expect.any(Function),
        expect.any(Function),
        expect.any(Function)
      )
      expect(mockInitializeFromWizardSignup).toHaveBeenCalledWith(user, 'at', 'rt', 900)
      expect(provisioningProgress.value).toBe(10)
      expect(sessionStorage.getItem('magic_link_token')).toBeNull()
    })

    it('should fail when the magic link token or email is missing', async () => {
      const { completeOnboarding, error } = useOnboarding()

      await expect(completeOnboarding()).rejects.toThrow('Missing magic link token or email')

      expect(error.value).toContain('Missing magic link token or email')
      expect(onboardingService.completeOnboarding).not.toHaveBeenCalled()
    })
  })

  describe('resetWizard', () => {
    it('should reset wizard to initial state', async () => {
      const { currentStep, nextStep, updateAgencyBasics, resetWizard, wizardState } = useOnboarding()

      // Move to different step
      nextStep()
      expect(currentStep.value).toBe('plan_selection')

      // Add some data
      const basics = {
        agencyName: 'Test Agency',
        firstName: 'John',
        lastName: 'Doe'
      }
      vi.mocked(onboardingService.updateAgencyBasics).mockResolvedValue({ agencyName: 'Test Agency' })
      await updateAgencyBasics(basics)

      // Reset
      resetWizard()

      expect(currentStep.value).toBe('agency_basics')
      expect(wizardState.value.agencyBasics).toBeUndefined()
      expect(wizardState.value.selectedPlan).toBeUndefined()
      expect(wizardState.value.setupPreferences).toBeUndefined()
    })
  })

  describe('progress tracking', () => {
    it('should calculate completion progress correctly', async () => {
      const { completionProgress, updateAgencyBasics } = useOnboarding()

      expect(completionProgress.value).toBe(0)

      // Complete one step
      vi.mocked(onboardingService.updateAgencyBasics).mockResolvedValue({ agencyName: 'Test' })
      await updateAgencyBasics({ agencyName: 'Test', firstName: 'John', lastName: 'Doe' })

      expect(completionProgress.value).toBe(33) // 1 of 3 steps
    })
  })
})
