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
    completeOnboarding: vi.fn()
  }
}))

describe('useOnboarding', () => {
  beforeEach(() => {
    vi.clearAllMocks()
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

      nextStep()
      expect(currentStep.value).toBe('complete')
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

      expect(currentStep.value).toBe('complete')
      expect(canGoNext.value).toBe(false)

      nextStep()
      expect(currentStep.value).toBe('complete')
    })
  })

  describe('updateAgencyBasics', () => {
    it('should successfully update agency basics', async () => {
      const { updateAgencyBasics, isLoading, error } = useOnboarding()

      const basics = {
        agencyName: 'Test Agency',
        firstName: 'John',
        lastName: 'Doe'
      }

      vi.mocked(onboardingService.updateAgencyBasics).mockResolvedValue({ agencyName: 'Test Agency' })

      expect(isLoading.value).toBe(false)

      const promise = updateAgencyBasics(basics)
      expect(isLoading.value).toBe(true)

      await promise

      expect(isLoading.value).toBe(false)
      expect(error.value).toBeNull()
      expect(onboardingService.updateAgencyBasics).toHaveBeenCalledWith(basics)
    })

    it('should handle update errors', async () => {
      const { updateAgencyBasics, isLoading, error } = useOnboarding()

      const basics = {
        agencyName: 'Test Agency',
        firstName: 'John',
        lastName: 'Doe'
      }

      const errorMessage = 'Failed to update'
      vi.mocked(onboardingService.updateAgencyBasics).mockRejectedValue(new Error(errorMessage))

      await expect(updateAgencyBasics(basics)).rejects.toThrow()

      expect(isLoading.value).toBe(false)
      expect(error.value).toContain(errorMessage)
    })
  })

  describe('selectSubscriptionPlan', () => {
    it('should successfully select subscription plan', async () => {
      const { selectSubscriptionPlan, isLoading, error } = useOnboarding()

      vi.mocked(onboardingService.selectSubscriptionPlan).mockResolvedValue({ plan: 'professional' })

      await selectSubscriptionPlan('professional')

      expect(isLoading.value).toBe(false)
      expect(error.value).toBeNull()
      expect(onboardingService.selectSubscriptionPlan).toHaveBeenCalledWith('professional')
    })
  })

  describe('savePreferences', () => {
    it('should successfully save setup preferences', async () => {
      const { savePreferences, isLoading, error } = useOnboarding()

      const prefs = {
        teamSize: 'solo' as const,
        hasMigrationData: false
      }

      vi.mocked(onboardingService.saveSetupPreferences).mockResolvedValue({ recommendedPath: 'solo_first' })

      await savePreferences(prefs)

      expect(isLoading.value).toBe(false)
      expect(error.value).toBeNull()
      expect(onboardingService.saveSetupPreferences).toHaveBeenCalledWith(prefs)
    })
  })

  describe('completeOnboarding', () => {
    it('should successfully complete onboarding', async () => {
      const { completeOnboarding, isLoading, error } = useOnboarding()

      vi.mocked(onboardingService.completeOnboarding).mockResolvedValue({ status: 'active' })

      await completeOnboarding()

      expect(isLoading.value).toBe(false)
      expect(error.value).toBeNull()
      expect(onboardingService.completeOnboarding).toHaveBeenCalled()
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

      expect(completionProgress.value).toBe(25) // 1 of 4 steps
    })
  })
})
