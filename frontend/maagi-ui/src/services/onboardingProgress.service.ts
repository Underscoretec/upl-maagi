/**
 * User Onboarding Progress Service
 * Handles user-specific onboarding progress tracking and milestone management
 * (Post-signup dashboard onboarding)
 */

import type { AxiosInstance } from 'axios'
import { createApiClient, handleApiResponse } from './apiClient'
import type { ApiResponse } from '@/types/api'
import type {
  UserOnboardingProgress,
  InitializeOnboardingRequest,
  UpdateCurrentStepRequest,
  UpdateMilestonesRequest,
  OnboardingCompletionStats,
  OnboardingMilestones
} from '@/types/onboarding'

class OnboardingProgressService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient({
      timeout: 10000
    })
  }

  /**
   * Get current user's onboarding progress
   */
  async getOnboardingProgress(): Promise<UserOnboardingProgress> {
    try {
      const response = await this.client.get<ApiResponse<UserOnboardingProgress>>(
        '/users/me/onboarding-progress'
      )

      const data = handleApiResponse(response)

      // Convert snake_case to camelCase
      return this.normalizeProgress(data as any)
    } catch (error: any) {
      // If not found (404), return null instead of throwing
      if (error.response?.status === 404) {
        throw new Error('ONBOARDING_NOT_INITIALIZED')
      }

      const message = error.response?.data?.message || error.message || 'Failed to get onboarding progress'
      throw new Error(message)
    }
  }

  /**
   * Initialize onboarding progress for current user
   */
  async initializeOnboarding(request: InitializeOnboardingRequest): Promise<UserOnboardingProgress> {
    try {
      const response = await this.client.post<ApiResponse<UserOnboardingProgress>>(
        '/users/me/onboarding-progress',
        {
          team_size: request.teamSize,
          has_migration_data: request.hasMigrationData
        }
      )

      const data = handleApiResponse(response)
      return this.normalizeProgress(data as any)
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to initialize onboarding'
      throw new Error(message)
    }
  }

  /**
   * Update current onboarding step
   */
  async updateCurrentStep(request: UpdateCurrentStepRequest): Promise<void> {
    try {
      await this.client.patch(
        '/users/me/onboarding-progress/step',
        {
          current_step: request.currentStep
        }
      )
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to update current step'
      throw new Error(message)
    }
  }

  /**
   * Mark a specific milestone as complete
   */
  async markMilestoneComplete(milestone: keyof OnboardingMilestones): Promise<void> {
    try {
      await this.client.post(`/users/me/onboarding-progress/milestones/${milestone}`)
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to mark milestone complete'
      throw new Error(message)
    }
  }

  /**
   * Update multiple milestones at once
   */
  async updateMilestones(request: UpdateMilestonesRequest): Promise<void> {
    try {
      await this.client.patch(
        '/users/me/onboarding-progress/milestones',
        {
          milestones: request.milestones
        }
      )
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to update milestones'
      throw new Error(message)
    }
  }

  /**
   * Dismiss onboarding UI for current user
   */
  async dismissOnboarding(): Promise<void> {
    try {
      await this.client.post('/users/me/onboarding-progress/dismiss')
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to dismiss onboarding'
      throw new Error(message)
    }
  }

  /**
   * Manually complete onboarding for current user
   */
  async completeOnboarding(): Promise<void> {
    try {
      await this.client.post('/users/me/onboarding-progress/complete')
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to complete onboarding'
      throw new Error(message)
    }
  }

  /**
   * Get tenant-wide onboarding completion statistics (admin only)
   */
  async getCompletionStats(): Promise<OnboardingCompletionStats> {
    try {
      const response = await this.client.get<ApiResponse<OnboardingCompletionStats>>(
        '/tenants/current/onboarding-stats'
      )

      const data = handleApiResponse(response)

      // Convert snake_case to camelCase
      return {
        total: data.total,
        completed: data.completed,
        inProgress: data.in_progress || data.inProgress,
        dismissed: data.dismissed,
        completionRate: data.completion_rate || data.completionRate,
        byStep: data.by_step || data.byStep || {},
        byTeamSize: data.by_team_size || data.byTeamSize || {}
      } as OnboardingCompletionStats
    } catch (error: any) {
      const message = error.response?.data?.message || error.message || 'Failed to get completion stats'
      throw new Error(message)
    }
  }

  /**
   * Check if user needs to see onboarding UI
   * Returns true if onboarding is incomplete and not dismissed
   */
  async shouldShowOnboarding(): Promise<boolean> {
    try {
      const progress = await this.getOnboardingProgress()
      return !progress.completed && !progress.dismissed
    } catch (error: any) {
      // If onboarding not initialized, don't show it yet
      if (error.message === 'ONBOARDING_NOT_INITIALIZED') {
        return false
      }
      // On other errors, don't show onboarding to avoid blocking the user
      console.error('Error checking onboarding status:', error)
      return false
    }
  }

  /**
   * Normalize backend response from snake_case to camelCase
   */
  private normalizeProgress(data: any): UserOnboardingProgress {
    return {
      userId: data.user_id || data.userId,
      tenantId: data.tenant_id || data.tenantId,
      completed: data.completed,
      dismissed: data.dismissed,
      currentStep: data.current_step || data.currentStep,
      teamSize: data.team_size || data.teamSize,
      hasMigrationData: data.has_migration_data || data.hasMigrationData,
      milestones: data.milestones || {},
      completionPercentage: data.completion_percentage || data.completionPercentage || 0,
      nextRecommendedStep: data.next_recommended_step || data.nextRecommendedStep,
      createdAt: data.created_at || data.createdAt,
      updatedAt: data.updated_at || data.updatedAt,
      completedAt: data.completed_at || data.completedAt,
      dismissedAt: data.dismissed_at || data.dismissedAt
    }
  }
}

export const onboardingProgressService = new OnboardingProgressService()
